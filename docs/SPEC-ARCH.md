# SPEC-ARCH: SSH CA 整体架构设计规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P0

---

## 1. 概述

### 1.1 目标
定义 SSH CA 认证系统的整体架构，包括组件角色、认证流程、信任模型和安全边界，为后续的具体实现提供架构指导。

### 1.2 适用范围
适用于需要集中管理 SSH 访问权限的所有 Linux 服务器环境，尤其是服务器数量超过 100 台的企业环境。

### 1.3 什么是 SSH CA 认证

| 传统 SSH 认证 | SSH CA 认证 |
|---|---|
| 每个用户公钥部署到每台服务器 | 服务器信任 CA，CA 签名用户证书 |
| 密钥变更需更新所有服务器 | 密钥变更只需重新签名 |
| 无法控制用户访问范围 | 证书嵌入权限控制（principal） |
| 没有有效期管理 | 证书有过期时间，自动失效 |
| 新增服务器需逐个部署 | 配置 CA 公钥即可信任所有已签名用户 |

---

## 2. 系统架构

### 2.1 组件角色

```
┌──────────────────────────────────────────────────────────┐
│                      SSH CA 系统                          │
│                                                          │
│  ┌─────────────┐    ┌──────────────────┐                 │
│  │  根 CA (离线) │    │  中间 CA (在线)   │                 │
│  │  root_ca     │───▶│  intermediate_ca  │                 │
│  │  仅用于签发   │    │  日常签发服务端/   │                 │
│  │  中间 CA     │    │  用户证书         │                 │
│  └─────────────┘    └────────┬─────────┘                 │
│                              │                           │
│         ┌────────────────────┼────────────────────┐      │
│         │                    │                    │      │
│         ▼                    ▼                    ▼      │
│  ┌──────────────┐   ┌──────────────┐   ┌──────────────┐ │
│  │  SSH 服务端   │   │  SSH 服务端   │   │  SSH 服务端   │ │
│  │  (管理区)     │   │  (应用区)     │   │  (数据区)     │ │
│  └──────────────┘   └──────────────┘   └──────────────┘ │
│         ▲                    ▲                    ▲      │
│         │                    │                    │      │
│         └────────────────────┼────────────────────┘      │
│                              │                           │
│                    ┌─────────┴─────────┐                 │
│                    │     SSH 客户端      │                 │
│                    │  (用户/CI/CD 系统)  │                 │
│                    └───────────────────┘                 │
└──────────────────────────────────────────────────────────┘
```

### 2.2 组件说明

| 组件 | 角色 | 安全级别 | 存储位置 |
|------|------|---------|---------|
| **根 CA** | 仅用于签发中间 CA 证书，日常不接触网络 | 🔒 最高 | 离线 USB/HSM，加密存储 |
| **中间 CA** | 用于签发服务端主机证书和用户证书，可在线操作 | 🔒 高 | CA 服务器，加密磁盘 |
| **SSH 服务端** | 配置 TrustedUserCAKeys 信任 CA，验证用户证书 | 🔒 中 | 生产服务器 |
| **SSH 客户端** | 使用证书登录，配置 KnownHosts 验证服务端 | 🔒 中 | 用户终端/CI 节点 |
| **证书管理平台** | 提供 Web UI 或 API 进行证书申请和审批 | 🔒 高 | CA 服务器或独立节点 |

### 2.3 证书体系

```
Root CA (root_ca)
  └── 自签名根证书
  └── 用于签发 Intermediate CA
       │
       └── Intermediate CA (intermediate_ca)
             ├── 由 Root CA 签名
             ├── 用于签发 主机证书 (Host Certificates)
             └── 用于签发 用户证书 (User Certificates)
```

---

## 3. 认证流程

### 3.1 主机认证流程（服务端 -> 客户端）

```
1. 服务端收到 SSH 连接请求
2. 服务端发送主机证书给客户端
3. 客户端验证主机证书签名（使用 KnownHosts 中的 CA 公钥）
4. 验证通过 → 确认服务端身份合法
5. 验证不通过 → 客户端告警并拒绝连接
```

### 3.2 用户认证流程（客户端 -> 服务端）

```
1. 客户端发起 SSH 登录请求
2. 服务端发送允许的认证方法列表
3. 客户端发送用户证书（public key 字段携带证书）
4. 服务端验证：
   a. 证书签名是否来自受信任的 CA（TrustedUserCAKeys）
   b. 证书有效期是否有效（-V 时间窗口）
   c. principal 是否在允许列表中（AuthorizedPrincipalsFile）
   d. 证书序列号是否未被撤销（KRL/CRL）
5. 全部通过 → 授予登录
6. 任何一项不通过 → 拒绝登录
```

### 3.3 端到端完整流程

```
User                    SSH Client              SSH Server              CA Server
 │                         │                       │                       │
 │  ssh user@server       │                       │                       │
 │────────────────────────▶│                       │                       │
 │                         │    建立 TCP 连接       │                       │
 │                         │──────────────────────▶│                       │
 │                         │    主机证书            │                       │
 │                         │◀──────────────────────│                       │
 │                         │  验证主机证书 ✅       │                       │
 │                         │    用户证书            │                       │
 │                         │──────────────────────▶│                       │
 │                         │                       │ 验证签名 (CA公钥) ✅   │
 │                         │                       │ 验证有效期 ✅          │
 │                         │                       │ 验证 principal ✅     │
 │                         │                       │ 验证未撤销 ✅          │
 │                         │     登录成功          │                       │
 │                         │◀──────────────────────│                       │
 │         Shell           │                       │                       │
 │◀────────────────────────│                       │                       │
```

---

## 4. 证书格式规范

### 4.1 主机证书格式

```json
{
  "type": "ssh-ed25519-cert-v01@openssh.com",
  "serial": 20260629001,
  "key": "AAA...（主机公钥）",
  "cert_principal": ["server01.example.com", "*.example.com"],
  "valid_after": "2026-06-29T00:00:00",
  "valid_before": "2027-06-29T00:00:00",
  "signing_ca": "ssh-ed25519 AAA... (CA 公钥)",
  "extensions": {
    "permit-pty": true,           // 允许分配 PTY
    "permit-agent-forwarding": false,  // 禁止代理转发
    "permit-port-forwarding": true,    // 允许端口转发
    "permit-user-rc": false,
    "permit-x11-forwarding": false
  },
  "reserved": null,
  "critical_options": null
}
```

### 4.2 用户证书格式

```json
{
  "type": "ssh-ed25519-cert-v01@openssh.com",
  "serial": 20260629002,
  "key": "AAA...（用户公钥）",
  "cert_principal": ["devops", "developer", "zhangsan"],
  "valid_after": "2026-06-29T00:00:00",
  "valid_before": "2026-07-06T00:00:00",
  "signing_ca": "ssh-ed25519 AAA... (CA 公钥)",
  "extensions": {
    "permit-pty": true,
    "permit-agent-forwarding": false,
    "permit-port-forwarding": true,
    "permit-user-rc": false,
    "permit-x11-forwarding": false
  },
  "reserved": null,
  "critical_options": {
    "source-address": "10.0.0.0/8,172.16.0.0/12"  // 限制源 IP
  }
}
```

---

## 5. 信任模型

### 5.1 单层信任模型

```
所有服务器信任同一个 CA 公钥
├── 简单易管理
├── 适合服务器规模 100~500 台
└── CA 私钥泄露 → 全部受影响（需要 KRL 撤销）
```

### 5.2 分层信任模型（推荐）

```
每个环境使用不同的中间 CA
├── 开发环境：dev-ca
├── 测试环境：staging-ca
├── 生产环境：prod-ca
│
所有中间 CA 由同一个根 CA 签名
├── 根 CA 离线存储
├── 中间 CA 可以独立轮换
└── 环境隔离，一个环境泄露不影响其他环境
```

### 5.3 Trust Anchor 配置

```
# 服务端 /etc/ssh/sshd_config
TrustedUserCAKeys /etc/ssh/ca_user_key.pub  # 信任的用户 CA 公钥
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub  # 主机证书

# 客户端 /etc/ssh/ssh_config 或 ~/.ssh/known_hosts
@cert-authority *.example.com ssh-ed25519 AAA...  # 信任的主机 CA
```

---

## 6. 安全边界

### 6.1 物理安全
- 根 CA 私钥存储在物理隔离的离线设备中（加密 USB / HSM）
- 中间 CA 私钥存储在 CA 服务器加密文件系统
- CA 服务器置于独立安全区域，严格网络访问控制

### 6.2 网络安全
- CA 服务仅监听内部管理网络
- 证书申请接口使用 mTLS 双向认证
- API 请求需要签名或 Token 认证

### 6.3 密钥安全
| 密钥 | 安全要求 | 存储 | 备份 |
|------|---------|------|------|
| 根 CA 私钥 | 离线存储，物理保护 | HSM / 加密 USB | 多重异地加密备份 |
| 中间 CA 私钥 | 加密存储，最小权限访问 | DM-Crypt / LUKS | 加密备份 |
| 主机私钥 | 600 权限，定期轮换 | 各服务器 | 无需备份 |
| 用户私钥 | 个人保管，密码保护 | 用户终端 | 用户自行负责 |

### 6.4 访问控制
- CA 操作需要双人审批（Break-Glass 机制）
- 所有操作记录审计日志
- 证书申请需要验证用户身份

---

## 7. 防火墙与端口

| 方向 | 源 | 目标 | 端口 | 协议 | 用途 |
|------|----|------|------|------|------|
| 入站 | 所有客户端 | SSH 服务端 | 22 | TCP | SSH 登录 |
| 入站 | CA 管理员 | CA 服务器 | 22/443 | TCP | CA 管理/API |
| 出站 | SSH 服务端 | 外部不可达 | - | - | 服务端无需访问 CA |

> **注意**: SSH 服务端验证证书时不需要联网访问 CA，证书签名验证在本地完成。这消除了对 CA 的运行时依赖。

---

## 8. 高可用设计

### 8.1 多中间 CA
```yaml
# 配置多个中间 CA 实现高可用
intermediate_cas:
  - name: ca-01
    location: 北京机房
    status: active
  - name: ca-02
    location: 上海机房
    status: active_standby

# 服务端配置多 CA 信任
TrustedUserCAKeys: |
  @/etc/ssh/ca_user_key.pub    # 主 CA
  @/etc/ssh/ca_user_key2.pub   # 备用 CA
```

### 8.2 CA 服务器高可用
```
负载均衡器
  ├── CA 主节点（active）
  │   ├── CA 私钥（加密存储）
  │   ├── 证书数据库
  │   └── KRL
  └── CA 备节点（standby）
      ├── CA 私钥（加密存储，实时同步）
      ├── 证书数据库（复制）
      └── KRL（复制）
```

---

## 9. 审计与监控

### 9.1 审计日志
```yaml
audit_events:
  - event: "cert_issue"
    fields: [serial, principal, validity, requester, timestamp]
  - event: "cert_revoke"
    fields: [serial, reason, revoker, timestamp]
  - event: "cert_renew"
    fields: [old_serial, new_serial, requester, timestamp]
  - event: "auth_success"
    fields: [user, source_ip, server, cert_serial, timestamp]
  - event: "auth_failure"
    fields: [user, source_ip, server, reason, timestamp]
```

### 9.2 监控指标
```prometheus
# 示例 Prometheus 指标
sshca_certificates_issued_total{type="user",status="active"} 12345
sshca_certificates_issued_total{type="host",status="active"} 500
sshca_certificates_expiring_soon{days="7"} 23
sshca_certificates_revoked_total{reason="compromised"} 3
sshca_auth_success_total{region="bj"} 100000
sshca_auth_failure_total{region="bj",reason="expired_cert"} 50
```

---

## 10. 技术决策记录 (ADR)

| ADR | 决策 | 理由 | 否决的方案 |
|-----|------|------|-----------|
| ADR-001 | 使用 Ed25519 优先 | 速度快、密钥短、安全强度高 | RSA 4096（慢、密钥长）|
| ADR-002 | 分层 CA 架构 | 风险隔离、独立轮换 | 单层 CA（单点故障）|
| ADR-003 | KRL 作为撤销机制 | 支持批量、性能优于 CRL | CRL（文件大、解析慢）|
| ADR-004 | 用户证书有效期 ≤30 天 | 减少泄露影响面 | 固定长期证书 |
| ADR-005 | 服务端本地验证证书 | 消除运行时对 CA 的依赖 | 在线 OCSP 验证 |

---

## 11. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | 基于本架构的 CA 搭建实施 |
| [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md) | 主机证书签发实施 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 用户证书签发实施 |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | 服务端配置实施 |
| [SPEC-CLIENT-CFG.md](SPEC-CLIENT-CFG.md) | 客户端配置实施 |
| [SPEC-REVOCATION.md](SPEC-REVOCATION.md) | 证书撤销实施 |
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | 自动化运维实施 |
