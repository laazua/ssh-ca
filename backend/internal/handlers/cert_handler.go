package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"sshca-server/internal/models"
	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CertHandler struct {
	DB         *gorm.DB
	CAService  *services.CAService
}

func NewCertHandler(db *gorm.DB, caService *services.CAService) *CertHandler {
	return &CertHandler{
		DB:        db,
		CAService: caService,
	}
}

// List 获取证书列表
func (h *CertHandler) List(c *gin.Context) {
	var certs []models.Certificate
	query := h.DB.Model(&models.Certificate{})

	if certType := c.Query("type"); certType != "" {
		query = query.Where("cert_type = ?", certType)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("username LIKE ? OR key_id LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%")
	}
	if expiring := c.Query("expiring"); expiring == "true" {
		expireDate := time.Now().AddDate(0, 0, 14) // 14 天内过期
		query = query.Where("valid_before <= ? AND valid_before > ? AND status = 'active'",
			expireDate, time.Now())
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	offset := (page - 1) * pageSize

	var total int64
	query.Count(&total)

	query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&certs)

	c.JSON(http.StatusOK, gin.H{
		"data":     certs,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// Get 获取证书详情
func (h *CertHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var cert models.Certificate
	if err := h.DB.First(&cert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}

	// 获取证书文件内容（CertContent 字段因 json:"-" 不自动序列化）
	content, err := h.CAService.GetCertContent(cert.Serial)
	certContent := ""
	if err == nil {
		certContent = content
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            cert.ID,
		"serial":        cert.Serial,
		"key_id":        cert.KeyID,
		"cert_type":     cert.CertType,
		"username":      cert.Username,
		"principals":    cert.Principals,
		"ca_pub_key_fp": cert.CAPubKeyFP,
		"valid_after":   cert.ValidAfter,
		"valid_before":  cert.ValidBefore,
		"status":        cert.Status,
		"revoke_reason": cert.RevokeReason,
		"issued_by":     cert.IssuedBy,
		"cert_content":  certContent,
		"created_at":    cert.CreatedAt,
		"revoked_at":    cert.RevokedAt,
	})
}

// Revoke 撤销证书
func (h *CertHandler) Revoke(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Reason string `json:"reason"`
	}
	c.ShouldBindJSON(&req)

	var cert models.Certificate
	if err := h.DB.First(&cert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}

	if cert.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只能撤销活跃状态的证书"})
		return
	}

	// 调用 CA 服务撤销
	if err := h.CAService.RevokeCert(cert.Serial); err != nil {
		// KRL 撤销失败，但仍然标记为撤销
		fmt.Printf("[Cert] KRL 撤销失败: %v\n", err)
	}

	now := time.Now()
	h.DB.Model(&cert).Updates(map[string]interface{}{
		"status":       "revoked",
		"revoke_reason": req.Reason,
		"revoked_at":   &now,
	})

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"revoke_cert", "certificate",
		fmt.Sprintf("%d", cert.ID), cert.Username,
		fmt.Sprintf("撤销证书: %s, 原因: %s", cert.KeyID, req.Reason),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{"message": "证书已撤销"})
}

// Stats 证书统计
func (h *CertHandler) Stats(c *gin.Context) {
	var total, active, revoked, expired, expiring int64

	h.DB.Model(&models.Certificate{}).Count(&total)
	h.DB.Model(&models.Certificate{}).Where("status = 'active'").Count(&active)
	h.DB.Model(&models.Certificate{}).Where("status = 'revoked'").Count(&revoked)
	h.DB.Model(&models.Certificate{}).Where("status = 'expired' OR valid_before < ?", time.Now()).Count(&expired)
	h.DB.Model(&models.Certificate{}).
		Where("status = 'active' AND valid_before <= ? AND valid_before > ?",
			time.Now().AddDate(0, 0, 14), time.Now()).
		Count(&expiring)

	// 主机/用户证书分类统计
	var hostCerts, userCerts int64
	h.DB.Model(&models.Certificate{}).Where("cert_type = 'host'").Count(&hostCerts)
	h.DB.Model(&models.Certificate{}).Where("cert_type = 'user'").Count(&userCerts)

	c.JSON(http.StatusOK, gin.H{
		"total":    total,
		"active":   active,
		"revoked":  revoked,
		"expired":  expired,
		"expiring": expiring,
		"details": gin.H{
			"host_certs": hostCerts,
			"user_certs": userCerts,
		},
	})
}

// Renew 续签证书
func (h *CertHandler) Renew(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays int  `json:"validity_days"`
		RevokeOld    bool `json:"revoke_old"`
	}
	c.ShouldBindJSON(&req)

	var oldCert models.Certificate
	if err := h.DB.First(&oldCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}

	if oldCert.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只能续签活跃状态的证书"})
		return
	}

	if req.ValidityDays <= 0 {
		req.ValidityDays = int(time.Until(oldCert.ValidBefore).Hours() / 24)
		if req.ValidityDays <= 0 {
			req.ValidityDays = 30
		}
	}

	var pubKey string
	var entityName string

	if oldCert.CertType == "host" {
		var host models.Host
		if err := h.DB.Where("name = ?", oldCert.Username).First(&host).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "关联的主机不存在"})
			return
		}
		if host.PublicKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "主机公钥为空，请先探测主机"})
			return
		}
		pubKey = host.PublicKey
		entityName = host.Name
	} else {
		var user models.SSHUser
		if err := h.DB.Where("username = ?", oldCert.Username).First(&user).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "关联的 SSH 用户不存在"})
			return
		}
		if user.PublicKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户公钥为空，请先上传公钥"})
			return
		}
		pubKey = user.PublicKey
		entityName = user.Username
	}

	var certResult *services.SignCertResult
	var err error

	if oldCert.CertType == "host" {
		certResult, err = h.CAService.SignHostCert(entityName, pubKey, oldCert.Principals, req.ValidityDays)
	} else {
		certResult, err = h.CAService.SignUserCert(entityName, pubKey, oldCert.Principals, req.ValidityDays, "")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书续签失败: %v", err)})
		return
	}

	now := time.Now()
	newCert := models.Certificate{
		CertType:    oldCert.CertType,
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    oldCert.Username,
		Principals:  oldCert.Principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&newCert)

	if oldCert.CertType == "host" {
		h.DB.Model(&models.Host{}).Where("name = ?", oldCert.Username).Updates(map[string]interface{}{
			"has_cert":    true,
			"cert_serial": certResult.Serial,
			"cert_expiry": now.AddDate(0, 0, req.ValidityDays),
		})
	}

	if req.RevokeOld {
		if err := h.CAService.RevokeCert(oldCert.Serial); err != nil {
			fmt.Printf("[Renew] KRL 撤销旧证书失败: %v\n", err)
		}
		h.DB.Model(&oldCert).Updates(map[string]interface{}{
			"status":       "revoked",
			"revoke_reason": "续签后主动撤销",
			"revoked_at":   &now,
		})
	}

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"renew_cert", "certificate",
		fmt.Sprintf("%d", newCert.ID), oldCert.Username,
		fmt.Sprintf("续签证书: %s, 原 serial=%d, 新 serial=%d, 有效期 %d 天", oldCert.KeyID, oldCert.Serial, certResult.Serial, req.ValidityDays),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_id":       newCert.ID,
		"serial":        certResult.Serial,
		"key_id":        certResult.KeyID,
		"cert_content":  certResult.Content,
		"principals":    oldCert.Principals,
		"validity_days": req.ValidityDays,
		"cert_type":     oldCert.CertType,
	})
}
