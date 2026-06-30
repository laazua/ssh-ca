# Task 2 Report: SystemUser + SSHUser 模型创建 + AutoMigrate 更新

## 实现内容

- **Created** `backend/internal/models/system_user.go` -- 新 SystemUser 模型，表名 `system_users`，包含 ID/Username/Password/Role/Status/LastLogin/Timestamps
- **Created** `backend/internal/models/ssh_user.go` -- 新 SSHUser 模型，表名 `ssh_users`，包含 ID/Username/DisplayName/PublicKey/Status/Timestamps
- **Deleted** `backend/internal/models/user.go` -- 旧的 User 模型
- **Modified** `backend/internal/database/database.go` -- AutoMigrate 从 `models.User{}` 改为 `models.SystemUser{}` + `models.SSHUser{}`

## 文件变更

| 操作 | 文件 |
|------|------|
| Create | `/opt/codes/ssh-ca/backend/internal/models/system_user.go` |
| Create | `/opt/codes/ssh-ca/backend/internal/models/ssh_user.go` |
| Delete | `/opt/codes/ssh-ca/backend/internal/models/user.go` |
| Modify | `/opt/codes/ssh-ca/backend/internal/database/database.go` |

## 构建结果

```
internal/services/auth_service.go:60:18: undefined: models.User
internal/services/auth_service.go:144:19: undefined: models.User
internal/services/auth_service.go:154:18: undefined: models.User
```

3 个编译错误全部来自 `auth_service.go` 仍在引用 `models.User`，属于预期行为。这些由后续任务负责修复。修改的文件本身（models 和 database）无语法或类型错误。

## 验证

- 两个新模型文件语法正确，字段定义与 brief 完全一致
- database.go AutoMigrate 已正确更新
- user.go 已删除（无残留空文件）
- 表名分别是 `system_users` 和 `ssh_users`，符合规范
