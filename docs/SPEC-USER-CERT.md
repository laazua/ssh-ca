# SPEC-USER-CERT: SSH 用户证书签发规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P0

---

## 1. 概述

### 1.1 目标
为用户签发 SSH 用户证书，使授权用户可以通过 CA 签名的证书登录所有受信任的服务器，无需在每台服务器上逐个部署用户公钥。

### 1.2 优势

| 传统密钥认证 | CA 证书认证 |
|---|---|
| 新员工入职 → 部署公钥到 N 台服务器 | 新员工入职 → 签发一次证书 |
| 密钥轮换 → 重新部署 N 台服务器 | 密钥轮换 → 重新签发证书 |
| 离职 → 从 N 台服务器删除公钥 | 离职 → 撤销证书 + KRL 同步 |
| 无法精确控制访问权限 | 证书 principal + source-address 控制 |
| 无有效期概念 | 证书自动过期 |

### 1.3 前置条件
- CA 已搭建完成（参考 [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md)）
- 用户已生成自己的 SSH 密钥对
- 服务端已配置 TrustedUserCAKeys（参考 [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md)）

---

## 2. 角色与职责

| 角色 | 职责 | 说明 |
|------|------|------|
| **CA 管理员** | 操作 CA 签发/撤销证书 | DevOps / 安全团队 |
| **用户** | 生成密钥、提交公钥、使用证书登录 | 开发者/运维人员 |
| **审批人** | 审核证书申请 | 团队 Leader / 安全负责人 |
| **审计员** | 检查证书日志 | 安全合规团队 |

---

## 3. 详细步骤

### 3.1 用户生成密钥对（用户终端）

```bash
# 1️⃣ 用户在自己的机器上生成 SSH 密钥对
ssh-keygen -t ed25519 -C "zhangsan@example.com"

# 输出:
# Your identification has been saved in /home/zhangsan/.ssh/id_ed25519
# Your public key has been saved in /home/zhangsan/.ssh/id_ed25519.pub

# 2️⃣ 查看并保存公钥内容（将提交给 CA 管理员）
cat ~/.ssh/id_ed25519.pub
# 输出:
# ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... zhangsan@example.com

# 3️⃣ 用户可以自选密码保护私钥（建议使用）
```

### 3.2 证书申请流程

```
用户                              CA 管理员                        审批人
 │                                 │                                │
 │  1. 提交 CSR（公钥 + 身份）      │                                │
 │ ──────────────────────────────▶ │                                │
 │                                 │  2. 验证用户身份                │
 │                                 │ ──────────────────────────────▶│
 │                                 │   3. 审批/拒绝                  │
 │                                 │ ◀──────────────────────────────│
 │                                 │                                │
 │                                 │  4. 签发证书                    │
 │  5. 返回证书文件                 │                                │
 │ ◀──────────────────────────────│                                │
 │                                 │                                │
 │  6. 使用证书登录                  │                                │
 │ ──────────────────────────▶ (SSH 服务端)                        │
```

### 3.3 CA 管理员签发用户证书

```bash
# ⚠️ CA 服务器上执行
CA_DIR="/etc/ssh/ca"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"
USER_CERT_DIR="${CA_DIR}/certs/users"
mkdir -p "${USER_CERT_DIR}"

# 1️⃣ 将用户的公钥保存为文件
# 管理员收到用户公钥内容后保存
# echo "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... zhangsan@example.com" > ${USER_CERT_DIR}/zhangsan.pub

# 2️⃣ 确认为真实用户并选择 principal
# principal 决定用户能登录哪些服务器上的哪些账号
# 常见的 principal 命名策略：
#   - 用户名（zhangsan）
#   - 角色名（devops, developer, admin, dba）
#   - 组名（team-backend, team-infra）

# 3️⃣ 签发用户证书
ssh-keygen \
  -s "${INT_CA_KEY}" \
  -I "user-zhangsan-$(date +%Y%m%d)" \
  -n "zhangsan,devops" \
  -V "+0d:+30d" \
  -z $(date +%s) \
  -O "clear:none" \
  -O "permit-pty" \
  -O "source-address=10.0.0.0/8,172.16.0.0/12" \
  "${USER_CERT_DIR}/zhangsan.pub"

# 参数说明
# -s: CA 私钥路径
# -I: 证书标识（用于审计日志标识用户）
# -n: principal 列表（决定用户可以以什么身份登录）
# -V: 有效期（推荐 7~30 天）
# -z: 唯一序列号（用于撤销）
# -O: 证书扩展选项
#      permit-pty: 允许终端访问
#      source-address: 限制源 IP 地址范围

# 输出:
# Signed user key /etc/ssh/ca/certs/users/zhangsan-cert.pub: ok
```

### 3.4 证书选项详解

#### -O 选项（`ssh-keygen -O`）

| 选项 | 用途 | 安全影响 |
|------|------|---------|
| `permit-pty` | 允许分配伪终端 | 普通用户需要 |
| `permit-agent-forwarding` | 允许 SSH 代理转发 | ⚠️ 安全风险，谨慎使用 |
| `permit-port-forwarding` | 允许端口转发 | ⚠️ 安全风险 |
| `permit-x11-forwarding` | 允许 X11 转发 | ⚠️ 安全风险，不建议 |
| `permit-user-rc` | 允许执行 ~/.ssh/rc | 通常不需要 |
| `source-address=CIDR` | 限制源 IP 地址 | ✅ 推荐使用 |
| `force-command=cmd` | 强制执行的命令 | 用于堡垒机/跳板机 |
| `clear:none` | 清除所有默认权限 | 配合单独 enable |

#### principal 命名策略

```yaml
建议策略:

# 策略 A：用户名直接映射（简单）
principals: "zhangsan"
服务器配置: AuthorizedPrincipalsFile 包含具体用户名

# 策略 B：基于角色（推荐）
principals: "zhangsan,devops"
服务器配置: AuthorizedPrincipalsFile 包含角色名
优点：团队成员变动无需更新服务器配置

# 策略 C：基于团队和角色
principals: "zhangsan,backend-dev,devops"
服务器配置: 
  - backend 服务器: 允许 "backend-dev"
  - ops 服务器: 允许 "devops"
```

### 3.5 返回证书给用户

```bash
# CA 管理员安全地将证书返回给用户
# 方法一：加密邮件附件
# 方法二：企业内部安全文件共享
# 方法三：通过内部 Portal 下载（推荐）

# 用户可以查看证书内容验证
ssh-keygen -L -f zhangsan-cert.pub
```

### 3.6 用户使用证书登录

```bash
# 用户在自己的终端上
# 1️⃣ 存放证书（建议放在 ~/.ssh/ 下）
cp ~/下载/zhangsan-cert.pub ~/.ssh/

# 2️⃣ 使用证书登录
ssh -i ~/.ssh/id_ed25519 -o "CertificateFile=~/.ssh/zhangsan-cert.pub" user@server.example.com

# 3️⃣ 如果证书文件名与私钥配对（id_ed25519-cert.pub），ssh 会自动加载
# 将证书重命名为: id_ed25519-cert.pub
cp ~/.ssh/zhangsan-cert.pub ~/.ssh/id_ed25519-cert.pub

# 4️⃣ 自动加载证书登录（无需指定证书文件）
ssh user@server.example.com

# 5️⃣ 查看这次登录使用的证书
ssh -v user@server.example.com 2>&1 | grep "Accepted certificate"
# 输出:
# debug1: Accepted certificate ID "user-zhangsan-20260629" signed by ED25519 CA ...
```

---

## 4. SSH 配置自动化（用户侧）

### 4.1 SSH 配置模板

用户编辑 `~/.ssh/config`：

```ssh-config
# 默认加载 id_ed25519 和配套证书
Host *
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub

# 登录堡垒机
Host bastion
    HostName bastion.example.com
    User zhangsan
    Port 22

# 登录内部服务器（通过堡垒机）
Host *.internal.example.com
    User zhangsan
    ProxyJump bastion
```

### 4.2 证书信息查看

```bash
# 查看证书内容
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub

# 查看证书哪些 principal 可用
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Principals" -A 5

# 查看有效期
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Valid:"

# 查看证书扩展
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Extensions" -A 5
```

---

## 5. 批量用户管理

### 5.1 角色模板

创建预定义的证书模板，根据角色快速签发：

```bash
#!/bin/bash
# 角色模板签发脚本

ROLE="${1:-}"
USER="${2:-}"
USER_PUB="${3:-}"

case "${ROLE}" in
    "developer")
        # 开发者：SSH + 端口转发，仅限内网
        CERT_OPTS="-O permit-pty -O permit-port-forwarding -O source-address=10.0.0.0/8"
        PRINCIPALS="${USER},developer"
        VALIDITY="+0d:+30d"
        ;;
    "devops")
        # 运维：SSH + 代理转发（部分），更广泛的网络
        CERT_OPTS="-O permit-pty -O permit-agent-forwarding -O source-address=0.0.0.0/0"
        PRINCIPALS="${USER},devops"
        VALIDITY="+0d:+14d"
        ;;
    "admin")
        # 管理员：完整权限，但短有效期
        CERT_OPTS="-O permit-pty -O permit-agent-forwarding -O permit-port-forwarding"
        PRINCIPALS="${USER},admin"
        VALIDITY="+0d:+7d"
        ;;
    "ci-cd")
        # CI/CD 服务账号：无交互终端，特定命令
        CERT_OPTS="-O permit-port-forwarding -O force-command=/usr/bin/deploy.sh"
        PRINCIPALS="ci-cd,${USER}"
        VALIDITY="+0d:+90d"
        ;;
    *)
        echo "未知角色: ${ROLE}"
        echo "可用角色: developer, devops, admin, ci-cd"
        exit 1
        ;;
esac

# 执行签发
ssh-keygen \
    -s /etc/ssh/ca/intermediate_ca/intermediate_ca_key \
    -I "user-${USER}-$(date +%Y%m%d)" \
    -n "${PRINCIPALS}" \
    -V "+0d:${VALIDITY}" \
    -z $(date +%s) \
    ${CERT_OPTS} \
    "${USER_PUB}"

echo "✅ ${ROLE} 证书已签发: ${USER}-cert.pub"
```

### 5.2 用户自助申请（API 方式）

```python
#!/usr/bin/env python3
"""CA 证书申请客户端示例"""

import requests
import json

CA_API_URL = "https://ca.internal.example.com/api/v1"

def apply_cert(user_pubkey: str, principal: str, duration_days: int = 30):
    """向 CA API 申请证书"""
    payload = {
        "public_key": user_pubkey,
        "principal": principal,
        "duration_days": duration_days,
        "source_ip_restriction": "10.0.0.0/8,172.16.0.0/12",
    }

    # API 请求需要携带用户 Token
    headers = {
        "Authorization": "Bearer <user_token>",
        "Content-Type": "application/json",
    }

    response = requests.post(
        f"{CA_API_URL}/certificates/issue",
        json=payload,
        headers=headers,
        timeout=30,
    )

    if response.status_code == 201:
        cert_data = response.json()
        with open("~/ssh/user-cert.pub", "w") as f:
            f.write(cert_data["certificate"])
        print(f"✅ 证书签发成功，有效期至 {cert_data['expires_at']}")
        return cert_data
    else:
        print(f"❌ 申请失败: {response.text}")
        return None
```

---

## 6. 验证方法

### 6.1 验证证书内容

```bash
# 查看签发证书的详细内容
ssh-keygen -L -f zhangsan-cert.pub
```

预期输出：
```
zhangsan-cert.pub:
        Type: ssh-ed25519-cert-v01@openssh.com
        Public key: ED25519 SHA256:xxxxxxxx
        Signing CA: ED25519 SHA256:yyyyyyyy (CA 指纹)
        Key ID: "user-zhangsan-20260629"
        Serial: 202606290123
        Valid: from 2026-06-29T00:00:00 to 2026-07-29T00:00:00
        Principals:
                zhangsan
                devops
        Critical Options:
                source-address 10.0.0.0/8,172.16.0.0/12
        Extensions:
                permit-pty
```

### 6.2 验证证书登录

```bash
# 在服务端查看认证日志
tail -f /var/log/auth.log | grep sshd
# 或 (Rocky/CentOS)
journalctl -u sshd -f

# 预期看到类似日志
# Jun 29 10:00:00 web01 sshd[12345]: Accepted publickey for zhangsan from 10.0.1.50 port 54321 ssh2: ED25519-CERT ID user-zhangsan-20260629 (serial 202606290123) CA ED25519 SHA256:yyyyyyyy
```

### 6.3 模拟访问权限验证

```bash
# 测试不同 principal 的访问权限
# 服务端配置要求:
# AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u
# /etc/ssh/auth_principals/zhangsan 文件中包含: devops

# 如果用户证书 principal 包含 devops，则登录成功
# 如果不包含，则被拒绝
ssh -v zhangsan@server.example.com 2>&1 | grep "principal"
# debug1: Authenticated with principal "devops" ✅
```

---

## 7. 证书生命周期

```
               签发
               +---+
               │   │
               ▼   │
  ┌─────────┐      │       ┌───────────┐
  │ 可用状态 │──────┘       │ 即将过期    │
  │ Active   │              │ Expiring   │
  └─────────┘              └─────┬─────┘
        │                        │
        │                        │
        ▼                        ▼
  ┌──────────┐             ┌──────────┐
  │ 已撤销    │             │ 已过期     │
  │ Revoked  │             │ Expired   │
  └──────────┘             └──────────┘
```

| 阶段 | 操作 | 说明 |
|------|------|------|
| 签发 | 申请 → 审批 → 签发 | 见 3.1~3.3 |
| 使用 | 用证书正常登录 | 见 3.6 |
| 即将过期 | 提前 3 天提醒用户续期 | 自动化通知 |
| 续期 | 重新签发新证书 | 同签发流程 |
| 撤销 | 用户离职/密钥泄露 | 见 [SPEC-REVOCATION.md](SPEC-REVOCATION.md) |
| 过期 | 证书自动失效 | 无需操作 |

---

## 8. 常见问题

### 8.1 "认证被拒绝：证书无效"

```
问题: "Authentication refused: bad certificate"
排查:
  1. 确认证书未过期: ssh-keygen -L -f cert.pub | grep "Valid"
  2. 确认 principal 匹配:
     - 证书中的 principal: ssh-keygen -L -f cert.pub | grep "Principals"
     - 服务端允许的 principal: cat /etc/ssh/auth_principals/<username>
  3. 确认 CA 公钥匹配:
     - 服务端的 TrustedUserCAKeys: cat /etc/ssh/ca_user_key.pub
     - 证书的签名 CA: ssh-keygen -L -f cert.pub | grep "Signing CA"
```

### 8.2 证书不在指定 IP 段

```
问题: 证书有 source-address 限制，但用户换了网络
错误: "Authentication refused: certificate source-address restriction"
解决:
  1. 检查证书的源 IP 限制:
     ssh-keygen -L -f cert.pub | grep "source-address"
  2. 用户需要连入内网 VPN 后再 SSH
  3. 或 CA 管理员重新签发无 IP 限制的证书
```

### 8.3 私钥密码遗忘

```
问题: 用户忘记私钥密码
解决: 重新生成密钥对，重新申请证书
步骤:
  1. ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519  # 覆盖生成
  2. 提交新的公钥给 CA 管理员
  3. CA 管理员签发新证书
  4. 旧证书由 CA 管理员撤销
```

---

## 9. 安全注意事项

1. **用户私钥永不离开用户终端**——只提交公钥用于签发
2. **证书有效期最小化**——建议 7~30 天，到期自动失效
3. **source-address 限制**——建议限制员工 VPN/办公网的 IP 范围
4. **principal 最小权限**——只授予用户所需的最小权限集
5. **离职即时撤销**——员工离职后立即撤销证书并更新 KRL
6. **服务账号证书**——CI/CD 系统使用独立的 principal，使用 force-command
7. **证书日志审计**——所有签发操作记录到日志系统和 SIEM
8. **定期扫描过期证书**——发现仍在使用的过期证书并告警

---

## 10. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | CA 搭建是签发用户证书的前提 |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | 服务端配置 TrustedUserCAKeys 和 principal |
| [SPEC-REVOCATION.md](SPEC-REVOCATION.md) | 用户证书撤销流程 |
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | 用户证书自动签发 API |
