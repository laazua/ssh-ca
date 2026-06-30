package services

// ServiceConfig 服务配置
type ServiceConfig struct {
	JWTSecret      string
	BaseDir        string
	CertsDir       string
	KRLPath        string
	KnownHostsPath string
	EncryptKey     string // AES-256 加密密钥（32字节），用于加密敏感字段
}
