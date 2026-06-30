package handlers

import (
	"fmt"
	"net/http"
	"time"

	"sshca-server/internal/models"
	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CAHandler struct {
	DB         *gorm.DB
	CAService  *services.CAService
}

func NewCAHandler(db *gorm.DB, caService *services.CAService) *CAHandler {
	return &CAHandler{
		DB:        db,
		CAService: caService,
	}
}

// GetStatus 获取 CA 状态信息
func (h *CAHandler) GetStatus(c *gin.Context) {
	info := h.CAService.GetCAInfo()

	// 证书统计
	var activeCerts, revokeCerts int64
	h.DB.Model(&models.Certificate{}).Where("status = 'active'").Count(&activeCerts)
	h.DB.Model(&models.Certificate{}).Where("status = 'revoked'").Count(&revokeCerts)

	info.CertIssued = activeCerts + revokeCerts
	info.CertActive = activeCerts
	info.CertRevoked = revokeCerts

	// KRL 信息
	krlInfo, _ := h.CAService.GetKRLInfo()

	c.JSON(http.StatusOK, gin.H{
		"ca":       info,
		"krl_info": krlInfo,
	})
}

// GetPublicKey 获取 CA 公钥
func (h *CAHandler) GetPublicKey(c *gin.Context) {
	fp, err := h.CAService.GetCAFingerprint()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "CA 尚未初始化"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"fingerprint": fp,
		"algorithm":   "ED25519",
	})
}

// GetPrincipalFile 获取指定用户的 principal 配置内容
func (h *CAHandler) GetPrincipalFile(c *gin.Context) {
	username := c.Param("username")
	principals := fmt.Sprintf("%s,developer", username)

	c.JSON(http.StatusOK, gin.H{
		"username":   username,
		"principals": principals,
		"file_content": fmt.Sprintf(`# SSH CA Principal 配置
# 用户: %s
# 生成时间: %s
# 以下每行代表一个允许的 principal

%s
developer
devops
`, username, time.Now().Format(time.RFC3339), username),
	})
}

// GetCAPubKeyContent 获取 CA 公钥文件内容（用于部署）
func (h *CAHandler) GetCAPubKeyContent(c *gin.Context) {
	pubkeyContent, err := h.CAService.GetCAPublicKeyContent()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "CA 尚未初始化"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"pubkey_content": pubkeyContent,
	})
}

// InitCA 初始化 CA（生成密钥对）
func (h *CAHandler) InitCA(c *gin.Context) {
	// 检查是否已初始化
	info := h.CAService.GetCAInfo()
	if info.CAExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CA 已经初始化，如需重新初始化请先手动删除 CA 密钥文件"})
		return
	}

	if err := h.CAService.InitCA(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("CA 初始化失败: %v", err)})
		return
	}

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"init_ca", "system",
		"", "",
		"初始化 CA（通过 Web 界面）",
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{"message": "CA 初始化成功"})
}
