# Task 2: 新建 SystemUser + SSHUser 模型 + 更新 AutoMigrate

## 目标
创建 SystemUser 和 SSHUser 两个数据模型文件，删除旧的 User 模型，更新 AutoMigrate

## 修改文件
- Create: `backend/internal/models/system_user.go`
- Create: `backend/internal/models/ssh_user.go`
- Delete: `backend/internal/models/user.go`
- Modify: `backend/internal/database/database.go`

## 操作步骤

### Step 1: 创建 system_user.go
文件路径：`/opt/codes/ssh-ca/backend/internal/models/system_user.go`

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

注意：Password 字段有 `json:"-"`，永远不会出现在 JSON 响应中。

### Step 2: 创建 ssh_user.go
文件路径：`/opt/codes/ssh-ca/backend/internal/models/ssh_user.go`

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

### Step 3: 删除旧 user.go
```bash
rm /opt/codes/ssh-ca/backend/internal/models/user.go
```

### Step 4: 更新 database.go 的 AutoMigrate
将：
```go
DB.AutoMigrate(
    &models.User{},
    &models.Host{},
    &models.Certificate{},
    &models.AuditLog{},
)
```
改为：
```go
DB.AutoMigrate(
    &models.SystemUser{},
    &models.SSHUser{},
    &models.Host{},
    &models.Certificate{},
    &models.AuditLog{},
)
```

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
编译成功，无 User 相关错误。

## 注意事项
- 确保 `models/user.go` 已删除，而不是留下空文件
- table name 分别是 `system_users` 和 `ssh_users`
- 不需要修改任何其他文件（services/handlers 的编译错误由后续任务处理）
