# SPEC-HOST-CERT: SSH 主机证书签发规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P0

---

## 1. 概述

### 1.1 目标
为 SSH 服务器（主机）签发主机证书，使客户端在连接时通过验证主机证书来确认服务器身份，消除首次连接的「Host Key Verification」提示。

### 1.2 工作原理

```
服务器                                   客户端
  │                                       │
  │  向客户端发送主机证书                    │
  │  ──────────────────────────────────▶   │
  │                                       │  验证证书签名
  │                                       │  验证主机名匹配
  │                                       │  验证有效期
  │                                       │  验证未被撤销
  │                                       │
  │  ✅ 自动信任，无需手动确认               │
  │  ❌ 证书无效 → 连接中断并告警            │
```

### 1.3 前置条件
- CA 已搭建完成（参考 [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md)）
- 目标服务器已安装 OpenSSH Server
- 目标服务器的主机密钥已生成（通常在 `/etc/ssh/` 下）
- 已获取目标服务器的 root 权限

---

## 2. 环境要求

### 2.1 服务器要求

| 项目 | 要求 |
|------|------|
| 操作系统 | Linux (kernel 3.0+) |
| OpenSSH | Server 8.0+ |
| 主机密钥 | Ed25519 优先，RSA 4096 备用 |
| 网络 | 能够将主机公钥传输到 CA 服务器 |

### 2.2 文件清单

```
目标服务器:
  /etc/ssh/
  ├── ssh_host_ed25519_key        # 🔒 主机私钥（已有）
  ├── ssh_host_ed25519_key.pub    # 主机公钥（用于签名）
  ├── ssh_host_ed25519_key-cert.pub  # 📌 主机证书（由 CA 签发）
  ├── ca_user_key.pub             # CA 公钥（验证用户证书）
  └── sshd_config                # SSH 服务端配置
```

---

## 3. 详细步骤

### 3.1 收集主机公钥

在需要签发证书的目标服务器上执行：

```bash
# 1️⃣ 查看主机公钥（Ed25519）
cat /etc/ssh/ssh_host_ed25519_key.pub

# 如果没有 Ed25519 密钥，生成并启用
# ssh-keygen -t ed25519 -f /etc/ssh/ssh_host_ed25519_key

# 2️⃣ 记录主机 FQDN
hostname -f
# 输出示例: web01.example.com
```

### 3.2 签发主机证书（在 CA 服务器上执行）

```bash
# CA 服务器上
CA_DIR="/etc/ssh/ca"
HOST_CERT_DIR="${CA_DIR}/certs/hosts"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"

# 确保目录存在
mkdir -p "${HOST_CERT_DIR}"

# 将目标服务器公钥内容保存到文件
# echo "公钥内容" > ${HOST_CERT_DIR}/web01.example.com.pub

# 签发主机证书
ssh-keygen \
  -s "${INT_CA_KEY}" \
  -I "host-web01-example-com-$(date +%Y%m%d)" \
  -h \                                # -h = 主机证书
  -n "web01.example.com,web01,10.0.1.10" \  # 所有有效主机名/IP
  -V "+0d:+365d" \                    # 有效期一年
  -z $(date +%s) \                    # 序列号（基于时间戳）
  "${HOST_CERT_DIR}/web01.example.com.pub"

# 参数详解
# -s CA私钥  ：使用哪个 CA 签名
# -I ID      ：证书标识符（用于审计）
# -h         ：标记为主机证书（而非用户证书）
# -n 主体名  ：证书的有效 principal（主机名、IP 地址等）
# -V 时间范围：有效期，+0d 表示从当前时间开始
# -z 序列号  ：唯一序列号（用于撤销）

# 签发成功后的输出
# Signed host key /etc/ssh/ca/certs/hosts/web01.example.com-cert.pub: ok
```

### 3.3 证书参数详解

#### principal 命名规范
```yaml
# 举例说明
principals:
  - "web01.example.com"     # FQDN ✅ 推荐
  - "web01"                 # 短主机名 ✅ 常用
  - "10.0.1.10"             # IP 地址 ✅ 推荐
  - "*.example.com"         # 通配符 ⚠️ 谨慎使用
  - "web01.example.com."    # 带点的 FQDN ❌ 可能不匹配

# 最佳实践
# 1. 必须包含 FQDN
# 2. 建议包含 IP 地址（用于 IP 直连场景）
# 3. 通配符适用于负载均衡集群
```

#### 有效期建议
| 环境 | 有效期 | 理由 |
|------|--------|------|
| 生产 | 180~365 天 | 平衡安全与运维成本 |
| 测试 | 90~180 天 | 环境变化频繁 |
| 临时容器 | 7~30 天 | 跟随容器生命周期 |

### 3.4 部署证书到目标服务器

```bash
# 将签发的证书和 CA 公钥复制到目标服务器
# CA 服务器上执行

TARGET_SERVER="root@web01.example.com"
HOSTNAME="web01.example.com"

# 复制主机证书
scp "${HOST_CERT_DIR}/${HOSTNAME}-cert.pub" \
    "${TARGET_SERVER}:/etc/ssh/ssh_host_ed25519_key-cert.pub"

# 或手动方式
# scp ${HOST_CERT_DIR}/${HOSTNAME}-cert.pub user@${HOSTNAME}:~
# 然后登录服务器移动到 /etc/ssh/ 并设置权限

# 复制 CA 公钥（用于验证用户证书）
scp "${CA_DIR}/ca_user_key.pub" \
    "${TARGET_SERVER}:/etc/ssh/ca_user_key.pub"
```

### 3.5 在目标服务器上配置

```bash
# 登录目标服务器执行

# 1️⃣ 设置证书权限
chmod 600 /etc/ssh/ssh_host_ed25519_key-cert.pub
chmod 644 /etc/ssh/ca_user_key.pub

# 2️⃣ 配置 sshd_config
cat >> /etc/ssh/sshd_config << 'EOF'

# 🔐 SSH CA 认证配置
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
TrustedUserCAKeys /etc/ssh/ca_user_key.pub
EOF

# 3️⃣ 验证配置文件
sshd -t
# 无输出 = 配置正确 ✅

# 4️⃣ 重新加载 sshd
systemctl reload sshd

# 5️⃣ 确认服务正常
systemctl status sshd --no-pager
```

---

## 4. 验证方法

### 4.1 验证主机证书内容

```bash
# 查看主机证书详情
ssh-keygen -L -f /etc/ssh/ssh_host_ed25519_key-cert.pub
```

预期输出：
```
/opt/codes/ssh-ca/web01-cert.pub:
        Type: ssh-ed25519-cert-v01@openssh.com
        Public key: ED25519 SHA256:xxxxxxxxxxxxxxxxxxxx
        Signing CA: ED25519 SHA256:yyyyyyyyyyyyyyyyyyyy (CA 指纹)
        Key ID: "host-web01-example-com-20260629"
        Serial: 202606290001
        Valid: from 2026-06-29T00:00:00 to 2027-06-29T00:00:00
        Principals:
                web01.example.com
                web01
                10.0.1.10
        Critical Options: (none)
        Extensions:
                permit-pty
```

### 4.2 验证服务端主机证书认证

```bash
# 从客户端连接，观察详细连接日志
ssh -v -o "GlobalKnownHostsFile=/dev/null" \
    -o "UserKnownHostsFile=/dev/null" \
    user@web01.example.com 2>&1 | grep -E "Host certificate|Accepted certificate"

# 预期输出中包含：
# debug1: Server host certificate: ssh-ed25519-cert-v01@openssh.com ...
# debug1: Host 'web01.example.com' is known and matches the certificate.
# debug1: Authentication succeeded (publickey).
```

### 4.3 配置客户端信任 CA 验证无需交互

```bash
# 在 ~/.ssh/known_hosts 中添加以下条目
# 格式: @cert-authority <域名模式> <CA 公钥>
echo '@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...' >> ~/.ssh/known_hosts

# 验证：连接时不再出现主机验证提示
ssh -o "StrictHostKeyChecking=yes" user@web01.example.com
# 自动通过，无交互提示 ✅
```

---

## 5. 批量签发

### 5.1 批量签发脚本

保存为 `sign_hosts_batch.sh`：

```bash
#!/bin/bash
# 批量签发主机证书
# 用法: ./sign_hosts_batch.sh <hostname_list_file>

set -euo pipefail

CA_DIR="/etc/ssh/ca"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"
HOST_CERT_DIR="${CA_DIR}/certs/hosts"
LIST_FILE="${1:-}"

if [[ -z "$LIST_FILE" || ! -f "$LIST_FILE" ]]; then
    echo "用法: $0 <host_list.txt>"
    echo "host_list.txt 格式（每行）："
    echo "  hostname fqdn principals"
    echo "  web01 web01.example.com 'web01.example.com,web01,10.0.1.10'"
    exit 1
fi

mkdir -p "${HOST_CERT_DIR}"

# 逐行读取 host_list.txt
while IFS=' ' read -r hostname fqdn principals; do
    # 跳过空行和注释行
    [[ -z "$hostname" || "$hostname" =~ ^# ]] && continue

    echo "========== 签发主机证书: ${hostname} =========="

    PUBKEY_FILE="${HOST_CERT_DIR}/${hostname}.pub"

    if [[ ! -f "$PUBKEY_FILE" ]]; then
        echo "⚠️  公钥文件不存在: ${PUBKEY_FILE}，跳过"
        continue
    fi

    ssh-keygen \
        -s "${INT_CA_KEY}" \
        -I "host-${hostname}-$(date +%Y%m%d)" \
        -h \
        -n "${principals}" \
        -V "+0d:+365d" \
        -z $(date +%s) \
        "${PUBKEY_FILE}"

    echo "✅ ${hostname} 证书已签发"
    echo ""
done < "$LIST_FILE"

echo "🎉 批量签发完成"
```

### 5.2 部署自动化

```bash
#!/bin/bash
# 批量部署主机证书到目标服务器
# 用法: ./deploy_host_certs.sh <hostname_list_file>

DEPLOY_LIST="${1:-}"

if [[ -z "$DEPLOY_LIST" ]]; then
    echo "用法: $0 <deploy_list.txt>"
    exit 1
fi

while IFS=' ' read -r hostname fqdn ip; do
    [[ -z "$hostname" || "$hostname" =~ ^# ]] && continue

    echo "部署证书到 ${fqdn} (${ip})..."

    scp "/etc/ssh/ca/certs/hosts/${hostname}-cert.pub" \
        "root@${ip}:/etc/ssh/ssh_host_ed25519_key-cert.pub"

    scp "/etc/ssh/ca/ca_user_key.pub" \
        "root@${ip}:/etc/ssh/ca_user_key.pub"

    ssh "root@${ip}" "
        chmod 600 /etc/ssh/ssh_host_ed25519_key-cert.pub
        chmod 644 /etc/ssh/ca_user_key.pub
        sshd -t && systemctl reload sshd
    "

    echo "✅ ${hostname} 部署完成"
done < "$DEPLOY_LIST"
```

---

## 6. 常见问题

### 6.1 主机证书不匹配

```
问题: ssh -v 时显示 "Host certificate mismatch"
原因: 客户端连接使用的主机名不在证书 principal 列表中
解决:
  1. 查看证书支持的 principal:
     ssh-keygen -L -f host-cert.pub | grep "Principals"
  2. 使用正确的 hostname 连接:
     ssh user@<principal_中的主机名>
  3. 或重新签发包含更多 principal 的证书
```

### 6.2 证书过期

```
问题: "Invalid certificate: certificate is expired"
原因: 主机证书已超过有效期
解决:
  1. 重新签发主机证书（重复 3.2 步骤）
  2. 考虑自动化证书续期：
     - 在 crontab 中设置每月任务检查证书到期
     - 或在接近过期前 30 天自动续期
```

### 6.3 sshd 重启后证书未生效

```
排查步骤:
  1. 检查配置文件语法: sshd -t
  2. 查看 sshd 日志: journalctl -u sshd -n 50
  3. 确认证书文件权限: ls -la /etc/ssh/ssh_host_ed25519_key-cert.pub
     期望: -rw-------  1 root root ...
  4. 确认 HostCertificate 路径正确
  5. 使用 sshd -T | grep hostcertificate 查看实际加载的路径
```

---

## 7. 安全注意事项

1. **主机私钥不离开目标服务器**——只将公钥传输到 CA 服务器签名
2. **证书 principal 最小化**——只包含服务器实际使用的主机名/IP
3. **通配符谨慎使用**——`*.example.com` 方便但增加了风险
4. **合理设置有效期**——太短增加运维负担，太长降低安全性
5. **记录证书序列号**——便于后续撤销管理
6. **主机证书不能用于用户认证**——`-h` 标志限制了用途

---

## 8. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | 使用已搭建的 CA 签发证书 |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | 服务端完整配置（含主机证书）|
| [SPEC-CLIENT-CFG.md](SPEC-CLIENT-CFG.md) | 客户端配置 known_hosts 信任 CA |
| [SPEC-REVOCATION.md](SPEC-REVOCATION.md) | 主机证书撤销流程 |
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | 主机证书自动签发与部署 |
