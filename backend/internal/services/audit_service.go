package services

import (
	"fmt"
	"time"

	"sshca-server/internal/database"
	"sshca-server/internal/models"
)

// AuditService 审计日志服务
type AuditService struct{}

func NewAuditService() *AuditService {
	return &AuditService{}
}

// Log 记录审计日志
func (s *AuditService) Log(action, targetType, targetID, targetName, detail, status, sourceIP string) {
	db := database.GetDB()

	log := models.AuditLog{
		Timestamp:  time.Now(),
		Operator:   "system",
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		TargetName: targetName,
		Detail:     detail,
		Status:     status,
		SourceIP:   sourceIP,
	}

	// 异步非阻塞写日志
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("[Audit] 日志写入 panic 恢复: %v\n", r)
			}
		}()
		if err := db.Create(&log).Error; err != nil {
			fmt.Printf("[Audit] 写入日志失败: %v\n", err)
		}
	}()
}

// LogWithUser 使用指定用户记录日志
func (s *AuditService) LogWithUser(operator, action, targetType, targetID, targetName, detail, status, sourceIP string) {
	db := database.GetDB()

	log := models.AuditLog{
		Timestamp:  time.Now(),
		Operator:   operator,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		TargetName: targetName,
		Detail:     detail,
		Status:     status,
		SourceIP:   sourceIP,
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("[Audit] 日志写入 panic 恢复: %v\n", r)
			}
		}()
		if err := db.Create(&log).Error; err != nil {
			fmt.Printf("[Audit] 写入日志失败: %v\n", err)
		}
	}()
}
