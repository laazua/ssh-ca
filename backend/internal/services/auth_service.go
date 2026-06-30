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
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token              string       `json:"token"`
	User               UserResponse `json:"user"`
	MustChangePassword bool         `json:"must_change_password"`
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

func NewAuthService(jwtSecret string) *AuthService {
	return &AuthService{
		JWTSecret: jwtSecret,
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

	// 如果用户需要修改密码，登录后标记 must_change_password
	if user.MustChangePassword {
		AuditLogService.Log("login_need_change_pwd", "system", fmt.Sprintf("%d", user.ID), user.Username, "首次登录，需要修改密码", "info", "")
	}

	return &LoginResponse{
		Token: tokenStr,
		User: UserResponse{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
		},
		MustChangePassword: user.MustChangePassword,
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

// ChangePassword 修改用户密码（验证旧密码，清除 MustChangePassword 标记）
func (s *AuthService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	db := database.GetDB()

	var user models.SystemUser
	if err := db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return errors.New("当前密码错误")
	}

	// 新密码不能与旧密码相同
	if oldPassword == newPassword {
		return errors.New("新密码不能与当前密码相同")
	}

	// 新密码长度校验
	if len(newPassword) < 8 {
		return errors.New("新密码长度不能少于 8 位")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	updates := map[string]interface{}{
		"password":             string(hash),
		"must_change_password": false,
	}
	db.Model(&user).Updates(updates)

	AuditLogService := NewAuditService()
	AuditLogService.Log("change_password", "system", fmt.Sprintf("%d", user.ID), user.Username, "用户修改密码", "success", "")

	return nil
}

// GetProfile 获取用户信息（含 MustChangePassword）
func (s *AuthService) GetProfile(userID uint) (*UserResponse, bool, error) {
	db := database.GetDB()
	var user models.SystemUser
	if err := db.First(&user, userID).Error; err != nil {
		return nil, false, errors.New("用户不存在")
	}
	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, user.MustChangePassword, nil
}

// EnsureAdmin 确保默认管理员账号存在
// 硬编码默认账号 admin/admin123，首次登录强制改密
func (s *AuthService) EnsureAdmin() {
	db := database.GetDB()
	var count int64
	db.Model(&models.SystemUser{}).Where("username = ?", "admin").Count(&count)
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return
	}

	admin := models.SystemUser{
		Username:           "admin",
		Role:               "admin",
		Status:             "active",
		Password:           string(hash),
		MustChangePassword: true,
	}
	db.Create(&admin)

	fmt.Println("[默认管理员] 已创建默认管理员账号 admin/admin123，首次登录请修改密码")
}
