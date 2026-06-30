# Task 5: SSHUser 处理器

## 目标
创建 SSHUser 的 CRUD + 签发证书 API 处理器（List/Create/Update/Delete/SignCert/GetCerts）

## 修改文件
- Create: `backend/internal/handlers/ssh_user_handler.go`

## 完整代码

文件路径：`/opt/codes/ssh-ca/backend/internal/handlers/ssh_user_handler.go`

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

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
预期：ssh_user_handler.go 编译通过，剩余错误来自 dashboard_handler.go 和 user_handler.go。

注意：`validatePubKey` 函数内部调用 `ssh-keygen -l`，这个命令在构建时不会被调用（仅运行时可执行）。
