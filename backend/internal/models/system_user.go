package models

import "time"

type SystemUser struct {
	ID                 uint       `json:"id" gorm:"primaryKey"`
	Username           string     `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Password           string     `json:"-" gorm:"size:256;not null"`
	Role               string     `json:"role" gorm:"size:32;default:admin;not null"`
	Status             string     `json:"status" gorm:"size:16;default:active"`
	MustChangePassword bool       `json:"must_change_password" gorm:"default:false"`
	LastLogin          *time.Time `json:"last_login"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (SystemUser) TableName() string { return "system_users" }
