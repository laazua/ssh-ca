package models

import "time"

type SSHUser struct {
    ID          uint      `json:"id" gorm:"primaryKey"`
    Username    string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
    DisplayName string    `json:"display_name" gorm:"size:128"`
    PublicKey   string    `json:"public_key" gorm:"type:text"`
    Status      string    `json:"status" gorm:"size:16;default:active"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

func (SSHUser) TableName() string { return "ssh_users" }
