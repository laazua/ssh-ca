# SSH CA 认证登录系统 & 管理系统

> 本项目基于 SSH Certificate Authority（证书颁发机构）实现 SSH 认证登录，替代传统的密码和密钥认证方式，实现企业级的 SSH 访问管理。包含**完整规范文档**和**可运行的管理系统**。

---

## 📋 导航入口

本项目采用 **一个入口 + 多个规范文档** 的架构：

| 文档 | 说明 | 优先级 |
|------|------|--------|
| **[docs/USER-MANUAL.md](docs/USER-MANUAL.md)** | 📖 **使用手册** — 从零开始完成 CA 初始化、证书签发与部署的全流程操作指南 | P0 |
| [AGENTS.md](AGENTS.md) | 📌 入口文件 — AI Agent 从这里开始阅读，根据任务导航到对应规范 | P0 |
| [docs/SPEC-ARCH.md](docs/SPEC-ARCH.md) | 整体架构设计规范 — 系统组件、认证流程、信任模型、安全边界 | P0 |
| [docs/SPEC-CA-SETUP.md](docs/SPEC-CA-SETUP.md) | CA 搭建规范 — 根 CA / 中间 CA 密钥生成与管理 | P0 |
| [docs/SPEC-HOST-CERT.md](docs/SPEC-HOST-CERT.md) | 主机证书签发规范 — 主机密钥签名、部署与轮换 | P0 |
| [docs/SPEC-USER-CERT.md](docs/SPEC-USER-CERT.md) | 用户证书签发规范 — 用户身份认证、证书申请与签发 | P0 |
| [docs/SPEC-SERVER-CFG.md](docs/SPEC-SERVER-CFG.md) | 服务端配置规范 — sshd_config 配置、TrustedUserCAKeys 设置 | P0 |
| [docs/SPEC-CLIENT-CFG.md](docs/SPEC-CLIENT-CFG.md) | 客户端配置规范 — ssh_config、KnownHosts 与证书使用 | P1 |
| [docs/SPEC-REVOCATION.md](docs/SPEC-REVOCATION.md) | 证书撤销规范 — CRL、KRL、证书吊销机制 | P1 |
| [docs/SPEC-AUTOMATION.md](docs/SPEC-AUTOMATION.md) | 自动化运维规范 — 工具脚本、持续集成与批量部署 | P2 |

---

## 🖥️ 管理系统架构

本项目包含一个可直接运行的 **SSH CA 管理系统**（Web UI + REST API），实现可视化管理。

### 系统功能

| 功能模块 | 说明 | 技术实现 |
|---------|------|---------|
| **仪表盘** | 概览主机、用户、证书统计数据 | Vue + Element Plus |
| **主机管理** | 添加/探测/签发证书/部署配置至远程服务器 | Go + SSH 远程执行 |
| **用户管理** | 创建用户/上传公钥/签发证书 | Go + ssh-keygen |
| **证书管理** | 查看/撤销证书、KRL 管理 | Go + OpenSSH 工具链 |
| **CA 管理** | CA 状态查看、Principal 配置 | 系统信息展示 |
| **审计日志** | 所有操作记录和查询 | SQLite + GORM |

### 项目结构

```
/opt/codes/ssh-ca/
├── AGENTS.md            # 📌 入口文件
├── CLAUDE.md            # AI 开发规范 @AGENTS.md
├── start.sh             # 系统启动脚本
├── Makefile             # 编译构建命令
│
├── backend/             # Go 后端 (19MB 编译后)
│   ├── cmd/server/      # 主入口
│   ├── internal/
│   │   ├── config/      # 配置
│   │   ├── database/    # SQLite 数据库
│   │   ├── models/      # 数据模型 (User/Host/Certificate/AuditLog)
│   │   ├── services/    # 核心服务 (CA/SSH/Auth/Audit)
│   │   ├── handlers/    # REST API 处理器
│   │   ├── middleware/   # JWT 认证/跨域
│   │   └── router/      # 路由注册
│   ├── build/           # 编译产物
│   ├── go.mod / go.sum
│
├── frontend/            # Vue 3 + TypeScript + Element Plus
│   ├── src/
│   │   ├── views/       # 6 个页面 (Login/Dashboard/Hosts/Users/Certs/CAConfig/Audit)
│   │   ├── components/  # AppLayout.vue
│   │   ├── api/         # Axios API 客户端
│   │   ├── router/      # 路由配置
│   │   ├── stores/      # Pinia 状态管理 (用户/侧边栏)
│   │   └── types/       # TypeScript 类型定义
│   └── dist/            # 构建产物
│
├── docs/                # SSH CA 规范文档 (8 份)
│   ├── SPEC-ARCH.md
│   ├── SPEC-CA-SETUP.md
│   ├── SPEC-HOST-CERT.md
│   ├── SPEC-USER-CERT.md
│   ├── SPEC-SERVER-CFG.md
│   ├── SPEC-CLIENT-CFG.md
│   ├── SPEC-REVOCATION.md
│   └── SPEC-AUTOMATION.md
└── scripts/             # 运维脚本
```

### 快速启动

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

# 或使用脚本
./start.sh start        # 启动全部
./start.sh status       # 查看状态
```

---

## 🤖 AI Agent 开发指南

### 如何开发新功能

```mermaid
flowchart LR
    A[理解需求] --> B[阅读相关SPEC]
    B --> C[修改后端模型/服务]
    C --> D[修改API处理器]
    D --> E[修改前端页面]
    E --> F[构建验证]
```

### 后端开发规范

| 层级 | 文件位置 | 规范 |
|------|---------|------|
| **Model** | `backend/internal/models/*.go` | GORM 模型，定义数据库表结构和 JSON 标签 |
| **Service** | `backend/internal/services/*.go` | 核心业务逻辑，不依赖 Gin |
| **Handler** | `backend/internal/handlers/*.go` | HTTP 处理器，调用 Service 层 |
| **Router** | `backend/internal/router/router.go` | 注册路由，挂载中间件 |
| **DB** | `backend/internal/database/database.go` | 数据库初始化和迁移 |

### 前端开发规范

| 层级 | 文件位置 | 规范 |
|------|---------|------|
| **Type** | `frontend/src/types/index.ts` | TypeScript 类型定义 |
| **API** | `frontend/src/api/index.ts` | Axios 请求封装 |
| **View** | `frontend/src/views/*.vue` | 页面组件，组合 Element Plus 组件 |
| **Router** | `frontend/src/router/index.ts` | 路由配置（Hash 模式）|
| **Store** | `frontend/src/stores/app.ts` | Pinia 状态管理 |

### 典型开发流程

```bash
# 1. 确认后端编译
cd /opt/codes/ssh-ca/backend
go build ./cmd/server/

# 2. 确认前端编译
cd /opt/codes/ssh-ca/frontend
npm run build

# 3. 新增数据库模型 -> internal/models/
# 4. 新增业务服务 -> internal/services/
# 5. 新增处理器 -> internal/handlers/
# 6. 注册路由 -> internal/router/router.go
# 7. 新增前端页面 -> frontend/src/views/
# 8. 添加 API 调用 -> frontend/src/api/index.ts
```

---

## 🎯 项目目标

1. **去中心化密钥分发** — 不再需要在每台服务器上部署用户公钥
2. **细粒度权限控制** — 通过证书扩展字段控制用户访问权限
3. **自动化证书生命周期** — 签发、续期、撤销全流程自动化
4. **安全审计** — 所有证书操作可追溯、可审计

---

## 🚀 AI Agent 工作流

### 阶段 1：理解架构
1. 阅读 [SPEC-ARCH.md](docs/SPEC-ARCH.md) 了解整体架构和认证流程
2. 理解信任模型、组件角色和安全边界

### 阶段 2：环境搭建
1. 按 [SPEC-CA-SETUP.md](docs/SPEC-CA-SETUP.md) 搭建 CA 环境
2. 按 [SPEC-HOST-CERT.md](docs/SPEC-HOST-CERT.md) 签发主机证书
3. 按 [SPEC-USER-CERT.md](docs/SPEC-USER-CERT.md) 签发用户证书

### 阶段 3：部署配置
1. 按 [SPEC-SERVER-CFG.md](docs/SPEC-SERVER-CFG.md) 配置所有服务端
2. 按 [SPEC-CLIENT-CFG.md](docs/SPEC-CLIENT-CFG.md) 配置所有客户端
3. 验证端到端 SSH CA 认证登录

### 阶段 4：运维管理
1. 按 [SPEC-REVOCATION.md](docs/SPEC-REVOCATION.md) 建立证书撤销机制
2. 按 [SPEC-AUTOMATION.md](docs/SPEC-AUTOMATION.md) 实现自动化运维

---

## ⚙️ 核心技术决策

| 决策项 | 选择 | 理由 |
|--------|------|------|
| 签名算法 | Ed25519（优先）/ RSA 4096 | Ed25519 性能高、密钥短、安全性强 |
| 中间 CA 架构 | 根 CA 离线 + 中间 CA 在线 | 根 CA 离线保障最高安全，中间 CA 用于日常签发 |
| 证书有效期 | 主机证书：1 年；用户证书：7~30 天 | 用户证书短有效期降低泄露风险 |
| 撤销机制 | KRL（Key Revocation List） | KRL 比 CRL 更高效，支持批量操作 |
| CA 密钥存储 | 硬件安全模块（HSM）或加密离线存储 | 保护 CA 私钥不被泄露 |

---

## 🛠️ 技术栈

- **操作系统**: Linux（CentOS / Ubuntu / Rocky Linux）
- **SSH**: OpenSSH 8.0+
- **编程语言**: Go（自动化工具）、Bash（部署脚本）
- **密钥管理**: OpenSSH `ssh-keygen` / `ssh-keygen -s`
- **PRINCE 原则**: PRompt INjection Check Everywhere（所有用户输入做注入检查）

---

## 📐 文档规范

每个规范文档遵循统一格式：

```markdown
## 1. 概述
目标、适用范围、前置条件

## 2. 环境要求
硬件/软件/网络要求

## 3. 详细步骤
可执行的命令序列

## 4. 验证方法
如何确认操作成功

## 5. 常见问题
典型错误及解决方案

## 6. 安全注意事项
必须遵守的安全规则
```

---

## 🔗 快速参考

| 命令 | 用途 |
|------|------|
| `ssh-keygen -t ed25519 -f ca_key` | 生成 CA 密钥对 |
| `ssh-keygen -s ca_key -I id -n principals -V duration cert.pub` | 签发证书 |
| `ssh-keygen -L -f cert.pub` | 查看证书内容 |
| `ssh-keygen -k -f krl_file -u -s ca_key cert_serial` | 撤销证书 |
| `AuthorizedPrincipalsFile` | 服务端配置允许的 principal |

---

## ⚠️ 安全第一

1. **CA 私钥是王冠上的珍宝** — 必须离线存储、加密保护、严格访问控制
2. **最小权限原则** — 证书 principal 仅授予所需的最小权限
3. **日志审计** — 所有 CA 操作记录日志，定期审计
4. **定期轮换** — 定期轮换 CA 中间密钥和主机密钥

---

## 注意事项
- 每次回答都用中文
- 给出的每次回复都加上[小甜甜]

## 项目技术栈
- Go + vue + typescript
