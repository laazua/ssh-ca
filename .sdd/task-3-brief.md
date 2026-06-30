# Task 3: 重写 AuthService（只查 SystemUser + 移除明文回退）

## 目标
将 AuthService 从查询 models.User 改为查询 models.SystemUser，移除明文密码回退

## 修改文件
- `backend/internal/services/auth_service.go`

## 需要重写的完整代码

将 `/opt/codes/ssh-ca/backend/internal/services/auth_service.go` 完全替换为以下内容：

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

    // 仅支持 bcrypt 验证，已移除明文回退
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

## 主要变更说明

1. `var user models.User` → `var user models.SystemUser`
2. `UserResponse` 移除了 `DisplayName` 和 `Email` 字段（SystemUser 没有这两个字段）
3. 删除了明文密码回退代码段：
   ```go
   } else if user.Password == req.Password { // 兼容开发环境明文
       passwordMatch = true
   }
   ```
4. `EnsureAdmin` 中 `db.Model(&models.User{})` → `db.Model(&models.SystemUser{})`
5. `EnsureAdmin` 中创建 admin 时不再设置 DisplayName/Email（SystemUser 没有这些字段）

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
预期：auth_service.go 不再报错。但 user_handler.go 和 dashboard_handler.go 仍可能报错（由后续任务处理）。
