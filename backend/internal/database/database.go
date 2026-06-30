package database

import (
	"log"

	"sshca-server/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dsn string) error {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return err
	}

	// 自动迁移表结构
	if err := DB.AutoMigrate(
		&models.SystemUser{},
		&models.SSHUser{},
		&models.Host{},
		&models.Certificate{},
		&models.AuditLog{},
	); err != nil {
		return err
	}

	log.Println("[DB] 数据库初始化完成")

	// 注意：管理员账号由 auth_service.EnsureAdmin() 创建
	// 使用配置文件中的 admin.username / admin.password

	return nil
}

func GetDB() *gorm.DB {
	return DB
}
