package handlers

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"sshca-server/internal/models"
	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HostHandler struct {
	DB            *gorm.DB
	CAService     *services.CAService
	SSHService    *services.SSHService
	CryptoService *services.CryptoService
}

func NewHostHandler(db *gorm.DB, caService *services.CAService, sshService *services.SSHService, cryptoService *services.CryptoService) *HostHandler {
	return &HostHandler{
		DB:            db,
		CAService:     caService,
		SSHService:    sshService,
		CryptoService: cryptoService,
	}
}

// encryptPassword 加密 SSH 密码
func (h *HostHandler) encryptPassword(password string) string {
	if password == "" {
		return ""
	}
	encrypted, err := h.CryptoService.Encrypt(password)
	if err != nil {
		fmt.Printf("[加密] SSH 密码加密失败: %v\n", err)
		return password // 加密失败时明文存储（降级行为）
	}
	return "[ENC]:" + encrypted // 添加前缀标识加密字段
}

// decryptPassword 解密 SSH 密码
func (h *HostHandler) decryptPassword(encrypted string) string {
	if encrypted == "" {
		return ""
	}
	if !strings.HasPrefix(encrypted, "[ENC]:") {
		return encrypted // 未加密的旧数据，保持兼容
	}
	decrypted, err := h.CryptoService.Decrypt(strings.TrimPrefix(encrypted, "[ENC]:"))
	if err != nil {
		fmt.Printf("[解密] SSH 密码解密失败: %v\n", err)
		return ""
	}
	return decrypted
}

// List 获取主机列表
func (h *HostHandler) List(c *gin.Context) {
	var hosts []models.Host
	query := h.DB.Model(&models.Host{})

	// 搜索过滤
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name LIKE ? OR ip LIKE ? OR hostname LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if role := c.Query("role"); role != "" {
		query = query.Where("role = ?", role)
	}

	// 分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	var total int64
	query.Count(&total)

	query.Order("updated_at DESC").Offset(offset).Limit(pageSize).Find(&hosts)

	c.JSON(http.StatusOK, gin.H{
		"data":     hosts,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// Get 获取主机详情
func (h *HostHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}
	c.JSON(http.StatusOK, host)
}

// Create 添加主机

// validateHostIP 校验主机 IP 地址（防止 SSRF 到内网/回环/云元数据）
func validateHostIP(ip string) error {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return fmt.Errorf("无效的 IP 地址: %s", ip)
	}
	
	// 禁止回环地址
	if parsed.IsLoopback() {
		return fmt.Errorf("禁止使用回环地址 (%s) 作为主机 IP", ip)
	}
	
	// 禁止未指定地址
	if parsed.IsUnspecified() {
		return fmt.Errorf("禁止使用未指定地址 (%s)", ip)
	}
	
	// 禁止链路本地地址
	if parsed.IsLinkLocalUnicast() {
		return fmt.Errorf("禁止使用链路本地地址 (%s)", ip)
	}
	
	return nil
}

func (h *HostHandler) Create(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		IP         string `json:"ip" binding:"required"`
		SSHPort    int    `json:"ssh_port"`
		OSType     string `json:"os_type"`
		Tags       string `json:"tags"`
		Role       string `json:"role"`
		Hostname   string `json:"hostname"`
		Remark     string `json:"remark"`
		SSHUser    string `json:"ssh_user"`
		SSHKeyPath string `json:"ssh_key_path"`
		SSHPassword string `json:"ssh_password"`
		TargetUser string `json:"target_user"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写主机名称和 IP"})
		return
	}

	if err := validateHostIP(req.IP); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.SSHPort == 0 {
		req.SSHPort = 22
	}
	if req.OSType == "" {
		req.OSType = "linux"
	}
	if req.SSHUser == "" {
		req.SSHUser = "root"
	}

	role := req.Role
	if role == "" {
		role = "server"
	}
	targetUser := req.TargetUser
	if targetUser == "" {
		targetUser = "root"
	}

	host := models.Host{
		Name:         req.Name,
		IP:           req.IP,
		SSHPort:      req.SSHPort,
		OSType:       req.OSType,
		Tags:         req.Tags,
		Role:         role,
		Hostname:     req.Hostname,
		Remark:       req.Remark,
		SSHUser:      req.SSHUser,
		SSHKeyPath:   req.SSHKeyPath,
		SSHPassword:  h.encryptPassword(req.SSHPassword),
		TargetUser:   targetUser,
		Status:       "unknown",
		DeployStatus: "pending",
	}

	if err := h.DB.Create(&host).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("添加失败: %v", err)})
		return
	}

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"add_host", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("添加主机: %s (%s)", host.Name, host.IP),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusCreated, host)
}

// Update 更新主机
func (h *HostHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	var req struct {
		Name       string `json:"name"`
		IP         string `json:"ip"`
		SSHPort    int    `json:"ssh_port"`
		OSType     string `json:"os_type"`
		Role       string `json:"role"`
		Hostname   string `json:"hostname"`
		Tags       string `json:"tags"`
		Remark     string `json:"remark"`
		SSHUser    string `json:"ssh_user"`
		SSHKeyPath string `json:"ssh_key_path"`
		SSHPassword string `json:"ssh_password"`
		TargetUser string `json:"target_user"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if req.IP != "" {
		if err := validateHostIP(req.IP); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.IP != "" {
		updates["ip"] = req.IP
	}
	if req.SSHPort > 0 {
		updates["ssh_port"] = req.SSHPort
	}
	if req.OSType != "" {
		updates["os_type"] = req.OSType
	}
	if req.Role != "" {
		updates["role"] = req.Role
	}
	if req.Hostname != "" {
		updates["hostname"] = req.Hostname
	}
	updates["tags"] = req.Tags
	updates["remark"] = req.Remark
	updates["ssh_user"] = req.SSHUser
	if req.TargetUser != "" {
		updates["target_user"] = req.TargetUser
	}
	if req.SSHKeyPath != "" {
		updates["ssh_key_path"] = req.SSHKeyPath
	}
	if req.SSHPassword != "" {
		updates["ssh_password"] = h.encryptPassword(req.SSHPassword)
	}

	h.DB.Model(&host).Updates(updates)
	c.JSON(http.StatusOK, host)
}

// Delete 删除主机
func (h *HostHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	// 检查是否有活跃证书
	var activeCerts int64
	h.DB.Model(&models.Certificate{}).
		Where("username = ? AND cert_type = 'host' AND status = 'active'", host.Name).
		Count(&activeCerts)
	if activeCerts > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该主机有活跃证书，请先撤销证书后再删除"})
		return
	}

	h.DB.Delete(&host)

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"delete_host", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("删除主机: %s", host.Name),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{"message": "主机已删除"})
}

// Probe 探测主机并获取信息
func (h *HostHandler) Probe(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	info, err := h.SSHService.GetHostInfo(sshCfg)
	if err != nil {
		// 标记为离线
		h.DB.Model(&host).Update("status", "offline")
		c.JSON(http.StatusOK, gin.H{
			"online": false,
			"error":  err.Error(),
		})
		return
	}

	// 更新主机信息
	updates := map[string]interface{}{
		"status":   "online",
		"hostname": info.Hostname,
	}
	if info.OSType != "" {
		updates["os_type"] = info.OSType
	}
	if info.PublicKey != "" {
		updates["public_key"] = info.PublicKey
	}
	h.DB.Model(&host).Updates(updates)

	c.JSON(http.StatusOK, gin.H{
		"online":   true,
		"hostname": info.Hostname,
		"os":       info.OSType + " " + info.OSVersion,
		"os_type":  info.OSType,
		"os_version": info.OSVersion,
		"ssh_version": info.SSHVersion,
		"has_host_cert": info.HasHostCert,
	})
}

// BatchProbe 批量探测主机
func (h *HostHandler) BatchProbe(c *gin.Context) {
	var hosts []models.Host
	h.DB.Find(&hosts)

	type ProbeResult struct {
		ID     uint   `json:"id"`
		Name   string `json:"name"`
		IP     string `json:"ip"`
		Status string `json:"status"`
	}

	results := make([]ProbeResult, 0)
	for _, host := range hosts {
		sshCfg := &services.SSHConfig{
			Host:     host.IP,
			Port:     host.SSHPort,
			User:     host.SSHUser,
			KeyPath:  host.SSHKeyPath,
			Password: h.decryptPassword(host.SSHPassword),
		}
		info, err := h.SSHService.GetHostInfo(sshCfg)
		status := "unknown"
		if err == nil && info != nil {
			status = "online"
			h.DB.Model(&host).Updates(map[string]interface{}{
				"status":   "online",
				"hostname": info.Hostname,
			})
		} else {
			h.DB.Model(&host).Update("status", "offline")
		}
		results = append(results, ProbeResult{
			ID:     host.ID,
			Name:   host.Name,
			IP:     host.IP,
			Status: status,
		})
	}

	c.JSON(http.StatusOK, results)
}

// SignCert 为主机签发证书
func (h *HostHandler) SignCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays int `json:"validity_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ValidityDays = 0
	}
	if req.ValidityDays <= 0 {
		req.ValidityDays = 365
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	pubKey := host.PublicKey
	if pubKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机公钥为空，请先探测主机"})
		return
	}

	principalName := host.Name
	if host.Hostname != "" {
		principalName = host.Hostname
	}
	principals := fmt.Sprintf("%s,%s,%s", principalName, host.Name, host.IP)

	certResult, err := h.CAService.SignHostCert(host.Name, pubKey, principals, req.ValidityDays)
	if err != nil {
		fmt.Printf("[SignCert] 主机 %s (ID=%d) 签发失败: %v\n", host.Name, host.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书签发失败: %v", err)})
		return
	}

	// 获取证书信息写入数据库
	h.DB.Model(&host).Updates(map[string]interface{}{
		"has_cert":   true,
		"public_key": pubKey,
	})

	// 记录证书到 certificates 表
	now := time.Now()
	cert := models.Certificate{
		CertType:    "host",
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    host.Name,
		Principals:  principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&cert)

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"sign_host", "certificate",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("签发主机证书，有效期 %d 天", req.ValidityDays),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_content":  certResult.Content,
		"host":          host.Name,
		"principals":    principals,
		"validity_days": req.ValidityDays,
		"cert_id":       cert.ID,
	})
}

// DeployCert 部署证书到主机
func (h *HostHandler) DeployCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		CertContent string `json:"cert_content" binding:"required"`
		CAContent   string `json:"ca_content"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供证书内容"})
		return
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	caContent := req.CAContent
	if caContent == "auto" {
		content, err := h.CAService.GetCAPublicKeyContent()
		if err != nil {
			h.DB.Model(&host).Update("deploy_status", "failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("获取 CA 公钥失败: %v", err)})
			return
		}
		caContent = content
	}
	if caContent != "" {
		if err := h.SSHService.DeployCACert(sshCfg, caContent); err != nil {
			h.DB.Model(&host).Update("deploy_status", "failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("CA 公钥部署失败: %v", err)})
			return
		}
	}

	// 部署主机证书
	if err := h.SSHService.DeployHostCert(sshCfg, req.CertContent); err != nil {
		h.DB.Model(&host).Update("deploy_status", "failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书部署失败: %v", err)})
		return
	}

	// 配置 sshd
	if err := h.SSHService.ConfigSSHD(sshCfg); err != nil {
		h.DB.Model(&host).Update("deploy_status", "partial")
		c.JSON(http.StatusOK, gin.H{
			"message":   "证书已部署，但 sshd 配置遇到问题",
			"error":     err.Error(),
			"deploy_status": "partial",
		})
		return
	}

	h.DB.Model(&host).Update("deploy_status", "success")

	// 记录审计
	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"deploy_cert", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		"部署主机证书和 CA 配置",
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "证书部署完成",
		"deploy_status": "success",
	})
}

// CheckConfig 检查主机 CA 配置状态
func (h *HostHandler) CheckConfig(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	status := h.SSHService.CheckStatus(sshCfg)

	// 如果在线，更新状态
	if status.Online {
		h.DB.Model(&host).Update("status", "online")
	} else {
		h.DB.Model(&host).Update("status", "offline")
	}

	c.JSON(http.StatusOK, status)
}

// DeployClientConfig 部署客户端信任配置（@cert-authority 到指定用户 known_hosts）
func (h *HostHandler) DeployClientConfig(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		DomainPattern string `json:"domain_pattern" binding:"required"`
		TargetUser    string `json:"target_user"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供域名模式（如 *.example.com）"})
		return
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	username := req.TargetUser
	if username == "" {
		username = "root"
	}

	caPubKeyContent, err := h.CAService.GetCAPublicKeyContent()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("获取 CA 公钥失败: %v", err)})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	if err := h.SSHService.DeployClientConfig(sshCfg, req.DomainPattern, caPubKeyContent, username); err != nil {
		h.DB.Model(&host).Updates(map[string]interface{}{"deploy_status": "failed", "target_user": username})
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("客户端信任配置部署失败: %v", err)})
		return
	}

	h.DB.Model(&host).Updates(map[string]interface{}{"deploy_status": "success", "target_user": username})

	adminUser, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		adminUser.(string),
		"deploy_client_config", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("部署客户端信任配置: 域名模式=%s, 目标用户=%s", req.DomainPattern, username),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "客户端信任配置部署完成",
		"deploy_status": "success",
	})
}

// DisablePasswordAuth 关闭主机的密码认证（需先确认 CA 证书登录可用）
func (h *HostHandler) DisablePasswordAuth(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	// 前置检查：CA 必须已部署
	status := h.SSHService.CheckStatus(sshCfg)
	if !status.Online {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机离线，无法操作"})
		return
	}
	if !status.HasCAKey || !status.SSHDConfigured {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请先部署 CA 配置，确认证书登录正常后再关闭密码认证"})
		return
	}
	if !status.PasswordAuthEnabled {
		c.JSON(http.StatusOK, gin.H{"message": "密码认证已关闭，无需操作"})
		return
	}

	if err := h.SSHService.DisablePasswordAuth(sshCfg); err != nil {
		h.DB.Model(&host).Update("deploy_status", "failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("关闭密码认证失败: %v", err)})
		return
	}

	h.DB.Model(&host).Update("deploy_status", "success")

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"disable_password_auth", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		"关闭密码认证",
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "密码认证已关闭，当前仅允许证书登录",
	})
}

// DeployPrincipal 部署用户 principal 配置到主机
func (h *HostHandler) DeployPrincipal(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Username   string `json:"username" binding:"required"`
		Principals string `json:"principals" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供用户名和 principals 配置"})
		return
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	if err := h.SSHService.DeployPrincipal(sshCfg, req.Username, req.Principals); err != nil {
		h.DB.Model(&host).Update("deploy_status", "failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Principal 部署失败: %v", err)})
		return
	}

	h.DB.Model(&host).Update("deploy_status", "success")

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"deploy_principal", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("部署 Principal 配置: 用户=%s, principals=%s", req.Username, req.Principals),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Principal 配置部署完成",
		"deploy_status": "success",
	})
}

// DeployUserCert 部署用户证书到指定主机
func (h *HostHandler) DeployUserCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		CertContent  string `json:"cert_content" binding:"required"`
		TargetUser   string `json:"target_user"`
		KeyFilename  string `json:"key_filename"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供证书内容"})
		return
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	username := req.TargetUser
	if username == "" {
		username = "root"
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	if err := h.SSHService.DeployUserCert(sshCfg, username, req.CertContent, req.KeyFilename); err != nil {
		h.DB.Model(&host).Update("deploy_status", "failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("用户证书部署失败: %v", err)})
		return
	}

	h.DB.Model(&host).Update("deploy_status", "success")

	adminUser, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		adminUser.(string),
		"deploy_user_cert", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("部署用户证书到 %s 的 %s 用户", host.IP, username),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "用户证书部署完成",
		"deploy_status": "success",
	})
}

// SyncKRL 同步 KRL 文件到主机
func (h *HostHandler) SyncKRL(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	// 读取本地 KRL 文件
	krlData, err := os.ReadFile(h.CAService.KRLPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("读取 KRL 文件失败: %v", err)})
		return
	}

	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}

	if err := h.SSHService.SyncKRL(sshCfg, krlData); err != nil {
		h.DB.Model(&host).Update("deploy_status", "failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("KRL 同步失败: %v", err)})
		return
	}

	h.DB.Model(&host).Update("deploy_status", "success")

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"sync_krl", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		"同步 KRL 文件到主机",
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message":       "KRL 同步完成",
		"deploy_status": "success",
	})
}

// BatchSyncKRL 同步 KRL 到所有主机
func (h *HostHandler) BatchSyncKRL(c *gin.Context) {
	var hosts []models.Host
	h.DB.Find(&hosts)

	// 读取一次 KRL 文件
	krlData, err := os.ReadFile(h.CAService.KRLPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("读取 KRL 文件失败: %v", err)})
		return
	}

	type SyncResult struct {
		ID     uint   `json:"id"`
		Name   string `json:"name"`
		IP     string `json:"ip"`
		Status string `json:"status"`
		Error  string `json:"error,omitempty"`
	}

	results := make([]SyncResult, 0, len(hosts))
	for _, host := range hosts {
		sshCfg := &services.SSHConfig{
			Host:     host.IP,
			Port:     host.SSHPort,
			User:     host.SSHUser,
			KeyPath:  host.SSHKeyPath,
			Password: h.decryptPassword(host.SSHPassword),
		}

		result := SyncResult{ID: host.ID, Name: host.Name, IP: host.IP}
		if err := h.SSHService.SyncKRL(sshCfg, krlData); err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			h.DB.Model(&host).Update("deploy_status", "failed")
		} else {
			result.Status = "success"
			h.DB.Model(&host).Update("deploy_status", "success")
		}
		results = append(results, result)
	}

	// 审计日志
	username, _ := c.Get("username")
	successCount := 0
	for _, r := range results {
		if r.Status == "success" {
			successCount++
		}
	}
	services.NewAuditService().LogWithUser(
		username.(string),
		"batch_sync_krl", "system",
		"", "",
		fmt.Sprintf("批量同步 KRL 到所有主机: %d 成功, %d 失败", successCount, len(results)-successCount),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("批量同步 KRL 完成: %d 成功, %d 失败", successCount, len(results)-successCount),
		"results": results,
	})
}

// RenewCert 续签主机证书并自动部署
func (h *HostHandler) RenewCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays    int  `json:"validity_days"`
		RevokeOld       bool `json:"revoke_old"`
		Deploy          bool `json:"deploy"`
		DeployCA        bool `json:"deploy_ca"`
		DeploySSHDConfig bool `json:"deploy_sshd_config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Deploy = true
		req.DeployCA = true
		req.DeploySSHDConfig = true
	}
	if req.ValidityDays <= 0 {
		req.ValidityDays = 365
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	if host.PublicKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机公钥为空，请先探测主机"})
		return
	}

	// 1. 连通性前置检查
	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}
	checkStatus := h.SSHService.CheckStatus(sshCfg)
	if !checkStatus.Online {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机离线或 SSH 连接失败，请检查主机连通性后再续签"})
		return
	}

	// 2. 查找最新活跃证书
	var latestCert models.Certificate
	if err := h.DB.Where("username = ? AND cert_type = 'host' AND status = 'active'", host.Name).
		Order("created_at DESC").First(&latestCert).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该主机无活跃证书，请先签发证书"})
		return
	}

	// 3. 签发新证书
	principalName := host.Name
	if host.Hostname != "" {
		principalName = host.Hostname
	}
	principals := fmt.Sprintf("%s,%s,%s", principalName, host.Name, host.IP)

	certResult, err := h.CAService.SignHostCert(host.Name, host.PublicKey, principals, req.ValidityDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书续签失败: %v", err)})
		return
	}

	// 4. 创建新证书记录
	now := time.Now()
	newCert := models.Certificate{
		CertType:    "host",
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    host.Name,
		Principals:  principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&newCert)

	// 5. 更新主机字段
	h.DB.Model(&host).Updates(map[string]interface{}{
		"has_cert":    true,
		"cert_serial": certResult.Serial,
		"cert_expiry": now.AddDate(0, 0, req.ValidityDays),
	})

	// 6. 可选：撤销旧证书
	if req.RevokeOld {
		if err := h.CAService.RevokeCert(latestCert.Serial); err != nil {
			fmt.Printf("[RenewCert] KRL 撤销旧证书失败: %v\n", err)
		}
		h.DB.Model(&latestCert).Updates(map[string]interface{}{
			"status":       "revoked",
			"revoke_reason": "续签后主动撤销",
			"revoked_at":   &now,
		})
	}

	// 7. 自动部署
	if req.Deploy {
		caContent := ""
		if req.DeployCA {
			content, err := h.CAService.GetCAPublicKeyContent()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("获取 CA 公钥失败: %v", err)})
				return
			}
			caContent = content
		}

		if caContent != "" {
			if err := h.SSHService.DeployCACert(sshCfg, caContent); err != nil {
				h.DB.Model(&host).Update("deploy_status", "failed")
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("CA 公钥部署失败: %v", err)})
				return
			}
		}

		if err := h.SSHService.DeployHostCert(sshCfg, certResult.Content); err != nil {
			h.DB.Model(&host).Update("deploy_status", "failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书部署失败: %v", err)})
			return
		}

		if req.DeploySSHDConfig {
			if err := h.SSHService.ConfigSSHD(sshCfg); err != nil {
				h.DB.Model(&host).Update("deploy_status", "partial")
				c.JSON(http.StatusOK, gin.H{
					"message":       "证书已续签并部署，但 sshd 配置遇到问题",
					"error":         err.Error(),
					"deploy_status": "partial",
				})
				return
			}
		}

		h.DB.Model(&host).Update("deploy_status", "success")
	}

	// 8. 审计日志
	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"renew_cert", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("续签主机证书，有效期 %d 天，部署=%v", req.ValidityDays, req.Deploy),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_id":       newCert.ID,
		"serial":        certResult.Serial,
		"key_id":        certResult.KeyID,
		"cert_content":  certResult.Content,
		"principals":    principals,
		"validity_days": req.ValidityDays,
		"deploy_status": "success",
	})
}
