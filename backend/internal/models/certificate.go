package models

import "time"

type Certificate struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	Serial         int64      `json:"serial" gorm:"uniqueIndex;not null"`
	KeyID          string     `json:"key_id" gorm:"size:256"`
	CertType       string     `json:"cert_type" gorm:"size:16;not null"` // host / user
	Username       string     `json:"username" gorm:"size:64;index"`     // 关联的用户名或主机名
	Principals     string     `json:"principals" gorm:"type:text"`
	CAPubKeyFP     string     `json:"ca_pub_key_fp" gorm:"size:128"`
	ValidAfter     time.Time  `json:"valid_after"`
	ValidBefore    time.Time  `json:"valid_before"`
	Status         string     `json:"status" gorm:"size:16;default:active"` // active / revoked / expired
	RevokeReason   string     `json:"revoke_reason,omitempty" gorm:"size:256"`
	IssuedBy       string     `json:"issued_by" gorm:"size:64"`
	CertContent    string     `json:"-" gorm:"type:text"` // 证书文件内容
	CreatedAt      time.Time  `json:"created_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
}

func (Certificate) TableName() string { return "certificates" }

// Principal 辅助结构
type Principal struct {
	Name      string `json:"name"`
	Env       string `json:"env,omitempty"`       // dev / staging / prod
	HostGroup string `json:"host_group,omitempty"` // web / db / bastion
}
