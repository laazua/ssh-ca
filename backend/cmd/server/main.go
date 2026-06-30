package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"sshca-server/internal/config"
	"sshca-server/internal/database"
	"sshca-server/internal/router"
	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 命令行参数
	configPath := flag.String("config", "", "配置文件路径（默认: ./config.yaml）")
	flag.Parse()

	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Println("[启动] SSH CA 管理系统后端服务")

	// 自动检测配置文件
	cfgPath := *configPath
	if cfgPath == "" {
		// 依次尝试查找配置文件
		candidates := []string{
			"config.yaml",
			"config.yml",
			filepath.Join("data", "ca", "config.yaml"),
			"/etc/ssh/ca/config.yaml",
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				cfgPath = c
				break
			}
		}
	}

	// 加载配置
	cfg := config.Load(cfgPath)

	// 确保目录存在
	if err := cfg.EnsureDirs(); err != nil {
		log.Fatalf("[错误] 创建目录失败: %v", err)
	}

	// 初始化数据库
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)
	if err := database.Init(dsn); err != nil {
		log.Fatalf("[错误] 数据库初始化失败: %v", err)
	}

	db := database.GetDB()

	// 创建加密服务（用于保护数据库中的敏感字段）
	encryptKey := os.Getenv("SSHCA_ENCRYPT_KEY")

	// 创建服务配置
	svcCfg := &services.ServiceConfig{
		JWTSecret:      cfg.JWTSecret(),
		BaseDir:        cfg.CA.BaseDir,
		CertsDir:       cfg.CertsDir,
		KRLPath:        cfg.KRLPath,
		KnownHostsPath: filepath.Join(cfg.CA.BaseDir, "known_hosts"),
		EncryptKey:     encryptKey,
	}

	// 确保默认管理员账号存在（admin/admin123，首次登录强制改密）
	authService := services.NewAuthService(svcCfg.JWTSecret)
	authService.EnsureAdmin()

	// 创建审计日志目录
	os.MkdirAll(cfg.LogDir, 0755)

	// 创建日志文件
	logFile := filepath.Join(cfg.LogDir, "server.log")
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		gin.DefaultWriter = f
		gin.DefaultErrorWriter = f
		defer f.Close()
	}

	// 设置路由
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := router.Setup(db, svcCfg)

	// 启动服务
	addr := fmt.Sprintf(":%s", cfg.Port())
	log.Printf("[启动] HTTP 服务监听在 %s", addr)
	log.Printf("[启动] 数据库: %s@%s:%d/%s", cfg.Database.User, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	log.Printf("[启动] CA 目录: %s", cfg.CA.BaseDir)
	log.Printf("[启动] 配置文件: %s", cfgPath)

	if err := r.Run(addr); err != nil {
		log.Fatalf("[错误] 服务启动失败: %v", err)
	}
}
