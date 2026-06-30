package handlers

import (
	"net/http"
	"sync"
	"time"

	"sshca-server/internal/services"

	"github.com/gin-gonic/gin"
)

// ====== 登录频率限制 ======

type loginAttempt struct {
	count       int
	firstTry    time.Time
	blocked     bool
	blockedUntil time.Time
}

var (
	loginAttempts = make(map[string]*loginAttempt)
	loginMu       sync.Mutex
)

const (
	maxAttempts    = 5               // 最大尝试次数
	attemptWindow  = 1 * time.Minute // 统计窗口
	blockDuration  = 1 * time.Minute // 封禁时长
)

// checkRateLimit 检查 IP 是否被限流
func checkRateLimit(ip string) bool {
	loginMu.Lock()
	defer loginMu.Unlock()

	attempt, exists := loginAttempts[ip]
	if !exists {
		loginAttempts[ip] = &loginAttempt{
			firstTry: time.Now(),
		}
		return true
	}

	// 检查是否在封禁中
	if attempt.blocked {
		if time.Now().Before(attempt.blockedUntil) {
			return false
		}
		// 封禁到期，重置
		attempt.blocked = false
		attempt.count = 0
		attempt.firstTry = time.Now()
		return true
	}

	// 检查窗口是否已过期
	if time.Since(attempt.firstTry) > attemptWindow {
		attempt.count = 0
		attempt.firstTry = time.Now()
		return true
	}

	return true
}

// recordFailedAttempt 记录失败尝试
func recordFailedAttempt(ip string) {
	loginMu.Lock()
	defer loginMu.Unlock()

	attempt, exists := loginAttempts[ip]
	if !exists {
		return
	}

	attempt.count++

	// 检查是否超过阈值
	if attempt.count >= maxAttempts {
		attempt.blocked = true
		attempt.blockedUntil = time.Now().Add(blockDuration)
	}
}

// resetRateLimit 登录成功后重置
func resetRateLimit(ip string) {
	loginMu.Lock()
	defer loginMu.Unlock()
	delete(loginAttempts, ip)
}

// startRateLimitCleanup 定时清理过期的限流记录，防止内存泄露
func startRateLimitCleanup() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			loginMu.Lock()
			now := time.Now()
			for ip, attempt := range loginAttempts {
				if attempt.blocked && now.After(attempt.blockedUntil) {
					delete(loginAttempts, ip)
					continue
				}
				if !attempt.blocked && now.Sub(attempt.firstTry) > attemptWindow*2 {
					delete(loginAttempts, ip)
					continue
				}
			}
			loginMu.Unlock()
		}
	}()
}

// ====== Auth Handler ======

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	startRateLimitCleanup()
	return &AuthHandler{AuthService: authService}
}

// Login 用户登录（含频率限制）
func (h *AuthHandler) Login(c *gin.Context) {
	clientIP := c.ClientIP()

	// 频率限制检查
	if !checkRateLimit(clientIP) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "登录尝试过于频繁，请 1 分钟后再试"})
		return
	}

	var req services.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}

	resp, err := h.AuthService.Login(&req)
	if err != nil {
		// 记录失败尝试
		recordFailedAttempt(clientIP)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 登录成功，重置计数器
	resetRateLimit(clientIP)

	c.JSON(http.StatusOK, resp)
}

// ChangePassword 修改当前用户密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写旧密码和新密码"})
		return
	}

	if err := h.AuthService.ChangePassword(userID.(uint), req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功，请重新登录"})
}

// GetProfile 获取当前用户信息
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"id":                   userID,
		"username":             username,
		"role":                 role,
		"must_change_password": false,
	})
}
