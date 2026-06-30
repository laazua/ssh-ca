# SPEC-REVOCATION: SSH 证书撤销规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P1

---

## 1. 概述

### 1.1 目标
建立证书撤销机制，当用户离职、密钥泄露、或不再需要访问权限时，能够快速撤销证书使其失效。

### 1.2 撤销触发条件

| 触发场景 | 紧急程度 | 处理时限 |
|---------|---------|---------|
| 用户离职 | 中 | 24 小时内完成 |
| 用户角色变更 | 低 | 7 天内完成 |
| 私钥泄露 | 🔴 紧急 | 立即（1 小时内）|
| CA 私钥泄露 | 🔴 紧急 | 立即（全盘重建）|
| 设备丢失/被盗 | 🔴 紧急 | 立即 |
| 员工长期休假 | 低 | 可选撤销 |

### 1.3 撤销机制对比

| 机制 | 优点 | 缺点 | 推荐场景 |
|------|------|------|---------|
| **KRL** (Key Revocation List) | 支持批量、性能好、文件小 | 需要 ssh-keygen 6.5+ | ✅ 推荐（日常使用）|
| **CRL** (Certificate Revocation List) | 兼容性好 | 文件大、解析慢 | 备用方案 |
| **短有效期** | 无需额外操作 | 运维负担 | 与 KRL 结合使用 |

---

## 2. KRL（Key Revocation List）机制

### 2.1 KRL 初始化

```bash
# CA 服务器上创建初始 KRL
CA_DIR="/etc/ssh/ca"
KRL_DIR="${CA_DIR}/krl"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"

mkdir -p "${KRL_DIR}"

# 创建空 KRL（使用 CA 签名）
ssh-keygen -k -f "${KRL_DIR}/user_krl" -s "${INT_CA_KEY}"

# 确认 KRL 创建成功
ls -la "${KRL_DIR}/user_krl"
# 预期输出: -rw-r--r-- 1 root root xxx Jun 29 10:00 user_krl
```

### 2.2 证书记录管理

在 CA 服务器上维护证书签发日志：

```bash
# /etc/ssh/ca/cert_log.csv
# 格式: 序列号,用户名,类型,签发日期,有效期至,状态,备注
"20260629001","web01.example.com","host","2026-06-29","2027-06-29","active",""
"20260629002","zhangsan","user","2026-06-29","2026-07-29","active","devops"
"20260629003","lisi","user","2026-06-29","2026-07-29","revoked","离职"
"20260629004","wangwu","user","2026-06-29","2026-07-13","revoked","密钥泄露"
```

### 2.3 撤销单个证书

```bash
# 方式一：按证书序列号撤销
ssh-keygen -k -f /etc/ssh/ca/krl/user_krl \
    -u \
    -s /etc/ssh/ca/intermediate_ca/intermediate_ca_key \
    -z 20260629002  # 要撤销的证书序列号

# 参数说明
# -k: 操作 KRL 文件
# -f: KRL 文件路径
# -u: 更新现有 KRL（而非创建新文件）
# -s: CA 私钥
# -z: 要撤销的证书序列号

# 方式二：按证书公钥文件撤销
ssh-keygen -k -f /etc/ssh/ca/krl/user_krl \
    -u \
    -s /etc/ssh/ca/intermediate_ca/intermediate_ca_key \
    /etc/ssh/ca/certs/users/zhangsan-cert.pub
```

### 2.4 批量撤销

```bash
#!/bin/bash
# 批量撤销证书

CA_DIR="/etc/ssh/ca"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"
KRL_FILE="${CA_DIR}/krl/user_krl"
REVOKE_LIST="${CA_DIR}/revoke_list.txt"

# revoke_list.txt 格式（按证书序列号）
# 20260629002
# 20260629003
# 20260629010

if [[ ! -f "${REVOKE_LIST}" ]]; then
    echo "未找到撤销列表: ${REVOKE_LIST}"
    exit 1
fi

echo "========== 批量撤销证书 =========="
echo "撤销列表: ${REVOKE_LIST}"
echo "" 

# 逐序列号撤销
while IFS= read -r serial; do
    [[ -z "$serial" || "$serial" =~ ^# ]] && continue

    echo "撤销证书: 序列号 ${serial}..."

    ssh-keygen -k -f "${KRL_FILE}" \
        -u -s "${INT_CA_KEY}" \
        -z "$serial" 2>&1

    if [[ $? -eq 0 ]]; then
        echo "✅ 序列号 ${serial} 已撤销"
        # 更新证书日志
        sed -i "s/^\"${serial}\",.*$/&,\"revoked\",\"批量操作\"/" "${CA_DIR}/cert_log.csv"
    else
        echo "❌ 序列号 ${serial} 撤销失败"
    fi
done < "${REVOKE_LIST}"

echo ""
echo "✅ 批量撤销完成"
```

### 2.5 查看 KRL 内容

```bash
# 查看 KRL 中的已撤销列表
ssh-keygen -k -f /etc/ssh/ca/krl/user_krl -Q

# 查看更详细的信息
ssh-keygen -l -f /etc/ssh/ca/krl/user_krl

# 检查特定证书是否被撤销
ssh-keygen -Q -f /etc/ssh/ca/krl/user_krl \
    -z 20260629002
# 输出: Certificate revoked True/False
```

---

## 3. CRL（备用方案）

### 3.1 CRL 格式说明

OpenSSH 也支持 PEM 格式的 CRL：

```bash
# 生成 CRL（需要使用 OpenSSL）
# 注意：SSH 的 CRL 支持有限，推荐使用 KRL

# 生成 CRL 文件
touch /etc/ssh/revoked_keys
chmod 644 /etc/ssh/revoked_keys

# 在 CRL 中添加要撤销的公钥（直接追加公钥内容）
echo "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... 已撤销用户" >> /etc/ssh/revoked_keys

# 配置 sshd 使用 CRL
echo "RevokedKeys /etc/ssh/revoked_keys" >> /etc/ssh/sshd_config
```

---

## 4. 服务端 KRL 同步机制

### 4.1 CA 服务器定时发布 KRL

```bash
#!/bin/bash
# /etc/cron.daily/publish-krl
# 每天生成并发布 KRL

CA_DIR="/etc/ssh/ca"
KRL_FILE="${CA_DIR}/krl/user_krl"
PUBLISH_DIR="${CA_DIR}/krl/publish"

mkdir -p "${PUBLISH_DIR}"

# 向 KRL 添加所有应撤销的证书
# （实际应撤销的序列号存储在数据库或文件中）

# 复制 KRL 到发布目录
cp "${KRL_FILE}" "${PUBLISH_DIR}/revoked_keys"

# 生成哈希校验文件
sha256sum "${PUBLISH_DIR}/revoked_keys" > "${PUBLISH_DIR}/revoked_keys.sha256"

echo "✅ KRL 已发布到 ${PUBLISH_DIR}"
echo "服务器可以通过以下方式同步:"
echo "  rsync ca-server:/etc/ssh/ca/krl/publish/revoked_keys /etc/ssh/krl/"
```

### 4.2 服务器端同步 KRL

```bash
#!/bin/bash
# /etc/cron.hourly/sync-krl
# 每小时从 CA 服务器同步 KRL

CA_HOST="ca.internal.example.com"
KRL_SOURCE="${CA_HOST}:/etc/ssh/ca/krl/publish/revoked_keys"
KRL_DEST="/etc/ssh/krl/revoked_keys"
TEMP_FILE="/tmp/revoked_keys.new"
SHA256_SOURCE="${CA_HOST}:/etc/ssh/ca/krl/publish/revoked_keys.sha256"

# 同步文件
rsync -a --timeout=10 "${KRL_SOURCE}" "${TEMP_FILE}"
rsync -a --timeout=10 "${SHA256_SOURCE}" "/tmp/revoked_keys.sha256"

# 校验完整性
if cd /tmp && sha256sum -c revoked_keys.sha256 > /dev/null 2>&1; then
    chmod 644 "${TEMP_FILE}"
    mv "${TEMP_FILE}" "${KRL_DEST}"
    logger "SSH KRL 已成功同步"
    echo "✅ KRL 同步完成"
else
    echo "❌ 校验失败，KRL 未更新"
    rm -f "${TEMP_FILE}"
fi
```

---

## 5. 紧急撤销流程（私钥泄露）

### 5.1 紧急响应步骤

```mermaid
graph TD
    A[发现密钥泄露] --> B[立即联系安全团队]
    B --> C[确认泄露范围]
    C --> D{影响评估}
    D -->|仅单个用户| E[撤销该用户证书]
    D -->|多用户/CA泄露| F[启动全量重建]

    E --> G[CA管理员执行撤销]
    G --> H[同步 KRL 到所有服务器]
    H --> I[通知用户重新申请证书]
    I --> J[调查泄露原因]

    F --> K[重新生成所有 CA 密钥]
    K --> L[重新签发所有证书]
    L --> M[更新所有服务器配置]
    M --> N[通知所有用户和系统]
    N --> O[全量安全审计]
```

### 5.2 紧急撤销脚本

```bash
#!/bin/bash
# emergency-revoke.sh
# 紧急撤销指定用户的所有证书

set -euo pipefail

USERNAME="${1:-}"
REASON="${2:-未知}"

if [[ -z "$USERNAME" ]]; then
    echo "用法: $0 <username> [reason]"
    echo "示例: $0 zhangsan '私钥泄露'"
    exit 1
fi

CA_DIR="/etc/ssh/ca"
INT_CA_KEY="${CA_DIR}/intermediate_ca/intermediate_ca_key"
KRL_FILE="${CA_DIR}/krl/user_krl"
CERT_LOG="${CA_DIR}/cert_log.csv"

echo "🔴 紧急撤销: ${USERNAME}"
echo "原因: ${REASON}"
echo "时间: $(date '+%Y-%m-%d %H:%M:%S')"
echo "操作人: $(whoami)"
echo ""

# 1. 记录操作审计
echo "$(date -Iseconds),${USERNAME},revoke,${REASON},$(whoami)" >> "${CA_DIR}/logs/audit.log"

# 2. 查找该用户的所有活跃证书
echo "查找 ${USERNAME} 的活跃证书..."
grep "\"${USERNAME}\"" "${CERT_LOG}" | grep '"active"' || echo "（未在日志中找到活跃记录）"

# 3. 从证书目录中撤销所有相关证书
for cert_file in "${CA_DIR}/certs/users/${USERNAME}"*.pub; do
    if [[ -f "$cert_file" ]]; then
        # 检查是否为证书文件
        head -c 20 "$cert_file" | grep -q "cert" || continue

        # 获取序列号
        serial=$(ssh-keygen -L -f "$cert_file" | grep "Serial:" | awk '{print $2}')

        # 撤销
        ssh-keygen -k -f "${KRL_FILE}" -u -s "${INT_CA_KEY}" -z "$serial"

        echo "✅ 已撤销: 序列号 ${serial}"

        # 更新日志
        sed -i "s/^\"${serial}\",.*$/&,\"revoked\",\"${REASON}\"/" "${CERT_LOG}" 2>/dev/null || true
    fi
done

# 4. 立即发布 KRL
cp "${KRL_FILE}" "${CA_DIR}/krl/publish/revoked_keys"
echo "📤 KRL 已发布"

# 5. 触发所有服务器同步（可选，通过 Ansible/Salt/SSH）
echo ""
echo "⚠️  请尽快在所有服务器上同步 KRL！"
echo "    ansible all -m synchronize -a 'src=/etc/ssh/krl/revoked_keys dest=/etc/ssh/krl/revoked_keys'"
echo ""
echo "🔴 紧急撤销完成 — $(date '+%Y-%m-%d %H:%M:%S')"
```

### 5.3 全量重建流程（CA 私钥泄露）

```bash
# 全量重建步骤纲要
# 这是最严重的场景，需要完整重建整个 CA 体系

# 1. 立即执行
# - 发布公告，通知所有用户停止使用现有证书
# - 在现有 KRL 中撤销所有尚未过期的证书

# 2. 重建根 CA
# - 在新的离线机器上重新生成根 CA
# - 销毁泄露的根 CA 私钥

# 3. 重建中间 CA
# - 生成新中间 CA
# - 由新根 CA 签名

# 4. 重新签发证书
# - 所有服务器需要重新签发主机证书
# - 所有用户需要重新申请用户证书

# 5. 更新配置
# - 所有服务器更新 TrustedUserCAKeys 为新 CA 公钥
# - 所有客户端更新 known_hosts 中的 @cert-authority

# 6. 事后分析
# - 调查 CA 私钥泄露根因
# - 完善安全措施
```

---

## 6. 证书生命周期自动化

### 6.1 自动过期提醒

```bash
#!/bin/bash
# /etc/cron.daily/check-expiring-certs
# 检查即将过期的证书并发送提醒

CA_DIR="/etc/ssh/ca"
THRESHOLD_DAYS=14
ALERT_EMAIL="security-team@company.com"

echo "========== 证书到期检查 =========="
echo "检查将于 ${THRESHOLD_DAYS} 天内到期的证书..."

# 检查用户证书
for cert_file in "${CA_DIR}/certs/users/"*.pub; do
    [[ -f "$cert_file" ]] || continue
    head -c 20 "$cert_file" | grep -q "cert" || continue

    expiry=$(ssh-keygen -L -f "$cert_file" | grep "Valid:" | awk -F'to ' '{print $2}')
    expiry_epoch=$(date -d "$expiry" +%s 2>/dev/null)
    now_epoch=$(date +%s)
    remaining=$(( (expiry_epoch - now_epoch) / 86400 ))

    if [[ $remaining -le $THRESHOLD_DAYS && $remaining -gt 0 ]]; then
        key_id=$(ssh-keygen -L -f "$cert_file" | grep "Key ID:" | awk '{print $NF}')
        echo "⚠️  证书即将过期: ${key_id} (剩余 ${remaining} 天)"
        # 发送提醒
        # mail -s "SSH 证书即将过期: ${key_id}" "${ALERT_EMAIL}" <<< "证书 ${key_id} 将于 ${remaining} 天后过期，请及时续期。"
    fi
done

echo "检查完成"
```

### 6.2 过期证书自动清理

```bash
#!/bin/bash
# 每月清理已过期证书文件

ARCHIVE_DIR="/etc/ssh/ca/archive/expired_certs"

mkdir -p "${ARCHIVE_DIR}"

for cert_file in /etc/ssh/ca/certs/users/*.pub /etc/ssh/ca/certs/hosts/*.pub; do
    [[ -f "$cert_file" ]] || continue
    head -c 20 "$cert_file" | grep -q "cert" || continue

    expiry=$(ssh-keygen -L -f "$cert_file" | grep "Valid:" | awk -F'to ' '{print $2}')
    expiry_epoch=$(date -d "$expiry" +%s 2>/dev/null)
    now_epoch=$(date +%s)

    if [[ $expiry_epoch -lt $now_epoch ]]; then
        key_id=$(ssh-keygen -L -f "$cert_file" | grep "Key ID:" | awk '{print $NF}')
        mv "$cert_file" "${ARCHIVE_DIR}/"
        echo "🗜️  已归档过期证书: ${key_id}"
    fi
done
```

---

## 7. 验证方法

### 7.1 验证证书已被撤销

```bash
# 在已配置 KRL 的服务器上登录测试
ssh user@server.example.com

# 预期输出:
# Permission denied (publickey).
# 同时在服务端日志中:
# journalctl -u sshd | grep "revoked"
# 出现 "Certificate revoked" 或 "Authentication refused: revoked"
```

### 7.2 验证 KRL 生效

```bash
# 在服务器本地检查
ssh-keygen -Q -f /etc/ssh/krl/revoked_keys \
    -z <被撤销的证书序列号>
# 输出: Certificate revoked -- True

# 或使用公钥文件检查
ssh-keygen -Q -f /etc/ssh/krl/revoked_keys \
    /path/to/revoked_cert.pub
# 输出: Certificate revoked -- True
```

### 7.3 验证 KRL 同步

```bash
# 在服务器上检查 KRL 版本/更新时间
ls -la /etc/ssh/krl/revoked_keys
stat /etc/ssh/krl/revoked_keys | grep Modify

# 检查同步日志
journalctl -t sync-krl --since "1 hour ago"
# 预期看到 "SSH KRL 已成功同步"
```

---

## 8. 安全注意事项

1. **撤销时效性**——紧急情况下，KRL 同步延迟不应超过 1 小时
2. **KRL 签名**——KRL 必须由 CA 签名，防止篡改（`-s` 参数）
3. **KRL 备份**——KRL 文件是重要证据，需要定期备份
4. **撤销记录**——所有撤销操作留痕，包括：谁、何时、为何撤销
5. **定期审计**——定期检查已撤销证书，确保未被重新签发
6. **验证流程**——撤销后必须验证确实无法再使用
7. **最小 TTL**——用户证书有效期建议 ≤30 天，最大程度降低撤销范围

---

## 9. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | CA 私钥用于签名 KRL |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | 服务端 KRL 配置 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 用户证书的申请与撤销联动 |
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | KRL 自动同步机制 |
