# Task 7: 更新路由注册 + 清理旧文件

## 目标
更新 router.go 注册新路由（system-users + ssh-users），移除旧路由（users），删除旧的 user_handler.go

## 修改文件
- Modify: `backend/internal/router/router.go`
- Delete: `backend/internal/handlers/user_handler.go`

## 操作步骤

### Step 1: 更新 router.go

将 `/opt/codes/ssh-ca/backend/internal/router/router.go` 中的 Setup 函数完全替换为以下内容：

```go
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
    authService := services.NewAuthService(cfg.JWTSecret, cfg.AdminUser, cfg.AdminPass)
    caService := services.NewCAService(cfg.BaseDir, cfg.CertsDir, cfg.KRLPath)
    sshService := services.NewSSHService()

    // 初始化处理器
    authHandler := handlers.NewAuthHandler(authService)
    dashboardHandler := handlers.NewDashboardHandler(db)
    hostHandler := handlers.NewHostHandler(db, caService, sshService)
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

        // 仪表盘
        protected.GET("/dashboard/overview", dashboardHandler.Overview)

        // 主机管理
        hosts := protected.Group("/hosts")
        {
            hosts.GET("", hostHandler.List)
            hosts.GET("/:id", hostHandler.Get)
            hosts.POST("", hostHandler.Create)
            hosts.PUT("/:id", hostHandler.Update)
            hosts.DELETE("/:id", hostHandler.Delete)
            hosts.GET("/:id/probe", hostHandler.Probe)
            hosts.POST("/:id/sign-cert", hostHandler.SignCert)
            hosts.POST("/:id/deploy-cert", hostHandler.DeployCert)
            hosts.POST("/:id/deploy-client-config", hostHandler.DeployClientConfig)
            hosts.GET("/:id/check-config", hostHandler.CheckConfig)
            hosts.POST("/batch-probe", hostHandler.BatchProbe)
        }

        // 系统用户管理
        systemUsers := protected.Group("/system-users")
        {
            systemUsers.GET("", systemUserHandler.List)
            systemUsers.POST("", systemUserHandler.Create)
            systemUsers.PUT("/:id", systemUserHandler.Update)
            systemUsers.DELETE("/:id", systemUserHandler.Delete)
        }

        // SSH 用户管理
        sshUsers := protected.Group("/ssh-users")
        {
            sshUsers.GET("", sshUserHandler.List)
            sshUsers.POST("", sshUserHandler.Create)
            sshUsers.PUT("/:id", sshUserHandler.Update)
            sshUsers.DELETE("/:id", sshUserHandler.Delete)
            sshUsers.POST("/:id/sign-cert", sshUserHandler.SignCert)
            sshUsers.GET("/:id/certs", sshUserHandler.GetCerts)
        }

        // 证书管理
        certs := protected.Group("/certs")
        {
            certs.GET("", certHandler.List)
            certs.GET("/:id", certHandler.Get)
            certs.POST("/:id/revoke", certHandler.Revoke)
            certs.GET("/stats", certHandler.Stats)
        }

        // CA 管理
        ca := protected.Group("/ca")
        {
            ca.GET("/status", caHandler.GetStatus)
            ca.GET("/public-key", caHandler.GetPublicKey)
            ca.GET("/principal/:username", caHandler.GetPrincipalFile)
            ca.GET("/pubkey-content", caHandler.GetCAPubKeyContent)
        }

        // 审计日志
        audit := protected.Group("/audit")
        {
            audit.GET("/logs", auditHandler.List)
            audit.GET("/stats", auditHandler.Stats)
        }
    }

    return r
}
```

主要变化：
1. `userHandler` 替换为 `systemUserHandler` + `sshUserHandler`
2. `/api/v1/users/*` 路由组移除，替换为 `/api/v1/system-users/*` 和 `/api/v1/ssh-users/*`

### Step 2: 删除旧文件

```bash
rm /opt/codes/ssh-ca/backend/internal/handlers/user_handler.go
```

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
预期：编译完全成功，无任何错误。
