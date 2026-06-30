# SSH CA 认证登录系统 & 管理系统

基于 SSH Certificate Authority（证书颁发机构）实现 SSH 认证登录，替代传统的密码和密钥认证方式，实现企业级的 SSH 访问管理。包含完整规范文档和可运行的管理系统（Web UI + REST API）。

## 功能特性

| 功能 | 说明 |
|------|------|
| **CA 管理** | 初始化 CA、查看 CA 公钥和指纹、Principal 配置模板 |
| **主机管理** | 添加/探测/签发证书/部署配置/关闭密码认证/续签证书 |
| **用户管理** | 创建用户/上传公钥/签发证书/续签证书 |
| **证书管理** | 查看/撤销/续签证书、KRL 管理 |
| **审计日志** | 所有操作记录和查询 |
| **仪表盘** | 概览主机、用户、证书统计数据 |

## 快速启动

```bash
# 1. 编译
make build

# 2. 初始化 CA（首次需要 root）
sudo make init-ca

# 3. 启动服务
make start
# 后端: http://localhost:8443
# 前端: http://localhost:3000
# 默认登录: admin / admin123
```

## 技术栈

| 层 | 技术 |
|---|------|
| 后端 | Go 1.21+ / Gin / GORM / PostgreSQL |
| 前端 | Vue 3 / TypeScript / Element Plus / Pinia |
| 工具链 | OpenSSH `ssh-keygen` / Ed25519 |
| 认证 | JWT (HS256) / bcrypt / AES-256-GCM |

## 项目结构

```
├── AGENTS.md              # AI 开发入口
├── start.sh               # 启动脚本
├── Makefile               # 编译构建
│
├── backend/               # Go 后端
│   ├── cmd/server/        # 主入口
│   └── internal/
│       ├── config/        # 配置
│       ├── database/      # 数据库
│       ├── models/        # 数据模型
│       ├── services/      # 核心服务 (CA/SSH/Auth/Audit)
│       ├── handlers/      # REST API 处理器
│       ├── middleware/    # JWT 认证/跨域
│       └── router/        # 路由注册
│
├── frontend/              # Vue 3 前端
│   ├── src/
│   │   ├── views/         # 页面 (Login/Dashboard/Hosts/Users/Certs/CAConfig/Audit/Manual)
│   │   ├── api/           # Axios API 客户端
│   │   ├── router/        # 路由配置
│   │   ├── stores/        # Pinia 状态管理
│   │   └── types/         # TypeScript 类型
│   └── dist/              # 构建产物
│
├── docs/                  # 规范文档
│   ├── USER-MANUAL.md     # 使用手册
│   ├── SPEC-ARCH.md       # 架构设计
│   ├── SPEC-CA-SETUP.md   # CA 搭建规范
│   ├── SPEC-HOST-CERT.md  # 主机证书规范
│   ├── SPEC-USER-CERT.md  # 用户证书规范
│   ├── SPEC-SERVER-CFG.md # 服务端配置
│   ├── SPEC-CLIENT-CFG.md # 客户端配置
│   ├── SPEC-REVOCATION.md # 证书撤销规范
│   └── SPEC-AUTOMATION.md # 自动化运维
│
└── scripts/               # 运维脚本
```

## 页面导航

| 页面 | 路径 | 说明 |
|------|------|------|
| 仪表盘 | `/#/` | 系统概览、证书统计、最近活动 |
| 主机管理 | `/#/hosts` | 管理 SSH 服务器，签发/部署/续签主机证书 |
| 用户管理 | `/#/ssh-users` | 管理用户，签发/续签用户证书 |
| 证书管理 | `/#/certs` | 查看/撤销/续签所有证书 |
| CA 管理 | `/#/ca-config` | 查看 CA 状态、公钥、Principal 模板 |
| 审计日志 | `/#/audit` | 所有操作记录 |
| 使用手册 | `/#/manual` | Web 版操作指南 |

## API 概览

所有 API 路径以 `/api/v1` 开头，需在 Header 携带 `Authorization: Bearer <TOKEN>`。

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/login` | 登录 |
| `GET` | `/hosts` | 主机列表 |
| `POST` | `/hosts/:id/sign-cert` | 签发主机证书 |
| `POST` | `/hosts/:id/renew-cert` | 续签主机证书（含自动部署） |
| `POST` | `/hosts/:id/deploy-cert` | 部署证书到主机 |
| `POST` | `/ssh-users/:id/sign-cert` | 签发用户证书 |
| `POST` | `/ssh-users/:id/renew-cert` | 续签用户证书 |
| `POST` | `/certs/:id/renew` | 通用续签证书 |
| `POST` | `/certs/:id/revoke` | 撤销证书 |
| `GET` | `/certs/stats` | 证书统计 |
| `GET` | `/ca/status` | CA 状态 |
| `GET` | `/audit/logs` | 审计日志 |

完整 API 文档见 [使用手册](docs/USER-MANUAL.md#十一api-参考给开发者)。

## 核心流程图

```
用户发请求 ─→ JWT 认证 ─→ 角色检查 ─→ 业务处理 ─→ 审计日志
                  │                      │
               Token 验证              CA 签名
                                    ssh-keygen -s
```

## 文档导航

- [使用手册](docs/USER-MANUAL.md) — 从零开始完成 CA 初始化、证书签发与续签、部署的全流程操作指南
- [架构设计](docs/SPEC-ARCH.md) — 系统组件、认证流程、信任模型、安全边界
- [CA 搭建](docs/SPEC-CA-SETUP.md) — 根 CA / 中间 CA 密钥生成与管理
- [主机证书](docs/SPEC-HOST-CERT.md) — 主机密钥签名、部署与轮换
- [用户证书](docs/SPEC-USER-CERT.md) — 用户身份认证、证书申请与签发
- [服务端配置](docs/SPEC-SERVER-CFG.md) — sshd_config 配置、TrustedUserCAKeys 设置
- [客户端配置](docs/SPEC-CLIENT-CFG.md) — ssh_config、KnownHosts 与证书使用
- [证书撤销](docs/SPEC-REVOCATION.md) — CRL、KRL、证书吊销机制
- [自动化运维](docs/SPEC-AUTOMATION.md) — 工具脚本、持续集成与批量部署

## 安全特性

- CA 私钥离线存储，仅中间 CA 在线用于日常签发
- Ed25519 签名算法，性能高、密钥短、安全性强
- 主机证书有效期 1 年，用户证书 7~30 天降低泄露风险
- KRL 撤销机制，支持批量操作
- AES-256-GCM 加密 SSH 密码存储
- JWT 认证 + 登录频率限制
- IP 地址校验防止 SSRF

## License

MIT
