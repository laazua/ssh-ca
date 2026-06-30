package handlers

import (
	"net/http"
	"strconv"

	"sshca-server/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuditHandler struct {
	DB *gorm.DB
}

func NewAuditHandler(db *gorm.DB) *AuditHandler {
	return &AuditHandler{DB: db}
}

// List 获取审计日志列表
func (h *AuditHandler) List(c *gin.Context) {
	var logs []models.AuditLog
	query := h.DB.Model(&models.AuditLog{})

	if action := c.Query("action"); action != "" {
		query = query.Where("action = ?", action)
	}
	if operator := c.Query("operator"); operator != "" {
		query = query.Where("operator LIKE ?", "%"+operator+"%")
	}
	if targetType := c.Query("target_type"); targetType != "" {
		query = query.Where("target_type = ?", targetType)
	}
	if startDate := c.Query("start_date"); startDate != "" {
		query = query.Where("timestamp >= ?", startDate)
	}
	if endDate := c.Query("end_date"); endDate != "" {
		query = query.Where("timestamp <= ?", endDate+" 23:59:59")
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "30"))
	offset := (page - 1) * pageSize

	var total int64
	query.Count(&total)

	query.Order("timestamp DESC").Offset(offset).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, gin.H{
		"data":     logs,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// Stats 审计统计
func (h *AuditHandler) Stats(c *gin.Context) {
	type ActionCount struct {
		Action string `json:"action"`
		Count  int64  `json:"count"`
	}

	var results []ActionCount
	h.DB.Model(&models.AuditLog{}).
		Select("action, count(*) as count").
		Group("action").
		Order("count desc").
		Find(&results)

	c.JSON(http.StatusOK, results)
}
