# Task 6: 更新仪表盘处理器

## 目标
将仪表盘中的用户统计从 models.User 拆分为 models.SystemUser + models.SSHUser

## 修改文件
- `backend/internal/handlers/dashboard_handler.go`

## 需要改的内容

在文件 `/opt/codes/ssh-ca/backend/internal/handlers/dashboard_handler.go` 中：

### 1. 替换用户统计代码段

找到这段代码（约第 29-31 行）：
```go
var totalUsers, activeUsers int64
h.DB.Model(&models.User{}).Count(&totalUsers)
h.DB.Model(&models.User{}).Where("status = 'active'").Count(&activeUsers)
```

替换为：
```go
var totalSystemUsers, activeSystemUsers, totalSSHUsers, activeSSHUsers int64
h.DB.Model(&models.SystemUser{}).Count(&totalSystemUsers)
h.DB.Model(&models.SystemUser{}).Where("status = 'active'").Count(&activeSystemUsers)
h.DB.Model(&models.SSHUser{}).Count(&totalSSHUsers)
h.DB.Model(&models.SSHUser{}).Where("status = 'active'").Count(&activeSSHUsers)
```

### 2. 更新 JSON 响应中的 users 字段

找到这段代码（约第 69-71 行）：
```go
"users": gin.H{
    "total":  totalUsers,
    "active": activeUsers,
},
```

替换为：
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

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
预期：dashboard_handler.go 编译通过，剩余错误仅来自 user_handler.go。
