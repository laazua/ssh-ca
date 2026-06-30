# User 拆分 + PostgreSQL 迁移 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 将混用的 User 表拆分为 SystemUser 与 SSHUser 两张独立表，并将数据库从 SQLite 切换为 PostgreSQL

**Architecture:** 后端数据模型拆分 → 认证服务只查 SystemUser → 独立 API 路由 → 前端两个独立页面。数据库通过配置文件连接 PostgreSQL，移除 SQLite 依赖。

**Tech Stack:** Go 1.26, GORM + PostgreSQL Driver, Vue 3 + TypeScript + Element Plus

## Global Constraints

- 纯 PostgreSQL，移除 SQLite 驱动
- SystemUser 无 PublicKey 字段，SSHUser 无 Password 字段
- 登录认证只查 SystemUser 表
- 旧路由 `/api/v1/users/*` 直接移除，不保留兼容
- 前端旧页面 `Users.vue` 移除，替换为 `SystemUsers.vue` + `SSHUsers.vue`
- 仪表盘统计拆分两类用户
- `EnsureAdmin` 初始化时只创建 SystemUser 管理员

---

### Task 1: 配置结构变更 + go.mod 依赖更新

**Files:**
- Modify: `backend/internal/config/config.go`
- Modify: `backend/go.mod`
- Modify: `backend/go.sum`（自动生成）

**Interfaces:**
- Consumes: 现有 Config 结构
- Produces: `config.DatabaseConfig` 改为 PG 连接参数结构，`go.mod` 新增 `gorm.io/driver/postgres`，移除 `gorm.io/driver/sqlite`

- [ ] **Step 1: 修改 Config.DatabaseConfig**

将 `database.go` 和 `config.go` 中 `DatabaseConfig` 从：
```go
type DatabaseConfig struct {
    Path string `yaml:"path"`
}
```
改为：
```go
type DatabaseConfig struct {
    Host     string `yaml:"host"`
    Port     int    `yaml:"port"`
    User     string `yaml:"user"`
    Password string `yaml:"password"`
    DBName   string `yaml:"dbname"`
    SSLMode  string `yaml:"sslmode"`
}
```

- [ ] **Step 2: 更新默认值和环境变量覆盖**

在 `defaultConfig()` 中设置默认值：
```go
Database: DatabaseConfig{
    Host:    "127.0.0.1",
    Port:    5432,
    User:    "sshca",
    Password: "sshca",
    DBName:  "sshca",
    SSLMode: "disable",
},
```

在 `Load()` 方法中增加对应的环境变量覆盖（从第 96 行开始加入）：
```go
if v := os.Getenv("SSHCA_DB_HOST"); v != "" {
    cfg.Database.Host = v
}
if v := os.Getenv("SSHCA_DB_PORT"); v != "" {
    if port, err := strconv.Atoi(v); err == nil {
        cfg.Database.Port = port
    }
}
if v := os.Getenv("SSHCA_DB_USER"); v != "" {
    cfg.Database.User = v
}
if v := os.Getenv("SSHCA_DB_PASS"); v != "" {
    cfg.Database.Password = v
}
if v := os.Getenv("SSHCA_DB_NAME"); v != "" {
    cfg.Database.DBName = v
}
if v := os.Getenv("SSHCA_DB_SSLMODE"); v != "" {
    cfg.Database.SSLMode = v
}
```
需要导入 `"strconv"`。

- [ ] **Step 3: 更新 resolvePaths 和 EnsureDirs**

移除数据库中关于文件路径的逻辑，PG 不需要创建目录。更新 `EnsureDirs()` 移除 `Database.Path` 相关目录创建。

移除 `config.go` 中的：
```go
cfg.DBPath = cfg.Database.Path
```

- [ ] **Step 4: 更新 go.mod 依赖**

```bash
cd /opt/codes/ssh-ca/backend
go get gorm.io/driver/postgres@v1.5.7
go mod tidy
```

确认 go.mod 中移除 `gorm.io/driver/sqlite` 和 `github.com/mattn/go-sqlite3`。

---

### Task 2: 数据库初始化层改用 PostgreSQL

**Files:**
- Modify: `backend/internal/database/database.go`
- Modify: `backend/cmd/server/main.go`

**Interfaces:**
- Consumes: `config.DatabaseConfig` 结构
- Produces: 用 `postgres.Open(dsn)` 替代 `sqlite.Open(dbPath)` 初始化 GORM

- [ ] **Step 1: 重写 database.Init**

```go
package database

import (
    "fmt"
    "log"

    "sshca-server/internal/config"
    "sshca-server/internal/models"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.DatabaseConfig) error {
    dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

    var err error
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Warn),
    })
    if err != nil {
        return fmt.Errorf("连接数据库失败: %w", err)
    }

    // 自动迁移表结构
    if err := DB.AutoMigrate(
        &models.SystemUser{},
        &models.SSHUser{},
        &models.Host{},
        &models.Certificate{},
        &models.AuditLog{},
    ); err != nil {
        return fmt.Errorf("数据库迁移失败: %w", err)
    }

    log.Println("[DB] 数据库初始化完成")
    return nil
}

func GetDB() *gorm.DB {
    return DB
}
```

- [ ] **Step 2: 更新 main.go 的调用**

修改为传递整个 DatabaseConfig 而非 DBPath：
```go
// 初始化数据库
if err := database.Init(&cfg.Database); err != nil {
    log.Fatalf("[错误] 数据库初始化失败: %v", err)
}
```

更新启动日志中的数据库信息：
```go
log.Printf("[启动] 数据库连接: %s@%s:%d/%s", cfg.Database.User, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
```

移除 `EnsureDirs` 中对数据库路径的依赖（`cfg.DBPath` 已移除）。

---

### Task 3: 新建 SystemUser + SSHUser 模型

**Files:**
- Create: `backend/internal/models/system_user.go`
- Create: `backend/internal/models/ssh_user.go`
- Delete: `backend/internal/models/user.go`

**Interfaces:**
- Produces: `models.SystemUser` — 系统用户，用于登录认证
- Produces: `models.SSHUser` — SSH 终端用户，用于签发证书

- [ ] **Step 1: 创建 system_user.go**

```go
package models

import "time"

type SystemUser struct {
    ID        uint       `json:"id" gorm:"primaryKey"`
    Username  string     `json:"username" gorm:"uniqueIndex;size:64;not null"`
    Password  string     `json:"-" gorm:"size:256;not null"`
    Role      string     `json:"role" gorm:"size:32;default:admin;not null"`
    Status    string     `json:"status" gorm:"size:16;default:active"`
    LastLogin *time.Time `json:"last_login"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
}

func (SystemUser) TableName() string { return "system_users" }
```

- [ ] **Step 2: 创建 ssh_user.go**

```go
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
```

- [ ] **Step 3: 删除旧 user.go**

```bash
rm /opt/codes/ssh-ca/backend/internal/models/user.go
```

---

### Task 4: 重写 AuthService（只查 SystemUser + 移除明文回退）

**Files:**
- Modify: `backend/internal/services/auth_service.go`

**Interfaces:**
- Consumes: `models.SystemUser`
- Produces: 登录验证只用 bcrypt，LoginResponse 中的 User 字段对应 SystemUser

- [ ] **Step 1: 重写 auth_service.go**

```go
package services

import (
    "errors"
    "fmt"
    "time"

    "sshca-server/internal/database"
    "sshca-server/internal/models"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

type AuthService struct {
    JWTSecret string
    AdminUser string
    AdminPass string
}

type LoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
    Token string       `json:"token"`
    User  UserResponse `json:"user"`
}

type UserResponse struct {
    ID       uint   `json:"id"`
    Username string `json:"username"`
    Role     string `json:"role"`
}

type JWTClaims struct {
    UserID   uint   `json:"user_id"`
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

func NewAuthService(jwtSecret, adminUser, adminPass string) *AuthService {
    return &AuthService{
        JWTSecret: jwtSecret,
        AdminUser: adminUser,
        AdminPass: adminPass,
    }
}

func (s *AuthService) Login(req *LoginRequest) (*LoginResponse, error) {
    db := database.GetDB()

    var user models.SystemUser
    err := db.Where("username = ?", req.Username).First(&user).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, errors.New("用户名或密码错误")
    }
    if err != nil {
        return nil, errors.New("登录失败")
    }

    if user.Status != "active" {
        return nil, errors.New("用户已被禁用")
    }

    // 仅支持 bcrypt 验证，移除明文回退
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
        return nil, errors.New("用户名或密码错误")
    }

    claims := JWTClaims{
        UserID:   user.ID,
        Username: user.Username,
        Role:     user.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenStr, err := token.SignedString([]byte(s.JWTSecret))
    if err != nil {
        return nil, errors.New("Token 生成失败")
    }

    now := time.Now()
    db.Model(&user).Update("last_login", &now)

    AuditLogService := NewAuditService()
    AuditLogService.Log("login", "system", fmt.Sprintf("%d", user.ID), user.Username, "用户登录", "success", "")

    return &LoginResponse{
        Token: tokenStr,
        User: UserResponse{
            ID:       user.ID,
            Username: user.Username,
            Role:     user.Role,
        },
    }, nil
}

func (s *AuthService) ValidateToken(tokenStr string) (*JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(s.JWTSecret), nil
    })
    if err != nil {
        return nil, errors.New("Token 无效")
    }

    claims, ok := token.Claims.(*JWTClaims)
    if !ok || !token.Valid {
        return nil, errors.New("Token 无效")
    }

    return claims, nil
}

// EnsureAdmin 创建默认管理员（SystemUser 表）
func (s *AuthService) EnsureAdmin() {
    db := database.GetDB()
    var count int64
    db.Model(&models.SystemUser{}).Where("username = ?", s.AdminUser).Count(&count)
    if count > 0 {
        return
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(s.AdminPass), bcrypt.DefaultCost)
    if err != nil {
        return
    }

    admin := models.SystemUser{
        Username: s.AdminUser,
        Role:     "admin",
        Status:   "active",
        Password: string(hash),
    }
    db.Create(&admin)
}
```

注意：`UserResponse` 移除了 `DisplayName` 和 `Email` 字段（SystemUser 没有这两个字段）。

---

### Task 5: SystemUser 处理器

**Files:**
- Create: `backend/internal/handlers/system_user_handler.go`

**Interfaces:**
- Consumes: `*gorm.DB`
- Produces: `/api/v1/system-users/*` 路由的处理器方法

- [ ] **Step 1: 创建 system_user_handler.go**

```go
package handlers

import (
    "fmt"
    "net/http"
    "strconv"
    "strings"
    "time"

    "sshca-server/internal/models"
    "sshca-server/internal/services"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/gorm"
)

type SystemUserHandler struct {
    DB *gorm.DB
}

func NewSystemUserHandler(db *gorm.DB) *SystemUserHandler {
    return &SystemUserHandler{DB: db}
}

// List 获取系统用户列表
func (h *SystemUserHandler) List(c *gin.Context) {
    var users []models.SystemUser
    query := h.DB.Model(&models.SystemUser{})

    if keyword := c.Query("keyword"); keyword != "" {
        query = query.Where("username LIKE ?", "%"+keyword+"%")
    }
    if role := c.Query("role"); role != "" {
        query = query.Where("role = ?", role)
    }

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    offset := (page - 1) * pageSize

    var total int64
    query.Count(&total)

    query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users)

    c.JSON(http.StatusOK, gin.H{
        "data":     users,
        "total":    total,
        "page":     page,
        "pageSize": pageSize,
    })
}

// Create 创建系统用户
func (h *SystemUserHandler) Create(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
        Role     string `json:"role"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请填写用户名和密码"})
        return
    }

    if len(req.Password) < 8 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能少于 8 位"})
        return
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
        return
    }

    if req.Role == "" {
        req.Role = "admin"
    }
    if req.Role != "admin" && req.Role != "auditor" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "角色无效，仅支持 admin/auditor"})
        return
    }

    user := models.SystemUser{
        Username: req.Username,
        Role:     req.Role,
        Status:   "active",
        Password: string(hash),
    }

    if err := h.DB.Create(&user).Error; err != nil {
        msg := err.Error()
        if strings.Contains(msg, "UNIQUE") || strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
            msg = "用户名已存在"
        }
        c.JSON(http.StatusBadRequest, gin.H{"error": msg})
        return
    }

    username, _ := c.Get("username")
    services.NewAuditService().LogWithUser(
        username.(string),
        "add_system_user", "system_user",
        fmt.Sprintf("%d", user.ID), user.Username,
        fmt.Sprintf("添加系统用户: %s (%s)", user.Username, user.Role),
        "success", c.ClientIP(),
    )

    c.JSON(http.StatusCreated, gin.H{
        "id":       user.ID,
        "username": user.Username,
        "role":     user.Role,
    })
}

// Update 更新系统用户
func (h *SystemUserHandler) Update(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var user models.SystemUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
        return
    }

    var req struct {
        Role     string `json:"role"`
        Status   string `json:"status"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
        return
    }

    updates := map[string]interface{}{}
    if req.Role != "" {
        if req.Role != "admin" && req.Role != "auditor" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "角色无效"})
            return
        }
        updates["role"] = req.Role
    }
    if req.Status != "" {
        updates["status"] = req.Status
    }
    if req.Password != "" {
        if len(req.Password) < 8 {
            c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能少于 8 位"})
            return
        }
        hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
        updates["password"] = string(hash)
    }

    h.DB.Model(&user).Updates(updates)
    c.JSON(http.StatusOK, gin.H{"message": "系统用户已更新"})
}

// Delete 删除系统用户（禁止删除最后一个 admin）
func (h *SystemUserHandler) Delete(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))

    var user models.SystemUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
        return
    }

    // 检查是否最后一个 admin
    if user.Role == "admin" {
        var adminCount int64
        h.DB.Model(&models.SystemUser{}).Where("role = 'admin'").Count(&adminCount)
        if adminCount <= 1 {
            c.JSON(http.StatusBadRequest, gin.H{"error": "至少保留一个管理员账号"})
            return
        }
    }

    // 记录审计
    username, _ := c.Get("username")
    services.NewAuditService().LogWithUser(
        username.(string),
        "delete_system_user", "system_user",
        fmt.Sprintf("%d", user.ID), user.Username,
        fmt.Sprintf("删除系统用户: %s", user.Username),
        "success", c.ClientIP(),
    )

    h.DB.Delete(&user)
    c.JSON(http.StatusOK, gin.H{"message": "系统用户已删除"})
}
```

---

### Task 6: SSHUser 处理器（含签发证书）

**Files:**
- Create: `backend/internal/handlers/ssh_user_handler.go`

**Interfaces:**
- Consumes: `*gorm.DB`, `*services.CAService`
- Produces: `/api/v1/ssh-users/*` 路由的处理器方法

- [ ] **Step 1: 创建 ssh_user_handler.go**

```go
package handlers

import (
    "fmt"
    "net/http"
    "os/exec"
    "strconv"
    "strings"
    "time"

    "sshca-server/internal/models"
    "sshca-server/internal/services"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type SSHUserHandler struct {
    DB        *gorm.DB
    CAService *services.CAService
}

func NewSSHUserHandler(db *gorm.DB, caService *services.CAService) *SSHUserHandler {
    return &SSHUserHandler{
        DB:        db,
        CAService: caService,
    }
}

// validatePubKey 校验公钥格式
func validatePubKey(pubKey string) bool {
    if pubKey == "" {
        return false
    }
    // 使用 ssh-keygen -l 校验公钥
    cmd := exec.Command("ssh-keygen", "-l", "-f", "-")
    cmd.Stdin = strings.NewReader(pubKey)
    return cmd.Run() == nil
}

// List 获取 SSH 用户列表
func (h *SSHUserHandler) List(c *gin.Context) {
    var users []models.SSHUser
    query := h.DB.Model(&models.SSHUser{})

    if keyword := c.Query("keyword"); keyword != "" {
        query = query.Where("username LIKE ? OR display_name LIKE ?",
            "%"+keyword+"%", "%"+keyword+"%")
    }
    if status := c.Query("status"); status != "" {
        query = query.Where("status = ?", status)
    }

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    offset := (page - 1) * pageSize

    var total int64
    query.Count(&total)

    query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users)

    // 附加 has_pub_key 字段
    type SSHUserVO struct {
        ID          uint      `json:"id"`
        Username    string    `json:"username"`
        DisplayName string    `json:"display_name"`
        HasPubKey   bool      `json:"has_pub_key"`
        Status      string    `json:"status"`
        CreatedAt   time.Time `json:"created_at"`
        UpdatedAt   time.Time `json:"updated_at"`
    }

    vos := make([]SSHUserVO, len(users))
    for i, u := range users {
        vos[i] = SSHUserVO{
            ID:          u.ID,
            Username:    u.Username,
            DisplayName: u.DisplayName,
            HasPubKey:   u.PublicKey != "",
            Status:      u.Status,
            CreatedAt:   u.CreatedAt,
            UpdatedAt:   u.UpdatedAt,
        }
    }

    c.JSON(http.StatusOK, gin.H{
        "data":     vos,
        "total":    total,
        "page":     page,
        "pageSize": pageSize,
    })
}

// Create 创建 SSH 用户
func (h *SSHUserHandler) Create(c *gin.Context) {
    var req struct {
        Username    string `json:"username" binding:"required"`
        DisplayName string `json:"display_name"`
        PublicKey   string `json:"public_key"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请填写用户名"})
        return
    }

    // 如果上传了公钥则校验格式
    if req.PublicKey != "" && !validatePubKey(req.PublicKey) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "公钥格式无效"})
        return
    }

    user := models.SSHUser{
        Username:    req.Username,
        DisplayName: req.DisplayName,
        PublicKey:   req.PublicKey,
        Status:      "active",
    }
    if user.DisplayName == "" {
        user.DisplayName = user.Username
    }

    if err := h.DB.Create(&user).Error; err != nil {
        msg := err.Error()
        if strings.Contains(msg, "UNIQUE") || strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
            msg = "用户名已存在"
        }
        c.JSON(http.StatusBadRequest, gin.H{"error": msg})
        return
    }

    username, _ := c.Get("username")
    services.NewAuditService().LogWithUser(
        username.(string),
        "add_ssh_user", "ssh_user",
        fmt.Sprintf("%d", user.ID), user.Username,
        fmt.Sprintf("添加SSH用户: %s", user.Username),
        "success", c.ClientIP(),
    )

    c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username})
}

// Update 更新 SSH 用户
func (h *SSHUserHandler) Update(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var user models.SSHUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
        return
    }

    var req struct {
        DisplayName string `json:"display_name"`
        PublicKey   string `json:"public_key"`
        Status      string `json:"status"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
        return
    }

    // 校验公钥格式
    if req.PublicKey != "" && !validatePubKey(req.PublicKey) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "公钥格式无效"})
        return
    }

    updates := map[string]interface{}{}
    if req.DisplayName != "" {
        updates["display_name"] = req.DisplayName
    }
    if req.PublicKey != "" {
        updates["public_key"] = req.PublicKey
    }
    if req.Status != "" {
        updates["status"] = req.Status
    }

    h.DB.Model(&user).Updates(updates)
    c.JSON(http.StatusOK, gin.H{"message": "SSH 用户已更新"})
}

// Delete 删除 SSH 用户（有活跃证书时禁止删除）
func (h *SSHUserHandler) Delete(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var user models.SSHUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
        return
    }

    // 检查是否有活跃证书
    var activeCerts int64
    h.DB.Model(&models.Certificate{}).
        Where("username = ? AND cert_type = 'user' AND status = 'active'", user.Username).
        Count(&activeCerts)
    if activeCerts > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "该用户有活跃证书，请先撤销证书后再删除"})
        return
    }

    username, _ := c.Get("username")
    services.NewAuditService().LogWithUser(
        username.(string),
        "delete_ssh_user", "ssh_user",
        fmt.Sprintf("%d", user.ID), user.Username,
        fmt.Sprintf("删除SSH用户: %s", user.Username),
        "success", c.ClientIP(),
    )

    h.DB.Delete(&user)
    c.JSON(http.StatusOK, gin.H{"message": "SSH 用户已删除"})
}

// SignCert 为 SSH 用户签发证书
func (h *SSHUserHandler) SignCert(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))

    var req struct {
        Principals   string `json:"principals"`
        ValidityDays int    `json:"validity_days"`
        SourceIP     string `json:"source_ip_restriction"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "请提供证书参数"})
        return
    }

    var user models.SSHUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "SSH 用户不存在"})
        return
    }

    if user.PublicKey == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "用户未提交公钥，请先上传公钥"})
        return
    }

    if req.ValidityDays <= 0 {
        req.ValidityDays = 30
    }
    if req.Principals == "" {
        req.Principals = user.Username
    }

    if req.SourceIP != "" {
        req.Principals = fmt.Sprintf("%s,source-address=%s", req.Principals, req.SourceIP)
    }

    certContent, err := h.CAService.SignUserCert(user.Username, user.PublicKey, req.Principals, req.ValidityDays)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书签发失败: %v", err)})
        return
    }

    now := time.Now()
    cert := models.Certificate{
        CertType:    "user",
        Username:    user.Username,
        Principals:  req.Principals,
        Status:      "active",
        ValidAfter:  now,
        ValidBefore: now.AddDate(0, 0, req.ValidityDays),
        IssuedBy:    "system",
    }
    h.DB.Create(&cert)

    username, _ := c.Get("username")
    services.NewAuditService().LogWithUser(
        username.(string),
        "sign_user", "certificate",
        fmt.Sprintf("%d", user.ID), user.Username,
        fmt.Sprintf("签发用户证书，有效期 %d 天", req.ValidityDays),
        "success", c.ClientIP(),
    )

    c.JSON(http.StatusOK, gin.H{
        "cert_content":  certContent,
        "username":      user.Username,
        "principals":    req.Principals,
        "validity_days": req.ValidityDays,
        "cert_id":       cert.ID,
    })
}

// GetCerts 查看该 SSH 用户的所有证书
func (h *SSHUserHandler) GetCerts(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var user models.SSHUser
    if err := h.DB.First(&user, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "SSH 用户不存在"})
        return
    }

    var certs []models.Certificate
    h.DB.Where("username = ? AND cert_type = 'user'", user.Username).
        Order("created_at DESC").
        Find(&certs)

    c.JSON(http.StatusOK, gin.H{"data": certs, "total": len(certs)})
}
```

---

### Task 7: 更新仪表盘处理器

**Files:**
- Modify: `backend/internal/handlers/dashboard_handler.go`

- [ ] **Step 1: 修改 dashboard_handler.go**

将 `models.User{}` 替换为 `models.SystemUser{}` 和 `models.SSHUser{}`：

```go
var totalSystemUsers, activeSystemUsers, totalSSHUsers, activeSSHUsers int64
h.DB.Model(&models.SystemUser{}).Count(&totalSystemUsers)
h.DB.Model(&models.SystemUser{}).Where("status = 'active'").Count(&activeSystemUsers)
h.DB.Model(&models.SSHUser{}).Count(&totalSSHUsers)
h.DB.Model(&models.SSHUser{}).Where("status = 'active'").Count(&activeSSHUsers)
```

更新 JSON 响应：
```go
"users": gin.H{
    "system_users": gin.H{
        "total":  totalSystemUsers,
        "active": activeSystemUsers,
    },
    "ssh_users": gin.H{
        "total":  totalSSHUsers,
        "active": activeSSHUsers,
    },
},
```

导入更新：添加 `"sshca-server/internal/models"`（如果还没有）。

---

### Task 8: 更新路由注册

**Files:**
- Modify: `backend/internal/router/router.go`
- Delete: `backend/internal/handlers/user_handler.go`（旧处理器）

- [ ] **Step 1: 更新路由注册**

```go
func Setup(db *gorm.DB, cfg *services.ServiceConfig) *gin.Engine {
    r := gin.Default()
    r.Use(middleware.CORSMiddleware())

    authService := services.NewAuthService(cfg.JWTSecret, cfg.AdminUser, cfg.AdminPass)
    caService := services.NewCAService(cfg.BaseDir, cfg.CertsDir, cfg.KRLPath)
    sshService := services.NewSSHService()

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

- [ ] **Step 2: 删除旧 user_handler.go**

```bash
rm /opt/codes/ssh-ca/backend/internal/handlers/user_handler.go
```

- [ ] **Step 3: 验证编译**

```bash
cd /opt/codes/ssh-ca/backend
go build ./cmd/server/
```
预期：编译成功，无错误。

---

### Task 9: 更新前端类型定义

**Files:**
- Modify: `frontend/src/types/index.ts`

- [ ] **Step 1: 更新 types/index.ts**

```typescript
// ====== 用户管理 ======

// SSH 用户
export interface SSHUserVO {
  id: number
  username: string
  display_name: string
  has_pub_key: boolean
  status: string
  created_at: string
  updated_at: string
}

export interface SSHUserForm {
  username?: string
  display_name?: string
  public_key?: string
  status?: string
}

// 系统用户
export interface SystemUserVO {
  id: number
  username: string
  role: string
  status: string
  last_login: string | null
  created_at: string
}

export interface SystemUserForm {
  username?: string
  password?: string
  role?: string
  status?: string
}
```

将 `DashboardOverview` 的 `users` 字段改为：
```typescript
users: {
  system_users: {
    total: number
    active: number
  }
  ssh_users: {
    total: number
    active: number
  }
}
```

保留现有的 `UserInfo`（登录响应仍需），但移除 `display_name` 和 `email`：
```typescript
export interface UserInfo {
  id: number
  username: string
  role: string
}
```

移除旧的 `UserVO` 和 `UserForm`。

---

### Task 10: 更新前端 API 层

**Files:**
- Modify: `frontend/src/api/index.ts`

- [ ] **Step 1: 替换 userApi 为 systemUserApi + sshUserApi**

```typescript
// ====== 系统用户管理 ======

export const systemUserApi = {
  list(params?: { keyword?: string; role?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<SystemUserVO>>('/system-users', { params }).then(r => r.data)
  },
  create(data: { username: string; password: string; role?: string }) {
    return http.post('/system-users', data).then(r => r.data)
  },
  update(id: number, data: { role?: string; status?: string; password?: string }) {
    return http.put(`/system-users/${id}`, data).then(r => r.data)
  },
  delete(id: number) {
    return http.delete(`/system-users/${id}`).then(r => r.data)
  },
}

// ====== SSH 用户管理 ======

export const sshUserApi = {
  list(params?: { keyword?: string; status?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<SSHUserVO>>('/ssh-users', { params }).then(r => r.data)
  },
  create(data: { username: string; display_name?: string; public_key?: string }) {
    return http.post('/ssh-users', data).then(r => r.data)
  },
  update(id: number, data: SSHUserForm) {
    return http.put(`/ssh-users/${id}`, data).then(r => r.data)
  },
  delete(id: number) {
    return http.delete(`/ssh-users/${id}`).then(r => r.data)
  },
  signCert(id: number, data: { principals?: string; validity_days?: number; source_ip_restriction?: string }) {
    return http.post<{ cert_content: string; username: string; principals: string; validity_days: number }>(
      `/ssh-users/${id}/sign-cert`, data
    ).then(r => r.data)
  },
  getCerts(id: number) {
    return http.get<{ data: Certificate[]; total: number }>(`/ssh-users/${id}/certs`).then(r => r.data)
  },
}
```

移除 `userApi` 对象（旧 API）。

更新 import 行，移除 `UserVO`、`UserForm`，新增 `SSHUserVO`、`SSHUserForm`、`SystemUserVO`、`SystemUserForm`。

---

### Task 11: 前端 SystemUsers 页面

**Files:**
- Create: `frontend/src/views/SystemUsers.vue`

- [ ] **Step 1: 创建 SystemUsers.vue**

```vue
<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索用户名" clearable style="width: 200px;"
            @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="roleFilter" placeholder="角色" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </div>
        <el-button type="danger" @click="showAdd = true">
          <el-icon><Plus /></el-icon> 添加系统用户
        </el-button>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="users" v-loading="loading" stripe size="small">
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="role" label="角色" width="80">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'warning'" size="small">
              {{ row.role === 'admin' ? '管理员' : '审计员' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="70">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_login" label="最后登录" width="160">
          <template #default="{ row }">
            {{ row.last_login ? new Date(row.last_login).toLocaleString() : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ new Date(row.created_at).toLocaleString() }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-popconfirm title="确定删除此系统用户？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button link type="danger" size="small">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div style="display: flex; justify-content: flex-end; margin-top: 16px;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          small
          @change="loadData"
        />
      </div>
    </el-card>

    <!-- 添加用户 -->
    <el-dialog v-model="showAdd" title="添加系统用户" width="420px">
      <el-form :model="addForm" label-width="100px">
        <el-form-item label="用户名" required>
          <el-input v-model="addForm.username" placeholder="英文名" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="addForm.role">
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="addForm.password" type="password" show-password placeholder="至少 8 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAdd = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑用户 -->
    <el-dialog v-model="showEdit" :title="'编辑系统用户 - ' + editUser?.username" width="420px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="角色">
          <el-select v-model="editForm.role">
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="editForm.status">
            <el-option label="正常" value="active" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="editForm.password" type="password" show-password placeholder="留空则不修改，至少 8 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="confirmEdit">确认更新</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { systemUserApi } from '@/api'
import type { SystemUserVO } from '@/types'
import { ElMessage } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'

const users = ref<SystemUserVO[]>([])
const loading = ref(false)
const search = ref('')
const roleFilter = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const showAdd = ref(false)
const addForm = reactive({ username: '', role: 'admin', password: '' })

const showEdit = ref(false)
const editUser = ref<SystemUserVO>()
const editForm = reactive({ role: 'admin', status: 'active', password: '' })

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await systemUserApi.list({
      keyword: search.value || undefined,
      role: roleFilter.value || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    users.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载系统用户列表失败')
  } finally {
    loading.value = false
  }
}

async function confirmAdd() {
  if (addForm.password.length < 8) {
    ElMessage.error('密码长度不能少于 8 位')
    return
  }
  try {
    await systemUserApi.create(addForm)
    ElMessage.success('添加成功')
    showAdd.value = false
    Object.assign(addForm, { username: '', role: 'admin', password: '' })
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '添加失败')
  }
}

function handleEdit(row: SystemUserVO) {
  editUser.value = row
  editForm.role = row.role
  editForm.status = row.status
  editForm.password = ''
  showEdit.value = true
}

async function confirmEdit() {
  if (!editUser.value) return
  const data: any = { role: editForm.role, status: editForm.status }
  if (editForm.password) {
    if (editForm.password.length < 8) {
      ElMessage.error('密码长度不能少于 8 位')
      return
    }
    data.password = editForm.password
  }
  try {
    await systemUserApi.update(editUser.value.id, data)
    ElMessage.success('已更新')
    showEdit.value = false
    loadData()
  } catch {
    ElMessage.error('更新失败')
  }
}

async function handleDelete(id: number) {
  try {
    await systemUserApi.delete(id)
    ElMessage.success('已删除')
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '删除失败')
  }
}
</script>
```

---

### Task 12: 前端 SSHUsers 页面

**Files:**
- Create: `frontend/src/views/SSHUsers.vue`

- [ ] **Step 1: 创建 SSHUsers.vue**

```vue
<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索用户" clearable style="width: 200px;"
            @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="statusFilter" placeholder="状态" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="活跃" value="active" />
            <el-option label="已禁用" value="disabled" />
          </el-select>
        </div>
        <el-button type="primary" @click="showAdd = true">
          <el-icon><Plus /></el-icon> 添加 SSH 用户
        </el-button>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="users" v-loading="loading" stripe size="small">
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="display_name" label="显示名" width="120" />
        <el-table-column prop="has_pub_key" label="公钥" width="60">
          <template #default="{ row }">
            <el-tag :type="row.has_pub_key ? 'success' : 'info'" size="small">
              {{ row.has_pub_key ? '有' : '无' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="70">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ new Date(row.created_at).toLocaleString() }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="primary" size="small" :disabled="!row.has_pub_key" @click="handleSignCert(row)">签发证书</el-button>
            <el-popconfirm title="此操作不可恢复，确定删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button link type="danger" size="small">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div style="display: flex; justify-content: flex-end; margin-top: 16px;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          small
          @change="loadData"
        />
      </div>
    </el-card>

    <!-- 添加 SSH 用户 -->
    <el-dialog v-model="showAdd" title="添加 SSH 用户" width="480px">
      <el-form :model="addForm" label-width="100px">
        <el-form-item label="用户名" required>
          <el-input v-model="addForm.username" placeholder="SSH 登录名" />
        </el-form-item>
        <el-form-item label="显示名">
          <el-input v-model="addForm.display_name" placeholder="中英文名" />
        </el-form-item>
        <el-form-item label="公钥">
          <el-input v-model="addForm.public_key" type="textarea" :rows="3" placeholder="ssh-ed25519 AAA...（可选，后续可上传）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAdd = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑 SSH 用户 -->
    <el-dialog v-model="showEdit" :title="'编辑 SSH 用户 - ' + editUser?.username" width="520px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="显示名">
          <el-input v-model="editForm.display_name" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="editForm.status">
            <el-option label="正常" value="active" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="公钥">
          <el-input v-model="editForm.public_key" type="textarea" :rows="3" placeholder="ssh-ed25519 AAA... 用户公钥" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="confirmEdit">确认更新</el-button>
      </template>
    </el-dialog>

    <!-- 签发证书 -->
    <el-dialog v-model="showCert" title="签发 SSH 用户证书" width="500px">
      <el-form label-width="120px">
        <el-form-item label="用户">
          <el-tag>{{ certUser?.username }}</el-tag>
        </el-form-item>
        <el-form-item label="Principal">
          <el-input v-model="certPrincipals" placeholder="用户名,角色" />
          <div style="font-size: 12px; color: #999; margin-top: 4px;">证书主体名称，以逗号分隔</div>
        </el-form-item>
        <el-form-item label="有效期（天）">
          <el-input-number v-model="certValidity" :min="1" :max="365" />
        </el-form-item>
        <el-form-item label="源 IP 限制">
          <el-input v-model="certSourceIP" placeholder="如 10.0.0.0/8" />
          <div style="font-size: 12px; color: #999; margin-top: 4px;">限制登录源 IP 段（可选）</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCert = false">取消</el-button>
        <el-button type="primary" @click="confirmCert" :loading="signing">签发证书</el-button>
      </template>

      <div v-if="certResult" style="margin-top: 16px;">
        <el-alert type="success" :closable="false">
          <template #title>证书签发成功！</template>
        </el-alert>
        <el-input type="textarea" :rows="4" :model-value="certResult" readonly style="margin-top: 12px;" />
        <el-button style="margin-top: 8px;" @click="copyText(certResult)">复制证书内容</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { sshUserApi } from '@/api'
import type { SSHUserVO } from '@/types'
import { ElMessage } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'

const users = ref<SSHUserVO[]>([])
const loading = ref(false)
const search = ref('')
const statusFilter = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const showAdd = ref(false)
const addForm = reactive({ username: '', display_name: '', public_key: '' })

const showEdit = ref(false)
const editUser = ref<SSHUserVO>()
const editForm = reactive({ display_name: '', status: 'active', public_key: '' })

const showCert = ref(false)
const certUser = ref<SSHUserVO>()
const certPrincipals = ref('')
const certValidity = ref(30)
const certSourceIP = ref('')
const certResult = ref('')
const signing = ref(false)

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await sshUserApi.list({
      keyword: search.value || undefined,
      status: statusFilter.value || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    users.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载 SSH 用户列表失败')
  } finally {
    loading.value = false
  }
}

async function confirmAdd() {
  try {
    await sshUserApi.create(addForm)
    ElMessage.success('添加成功')
    showAdd.value = false
    Object.assign(addForm, { username: '', display_name: '', public_key: '' })
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '添加失败')
  }
}

function handleEdit(row: SSHUserVO) {
  editUser.value = row
  editForm.display_name = row.display_name
  editForm.status = row.status
  editForm.public_key = ''
  showEdit.value = true
}

async function confirmEdit() {
  if (!editUser.value) return
  try {
    await sshUserApi.update(editUser.value.id, {
      display_name: editForm.display_name,
      status: editForm.status,
      public_key: editForm.public_key || undefined,
    })
    ElMessage.success('已更新')
    showEdit.value = false
    loadData()
  } catch {
    ElMessage.error('更新失败')
  }
}

function handleSignCert(row: SSHUserVO) {
  certUser.value = row
  certPrincipals.value = row.username
  certValidity.value = 30
  certSourceIP.value = ''
  certResult.value = ''
  showCert.value = true
}

async function confirmCert() {
  if (!certUser.value) return
  signing.value = true
  try {
    const res = await sshUserApi.signCert(certUser.value.id, {
      principals: certPrincipals.value,
      validity_days: certValidity.value,
      source_ip_restriction: certSourceIP.value || undefined,
    })
    certResult.value = res.cert_content
    ElMessage.success('证书签发成功')
  } catch (err: any) {
    ElMessage.error(err?.error || '签发失败')
  } finally {
    signing.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await sshUserApi.delete(id)
    ElMessage.success('已删除')
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '删除失败')
  }
}

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(() => ElMessage.success('已复制'))
}
</script>
```

---

### Task 13: 更新前端路由和仪表盘

**Files:**
- Modify: `frontend/src/router/index.ts`
- Modify: `frontend/src/views/Dashboard.vue`
- Delete: `frontend/src/views/Users.vue`（旧页面）

- [ ] **Step 1: 更新路由注册**

在 `router/index.ts` 中，将 `users` 路由替换为两条独立路由：

```typescript
{
  path: 'system-users',
  name: 'SystemUsers',
  component: () => import('@/views/SystemUsers.vue'),
  meta: { title: '系统用户管理', icon: 'User' },
},
{
  path: 'ssh-users',
  name: 'SSHUsers',
  component: () => import('@/views/SSHUsers.vue'),
  meta: { title: 'SSH 用户管理', icon: 'UserFilled' },
},
```

移除旧的 `users` 路由配置。

- [ ] **Step 2: 更新仪表盘页面**

将 Dashboard.vue 中的用户统计卡片改为显示系统和 SSH 用户的拆分数据：

```vue
<el-col :span="6">
  <el-card shadow="hover" style="border-radius: 8px;">
    <div style="display: flex; align-items: center; justify-content: space-between;">
      <div>
        <div style="color: #999; font-size: 13px;">系统用户</div>
        <div style="font-size: 28px; font-weight: 700; color: #67c23a; margin-top: 4px;">
          {{ overview?.users.system_users.total || 0 }}
        </div>
        <div style="font-size: 12px; color: #999; margin-top: 4px;">
          活跃: {{ overview?.users.system_users.active || 0 }}
        </div>
      </div>
      <el-icon style="font-size: 40px; color: #67c23a20;"><User /></el-icon>
    </div>
  </el-card>
</el-col>
<el-col :span="6">
  <el-card shadow="hover" style="border-radius: 8px;">
    <div style="display: flex; align-items: center; justify-content: space-between;">
      <div>
        <div style="color: #999; font-size: 13px;">SSH 用户</div>
        <div style="font-size: 28px; font-weight: 700; color: #409eff; margin-top: 4px;">
          {{ overview?.users.ssh_users.total || 0 }}
        </div>
        <div style="font-size: 12px; color: #999; margin-top: 4px;">
          活跃: {{ overview?.users.ssh_users.active || 0 }}
        </div>
      </div>
      <el-icon style="font-size: 40px; color: #409eff20;"><UserFilled /></el-icon>
    </div>
  </el-card>
</el-col>
```

导入添加 `UserFilled`。

- [ ] **Step 3: 删除旧 Users.vue**

```bash
rm /opt/codes/ssh-ca/frontend/src/views/Users.vue
```

---

### Task 14: 构建验证

- [ ] **Step 1: 后端编译**

```bash
cd /opt/codes/ssh-ca/backend
go build ./cmd/server/
```
预期：编译成功，生成 `server` 二进制文件。

- [ ] **Step 2: 前端编译**

```bash
cd /opt/codes/ssh-ca/frontend
npm run build
```
预期：编译成功，`dist/` 目录生成。

- [ ] **Step 3: 确保 PostgreSQL 可连接**

```bash
# 检查配置文件
cat config.yaml
# 确认 database 段配置正确

# 测试连接
psql -h 127.0.0.1 -U sshca -d sshca -c "SELECT 1"
```
预期：连接成功。

- [ ] **Step 4: 启动测试**

```bash
cd /opt/codes/ssh-ca
./start.sh start
# 或
make start
```
预期：服务启动成功，访问 http://localhost:8443 正常。
