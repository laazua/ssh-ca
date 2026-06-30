package models

import "time"

type AuditLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Timestamp    time.Time `json:"timestamp" gorm:"index"`
	Operator     string    `json:"operator" gorm:"size:64;index"`
	Action       string    `json:"action" gorm:"size:48;index"`   // login / sign_host / sign_user / revoke / deploy / add_host / delete_host
	TargetType   string    `json:"target_type" gorm:"size:32"`    // host / user / certificate / system
	TargetID     string    `json:"target_id" gorm:"size:64"`
	TargetName   string    `json:"target_name" gorm:"size:128"`
	Detail       string    `json:"detail" gorm:"type:text"`
	Status       string    `json:"status" gorm:"size:16;default:success"` // success / failure
	SourceIP     string    `json:"source_ip" gorm:"size:64"`
}

func (AuditLog) TableName() string { return "audit_logs" }
