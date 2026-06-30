package models

import "time"

type Host struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"uniqueIndex;size:128;not null"`
	IP           string    `json:"ip" gorm:"size:64;not null"`
	SSHPort      int       `json:"ssh_port" gorm:"default:22"`
	OSType       string    `json:"os_type" gorm:"size:32"`         // linux / macos
	OSVersion    string    `json:"os_version" gorm:"size:64"`
	Hostname     string    `json:"hostname" gorm:"size:256"`       // FQDN
	Tags         string    `json:"tags" gorm:"size:512"`           // json array
	Role         string    `json:"role" gorm:"size:16;default:server;not null"` // server / client
	Status       string    `json:"status" gorm:"size:16;default:unknown"` // online / offline / unknown
	HasCert      bool      `json:"has_cert" gorm:"default:false"`
	CertSerial   int64     `json:"cert_serial,omitempty"`
	CertExpiry   *time.Time `json:"cert_expiry,omitempty"`
	PublicKey    string    `json:"public_key" gorm:"type:text"`      // 主机公钥内容
	SSHUser      string    `json:"ssh_user" gorm:"size:64"`          // 用于部署的SSH用户
	SSHAuthType  string    `json:"ssh_auth_type" gorm:"size:16;default:key"` // key / password
	SSHPassword  string    `json:"ssh_password" gorm:"size:256"`
	SSHKeyPath   string    `json:"ssh_key_path" gorm:"size:256"`
	DeployStatus string    `json:"deploy_status" gorm:"size:16;default:pending"` // pending / success / failed
	TargetUser   string    `json:"target_user" gorm:"size:64;default:root"`
	Remark       string    `json:"remark" gorm:"size:512"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Host) TableName() string { return "hosts" }
