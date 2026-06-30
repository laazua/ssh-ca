# SPEC-CA-SETUP: SSH CA 搭建规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P0

---

## 1. 概述

### 1.1 目标
搭建 SSH CA 证书颁发系统，包括根 CA（Root CA）和中间 CA（Intermediate CA），为后续签发主机证书和用户证书提供信任基础。

### 1.2 架构选择
```
┌────────────────────────────────────────────────────────────┐
│ 推荐：双层 CA 架构                                           │
│                                                            │
│  Root CA（离线）  ──签名──▶  Intermediate CA（在线）          │
│  只在安全时间窗口使用       日常用于签发证书                   │
│  物理隔离存储               API/自动化访问                    │
│  不接入网络                 接入管理网络                       │
└────────────────────────────────────────────────────────────┘
```

### 1.3 前置条件
- Linux 服务器（推荐 Ubuntu 22.04+ / Rocky Linux 9+）
- OpenSSH 8.0 以上（`ssh-keygen` 支持 Ed25519 和证书签发）
- 至少两台机器（一台离线用于根 CA，一台在线用于中间 CA）
- root 权限或 sudo 权限

---

## 2. 环境要求

### 2.1 硬件要求

| 组件 | 最低配置 | 推荐配置 |
|------|---------|---------|
| 根 CA（离线） | 1 CPU, 512MB RAM, 10GB 磁盘 | 2 CPU, 2GB RAM, 20GB 磁盘 |
| 中间 CA（在线） | 2 CPU, 2GB RAM, 50GB 磁盘 | 4 CPU, 8GB RAM, 100GB 磁盘（SSD）|

### 2.2 软件要求

```bash
# 检查 OpenSSH 版本
ssh -V
# 预期输出: OpenSSH_8.x, OpenSSL 1.1.1x 或更新

# 安装所需工具
# Ubuntu/Debian
apt-get update && apt-get install -y openssh-client openssh-server

# Rocky/CentOS/RHEL 9
dnf install -y openssh-clients openssh-server
```

### 2.3 目录结构

```bash
# 在 CA 服务器上创建的目录结构
/etc/ssh/ca/
├── root_ca/                  # 根 CA（离线机器）
│   ├── root_ca_key          # 🔒 根 CA 私钥（权限 600）
│   ├── root_ca_key.pub      # 根 CA 公钥
│   └── root_ca_key.pub.cert # 根 CA 自签名证书（可选）
├── intermediate_ca/          # 中间 CA（在线机器）
│   ├── intermediate_ca_key          # 🔒 中间 CA 私钥（权限 600）
│   ├── intermediate_ca_key.pub      # 中间 CA 公钥
│   └── intermediate_ca_key.pub.cert # 中间 CA 证书（由根 CA 签名）
├── certs/                    # 已签发的证书
│   ├── hosts/                # 主机证书
│   └── users/                # 用户证书
├── krl/                      # 密钥撤销列表
│   └── user_krl              # 用户 KRL 文件
├── logs/                     # 审计日志
└── ca_config.sh              # CA 配置工具脚本（可选）
```

---

## 3. 详细步骤

### 3.1 生成根 CA 密钥对（在离线机器上执行）

```bash
# 创建目录
ROOT_CA_DIR="/root/ca/root_ca"
mkdir -p "${ROOT_CA_DIR}"
cd "${ROOT_CA_DIR}"

# 1️⃣ 生成根 CA 密钥对（推荐 Ed25519）
ssh-keygen -t ed25519 -f root_ca_key -C "Root CA for SSH @ $(date +%Y-%m-%d)"

# 如果环境不支持 Ed25519，使用 RSA 4096 备用
# ssh-keygen -t rsa -b 4096 -f root_ca_key -C "Root CA for SSH @ $(date +%Y-%m-%d)"

# 2️⃣ 设置严格权限
chmod 600 root_ca_key
chmod 644 root_ca_key.pub

# 3️⃣ 查看生成的公钥指纹（备份记录）
ssh-keygen -lf root_ca_key.pub

# 4️⃣ 打印公钥内容（将用于中间 CA 签名）
cat root_ca_key.pub
```

### 3.2 安全存储根 CA 私钥

```bash
# 方案一：加密压缩归档到 USB
# 使用 GPG 加密私钥后存储到 USB 设备
gpg --symmetric --cipher-algo AES256 -o root_ca_key.gpg root_ca_key
cp root_ca_key.gpg /mnt/usb/backup/

# 方案二：使用 openssl 加密
openssl enc -aes-256-cbc -salt -in root_ca_key -out root_ca_key.enc

# 建议多重备份
# - 主副本：加密 USB，存放在保险柜
# - 备用副本：加密后存放到另一个安全地点的保险柜
# - 密码 / 口令：分开保管（两人各持一半）

# 从离线机器移除未加密的私钥（操作完成后）
# shred -u root_ca_key
```

### 3.3 生成中间 CA 密钥对（在 CA 服务器上执行）

```bash
# 在在线 CA 服务器上
INT_CA_DIR="/etc/ssh/ca/intermediate_ca"
mkdir -p "${INT_CA_DIR}"
cd "${INT_CA_DIR}"

# 生成中间 CA 密钥对
ssh-keygen -t ed25519 -f intermediate_ca_key -C "Intermediate CA for SSH @ $(date +%Y-%m-%d)"

# 设置严格权限
chmod 600 intermediate_ca_key
chmod 644 intermediate_ca_key.pub

# 输出公钥（将带到离线机器签名）
echo "=== 中间 CA 公钥（复制到离线机器用于签名）==="
cat intermediate_ca_key.pub
```

### 3.4 根 CA 签名中间 CA 证书（在离线机器上执行）

```bash
# 在离线机器上
# 假设中间 CA 公钥已复制到 ${ROOT_CA_DIR}/intermediate_ca_key.pub

cd "${ROOT_CA_DIR}"

# 1️⃣ 为中间 CA 签发证书（有效期 5 年）
ssh-keygen \
  -s root_ca_key \
  -I "intermediate-ca-001" \
  -n "intermediate-ca" \
  -V "+0d:+1825d" \
  -h \                        # -h：签名主机 CA（用于签署其他证书）
  intermediate_ca_key.pub

# 参数说明
# -s：CA 私钥
# -I：证书标识（用于审计）
# -n：principal（主体名）
# -V：有效期 +0d 起始，+1825d 结束（5 年）
# -h：标记此证书为 CA 证书（可以用于签名其他证书）

# 2️⃣ 验证生成的证书
ssh-keygen -L -f intermediate_ca_key-cert.pub

# 输出示例（预期看到 CA:true）：
#   Type: ssh-ed25519-cert-v01@openssh.com
#   Public key: ED25519 SHA256:xxxx
#   Signing CA: ED25519 SHA256:xxxx
#   Key ID: "intermediate-ca-001"
#   Serial: 0
#   Valid: from 2026-06-29T00:00:00 to 2031-06-29T00:00:00
#   Principals:
#     81  intermediate-ca
#   Critical Options: (none)
#   Extensions:
#       81  permit-X509v3-certificate
```

### 3.5 部署中间 CA 证书（复制回 CA 服务器）

```bash
# 将签名后的中间 CA 证书复制到在线 CA 服务器
# 方法：通过加密 USB 或安全的 scp 传输

# 在 CA 服务器上
cp /path/to/intermediate_ca_key-cert.pub /etc/ssh/ca/intermediate_ca/
chmod 644 /etc/ssh/ca/intermediate_ca/intermediate_ca_key-cert.pub

# 确认安装
ssh-keygen -L -f /etc/ssh/ca/intermediate_ca/intermediate_ca_key-cert.pub

# 确认 CA 可以用于签发
# 从证书中提取 CA 公钥（用于配置服务端 TrustedUserCAKeys）
ssh-keygen -L -f /etc/ssh/ca/intermediate_ca/intermediate_ca_key-cert.pub | grep "Signing CA" | awk '{print $4" "$5" "$6}' > /etc/ssh/ca/ca_user_key.pub
```

### 3.6 CA 工具脚本

将以下脚本保存为 `/etc/ssh/ca/sign_host.sh`：

```bash
#!/bin/bash
# SSH CA 主机证书签发脚本
# 用法: ./sign_host.sh <hostname> [principals]

set -euo pipefail

CA_DIR="/etc/ssh/ca"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"
HOST_CERT_DIR="${CA_DIR}/certs/hosts"

HOSTNAME="${1:-}"
PRINCIPALS="${2:-$HOSTNAME}"

if [[ -z "$HOSTNAME" ]]; then
    echo "用法: $0 <hostname> [principals]"
    echo "示例: $0 web01.example.com 'web01.example.com,*.example.com'"
    exit 1
fi

mkdir -p "${HOST_CERT_DIR}"

# 注：主机公钥通常由管理员从目标服务器获取
# 由运维人员上传主机公钥，本脚本进行签名
echo "准备为 ${HOSTNAME} 签发主机证书..."
echo "请将要签名的主机公钥放在 ${HOST_CERT_DIR}/${HOSTNAME}.pub"

if [[ ! -f "${HOST_CERT_DIR}/${HOSTNAME}.pub" ]]; then
    echo "错误: 主机公钥文件不存在: ${HOST_CERT_DIR}/${HOSTNAME}.pub"
    exit 1
fi

ssh-keygen \
    -s "${INT_CA_KEY}" \
    -I "host-${HOSTNAME}-$(date +%Y%m%d)" \
    -h \
    -n "${PRINCIPALS}" \
    -V "+0d:+365d" \
    -z $(($(date +%s) / 100)) \
    "${HOST_CERT_DIR}/${HOSTNAME}.pub"

echo "✅ 主机证书已签发: ${HOST_CERT_DIR}/${HOSTNAME}-cert.pub"
echo "请将以下文件部署到 ${HOSTNAME} 的 /etc/ssh/:"
echo "  1. 主机私钥: /etc/ssh/ssh_host_ed25519_key"
echo "  2. 主机证书: ${HOST_CERT_DIR}/${HOSTNAME}-cert.pub → /etc/ssh/ssh_host_ed25519_key-cert.pub"
echo "  3. CA 公钥:  ${CA_DIR}/ca_user_key.pub → /etc/ssh/ca_user_key.pub"
```

---

## 4. 验证方法

### 4.1 验证根 CA

```bash
# 验证根 CA 密钥对一致性
ssh-keygen -y -f root_ca_key | diff - root_ca_key.pub
# 无输出 = 密钥对匹配 ✅

# 查看根 CA 指纹并记录
ssh-keygen -lf root_ca_key.pub
echo "请记录此指纹以备后续验证"
```

### 4.2 验证中间 CA

```bash
# 验证中间 CA 证书是否由根 CA 正确签名
CA_PUB=$(ssh-keygen -L -f intermediate_ca_key-cert.pub | grep "Signing CA" | awk '{print $4" "$5" "$6}')
ROOT_PUB=$(cat root_ca_key.pub)

if [[ "$(echo ${CA_PUB})" == "$(echo ${ROOT_PUB})" ]]; then
    echo "✅ 中间 CA 证书由根 CA 正确签名"
else
    echo "❌ 签名不匹配！请确认签名过程正确"
fi

# 验证中间 CA 私钥与证书匹配（需要提取公钥比较，OpenSSH 8.2+）
ssh-keygen -Y match -f intermediate_ca_key.pub -I "intermediate-ca-001" intermediate_ca_key-cert.pub || true
echo "⚠️ 如果版本不支持 -Y match，至少确认公钥指纹匹配"
ssh-keygen -lf intermediate_ca_key.pub
ssh-keygen -L -f intermediate_ca_key-cert.pub | grep "Public key" | awk '{print $4}'
```

### 4.3 验证签发能力

```bash
# 使用中间 CA 签发一个测试证书
echo "test-cert" > /tmp/test_ca_pub.pub
ssh-keygen -s /etc/ssh/ca/intermediate_ca/intermediate_ca_key \
    -I "test-cert" -n "test" -V "+0d:+1d" /tmp/test_ca_pub.pub 2>&1

# 预期看到签名成功信息
ls -la /tmp/test_ca_pub-cert.pub

# 清理测试证书
rm -f /tmp/test_ca_pub.pub /tmp/test_ca_pub-cert.pub
echo "✅ CA 搭建完成，签发功能正常"
```

---

## 5. 常见问题

### 5.1 "Couldn't read CA public key" 错误

```
问题: ssh-keygen -s 时报无法读取 CA 公钥
原因: -s 参数后应跟私钥，错误使用了公钥
解决: 
  # ❌ 错误
  ssh-keygen -s ca_key.pub ...
  # ✅ 正确
  ssh-keygen -s ca_key ...
```

### 5.2 "Invalid certificate format"

```
问题: 证书格式无效
原因: OpenSSH 版本过低或证书文件损坏
解决:
  # 检查 OpenSSH 版本
  ssh -V  # 需要 8.0+
  # 重新生成证书
  ssh-keygen -s ca_key -I "id" -n "principal" -V "+0d:+30d" user.pub
```

### 5.3 根 CA 私钥丢失

```
问题: 根 CA 私钥丢失
影响: 无法签发新的中间 CA
解决方案:
  1. 如果中间 CA 仍在有效期内，可以继续使用
  2. 在中间 CA 过期前，需要重建新的根 CA 并重新签发中间 CA
  3. 如果已有 KRL 由旧根 CA 签名，需使用新 CA 重新签发

恢复步骤（在中间 CA 过期前）:
  1. 生成新根 CA
  2. 生成新中间 CA
  3. 用新根 CA 签名新中间 CA
  4. 重新签署所有主机和用户证书
  5. 更新所有服务端的 TrustedUserCAKeys
```

### 5.4 权限问题

```
# 私钥权限过松时 ssh-keygen 会拒绝使用
Permissions 0644 for 'ca_key' are too open.
It is required that your private key files are NOT accessible by others.
This private key will be ignored.

解决: chmod 600 ca_key
```

---

## 6. 安全注意事项

### ⚠️ 根 CA 安全
1. **永远不要将根 CA 私钥连接到网络**——它在物理隔离的环境中使用
2. 根 CA 私钥只在签名中间 CA 的时间窗口内解密使用，用后立即擦除
3. 多重备份加密存储，密码分开保管
4. 记录根 CA 的使用日志（谁、什么时间、为什么使用）
5. 考虑使用 YubiKey / Nitrokey 等硬件安全模块

### ⚠️ 中间 CA 安全
1. 中间 CA 私钥使用 LUKS 或 eCryptfs 加密存储
2. 只有 CA 管理员才能通过 sudo 访问私钥
3. 配置 fail2ban 防止暴力破解
4. 启用系统审计（auditd）监控私钥文件访问

### ⚠️ 操作安全
1. 所有 CA 操作需要双人审批
2. 脚本和自动化工具需要版本控制并经过 Code Review
3. 定期演练密钥轮换和灾难恢复流程（至少每年一次）
4. CA 服务器需要及时安装安全更新

---

## 7. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-ARCH.md](SPEC-ARCH.md) | 架构设计中的 CA 角色说明 |
| [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md) | 使用本 CA 签发主机证书 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 使用本 CA 签发用户证书 |
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | CA 操作的自动化脚本和流程 |
