package handlers

import (
	"net/http"
	"time"

	"sshca-server/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	DB *gorm.DB
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{DB: db}
}

// Overview 获取仪表盘概览数据
func (h *DashboardHandler) Overview(c *gin.Context) {
	// 基础统计
	var totalHosts, onlineHosts, configuredHosts int64
	h.DB.Model(&models.Host{}).Count(&totalHosts)
	h.DB.Model(&models.Host{}).Where("status = 'online'").Count(&onlineHosts)
	h.DB.Model(&models.Host{}).Where("deploy_status = 'success'").Count(&configuredHosts)

	var totalSystemUsers, activeSystemUsers, totalSSHUsers, activeSSHUsers int64
	h.DB.Model(&models.SystemUser{}).Count(&totalSystemUsers)
	h.DB.Model(&models.SystemUser{}).Where("status = 'active'").Count(&activeSystemUsers)
		h.DB.Model(&models.SSHUser{}).Count(&totalSSHUsers)
	h.DB.Model(&models.SSHUser{}).Where("status = 'active'").Count(&activeSSHUsers)

	var totalCerts, activeCerts, revokedCerts, expiringCerts int64
	now := time.Now()
	h.DB.Model(&models.Certificate{}).Count(&totalCerts)
	h.DB.Model(&models.Certificate{}).Where("status = 'active'").Count(&activeCerts)
	h.DB.Model(&models.Certificate{}).Where("status = 'revoked'").Count(&revokedCerts)
	h.DB.Model(&models.Certificate{}).
		Where("status = 'active' AND valid_before <= ? AND valid_before > ?",
			now.AddDate(0, 0, 14), now).
		Count(&expiringCerts)

	// 最近活动
	var recentLogs []models.AuditLog
	h.DB.Order("timestamp DESC").Limit(10).Find(&recentLogs)

	// 即将过期的证书列表
	var expiringList []models.Certificate
	h.DB.Where("status = 'active' AND valid_before <= ? AND valid_before > ?",
		now.AddDate(0, 0, 14), now).
		Order("valid_before ASC").
		Limit(10).
		Find(&expiringList)

	// 离线主机
	var offlineHosts []models.Host
	h.DB.Where("status = 'offline' OR status = 'unknown'").
		Limit(10).
		Find(&offlineHosts)

	c.JSON(http.StatusOK, gin.H{
		"hosts": gin.H{
			"total":     totalHosts,
			"online":    onlineHosts,
			"configured": configuredHosts,
			"offline":   totalHosts - onlineHosts,
		},
		"users": gin.H{
			"system_users": gin.H{
				"total":  totalSystemUsers,
				"active": activeSystemUsers,
			},
			"ssh_users": gin.H{
				"total":  totalSSHUsers,
				"active": activeSSHUsers,
			},
		},
		"certificates": gin.H{
			"total":    totalCerts,
			"active":   activeCerts,
			"revoked":  revokedCerts,
			"expiring": expiringCerts,
		},
		"recent_activities":  recentLogs,
		"expiring_certs":     expiringList,
		"offline_hosts":      offlineHosts,
	})
}
