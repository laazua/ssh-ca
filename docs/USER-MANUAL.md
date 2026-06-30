# SSH CA 管理系统 - 使用手册

> **版本**: 1.0 | **适用系统**: Linux (OpenSSH 8.0+) | **技术栈**: Go + Vue + TypeScript

---

## 一、快速导航

| 如果你想做... | 直接看这里 |
|-------------|-----------|
| 第一次使用，搭建环境 | [二、环境准备](#二环境准备) |
| 初始化 CA | [三、初始化 CA](#三初始化-ca) |
| 给服务器发证书 | [四、管理主机与主机证书](#四管理主机与主机证书) |
| **续签主机证书** | **[4.7 续签主机证书](#47-续签主机证书)** |
| 给员工发证书 | [五、管理用户与用户证书](#五管理用户与用户证书) |
| **续签用户证书** | **[5.6 续签用户证书](#56-续签用户证书)** |
| 配置服务器使用 CA | [六、服务器端配置](#六服务器端配置) |
| 配置客户端使用证书 | [七、客户端配置](#七客户端配置) |
| 撤销证书 / **续签管理** | [八、证书撤销与管理](#八证书撤销与管理) |
| 常见问题排查 | [九、常见问题](#九常见问题) |

---

## 二、环境准备

### 2.1 启动系统

```bash
# 1. 进入项目目录
cd /opt/codes/ssh-ca

# 2. 编译前后端
make build

# 3. 初始化 CA（首次只需要做一次）
make init-ca

# 4. 启动服务
make start
# 后端服务: http://localhost:8443
# 前端页面: http://localhost:3000

# 如果希望指定端口
SSHCA_PORT=9090 make start
```

### 2.2 登录系统

打开浏览器访问 **http://localhost:3000**

```
默认登录账号:
  用户名: admin
  密码:   admin123

（可在 backend/config.yaml 中修改）
```

### 2.3 界面总览

登录后看到左侧导航栏，包含 6 个功能模块：

```
🔐 SSH CA 管理系统
├── 📊 仪表盘      — 系统概览、证书统计、最近活动
├── 🖥️ 主机管理    — 管理 SSH 服务器、签发/部署主机证书
├── 👥 用户管理    — 管理用户、签发用户证书
├── 🔑 证书管理    — 查看/撤销所有证书
├── ⚙️  CA 管理    — 查看 CA 状态、公钥、Principal 配置
└── 📋 审计日志    — 所有操作记录
```

---

## 三、初始化 CA

> **CA（Certificate Authority）** 是整个系统的信任根。CA 的私钥用于签名所有主机和用户证书。

### 3.1 在管理系统中初始化

如果使用 `make init-ca` 已初始化过，可在 **CA 管理** 页面查看状态：

![CA 管理页面示意]

```
CA 状态信息:
- 算法: ED25519
- 公钥指纹: SHA256:Y0VMkwo9wY1cROExKgopdVZSoUd5mONHgJxjNjFr2M4
- 证书文件: /opt/codes/ssh-ca/data/ca/intermediate_ca/intermediate_ca_key-cert.pub
- 已签发: 0 张证书
```

### 3.2 手动初始化（如果需要在服务器上直接操作）

```bash
# 生成 CA 密钥对
ssh-keygen -t ed25519 -f /etc/ssh/ca/intermediate_ca/intermediate_ca_key -N ""

# 查看 CA 公钥指纹（记录备用）
ssh-keygen -lf /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub

# 查看 CA 公钥内容（用于配置服务端）
cat /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub
```

### 3.3 查看 CA 公钥

在 **CA 管理 → 查看 CA 公钥** 中可以看到公钥指纹和内容。

> **💡 注意**: CA 公钥需要部署到所有 SSH 服务器上（后面会讲到）。

---

## 四、管理主机与主机证书

> 主机证书让 SSH 客户端能验证服务器的真实性，消除 "Host Key Verification" 提示。

### 4.1 添加主机

**路径**: 主机管理 → 添加主机

```
填写内容:
┌──────────────────────────────────────┐
│  主机名称 *    web01                  │
│  IP 地址 *     10.0.1.50             │
│  SSH 端口      22                     │
│  主机名        web01.example.com      │
│  SSH 用户      root                   │
│  操作系统      Linux                  │
│  标签          web,生产               │
│  备注          前端 Web 服务器         │
└──────────────────────────────────────┘
```

或者通过 API 添加：

```bash
curl -X POST http://localhost:8443/api/v1/hosts \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "web01",
    "ip": "10.0.1.50",
    "ssh_port": 22,
    "hostname": "web01.example.com",
    "ssh_user": "root",
    "os_type": "linux"
  }'
```

### 4.2 探测主机

添加主机后，点击 **探测** 按钮。系统会通过 SSH 连接目标服务器，自动获取：

- 主机名
- 操作系统类型和版本
- SSH 版本
- **主机公钥**（用于签发证书的关键信息）
- 是否已有主机证书

```
探测成功 ✅:
  主机名: web01.example.com
  系统: Linux Rocky 9.4
  SSH 版本: OpenSSH_8.7
  主机公钥: ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
  已有证书: 否
```

> **⚠️ 探测需要在主机列表配置了 SSH 用户**（一般为 root 或有 sudo 权限的用户）。

### 4.3 签发主机证书

探测获取到主机公钥后，点击 **签发证书**：

```
签发参数:
- 主机名: web01.example.com
- Principal: web01.example.com,web01,10.0.1.50
- 有效期: 365 天
```

系统调用 CA 私钥为主机签名，生成证书：

```
签发成功 ✅
证书内容:
ssh-ed25519-cert-v01@openssh.com AAAAHHNzaC1yc2EtY2VydC12MDFAb3Bl...

主机名/Principal: web01.example.com,web01,10.0.1.50
```

### 4.4 部署证书到目标服务器

点击 **部署**，系统会自动：

1. **复制 CA 公钥**到 `/etc/ssh/ca_user_key.pub`
2. **复制主机证书**到 `/etc/ssh/ssh_host_ed25519_key-cert.pub`
3. **修改 sshd_config** 添加 CA 相关配置
4. **验证配置** (`sshd -t`)
5. **重新加载 sshd**

```
部署完成 ✅
  ✓ CA 公钥已部署
  ✓ 主机证书已部署
  ✓ sshd 配置已更新
  ✓ sshd 服务已重载
```

### 4.5 验证主机证书

部署完成后，从任意客户端验证：

```bash
# 在客户端配置信任 CA
echo '@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...' >> ~/.ssh/known_hosts

# 连接测试（不会出现主机确认提示）
ssh root@web01.example.com
# ✅ 直接进入认证阶段，无交互提示

# 查看连接细节
ssh -v root@web01.example.com 2>&1 | grep "Host certificate"
# debug1: Server host certificate: ssh-ed25519-cert-v01@openssh.com ...
# debug1: Host 'web01.example.com' is known and matches the cert-authority.
```

### 4.6 检查主机配置状态

点击 **检查** 查看远程主机的 CA 配置状态：

```
检查结果:
  ✅ 在线
  ✅ CA 公钥: 已部署
  ✅ 主机证书: 已部署
  ✅ sshd 配置: 已配置
  ❌ KRL: 未配置（可选）
```

### 4.7 续签主机证书

> 主机证书临近过期时，可以通过"续签证书"一键完成重新签发和自动部署，无需重新探测和手动部署。

**前置条件**：
- 主机已有活跃证书（`has_cert=true`）
- 主机在线且 SSH 可达（续签前自动进行连通性检查）

**路径**：主机管理 → 操作列 → **续签证书**

```
续签对话框:
┌──────────────────────────────────────────────┐
│  ℹ️ 将续签 web01 (10.0.1.50) 的证书并自动部署 │
│                                              │
│  有效期（天）              [365]              │
│  撤销旧证书              [OFF]               │
│  自动部署                [ON]                │
│    ├─ 部署 CA 公钥       [ON]                │
│    └─ 配置 sshd          [ON]                │
│                                              │
│          [取消]     [确认续签]                 │
└──────────────────────────────────────────────┘
```

**参数说明**：

| 参数 | 说明 | 默认值 |
|------|------|--------|
| 有效期（天） | 新证书的有效天数 | 365 |
| 撤销旧证书 | 开启后立即将原证书加入 KRL 撤销列表 | 关闭 |
| 自动部署 | 签发后自动通过 SSH 推送到目标主机 | 开启 |
| 部署 CA 公钥 | 同步部署 CA 公钥到 `/etc/ssh/ca_user_key.pub` | 开启 |
| 配置 sshd | 同步配置 sshd_config（HostCertificate、TrustedUserCAKeys 等） | 开启 |

**续签流程**：

```
1. 连通性检查 → SSH 连接目标主机，确认在线（否则拒绝操作）
2. 签发新证书 → 调用 CA 重新签名，保留原有 Principal
3. 保存记录   → 写入 certificates 表，更新 host.cert_serial
4. 自动部署   → 部署新证书 + 可选 CA 公钥 + 可选 sshd 配置
5. 审计记录   → 操作写入审计日志
```

**续签成功**：

```
✅ 证书续签并部署成功！
  - 新序列号: 1203489374590001234
  - Key ID: host-web01-20260630
  - 有效期: 365 天
  - 部署状态: 已部署
```

> **注意**：旧证书默认保留（不撤销），正在使用旧证书的 SSH 连接不会中断。
> 旧证书将在原有效期到达后自然过期，新旧证书在重叠期内均有效。

通过 API 续签：

```bash
curl -X POST http://localhost:8443/api/v1/hosts/1/renew-cert \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "validity_days": 365,
    "revoke_old": false,
    "deploy": true,
    "deploy_ca": true,
    "deploy_sshd_config": true
  }'
```

---

## 五、管理用户与用户证书

> 用户证书让用户只需一个 CA 签名的证书就能登录所有受信任的服务器，无需在每台服务器上部署公钥。

### 5.1 添加用户

**路径**: 用户管理 → 添加用户

```
填写内容:
┌──────────────────────────────────────┐
│  用户名 *     zhangsan                │
│  显示名       张三                     │
│  邮箱         zhangsan@example.com    │
│  角色         普通用户                 │
│  密码 *       ********                │
└──────────────────────────────────────┘
```

角色说明:
| 角色 | 权限 |
|------|------|
| 管理员 (admin) | 系统全部功能 |
| 普通用户 (user) | 查看和管理自己的证书 |
| 审计员 (auditor) | 仅查看审计日志 |

### 5.2 用户上传公钥

用户在自己的机器上生成密钥对：

```bash
# 在用户自己的电脑上执行
ssh-keygen -t ed25519 -C "zhangsan@example.com"

# 查看公钥内容（提供给管理员）
cat ~/.ssh/id_ed25519.pub
# ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... zhangsan@example.com
```

管理员在 **用户管理 → 编辑 → 公钥** 中填入用户公钥。

### 5.3 签发用户证书

在用户列表点击 **签发证书**：

```
签发参数:
  Principal:    zhangsan,developer     ← 控制用户可以登录哪些账号
  有效期(天):   30                     ← 建议短有效期
  源 IP 限制:   10.0.0.0/8            ← 可选，限制登录源
```

**Principal 说明**（关键概念）:

```
证书中的 principal 相当于"身份标签"。
服务端通过 principal 判断是否允许登录。

示例:
  "zhangsan,developer"
  表示用户 zhangsan 可以:
  - 以 zhangsan 身份登录（需要服务端授权 zhangsan）
  - 以 developer 身份登录（需要服务端授权 developer）
```

### 5.4 用户使用证书登录

用户将证书保存到本地：

```bash
# 保存证书
# 将管理员返回的证书内容保存到 ~/.ssh/id_ed25519-cert.pub

# 方法一：ssh 自动加载（推荐）
# 证书名为 id_ed25519-cert.pub 时 ssh 自动识别
ssh zhangsan@web01.example.com

# 方法二：明确指定证书
ssh -i ~/.ssh/id_ed25519 -o "CertificateFile=~/.ssh/id_ed25519-cert.pub" zhangsan@web01.example.com

# 查看证书信息
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub
```

### 5.5 配置服务器为用户授权 principal

在服务器上创建 principal 文件：

```bash
# 在目标服务器上执行
# 告诉 sshd：用户 zhangsan 可以使用哪些 principal 登录

cat > /etc/ssh/auth_principals/zhangsan << 'EOF'
zhangsan
developer
devops
EOF

chmod 644 /etc/ssh/auth_principals/zhangsan
```

也可以在管理系统 **CA 管理 → 查看 Principal 配置** 中查看配置内容。

### 5.6 续签用户证书

> 用户证书通常有效期较短（7~30 天），续签功能让用户可以快速延长证书有效期，无需重新输入公钥和 Principal。

**前置条件**：
- 用户已有活跃证书（已签发过且未过期）
- 用户公钥仍然有效

**路径**：用户管理 → 操作列 → **续签证书**

```
续签对话框:
┌──────────────────────────────────────┐
│  用户         [zhangsan]             │
│  有效期（天）  [30]                   │
│  撤销旧证书   [OFF]                   │
│                                      │
│      [取消]     [确认续签]             │
└──────────────────────────────────────┘
```

续签成功后，对话框内展示新证书内容，可直接复制或部署到主机：

```
✅ 证书续签成功！

证书内容:
ssh-ed25519-cert-v01@openssh.com AAAAHHNzaC...

[复制证书内容]  [部署到主机]
```

通过 API 续签：

```bash
curl -X POST http://localhost:8443/api/v1/ssh-users/1/renew-cert \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "validity_days": 30,
    "revoke_old": false
  }'
```

> **建议**：用户证书有效期短（推荐 14 天），可以结合自动化脚本定期续签。
> 如果勾选"撤销旧证书"，旧证书将立即加入 KRL 撤销列表。

---

## 六、服务器端配置

> 这是让服务器"信任 CA"的关键步骤。每台 SSH 服务器都需要配置。

### 6.1 自动部署（通过管理系统）

在 **主机管理 → 部署** 即可一键完成，包含：

| 配置项 | 文件路径 | 作用 |
|--------|---------|------|
| CA 公钥 | `/etc/ssh/ca_user_key.pub` | 信任此 CA 签发的用户证书 |
| 主机证书 | `/etc/ssh/ssh_host_ed25519_key-cert.pub` | 向客户端证明服务器身份 |
| sshd 配置 | `/etc/ssh/sshd_config` | CA 认证相关参数 |

### 6.2 手动配置（如果需要在服务器上直接操作）

```bash
# 1. 部署 CA 公钥
cat > /etc/ssh/ca_user_key.pub << 'EOF'
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... (从管理系统复制)
EOF
chmod 644 /etc/ssh/ca_user_key.pub

# 2. 部署主机证书
cp host-cert.pub /etc/ssh/ssh_host_ed25519_key-cert.pub
chmod 600 /etc/ssh/ssh_host_ed25519_key-cert.pub

# 3. 配置 sshd
cat >> /etc/ssh/sshd_config << 'EOF'

# SSH CA 认证
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
TrustedUserCAKeys /etc/ssh/ca_user_key.pub
AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u
PasswordAuthentication no
PubkeyAuthentication yes
LogLevel VERBOSE
EOF

# 4. 创建 principal 目录
mkdir -p /etc/ssh/auth_principals

# 5. 为用户创建 principal 授权
cat > /etc/ssh/auth_principals/zhangsan << 'EOF'
zhangsan
devops
EOF

# 6. 验证并重载 sshd
sshd -t && systemctl reload sshd
```

### 6.3 验证服务端配置

```bash
# 查看当前生效的 CA 配置
sshd -T | grep -E "(trustedusercakeys|hostcertificate|authorizedprincipals)"

# 预期输出:
# trustedusercakeys /etc/ssh/ca_user_key.pub
# hostcertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
# authorizedprincipalsfile /etc/ssh/auth_principals/%u
```

---

## 七、客户端配置

### 7.1 配置主机证书信任（消除首次连接提示）

```bash
# 在客户端 ~/.ssh/known_hosts 或 /etc/ssh/ssh_config 中添加

# 来自 "CA 管理 → 查看 CA 公钥"
echo '@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...' >> ~/.ssh/known_hosts

# 现在连接服务器不再有确认提示
ssh root@web01.example.com
# 不再出现 "The authenticity of host ... can't be established"
```

### 7.2 配置用户证书自动加载

```bash
# ~/.ssh/config
Host *.example.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    # 如果证书名为 id_ed25519-cert.pub，ssh 会自动加载
    # 否则使用 CertificateFile 指定
    CertificateFile ~/.ssh/id_ed25519-cert.pub
```

### 7.3 通过堡垒机连接

```bash
# ~/.ssh/config
Host bastion
    HostName bastion.example.com
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519

Host 10.* 172.*
    User zhangsan
    IdentityFile ~/.ssh/id_ed25519
    ProxyJump bastion
```

---

## 八、证书撤销与管理

### 8.1 撤销证书

**路径**: 证书管理 → 找到目标证书 → 撤销

```
撤销原因（可选）:
  员工离职
  密钥泄露
  角色变更
  设备丢失
```

### 8.2 查看和管理 KRL

在 **CA 管理** 页面可以查看 KRL（密钥撤销列表）内容。

### 8.3 证书续签

管理系统提供三种续签入口，均仅限管理员操作：

| 入口位置 | 端点 | 说明 |
|---------|------|------|
| 证书管理 → 详情 → **续签** | `POST /api/v1/certs/:id/renew` | 通用续签，自动判断主机/用户类型 |
| 主机管理 → 操作列 → **续签证书** | `POST /api/v1/hosts/:id/renew-cert` | 主机续签 + 自动部署 |
| 用户管理 → 操作列 → **续签证书** | `POST /api/v1/ssh-users/:id/renew-cert` | 用户续签 |

续签的核心逻辑：
1. 查找原证书关联的主机/用户，获取当前最新公钥（**不是原证书中的公钥**）
2. 继承原证书的 Principal 配置
3. 使用 CA 重新签名，生成新的序列号
4. 创建新证书记录并更新主机关联字段
5. 可选：撤销旧证书

> **注意**：续签使用的是关联主机/用户的 **当前公钥**，而非原证书签发时的公钥。
> 如果主机重新探测或用户更新了公钥，续签时会使用最新的公钥。

### 8.4 证书生命周期

```
签 发  →  使 用  →  即将过期  →  续 签  →  延长期限
  │                       │
  ├── 撤 销 ←──────────────┤  (密钥泄露/离职)
  │                        │
  └── 自动过期 ←───────────┘  (不续签则到期失效)
```

**建议证书有效期**:
- 主机证书: 180~365 天
- 用户证书: 7~30 天（推荐 14 天）

**续签时机建议**:
- 主机证书: 到期前 30 天续签
- 用户证书: 到期前 3~5 天续签（有效期短，可配合自动化）

### 8.6 审计日志

**路径**: 审计日志

记录所有操作，包括：

| 操作 | 记录内容 |
|------|---------|
| 登录 | 用户名、时间、IP |
| 添加主机 | 主机名、IP、操作人 |
| 签发证书 | 目标、类型、序列号、有效期 |
| **续签证书** | **原证书序列号、新证书序列号、目标、有效期、部署情况** |
| 部署证书 | 目标主机、部署结果 |
| 撤销证书 | 证书序列号、原因、操作人 |

---

## 九、常见问题

### 9.1 登录报错 "用户名或密码错误"

```
可能原因:
  - 管理员密码与 config.yaml 不一致

解决方法:
  1. 停止服务
  2. 删除数据库: rm -f data/ca/sshca.db
  3. 修改 config.yaml 中的密码
  4. 重启服务
```

### 9.2 主机探测失败

```
可能原因:
  - 主机 SSH 端口不是默认的 22
  - SSH 用户没有配置
  - 防火墙阻止了连接
  - SSH 密钥认证失败

解决方法:
  1. 确认主机 IP 和端口正确
  2. 在主机编辑中配置 SSH 用户
  3. 确保管理机能 SSH 到目标主机
```

### 9.3 证书签发失败

```
可能原因:
  - 主机公钥为空（未探测或探测失败）
  - 用户未上传公钥
  - CA 私钥不存在（未初始化）

解决方法:
  1. 主机: 先探测获取公钥
  2. 用户: 在编辑中上传公钥
  3. 运行 make init-ca 初始化 CA
```

### 9.4 部署证书失败

```
可能原因:
  - 目标服务器 SSH 连接失败
  - sshd 配置验证未通过
  - 目标服务器权限不足

解决方法:
  1. 先探测确认能连接
  2. 点击 "检查" 查看当前状态
  3. 手动登录服务器排查 sshd 配置
```

### 9.5 登录服务器提示 "Permission denied"

```
排查步骤:
  1. 确认证书未过期:
     ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Valid"

  2. 确认服务器信任了正确的 CA:
     检查 /etc/ssh/ca_user_key.pub 内容

  3. 确认 principal 授权:
     检查 /etc/ssh/auth_principals/<用户名>
     证书中的 principal 必须在此文件中

  4. 查看服务端日志:
     journalctl -u sshd -n 20 | grep "Failed"
```

### 9.6 修改配置

```
配置文件位置: backend/config.yaml

修改后需要重启服务:
  make server     # 仅后端
  make start      # 前后端一起
```

---

## 十、完整流程示例

### 场景：公司新入职一名运维工程师

```
1. 管理员操作:
   ├── 用户管理 → 添加用户 (zhangsan)
   ├── 用户管理 → 编辑 → 填入公钥
   └── 用户管理 → 签发证书 (principal: zhangsan,devops)

2. 服务器配置（已有主机，首次配置）:
   ├── 主机管理 → 添加主机
   ├── 主机管理 → 探测
   ├── 主机管理 → 签发证书
   └── 主机管理 → 部署（一键完成）

3. 员工拿到证书后:
   ├── 保存到 ~/.ssh/id_ed25519-cert.pub
   ├── 配置 ~/.ssh/config
   └── 直接 ssh zhangsan@server 登录
```

### 场景：证书即将过期需要续签

```
主机证书续签:
  主机管理 → 续签证书 → 设置有效期 → 确认
  ├── 系统自动 SSH 检查主机连通性
  ├── 重新签发主机证书
  └── 自动部署新证书 + CA + sshd 配置到远程主机

用户证书续签:
  用户管理 → 续签证书 → 设置有效期 → 确认
  ├── 重新签发用户证书
  └── 展示新证书内容，用户复制到本地

通用续签:
  证书管理 → 查看详情 → 续签
  ├── 自动识别主机/用户类型
  └── 仅签发不涉及部署操作
```

### 名词解释

| 术语 | 说明 |
|------|------|
| **CA** | 证书颁发机构，负责签名和撤销证书 |
| **证书** | CA 签名的数字身份证明，包含公钥、身份、有效期 |
| **Principal** | 证书中的"身份标签"，服务端用它判断权限 |
| **KRL** | 密钥撤销列表，记录已撤销的证书 |
| **探测** | 系统通过 SSH 连接主机并获取信息 |
| **部署** | 将证书和配置下发到目标服务器 |

---

## 十一、API 参考（给开发者）

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/v1/login` | 登录获取 Token |
| `GET` | `/api/v1/health` | 健康检查 |
| `GET` | `/api/v1/dashboard/overview` | 仪表盘概览 |
| `GET/POST/PUT/DELETE` | `/api/v1/hosts` | 主机 CRUD |
| `GET` | `/api/v1/hosts/:id/probe` | 探测主机 |
| `POST` | `/api/v1/hosts/:id/sign-cert` | 签发主机证书 |
| `POST` | `/api/v1/hosts/:id/renew-cert` | **续签主机证书（含自动部署）** |
| `POST` | `/api/v1/hosts/:id/deploy-cert` | 部署证书到主机 |
| `GET` | `/api/v1/hosts/:id/check-config` | 检查主机配置 |
| `GET/POST/PUT` | `/api/v1/users` | 用户 CRUD |
| `POST` | `/api/v1/users/:id/sign-cert` | 签发用户证书 |
| `POST` | `/api/v1/users/:id/renew-cert` | **续签用户证书** |
| `GET` | `/api/v1/certs` | 证书列表 |
| `POST` | `/api/v1/certs/:id/revoke` | 撤销证书 |
| `POST` | `/api/v1/certs/:id/renew` | **通用续签证书** |
| `GET` | `/api/v1/ca/status` | CA 状态 |
| `GET` | `/api/v1/audit/logs` | 审计日志 |

所有 API 需要在 Header 中携带 Token:

```
Authorization: Bearer <你的Token>
```
