# Task 4: SystemUser 处理器

## 目标
创建 SystemUser 的 CRUD API 处理器（List/Create/Update/Delete）

## 修改文件
- Create: `backend/internal/handlers/system_user_handler.go`

## 完整代码

文件路径：`/opt/codes/ssh-ca/backend/internal/handlers/system_user_handler.go`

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

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
预期：system_user_handler.go 编译通过，剩余错误来自 user_handler.go 和 dashboard_handler.go（后续任务处理）。
