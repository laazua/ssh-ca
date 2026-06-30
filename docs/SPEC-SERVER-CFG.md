# SPEC-SERVER-CFG: SSH 服务端配置规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P0

---

## 1. 概述

### 1.1 目标
配置 SSH 服务端（sshd_config）以支持 CA 认证，包括信任 CA 用户证书、配置主机证书、设置 principal 认证规则，以及安全加固。

### 1.2 前置条件
- CA 已搭建（参考 [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md)）
- 主机证书已签发（参考 [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md)）
- 用户证书已签发（参考 [SPEC-USER-CERT.md](SPEC-USER-CERT.md)）
- 目标 server root 权限

---

## 2. sshd_config 核心配置

### 2.1 完整配置模板

```ssh-config
# /etc/ssh/sshd_config
# ===== SSH CA 认证配置 =====

# 🔑 主机证书（用于客户端验证本服务器身份）
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub

# 🔐 信任的用户 CA 公钥（用于验证用户证书签名）
TrustedUserCAKeys /etc/ssh/ca_user_key.pub

# 👤 用户 principal 验证方式（二选一）
# 方式一：使用 AuthorizedPrincipalsFile（推荐）
AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u
# %u = 用户名，每个用户一个文件

# 方式二：使用 AuthorizedPrincipalsCommand（动态，适用于 LDAP/DB 集成）
# AuthorizedPrincipalsCommand /usr/local/bin/get_principals.sh %u
# AuthorizedPrincipalsCommandUser nobody

# ⏰ 证书认证设置
CASignatureAlgorithms sk-ssh-ed25519@openssh.com,ssh-ed25519

# ===== 认证方法配置 =====

# 认证方法顺序（推荐：仅使用 publickey）
AuthenticationMethods publickey

# 允许的公钥算法
PubkeyAcceptedAlgorithms +ssh-ed25519-cert-v01@openssh.com

# ===== 安全加固 =====

# 禁止 root 密码登录
PermitRootLogin prohibit-password

# 禁止密码认证（仅证书和密钥认证）
PasswordAuthentication no

# 禁止空密码
PermitEmptyPasswords no

# 禁止挑战-应答认证
ChallengeResponseAuthentication no

# 禁止 GSSAPI 认证
GSSAPIAuthentication no
KerberosAuthentication no

# 禁止主机密码认证（推荐）
HostbasedAuthentication no

# 允许的公钥认证（需要打开）
PubkeyAuthentication yes

# ===== 会话控制 =====

# 最大认证尝试次数
MaxAuthTries 3

# 最大会话数
MaxSessions 10

# 登录超时（秒）
LoginGraceTime 60

# 客户端存活时间（秒）
ClientAliveInterval 300
ClientAliveCountMax 3

# ===== 转发控制 =====

# 禁止 X11 转发
X11Forwarding no

# 禁止 TCP 端口转发（可选，按需开启）
# AllowTcpForwarding no

# 禁止代理转发（可选）
# AllowAgentForwarding no

# ===== 日志和审计 =====

# 日志级别
LogLevel VERBOSE

# 记录 SFTP 日志
Subsystem sftp /usr/libexec/openssh/sftp-server -l INFO

# ===== 访问控制 =====

# 允许的用户（白名单）
AllowUsers zhangsan lisi wangwu

# 允许的组（白名单）
# AllowGroups devops developers

# 禁止的组（黑名单）
DenyGroups guests
```

---

## 3. Principal 认证机制

### 3.1 AuthorizedPrincipalsFile

这是服务端控制用户访问权限的核心机制。流程如下：

```
用户登录请求（携带证书）
          │
          ▼
  服务端提取证书中的 principals
          │
          ▼
  读取 /etc/ssh/auth_principals/<用户名>
          │
          ▼
  检查证书中的任何一个 principal
  是否在授权列表文件中？
          │
    ┌─────┴─────┐
    ▼            ▼
  匹配 ✅      不匹配 ❌
  允许登录     拒绝登录
```

### 3.2 principal 文件配置

```bash
# 创建目录
mkdir -p /etc/ssh/auth_principals

# 为每个用户创建 principal 授权文件
# 文件内容 = 该用户允许登录的 principal

# 运维工程师 zhangsan
cat > /etc/ssh/auth_principals/zhangsan << 'EOF'
zhangsan
devops
EOF

# 开发工程师 lisi
cat > /etc/ssh/auth_principals/lisi << 'EOF'
lisi
developer
EOF

# CI/CD 账号
cat > /etc/ssh/auth_principals/cicd << 'EOF'
ci-cd
EOF

# 设置严格权限
chmod 755 /etc/ssh/auth_principals
chmod 644 /etc/ssh/auth_principals/*
chown root:root /etc/ssh/auth_principals/*
```

### 3.3 基于角色的访问控制

```yaml
# 环境与角色矩阵

# 开发环境
/etc/ssh/auth_principals/dev-deploy:
  - developer    # 所有开发者
  - devops       # 运维人员
  - ci-cd        # 自动部署

# 预发布环境
/etc/ssh/auth_principals/staging-deploy:
  - senior-dev   # 高级开发
  - devops       # 运维人员
  - ci-cd        # 自动部署

# 生产环境
/etc/ssh/auth_principals/prod-admin:
  - devops       # 运维人员
  - admin        # 管理员
  - auditor      # 审计人员（只读日志）

# 数据库服务器
/etc/ssh/auth_principals/db-operator:
  - dba          # DBA
  - devops       # 运维人员

# 堡垒机/Jump Server
/etc/ssh/auth_principals/jump-user:
  - zhangsan     # 具体用户名
  - lisi
  - wangwu
```

### 3.4 多用户相同 principal（组管理）

```bash
#!/bin/bash
# 批量创建相同角色的用户 principal

ROLE="developer"
USERS="zhangsan lisi wangwu zhaoliu"

for user in $USERS; do
    echo "$user" > "/etc/ssh/auth_principals/$user"
    echo "$ROLE" >> "/etc/ssh/auth_principals/$user"
    chmod 644 "/etc/ssh/auth_principals/$user"
done

echo "✅ 已为用户 ${USERS} 添加 developer 角色权限"
```

---

## 4. 密钥撤销列表配置

### 4.1 配置 KRL（Key Revocation List）

```bash
# 创建 KRL 目录
mkdir -p /etc/ssh/krl

# 生成初始 KRL 文件
ssh-keygen -k -f /etc/ssh/krl/revoked_keys -s /etc/ssh/ca/ca_user_key.pub

# 配置 sshd_config 启用 KRL
echo "RevokedKeys /etc/ssh/krl/revoked_keys" >> /etc/ssh/sshd_config

# 重新加载 sshd
sshd -t && systemctl reload sshd
```

### 4.2 周期性同步 KRL

```bash
#!/bin/bash
# /etc/cron.hourly/sync-krl
# 每小时同步撤销列表

KRL_SOURCE="ca-srv:/etc/ssh/ca/krl/revoked_keys"
KRL_DEST="/etc/ssh/krl/revoked_keys"
KRL_NEW="${KRL_DEST}.new"

# 从 CA 同步 KRL
rsync -a --timeout=10 "${KRL_SOURCE}" "${KRL_NEW}"

if [[ -f "${KRL_NEW}" ]]; then
    chmod 644 "${KRL_NEW}"
    mv "${KRL_NEW}" "${KRL_DEST}"
    logger "SSH KRL 已同步"
fi
```

---

## 5. 一键部署脚本

### 5.1 初始化部署脚本

保存为 `/usr/local/bin/init-ssh-ca.sh`：

```bash
#!/bin/bash
# SSH CA 服务端初始化脚本
# 在目标服务器上运行一次，完成所有配置

set -euo pipefail

# ========== 配置变量（请按需修改）==========
CA_PUB_KEY_CONTENT="ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... (CA 公钥内容)"
HOST_CERT_FILE="host-cert.pub"  # 主机证书文件路径

# ========== 创建目录 ==========
mkdir -p /etc/ssh/auth_principals
mkdir -p /etc/ssh/krl

# ========== 部署 CA 公钥 ==========
echo "${CA_PUB_KEY_CONTENT}" > /etc/ssh/ca_user_key.pub
chmod 644 /etc/ssh/ca_user_key.pub
echo "✅ CA 公钥已部署"

# ========== 部署主机证书 ==========
if [[ -f "${HOST_CERT_FILE}" ]]; then
    cp "${HOST_CERT_FILE}" /etc/ssh/ssh_host_ed25519_key-cert.pub
    chmod 600 /etc/ssh/ssh_host_ed25519_key-cert.pub
    echo "✅ 主机证书已部署"
fi

# ========== 备份原配置 ==========
SSHD_CONFIG="/etc/ssh/sshd_config"
BACKUP="${SSHD_CONFIG}.bak.$(date +%Y%m%d)"
cp "${SSHD_CONFIG}" "${BACKUP}"
echo "✅ 原配置已备份到 ${BACKUP}"

# ========== 应用 CA 配置 ==========
# 如果已有配置，替换；否则追加
for setting in \
    "HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub" \
    "TrustedUserCAKeys /etc/ssh/ca_user_key.pub" \
    "AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u" \
    "PasswordAuthentication no" \
    "ChallengeResponseAuthentication no" \
    "PubkeyAuthentication yes" \
    "LogLevel VERBOSE" \
; do
    key="${setting%% *}"
    if grep -q "^${key}" "${SSHD_CONFIG}"; then
        sed -i "s|^${key}.*|${setting}|" "${SSHD_CONFIG}"
    else
        echo "${setting}" >> "${SSHD_CONFIG}"
    fi
done

echo "✅ sshd_config 已更新"

# ========== 验证并重启 ==========
if sshd -t; then
    systemctl reload sshd
    echo "✅ SSH 服务已重新加载"
else
    echo "❌ 配置错误，恢复备份..."
    cp "${BACKUP}" "${SSHD_CONFIG}"
    sshd -t && systemctl reload sshd
    exit 1
fi

# ========== 检查服务状态 ==========
systemctl status sshd --no-pager | grep "Active:"
echo ""
echo "🎉 SSH CA 服务端配置完成！"
echo "请创建用户 principal 文件在 /etc/ssh/auth_principals/"
```

---

## 6. 验证方法

### 6.1 验证 sshd 配置

```bash
# 查看当前生效配置
sshd -T | grep -E "(hostcertificate|trustedusercakeys|authorizedprincipals|revokedkeys)"

# 预期输出
# hostcertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
# trustedusercakeys /etc/ssh/ca_user_key.pub
# authorizedprincipalsfile /etc/ssh/auth_principals/%u
# revokedkeys /etc/ssh/krl/revoked_keys
```

### 6.2 验证用户证书认证

```bash
# 使用证书登录测试
ssh -i ~/.ssh/id_ed25519 -o "CertificateFile=~/.ssh/id_ed25519-cert.pub" user@server

# 查看服务端日志确认
journalctl -u sshd -n 10 | grep "Accepted certificate"
# 预期看到 "Accepted publickey for user from x.x.x.x ... ED25519-CERT"
```

### 6.3 验证主机证书

```bash
# 从客户端验证主机证书
ssh-keyscan -t ssh-ed25519-cert-v01@openssh.com server.example.com

# 或使用详细日志
ssh -v user@server.example.com 2>&1 | grep "Server host certificate"
# 预期输出: "debug1: Server host certificate: ..."
```

### 6.4 测试不同场景

```bash
# 场景 1：有效证书 + 有效 principal = 成功
ssh user@server.example.com && echo "✅ 场景 1 通过"

# 场景 2：证书不包含匹配的 principal = 失败
ssh -o "CertificateFile=/path/to/wrong-principal-cert.pub" user@server.example.com
# 预期: "Authentication refused"

# 场景 3：使用已撤销的证书 = 失败
# （需要在 KRL 中撤销后再试）
# 预期: "Authentication refused: revoked"

# 场景 4：使用过期证书 = 失败
# 预期: "Authentication refused: expired"
```

---

## 7. 自动化与集成

### 7.1 Ansible 部署示例

```yaml
---
# deploy-ssh-ca.yml
- name: 部署 SSH CA 服务端配置
  hosts: all
  become: yes
  vars:
    ca_pub_key: "{{ lookup('file', 'files/ca_user_key.pub') }}"
    host_cert: "{{ lookup('file', 'files/{{ inventory_hostname }}-cert.pub') }}"

  tasks:
    - name: 创建目录
      file:
        path: "{{ item }}"
        state: directory
        mode: 0755
      loop:
        - /etc/ssh/auth_principals
        - /etc/ssh/krl

    - name: 部署 CA 公钥
      copy:
        content: "{{ ca_pub_key }}"
        dest: /etc/ssh/ca_user_key.pub
        mode: 0644

    - name: 部署主机证书
      copy:
        content: "{{ host_cert }}"
        dest: /etc/ssh/ssh_host_ed25519_key-cert.pub
        mode: 0600

    - name: 配置 sshd_config
      lineinfile:
        path: /etc/ssh/sshd_config
        regexp: "^{{ item.key }}"
        line: "{{ item.key }} {{ item.value }}"
        state: present
      loop:
        - {key: "HostCertificate", value: "/etc/ssh/ssh_host_ed25519_key-cert.pub"}
        - {key: "TrustedUserCAKeys", value: "/etc/ssh/ca_user_key.pub"}
        - {key: "AuthorizedPrincipalsFile", value: "/etc/ssh/auth_principals/%u"}
        - {key: "PasswordAuthentication", value: "no"}
        - {key: "PubkeyAuthentication", value: "yes"}
        - {key: "LogLevel", value: "VERBOSE"}

    - name: 验证 sshd 配置
      command: sshd -t

    - name: 重载 sshd
      systemd:
        name: sshd
        state: reloaded
```

### 7.2 SaltStack 部署示例

```sls
# ssh_ca_server.sls
/etc/ssh/ca_user_key.pub:
  file.managed:
    - source: salt://ssh-ca/files/ca_user_key.pub
    - mode: 644

/etc/ssh/ssh_host_ed25519_key-cert.pub:
  file.managed:
    - source: salt://ssh-ca/files/hosts/{{ grains.id }}-cert.pub
    - mode: 600

/etc/ssh/ssh_known_hosts:
  file.append:
    - text: '@cert-authority *.example.com {{ salt.cp.get_file_str("salt://ssh-ca/files/host_ca.pub") }}'

sshd_config_ca:
  file.replace:
    - name: /etc/ssh/sshd_config
    - pattern: '^#?(HostCertificate|TrustedUserCAKeys|AuthorizedPrincipalsFile).*'
    - repl: |-
        HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
        TrustedUserCAKeys /etc/ssh/ca_user_key.pub
        AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u
    - require:
      - file: /etc/ssh/ca_user_key.pub

sshd_service:
  service.running:
    - name: sshd
    - reload: True
    - watch:
      - file: /etc/ssh/ca_user_key.pub
      - file: /etc/ssh/ssh_host_ed25519_key-cert.pub
```

---

## 8. 常见问题

### 8.1 "no matching key exchange method" 错误

```
问题: 客户端连接时提示 KEX 算法不匹配
原因: 客户端 OpenSSH 版本过旧
解决:
  # 服务端启用兼容算法（临时方案）
  echo "KexAlgorithms +diffie-hellman-group-exchange-sha256" >> /etc/ssh/sshd_config
  # 推荐：升级客户端 OpenSSH 版本
```

### 8.2 "Authentication refused: bad permissions" 错误

```
问题: SSH 拒绝认证
原因: 文件权限配置错误
检查:
  # CA 公钥权限
  ls -la /etc/ssh/ca_user_key.pub
  # 期望: -rw-r--r--  1 root root

  # 主机私钥权限
  ls -la /etc/ssh/ssh_host_ed25519_key
  # 期望: -rw-------  1 root root

  # 主机证书权限
  ls -la /etc/ssh/ssh_host_ed25519_key-cert.pub
  # 期望: -rw-------  1 root root

  # principal 目录权限
  ls -la /etc/ssh/auth_principals/
  # 期望: drwxr-xr-x  2 root root
```

### 8.3 重启 sshd 后用户连接中断

```bash
# 排查步骤
# 1. 检查 sshd 是否正常运行
systemctl is-active sshd

# 2. 检查端口监听
ss -tlnp | grep :22

# 3. 检查日志
journalctl -u sshd -n 20 --no-pager

# 4. 临时开启另一个 SSH 连接备用（如启用 telnet 或带外管理）
# 或者使用信号重启（不中断现有连接）
kill -SIGHUP $(cat /var/run/sshd.pid)
```

---

## 9. 安全基线检查

```bash
#!/bin/bash
# SSH 安全基线检查脚本
# 在每台服务器上运行，检查 sshd 配置是否符合 CA 安全规范

PASS=0
FAIL=0

check() {
    local desc="$1" status="$2"
    if [[ "$status" == "pass" ]]; then
        echo "✅ ${desc}"
        ((PASS++))
    else
        echo "❌ ${desc}"
        ((FAIL++))
    fi
}

echo "========== SSH CA 安全基线检查 =========="
echo ""

# 1. 检查 CA 相关配置
HAS_CA=$(sshd -T 2>/dev/null | grep -c "trustedusercakeys")
check "TrustedUserCAKeys 已配置" $([ "$HAS_CA" -gt 0 ] && echo "pass" || echo "fail")

# 2. 检查主机证书
HAS_CERT=$(sshd -T 2>/dev/null | grep -c "hostcertificate")
check "HostCertificate 已配置" $([ "$HAS_CERT" -gt 0 ] && echo "pass" || echo "fail")

# 3. 检查 AuthorizedPrincipalsFile 或 AuthorizedPrincipalsCommand
HAS_PRINC=$(sshd -T 2>/dev/null | grep -c "authorizedprincipals")
check "AuthorizedPrincipals 已配置" $([ "$HAS_PRINC" -gt 0 ] && echo "pass" || echo "fail")

# 4. 检查密码认证是否关闭
PWD_AUTH=$(sshd -T 2>/dev/null | grep "passwordauthentication" | awk '{print $2}')
check "密码认证已关闭" $([ "$PWD_AUTH" == "no" ] && echo "pass" || echo "fail")

# 5. 检查 root 登录
ROOT_LOGIN=$(sshd -T 2>/dev/null | grep "permitrootlogin" | awk '{print $2}')
check "Root 登录已限制" $([ "$ROOT_LOGIN" == "prohibit-password" ] || [ "$ROOT_LOGIN" == "no" ] && echo "pass" || echo "fail")

# 6. 检查日志级别
LOG_LEVEL=$(sshd -T 2>/dev/null | grep "loglevel" | awk '{print $2}')
check "日志级别为 VERBOSE" $([ "$LOG_LEVEL" == "VERBOSE" ] && echo "pass" || echo "fail")

# 7. 检查 CA 公钥文件
if [[ -f /etc/ssh/ca_user_key.pub ]]; then
    PERM=$(stat -c "%a" /etc/ssh/ca_user_key.pub)
    check "CA 公钥权限正确（644)" $([ "$PERM" == "644" ] && echo "pass" || echo "fail")
else
    check "CA 公钥文件存在" "fail"
fi

# 8. 检查 RevokedKeys
HAS_KRL=$(sshd -T 2>/dev/null | grep -c "revokedkeys")
check "KRL 已配置" $([ "$HAS_KRL" -gt 0 ] && echo "pass" || echo "fail")

echo ""
echo "========== 检查结果 =========="
echo "通过: ${PASS} / 失败: ${FAIL} / 总计: $((PASS + FAIL))"

if [[ "$FAIL" -gt 0 ]]; then
    echo "⚠️  存在 $FAIL 项不达标，请修复"
    exit 1
else
    echo "✅ 所有检查通过"
fi
```

---

## 10. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-ARCH.md](SPEC-ARCH.md) | 服务端在整体架构中的角色 |
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | CA 公钥的来源 |
| [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md) | 主机证书签发 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 与 principal 配合的用户证书 |
| [SPEC-CLIENT-CFG.md](SPEC-CLIENT-CFG.md) | 客户端的 ssh_config 配置 |
| [SPEC-REVOCATION.md](SPEC-REVOCATION.md) | KRL 撤销列表管理 |
