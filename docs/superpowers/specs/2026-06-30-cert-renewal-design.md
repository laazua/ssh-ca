# SSH CA 证书续签功能设计文档

## 1. 概述

在现有 SSH CA 管理系统中新增 **证书续签** 功能，允许管理员对已签发的活跃证书进行续签（renew），以延长其有效期，避免证书过期导致的访问中断。

### 1.1 目标

- 主机证书和用户证书均支持续签
- 主机证书续签后自动部署到远程主机
- 续签时不修改旧证书状态，保证现有免密登录不受影响
- 续签前进行连通性检查，确保操作可执行

### 1.2 核心原则

- **不修改现有功能**：已有的 Sign Cert 流程、撤销流程、部署流程完全不变
- **复用底层签名逻辑**：续签本质是重新签名，复用 CAService 现有接口
- **最小权限**：续签操作仅限 admin 角色

## 2. 后端设计

### 2.1 API 端点

新增 3 个 REST API 端点，均需要 admin 权限：

#### POST /api/v1/certs/:id/renew

通用续签入口，根据证书类型自动分发处理。

**请求体：**

```json
{
  "validity_days": 365,
  "revoke_old": false
}
```

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `validity_days` | int | 继承原证书 | 新证书有效期天数 |
| `revoke_old` | bool | false | 是否同时撤销旧证书 |

**响应：**

```json
{
  "cert_id": 42,
  "serial": 12345,
  "key_id": "host-web01-20260630",
  "cert_content": "ssh-ed25519-cert-v01@openssh.com AAA...",
  "principals": "web01,web01,10.0.1.50",
  "validity_days": 365
}
```

**处理逻辑：**

1. 根据 `cert.id` 查询数据库获取原证书记录
2. 校验：证书状态必须为 `active`（不可续签已撤销或已过期的证书）
3. 根据 `cert_type` 查找关联实体获取公钥：
   - `cert_type = "host"` → 在 `hosts` 表中查找 `name = cert.username`，获取 `public_key`
   - `cert_type = "user"` → 在 `ssh_users` 表中查找 `username = cert.username`，获取 `public_key`
4. 如果实体不存在或无公钥，返回错误
5. 继承原证书的 `principals`
6. 调用 `CAService.SignHostCert()` 或 `CAService.SignUserCert()` 签发新证书
7. 在 `certificates` 表创建新记录
8. 如果是主机证书，更新 `hosts` 表的 `cert_serial`、`has_cert`、`cert_expiry`
9. 如果 `revoke_old=true`，调用 `CAService.RevokeCert()` + 更新旧证书状态
10. 记录审计日志，action 为 `renew_cert`

#### POST /api/v1/hosts/:id/renew-cert

主机续签便利端点，续签后自动部署。

**请求体：**

```json
{
  "validity_days": 365,
  "revoke_old": false,
  "deploy": true,
  "deploy_ca": true,
  "deploy_sshd_config": true
}
```

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `validity_days` | int | 365 | 新证书有效期 |
| `revoke_old` | bool | false | 是否撤销旧证书 |
| `deploy` | bool | true | 是否自动部署到主机 |
| `deploy_ca` | bool | true | 是否同时部署 CA 公钥 |
| `deploy_sshd_config` | bool | true | 是否同时配置 sshd |

**处理逻辑：**

1. **连通性前置检查**：使用主机配置的 `ssh_user`/`ssh_key_path`/`ssh_password` 尝试 SSH 连接并执行 `CheckStatus`。若主机离线或 SSH 连接失败，拒绝操作并返回错误
2. 查找该主机最近的一条活跃证书（`cert_type=host AND username=host.name AND status=active`），取最新一条
3. 如果没有活跃证书，返回错误提示"该主机无活跃证书，请先签发证书"
4. 调用通用续签逻辑（复用 `/certs/:id/renew` 的核心流程）
5. 如果 `deploy=true`，调用现有 `DeployCert` 逻辑：
   - 部署新证书到主机
   - 如果 `deploy_ca=true`，部署 CA 公钥
   - 如果 `deploy_sshd_config=true`，配置 sshd_config
6. 记录审计日志

#### POST /api/v1/ssh-users/:id/renew-cert

用户证书续签便利端点。

**请求体：**

```json
{
  "validity_days": 30,
  "revoke_old": false
}
```

**处理逻辑：**

1. 查找该用户的最近一条活跃证书
2. 如果没有活跃证书，返回错误
3. 调用通用续签逻辑
4. 返回新证书内容（前端可展示并让用户选择是否部署到主机）

### 2.2 代码变化明细

#### handlers/cert_handler.go

新增方法 `Renew(c *gin.Context)`：

- `POST /api/v1/certs/:id/renew` 的处理方法
- 实现上述通用续签逻辑
- 提取公共方法 `renewCert(certID, validityDays, revokeOld)` 供其他 handler 复用

#### handlers/host_handler.go

新增方法 `RenewCert(c *gin.Context)`：

- `POST /api/v1/hosts/:id/renew-cert` 的处理方法
- 连通性检查逻辑
- 查找主机最新活跃证书
- 调用 `renewCert` + 自动部署

#### handlers/ssh_user_handler.go

新增方法 `RenewCert(c *gin.Context)`：

- `POST /api/v1/ssh-users/:id/renew-cert` 的处理方法
- 查找用户最新活跃证书
- 调用 `renewCert`

#### router/router.go

新增 3 条路由：

```go
// 证书管理
certs.POST("/:id/renew", middleware.AdminRequired(), certHandler.Renew)

// 主机管理
hosts.POST("/:id/renew-cert", middleware.AdminRequired(), hostHandler.RenewCert)

// SSH 用户管理
sshUsers.POST("/:id/renew-cert", middleware.AdminRequired(), sshUserHandler.RenewCert)
```

### 2.3 不变的部分

- `services/ca_service.go`：无需任何改动，直接复用 `SignHostCert`/`SignUserCert`
- `models/*.go`：无新字段，无新表
- `database/database.go`：无迁移变更
- `middleware/`：路由守卫不变
- 现有的 Sign、Revoke、Deploy 流程完全不变

## 3. 前端设计

### 3.1 新增 API 调用

在 `frontend/src/api/index.ts` 中新增：

```typescript
// certApi
renew(id: number, data: { validity_days?: number; revoke_old?: boolean }) {
  return http.post(`/certs/${id}/renew`, data).then(r => r.data)
}

// hostApi
renewCert(id: number, data: { validity_days?: number; revoke_old?: boolean; deploy?: boolean; deploy_ca?: boolean; deploy_sshd_config?: boolean }) {
  return http.post(`/hosts/${id}/renew-cert`, data).then(r => r.data)
}

// sshUserApi
renewCert(id: number, data: { validity_days?: number; revoke_old?: boolean }) {
  return http.post(`/ssh-users/${id}/renew-cert`, data).then(r => r.data)
}
```

### 3.2 Certs.vue — 证书管理页

**证书详情对话框**底部增加"续签"按钮：

- 仅对状态为 `active` 的证书显示
- 点击弹出续签对话框：
  - 有效期输入（默认继承原证书天数）
  - "是否撤销旧证书" 复选框（默认否）
  - 确认按钮
- 续签成功后刷新列表，展示新证书

### 3.3 Hosts.vue — 主机管理页

**操作列**新增"续签证书"按钮：

- 仅对 `has_cert=true` 的主机显示
- 点击弹出续签对话框：
  - 有效期输入（默认 365 天）
  - 部署选项：部署 CA、部署 sshd_config（默认勾选）
  - "是否撤销旧证书"（默认否）
- 确认后显示加载状态：
  1. 连通性检查
  2. 签发新证书
  3. 部署到远程主机
- 完成后提示成功/失败信息，刷新列表

**续签成功弹出**：简要展示新证书信息 + 旧证书状态。

### 3.4 SSHUsers.vue — SSH 用户管理页

**操作列**新增"续签证书"按钮：

- 仅对 `has_pub_key=true` 的用户显示
- 点击弹出续签对话框：
  - 有效期输入（默认 30 天）
  - "是否撤销旧证书"（默认否）
- 确认后签发新证书
- 成功后展示证书内容，提供"复制证书" 和 "部署到主机" 按钮（复用现有逻辑）

## 4. 安全考虑

- 所有续签端点需要 admin 权限
- 续签前校验旧证书为 `active` 状态，不可续签已撤销/已过期的证书
- 主机续签时强制 SSH 连通性检查，避免部署失败导致主机不可用
- 旧证书默认不撤销，确保续签过程中不影响现有登录
- 审计日志完整记录续签操作（操作人、时间、目标、新证书 serial）

## 5. 边界情况

| 场景 | 处理方式 |
|------|---------|
| 续签一个已过期的证书 | 返回错误：只能续签活跃证书 |
| 续签一个已撤销的证书 | 返回错误：只能续签活跃证书 |
| 主机无活跃证书 | 返回错误：请先签发证书 |
| 续签时主机离线 | 返回错误：主机不可达，请检查 SSH 连接 |
| 续签时公钥已变更 | 使用主机/用户当前的最新公钥（而非原证书中的公钥） |
| 并发续签同一证书 | 每次生成新的 serial，数据库层面无冲突 |
| 证书关联的主机/用户已被删除 | 返回错误：关联实体不存在 |
