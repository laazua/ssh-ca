package router

import (
	"sshca-server/internal/handlers"
	"sshca-server/internal/middleware"
	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, cfg *services.ServiceConfig) *gin.Engine {
	r := gin.Default()

	// 跨域
	r.Use(middleware.CORSMiddleware())

	// 初始化服务
	authService := services.NewAuthService(cfg.JWTSecret)
	caService := services.NewCAService(cfg.BaseDir, cfg.CertsDir, cfg.KRLPath)
	sshService := services.NewSSHService(cfg.KnownHostsPath)
	cryptoService := services.NewCryptoService([]byte(cfg.EncryptKey))

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(authService)
	dashboardHandler := handlers.NewDashboardHandler(db)
	hostHandler := handlers.NewHostHandler(db, caService, sshService, cryptoService)
	systemUserHandler := handlers.NewSystemUserHandler(db)
	sshUserHandler := handlers.NewSSHUserHandler(db, caService)
	certHandler := handlers.NewCertHandler(db, caService)
	caHandler := handlers.NewCAHandler(db, caService)
	auditHandler := handlers.NewAuditHandler(db)

	// ========== 公开路由 ==========
	api := r.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "service": "ssh-ca-manager"})
		})
	}

	// ========== 需要认证的路由 ==========
	protected := api.Group("")
	protected.Use(middleware.JWTAuth(authService))
	{
		// 当前用户
		protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/change-password", authHandler.ChangePassword)

		// 仪表盘
		protected.GET("/dashboard/overview", dashboardHandler.Overview)

		// 主机管理（审计员可查看，仅管理员可写操作）
		hosts := protected.Group("/hosts")
		{
			hosts.GET("", hostHandler.List)
			hosts.GET("/:id", hostHandler.Get)
			// 写操作需要管理员权限
			hosts.POST("", middleware.AdminRequired(), hostHandler.Create)
			hosts.PUT("/:id", middleware.AdminRequired(), hostHandler.Update)
			hosts.DELETE("/:id", middleware.AdminRequired(), hostHandler.Delete)
			hosts.GET("/:id/probe", middleware.AdminRequired(), hostHandler.Probe)
			hosts.POST("/batch-probe", middleware.AdminRequired(), hostHandler.BatchProbe)
			hosts.POST("/:id/sign-cert", middleware.AdminRequired(), hostHandler.SignCert)
			hosts.POST("/:id/renew-cert", middleware.AdminRequired(), hostHandler.RenewCert)
			hosts.POST("/:id/deploy-cert", middleware.AdminRequired(), hostHandler.DeployCert)
			hosts.POST("/:id/deploy-client-config", middleware.AdminRequired(), hostHandler.DeployClientConfig)
			hosts.POST("/:id/deploy-principal", middleware.AdminRequired(), hostHandler.DeployPrincipal)
			hosts.POST("/:id/disable-password-auth", middleware.AdminRequired(), hostHandler.DisablePasswordAuth)
			hosts.POST("/:id/deploy-user-cert", middleware.AdminRequired(), hostHandler.DeployUserCert)
			hosts.POST("/:id/sync-krl", middleware.AdminRequired(), hostHandler.SyncKRL)
			hosts.POST("/batch-sync-krl", middleware.AdminRequired(), hostHandler.BatchSyncKRL)
			hosts.GET("/:id/check-config", middleware.AdminRequired(), hostHandler.CheckConfig)
		}

		// 系统用户管理（仅管理员）
		systemUsers := protected.Group("/system-users")
		systemUsers.Use(middleware.AdminRequired())
		{
			systemUsers.GET("", systemUserHandler.List)
			systemUsers.POST("", systemUserHandler.Create)
			systemUsers.PUT("/:id", systemUserHandler.Update)
			systemUsers.DELETE("/:id", systemUserHandler.Delete)
		}

		// SSH 用户管理（审计员可查看，仅管理员可写操作）
		sshUsers := protected.Group("/ssh-users")
		{
			sshUsers.GET("", sshUserHandler.List)
			sshUsers.GET("/:id", sshUserHandler.Get)
			sshUsers.POST("", middleware.AdminRequired(), sshUserHandler.Create)
			sshUsers.PUT("/:id", middleware.AdminRequired(), sshUserHandler.Update)
			sshUsers.DELETE("/:id", middleware.AdminRequired(), sshUserHandler.Delete)
			sshUsers.POST("/:id/sign-cert", middleware.AdminRequired(), sshUserHandler.SignCert)
			sshUsers.POST("/:id/renew-cert", middleware.AdminRequired(), sshUserHandler.RenewCert)
			sshUsers.GET("/:id/certs", sshUserHandler.GetCerts)
		}

		// 证书管理（审计员可查看，仅管理员可撤销）
		certs := protected.Group("/certs")
		{
			certs.GET("", certHandler.List)
			certs.GET("/:id", certHandler.Get)
			certs.POST("/:id/revoke", middleware.AdminRequired(), certHandler.Revoke)
			certs.POST("/:id/renew", middleware.AdminRequired(), certHandler.Renew)
			certs.GET("/stats", certHandler.Stats)
		}

		// CA 管理（仅管理员）
		ca := protected.Group("/ca")
		ca.Use(middleware.AdminRequired())
		{
			ca.GET("/status", caHandler.GetStatus)
			ca.GET("/public-key", caHandler.GetPublicKey)
			ca.GET("/principal/:username", caHandler.GetPrincipalFile)
			ca.GET("/pubkey-content", caHandler.GetCAPubKeyContent)
			ca.POST("/init", caHandler.InitCA)
		}

		// 审计日志（审计员和管理员均可查看）
		audit := protected.Group("/audit")
		{
			audit.GET("/logs", auditHandler.List)
			audit.GET("/stats", auditHandler.Stats)
		}
	}

	return r
}
