# SSH CA 管理系统安全重构设计

## 1. 概述

### 1.1 目标

- **User 模型拆分**：将当前混用的 `User` 表拆分为 `SystemUser`（管理系统用户）和 `SSHUser`（SSH 终端用户），从数据模型层面实现职责隔离
- **数据库迁移**：将本地 SQLite 替换为 PostgreSQL，通过配置文件管理连接参数
- **安全加固**：借重构机会消除已有安全隐患（明文密码回退、公钥无校验等）

### 1.2 安全原则

| 优先级 | 原则 | 含义 |
|--------|------|------|
| P0 | 职责分离 | 系统用户与 SSH 用户数据模型完全独立 |
| P0 | 最小权限 | SSH 用户无法登录管理界面；系统用户无法被签发 SSH 证书 |
| P1 | 攻击面最小 | API 仅暴露必要字段，减少数据泄露风险 |
| P1 | 安全边界明确 | 登录认证只查 SystemUser 表，无歧路 |
| P2 | 可审计 | 所有操作记录操作人（SystemUser）与操作对象 |

---

## 2. 数据模型设计

### 2.1 SystemUser — 管理系统用户

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | PK | — |
| username | string | unique, not null, size:64 | 登录名 |
| password | string | not null, size:256 | bcrypt 哈希，**绝不返回 JSON** |
| role | string | not null, default:admin | admin / auditor |
| status | string | default:active | active / disabled |
| last_login | *time.Time | — | 最近一次登录时间 |
| created_at | time.Time | — | — |
| updated_at | time.Time | — | — |

**安全约束：**
- `password` 带 `json:"-"` 标签，永不出现在 API 响应中
- 无 `public_key`、`display_name`、`email` 等多余字段
- 角色只有 `admin`（完全控制）和 `auditor`（只读审计），不设普通系统用户

### 2.2 SSHUser — SSH 终端用户

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| ID | uint | PK | — |
| username | string | unique, not null, size:64 | SSH 登录用户名 |
| display_name | string | size:128 | 显示名 |
| public_key | string | type:text | 用于签发证书的公钥内容 |
| status | string | default:active | active / disabled |
| created_at | time.Time | — | — |
| updated_at | time.Time | — | — |

**安全约束：**
- 无 `password` 字段 — 不可登录管理系统
- 无 `role` 字段 — 无管理系统权限概念
- 无 `last_login` 字段 — 不跟踪此维度

### 2.3 Certificate 关联调整

Certificate 表中 `username` 字段保持业务关联 SSHUser.Username，**不设外键约束**。

原因：
- 撤销证书不应因用户已被删除而失败
- 审计追溯需要保留历史记录

### 2.4 AuditLog 关联调整

| 字段 | 当前 | 改进 |
|------|------|------|
| operator | 字符串 | 引用 SystemUser.Username（业务关联） |
| target_type | 字符串 | 扩展为 system_user / ssh_user / host / certificate |
| target_id | 字符串 | 对应 ID |

---

## 3. 数据库：PostgreSQL 迁移

### 3.1 配置格式

```yaml
# config.yaml 示例
database:
  host: 127.0.0.1
  port: 5432
  user: sshca
  password: sshca_secret
  dbname: sshca
  sslmode: disable
```

环境变量覆盖（保持当前风格）：

| 环境变量 | 对应字段 |
|---------|---------|
| `SSHCA_DB_HOST` | database.host |
| `SSHCA_DB_PORT` | database.port |
| `SSHCA_DB_USER` | database.user |
| `SSHCA_DB_PASS` | database.password |
| `SSHCA_DB_NAME` | database.dbname |
| `SSHCA_DB_SSLMODE` | database.sslmode |

### 3.2 依赖变更

```
移除: gorm.io/driver/sqlite
移除: github.com/mattn/go-sqlite3
新增: gorm.io/driver/postgres
```

### 3.3 数据库初始化

```go
func Init(cfg *config.DatabaseConfig) error {
    dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)
    dialector = postgres.Open(dsn)
    DB, err = gorm.Open(dialector, &gorm.Config{...})
    DB.AutoMigrate(&models.SystemUser{}, &models.SSHUser{}, &models.Host{}, &models.Certificate{}, &models.AuditLog{})
}
```

---

## 4. API 路由设计

### 4.1 认证路由（不变）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/login` | 登录，只查 SystemUser 表 |

### 4.2 系统用户管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/system-users` | admin | 列表 |
| GET | `/api/v1/system-users/:id` | admin | 详情 |
| POST | `/api/v1/system-users` | admin | 创建 |
| PUT | `/api/v1/system-users/:id` | admin | 更新 |
| DELETE | `/api/v1/system-users/:id` | admin | 删除（禁止删除最后一个 admin） |

### 4.3 SSH 用户管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/ssh-users` | admin | 列表 |
| GET | `/api/v1/ssh-users/:id` | admin | 详情 |
| POST | `/api/v1/ssh-users` | admin | 创建 SSH 用户（含公钥校验） |
| PUT | `/api/v1/ssh-users/:id` | admin | 更新，含公钥上传 |
| DELETE | `/api/v1/ssh-users/:id` | admin | 删除（仅当无活跃证书时可删） |
| POST | `/api/v1/ssh-users/:id/sign-cert` | admin | 签发用户证书 |
| GET | `/api/v1/ssh-users/:id/certs` | admin | 查看该用户的所有证书 |

### 4.4 旧路由兼容

旧 `/api/v1/users/*` 路由 **直接移除**（干净重来，无迁移数据）。

---

## 5. 前端页面变化

| 导航菜单 | 页面 | 说明 |
|---------|------|------|
| 系统用户管理 | `SystemUsers.vue` | admin 专属，管理系统账号 |
| SSH 用户管理 | `SSHUsers.vue` | 管理 SSH 终端用户，含公钥上传和签发证书 |
| 登录页 | 不变 | `Login.vue` |

仪表盘统计改为：
```
系统用户: 2  (管理员: 1, 审计员: 1)
SSH 用户: 24 (活跃: 22, 已禁用: 2)
证书统计: ...
```

---

## 6. 安全加固清单

| 序号 | 加固项 | 现状 | 改进 |
|------|--------|------|------|
| S1 | 明文密码回退 | `auth_service.go` 有 `bytes.Equal` 兜底 | 移除，仅允许 bcrypt 验证 |
| S2 | 公钥格式校验 | 无校验直接传入 `ssh-keygen -s` | 创建/更新 SSHUser 时校验公钥格式（`ssh-keygen -l -f`） |
| S3 | 密码复杂度 | 无限制 | 不少于 8 位 |
| S4 | 最后 admin 保护 | 无 | DELETE 时检查 count，不少于 1 个 admin |
| S5 | SSH 用户删除保护 | 无 | 有活跃证书时禁止删除 |
| S6 | 密码不返回 JSON | 已有 `json:"-"` | 保持，新增字段同样遵循 |

---

## 7. 实施计划

### 阶段 1：后端数据模型（P0）
1. 修改 `config.go`：配置结构改用 PostgreSQL 参数
2. 修改 `database.go`：改用 PostgreSQL 驱动
3. 新建 `models/system_user.go`、`models/ssh_user.go`
4. 删除 `models/user.go`
5. 更新 `go.mod` 依赖

### 阶段 2：后端服务与 API（P0）
6. 重写 `auth_service.go`：只查 SystemUser 表，移除明文回退
7. 新增 `ssh_user_handler.go`
8. 重写 `user_handler.go` → `system_user_handler.go`
9. 更新 `dashboard_handler.go`：统计拆分
10. 更新 `router.go`：新路由 + 移除旧路由
11. 更新 `main.go`：EnsureAdmin 适配

### 阶段 3：前端页面（P1）
12. 新增 `SSHUsers.vue`
13. 重写 `Users.vue` → `SystemUsers.vue`
14. 更新路由注册
15. 更新 API 调用
16. 更新仪表盘适配

### 阶段 4：验证（P1）
17. 后端编译验证
18. 前端编译验证
19. API 端点测试

---

## 8. 风险与对策

| 风险 | 影响 | 对策 |
|------|------|------|
| 旧数据兼容 | 旧 User 数据不可用 | 干净重来，初始化时仅创建默认 admin |
| PostgreSQL 连接失败 | 服务无法启动 | 配置文件明确，启动时校验连接 |
| 前端 API 调用不匹配 | 页面白屏 | 按阶段编译验证，一阶段一验证 |
