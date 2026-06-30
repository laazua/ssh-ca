# SPEC-CLIENT-CFG: SSH 客户端配置规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P1

---

## 1. 概述

### 1.1 目标
配置 SSH 客户端以无缝使用 CA 证书进行认证——包括信任服务器主机证书、自动加载用户证书、以及常见场景的配置模板。

### 1.2 前置条件
- 用户已获得由 CA 签发的个人证书（参考 [SPEC-USER-CERT.md](SPEC-USER-CERT.md)）
- SSH 客户端已安装（OpenSSH 8.0+）
- 客户端操作系统：Linux / macOS / WSL

---

## 2. 主机证书信任配置

### 2.1 全局配置（所有用户生效）

```bash
# /etc/ssh/ssh_config 或 /etc/ssh/ssh_config.d/99-ca.conf

# 信任指定域名的所有服务器主机证书
# 语法: @cert-authority <域名模式> <CA主机证书公钥>
@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...  # Host CA 公钥
@cert-authority *.internal.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
```

### 2.2 用户配置

```bash
# ~/.ssh/known_hosts 或 ~/.ssh/known_hosts.d/ca-hosts

# 配置信任的主机 CA
@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
@cert-authority 192.168.* ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
@cert-authority 10.* ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
```

### 2.3 验证主机证书信任

```bash
# 连接时，如果主机证书有效则自动信任
ssh -v user@server.example.com 2>&1 | grep "Host certificate"

# 预期输出:
# debug1: Server host certificate: ssh-ed25519-cert-v01@openssh.com ...
# debug1: Host 'server.example.com' is known and matches the cert-authority.
# debug1: Found CA key in known_hosts: ...
```

### 2.4 严格主机密钥检查

```bash
# 在 ~/.ssh/config 中启用严格检查
echo "StrictHostKeyChecking yes" >> ~/.ssh/config

# 连接测试（如果主机证书有效，不会出现交互式确认）
ssh user@server.example.com
# ✅ 自动通过，无 "Are you sure you want to continue connecting" 提示

# 测试证书无效时的行为
ssh user@fake-server.example.com 2>&1 | grep -c "Host certificate verification failed"
# 预期: 1（证书无效时拒绝连接）
```

---

## 3. 用户证书配置

### 3.1 基本配置

```bash
# ~/.ssh/config

# 全局设置
Host *
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    # 注意：OpenSSH 会自动加载与私钥同名的证书
    # 即 id_ed25519 → 自动加载 id_ed25519-cert.pub
    # 因此这行通常可以省略
```

### 3.2 自动证书加载命名规则

OpenSSH 客户端会自动查找并加载与私钥文件名匹配的证书：

```bash
# 私钥文件 → 自动加载的证书文件（如果存在）
~/.ssh/id_ed25519            → ~/.ssh/id_ed25519-cert.pub     ✅ 自动
~/.ssh/id_rsa                → ~/.ssh/id_rsa-cert.pub         ✅ 自动
~/.ssh/my_deploy_key         → ~/.ssh/my_deploy_key-cert.pub  ✅ 自动
~/.ssh/company_key           → ~/.ssh/company_key-cert.pub    ✅ 自动
```

### 3.3 多证书配置（多环境）

```bash
# ~/.ssh/config

# 默认配置 - 工作环境
Host *.example.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/ed25519-cert.pub
    StrictHostKeyChecking yes

# 个人环境
Host *.personal.com
    User zhang
    IdentityFile ~/.ssh/personal_ed25519
    CertificateFile ~/.ssh/personal_ed25519-cert.pub

# 生产环境 - 使用独立证书
Host prod-*
    User zhangsan
    IdentityFile ~/.ssh/prod_ed25519
    CertificateFile ~/.ssh/prod_ed25519-cert.pub
    ProxyJump bastion.example.com
    ForwardAgent no

# 堡垒机/Jump Server
Host bastion
    HostName bastion.example.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    LocalForward 3306 db.internal:3306  # 数据库隧道

# 通过堡垒机连接内部服务器
Host *.internal.example.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    ProxyJump bastion
```

---

## 4. 完整 SSH 配置模板

### 4.1 Linux 用户完整配置

```bash
# ~/.ssh/config
# SSH CA 认证完整配置

# ===== 全局默认设置 =====
Host *
    # 算法优先级
    HostKeyAlgorithms +ssh-ed25519-cert-v01@openssh.com
    PubkeyAcceptedAlgorithms +ssh-ed25519-cert-v01@openssh.com

    # 使用公钥认证
    PreferredAuthentications publickey

    # 加密算法（优先使用安全的）
    Ciphers chacha20-poly1305@openssh.com,aes256-gcm@openssh.com

    # 日志（用于调试，可设为 QUIET）
    LogLevel INFO

    # 压缩
    Compression no

    # 保持连接存活
    ServerAliveInterval 60
    ServerAliveCountMax 3

# ===== 公司工作环境 =====
Host *.company.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    StrictHostKeyChecking yes
    UserKnownHostsFile ~/.ssh/known_hosts

# ===== 开发环境 =====
Host dev-*
    HostName %h.dev.company.com
    User devops
    Port 2222
    IdentityFile ~/.ssh/dev_key

# ===== GitHub =====
Host github.com
    User git
    IdentityFile ~/.ssh/github_ed25519
    # GitHub 不支持证书，所以此处不用 CertificateFile

# ===== GitLab =====
Host gitlab.company.com
    User git
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
```

### 4.2 macOS 用户配置

```bash
# ~/.ssh/config（macOS 额外注意事项）

Host *
    # macOS 使用系统 Keychain 管理私钥密码
    UseKeychain yes
    AddKeysToAgent yes

    # 算法优先级（macOS 自带 OpenSSH 通常已支持）
    HostKeyAlgorithms +ssh-ed25519-cert-v01@openssh.com
    PubkeyAcceptedAlgorithms +ssh-ed25519-cert-v01@openssh.com

Host *.company.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
```

---

## 5. SSH Agent 配置

### 5.1 使用 SSH Agent 管理私钥

```bash
# 启动 SSH Agent
eval "$(ssh-agent -s)"

# 添加私钥（Agent 自动加载对应证书）
ssh-add ~/.ssh/id_ed25519

# 查看已加载的密钥
ssh-add -l

# 查看已加载的密钥和证书详细信息
ssh-add -L
```

### 5.2 自动加载 SSH Agent

在 `~/.bashrc` 或 `~/.zshrc` 中添加：

```bash
# SSH Agent 自动启动
SSH_ENV="$HOME/.ssh/agent-env"

function start_agent {
    /usr/bin/ssh-agent | sed 's/^echo/#echo/' > "${SSH_ENV}"
    chmod 600 "${SSH_ENV}"
    . "${SSH_ENV}" > /dev/null
    /usr/bin/ssh-add
}

# 启动 Agent 并加载密钥
if [ -f "${SSH_ENV}" ]; then
    . "${SSH_ENV}" > /dev/null
    ps -ef | grep "${SSH_AGENT_PID}" | grep -v grep | grep ssh-agent > /dev/null || {
        start_agent
    }
else
    start_agent
fi

# SSH CA 快捷命令
alias ssh-cert-info='ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub 2>/dev/null || echo "证书文件不存在"'
alias ssh-cert-renew='echo "请联系 CA 管理员更新证书"'
```

### 5.3 证书信息快捷查看

```bash
# 添加到 ~/.bashrc 或 ~/.zshrc 的实用函数
ssl-cert-check() {
    local cert_file="${1:-$HOME/.ssh/id_ed25519-cert.pub}"

    if [[ ! -f "$cert_file" ]]; then
        echo "❌ 证书文件不存在: $cert_file"
        return 1
    fi

    echo "📜 证书文件: $cert_file"
    echo "═══════════════════════"
    ssh-keygen -L -f "$cert_file" | head -12

    # 检查是否过期
    local expiry=$(ssh-keygen -L -f "$cert_file" | grep "Valid:" | awk -F'to ' '{print $2}')
    if [[ -n "$expiry" ]]; then
        local expiry_epoch=$(date -d "$expiry" +%s 2>/dev/null)
        local now_epoch=$(date +%s)
        local remaining=$(( (expiry_epoch - now_epoch) / 86400 ))
        if [[ $remaining -gt 0 ]]; then
            echo "⏳ 剩余有效期: ${remaining} 天"
        else
            echo "❌ 证书已过期!"
        fi
    fi
}
```

---

## 6. 常见场景配置

### 6.1 通过堡垒机连接内网

```bash
# ~/.ssh/config

# 堡垒机（外网可达，使用证书认证）
Host bastion
    HostName bastion.company.com
    User zhangsan
    Port 22
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    # 堡垒机开启代理转发
    ForwardAgent yes

# 内网服务器（通过堡垒机跳转）
Host 10.* 172.* 192.168.*
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    CertificateFile ~/.ssh/id_ed25519-cert.pub
    ProxyJump bastion
    # 内网不再需要代理转发
    ForwardAgent no

# 单行连接示例
# ssh -J zhangsan@bastion.company.com zhangsan@10.0.1.50
```

### 6.2 证书轮换

```bash
#!/bin/bash
# 证书轮换脚本
# CA 管理员重新签发证书后执行

CERT_DIR="$HOME/.ssh"
OLD_CERT="${CERT_DIR}/id_ed25519-cert.pub"
NEW_CERT="${CERT_DIR}/id_ed25519-cert.pub.new"

if [[ -f "$NEW_CERT" ]]; then
    # 备份旧证书
    cp "$OLD_CERT" "${OLD_CERT}.$(date +%Y%m%d).bak"
    # 替换为新证书
    mv "$NEW_CERT" "$OLD_CERT"
    chmod 644 "$OLD_CERT"

    echo "✅ 证书已更新"

    # 验证新证书
    ssh-keygen -L -f "$OLD_CERT" | grep "Valid:"
else
    echo "❌ 未找到新证书文件: $NEW_CERT"
    echo "请从 CA 管理员获取新证书并保存为 ${NEW_CERT}"
fi
```

### 6.3 多操作系统兼容

```bash
# ~/.ssh/config（跨平台）

Host *
    # Linux/macOS 通用
    IdentityFile ~/.ssh/id_ed25519

    # Windows (Git Bash / WSL)
    # IdentityFile /c/Users/zhangsan/.ssh/id_ed25519

    # macOS Keychain 集成
    # UseKeychain yes
```

---

## 7. 验证方法

### 7.1 验证客户端配置

```bash
# 查看当前连接使用的配置
ssh -G user@server.example.com | grep -E "(identityfile|certificatefile|user|hostname)"

# 预期输出显示正确的身份文件和证书路径
```

### 7.2 验证主机证书信任

```bash
# 连接时，观察是否跳过手动确认
ssh -o "StrictHostKeyChecking=yes" user@server.example.com

# 如果配置正确，不会出现 "The authenticity of host ... can't be established" 提示
# 而是直接进入认证阶段
```

### 7.3 验证用户证书认证

```bash
# 使用 ssh -v 查看连接细节
ssh -v user@server.example.com 2>&1 | grep -E "(Offering public key|Accepted certificate|Authenticated)"

# 预期输出包含:
# debug1: Offering public key: /home/user/.ssh/id_ed25519 ED25519-CERT ...
# debug1: Authentication succeeded (publickey).
# debug1: Accepted certificate ID "user-zhangsan-20260629" ...
```

### 7.4 完整连接测试

```bash
#!/bin/bash
# 客户端连接测试脚本

SERVERS=(
    "web01.example.com"
    "db01.example.com"
    "bastion.example.com"
)

echo "========== SSH CA 连接测试 =========="

for server in "${SERVERS[@]}"; do
    echo -n "测试 ${server} ... "
    if ssh -o "ConnectTimeout=5" -o "BatchMode=yes" "user@${server}" "echo ok" 2>/dev/null; then
        echo "✅ 连接成功"
    else
        echo "❌ 连接失败"
    fi
done
```

---

## 8. 常见问题

### 8.1 "Permission denied (publickey)"

```
问题: 权限被拒绝
原因排查:
  1. 确认证书未过期:
     ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Valid"

  2. 确认证书与私钥匹配:
     ssh-keygen -y -f ~/.ssh/id_ed25519 | diff - ~/.ssh/id_ed25519-cert.pub
     # 提取的公钥应匹配证书中的 key 部分

  3. 确认服务端信任 CA:
     ssh -v user@server 2>&1 | grep "trusted CA keys"
     # 应该看到 "debug1: Found trusted CA keys from ..."

  4. 使用 -i 明确指定私钥和证书:
     ssh -i ~/.ssh/id_ed25519 -o "CertificateFile=~/.ssh/id_ed25519-cert.pub" user@server
```

### 8.2 "no matching host key type found"

```
问题: 主机密钥类型不匹配
原因: 客户端默认不支持证书类型
解决:
  # 在 ~/.ssh/config 中添加:
  Host *
      HostKeyAlgorithms +ssh-ed25519-cert-v01@openssh.com

  # 或升级 OpenSSH:
  ssh -V  # 需要 8.0+
```

### 8.3 "Certificate invalid: name is not a listed principal"

```
问题: 证书 principal 不匹配
原因: 证书中的 principal 与服务端授权的不一致
解决:
  1. 查看证书中的 principal:
     ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Principals"
  2. 查看服务端授权:
     # 需要联系管理员确认 AuthorizedPrincipalsFile 配置
  3. 联系管理员重新签发包含正确 principal 的证书
```

### 8.4 连接速度慢

```
问题: SSH 连接建立慢（超过 2 秒）
原因: 通常是 DNS 反向查询或 GSSAPI 超时
解决:
  # 在 ~/.ssh/config 中添加:
  Host *
      GSSAPIAuthentication no
      GSSAPIKeyExchange no
      GSSAPIDelegateCredentials no
      UseDNS no
      IPQoS throughput
```

---

## 9. 安全注意事项

1. **私钥密码保护**——始终为私钥设置强密码，不要使用无密码私钥
2. **证书文件权限**——`chmod 600 ~/.ssh/id_ed25519-cert.pub`
3. **不共享证书**——每个用户有自己的证书，不可混用
4. **定期检查证书状态**——使用 `ssh-keygen -L -f cert.pub` 查看有效期
5. **及时更新证书**——在证书过期前联系管理员续期
6. **不用 root 操作**——避免在 root 下配置和使用 SSH 证书
7. **known_hosts 管理**——定期清理旧的 known_hosts 条目
8. **SSH Agent 注意**——不要随意将 SSH Agent socket 暴露给不受信任的进程

---

## 10. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | CA 搭建是签发证书的基础 |
| [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md) | 主机证书签发流程 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 用户证书签发流程 |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | 服务端配置（反向配合）|
| [SPEC-AUTOMATION.md](SPEC-AUTOMATION.md) | 客户端自动化配置 |
