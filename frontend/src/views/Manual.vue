<template>
  <div class="manual-page">
    <!-- 左侧 TOC 导航 -->
    <aside class="manual-toc" :class="{ collapsed: tocCollapsed }">
      <div class="toc-header">
        <span class="toc-title">📖 目录</span>
        <el-button link size="small" @click="tocCollapsed = !tocCollapsed" class="toc-toggle">
          {{ tocCollapsed ? '展开' : '收起' }}
        </el-button>
      </div>
      <div class="toc-items" v-show="!tocCollapsed">
        <div
          v-for="item in tocItems"
          :key="item.id"
          :class="['toc-item', { active: activeSection === item.id }]"
          @click="scrollTo(item.id)"
        >
          {{ item.label }}
        </div>
      </div>
    </aside>

    <!-- 右侧内容区 -->
    <div class="manual-content">
      <!-- ========== 第1章：系统简介 ========== -->
      <section id="section-1" class="manual-section" ref="sectionRefs" data-index="section-1">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">1. 系统简介</h2>
          <el-divider />

          <h3>什么是 SSH CA？</h3>
          <p>
            SSH CA（Certificate Authority，证书颁发机构）是一种替代传统 SSH 密码和密钥认证的企业级认证方案。
            通过 CA 统一签名的主机证书和用户证书，实现无需在每台服务器上部署公钥、无需记忆密码的 SSH 访问管理。
          </p>

          <el-alert title="核心理念" type="success" :closable="false" class="section-alert">
            <template #default>
              <p><strong>去中心化密钥管理</strong> — CA 一次签名，所有服务器信任，用户凭证书畅行无阻</p>
            </template>
          </el-alert>

          <h3>工作原理</h3>
          <pre class="code-block"><code>┌──────────────┐       ┌──────────────┐       ┌──────────────┐
│  管理系统     │       │  SSH 服务器   │       │  SSH 客户端   │
│  (Web UI)     │       │  (目标主机)   │       │  (用户终端)   │
│              │       │              │       │              │
│  ┌────────┐  │       │  ┌────────┐  │       │  ┌────────┐  │
│  │ CA 私钥 │  │       │  │ 主机证书 │  │       │  │ 用户证书 │  │
│  │ 密钥签名 │──┼───────┼─▶│ 由CA签名 │  │       │  │ 由CA签名 │  │
│  └────────┘  │       │  └────────┘  │       │  └────────┘  │
│              │       │  ┌────────┐  │       │  ┌────────┐  │
│              │       │  │ CA公钥  │  │       │  │ CA公钥  │  │
│              │       │  │信任用户 │  │       │  │信任主机 │  │
│              │       │  └────────┘  │       │  └────────┘  │
└──────────────┘       └──────────────┘       └──────────────┘</code></pre>

          <h3>关键术语</h3>
          <el-table :data="termData" stripe size="small" class="term-table">
            <el-table-column prop="term" label="术语" width="160" />
            <el-table-column prop="desc" label="说明" />
          </el-table>

          <h3>系统架构</h3>
          <p>
            本管理系统包含 <el-tag size="small">管理端</el-tag>、<el-tag size="small" type="success">服务端</el-tag>、<el-tag size="small" type="warning">客户端</el-tag> 三层：
          </p>
          <el-table :data="archData" stripe size="small" class="term-table">
            <el-table-column prop="layer" label="层级" width="120" />
            <el-table-column prop="component" label="组件" width="200" />
            <el-table-column prop="desc" label="职责" />
          </el-table>
        </el-card>
      </section>

      <!-- ========== 第2章：快速上手 ========== -->
      <section id="section-2" class="manual-section" ref="sectionRefs" data-index="section-2">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">2. 快速上手</h2>
          <el-divider />

          <h3>2.1 访问系统</h3>
          <p>确保服务已启动（<code>make start</code> 或 <code>./start.sh start</code>），打开浏览器访问：</p>
          <pre class="code-block"><code>前端页面: http://localhost:3000
后端 API: http://localhost:8443</code></pre>

          <h3>2.2 登录</h3>
          <p>在登录页面输入默认管理员账号：</p>
          <el-descriptions :column="2" border size="small" class="config-table">
            <el-descriptions-item label="用户名">admin</el-descriptions-item>
            <el-descriptions-item label="密码">admin123</el-descriptions-item>
          </el-descriptions>
          <el-alert title="提示" type="info" :closable="false" show-icon class="section-alert">
            首次登录后建议在「系统用户管理」中修改密码。
          </el-alert>

          <h3>2.3 界面导览</h3>
          <p>登录后看到左侧导航栏，包含以下功能模块：</p>
          <el-table :data="navData" stripe size="small" class="term-table">
            <el-table-column prop="module" label="导航模块" width="140" />
            <el-table-column prop="desc" label="功能说明" />
          </el-table>

          <el-alert title="推荐操作顺序" type="success" :closable="false" show-icon class="section-alert">
            <template #default>
              <p><strong>第 1 步：</strong>CA 管理 → 确认 CA 已初始化（绿色就绪状态）</p>
              <p><strong>第 2 步：</strong>主机管理 → 添加主机 → 探测 → 签发证书 → 部署</p>
              <p><strong>第 3 步：</strong>SSH 用户管理 → 创建用户 → 上传公钥 → 签发证书</p>
              <p><strong>第 4 步：</strong>客户端配置 known_hosts 信任 CA → 使用证书 SSH 登录</p>
            </template>
          </el-alert>
        </el-card>
      </section>

      <!-- ========== 第3章：主机证书配置（重点） ========== -->
      <section id="section-3" class="manual-section" ref="sectionRefs" data-index="section-3">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">3. 主机证书配置 <el-tag size="small" type="danger">重点</el-tag></h2>
          <p class="section-desc">主机证书让 SSH 客户端能验证服务器的真实性，消除首次连接的 "Host Key Verification" 提示。</p>
          <el-divider />

          <!-- 步骤条概览 -->
          <el-steps :active="5" align-center finish-status="success" class="workflow-steps">
            <el-step title="① 添加主机" description="录入服务器信息" />
            <el-step title="② 探测主机" description="获取主机公钥" />
            <el-step title="③ 签发证书" description="CA 签名主机证书" />
            <el-step title="④ 部署证书" description="下发到目标服务器" />
            <el-step title="⑤ 验证连接" description="确认认证成功" />
          </el-steps>

          <!-- Step 1 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 1</el-tag> 添加主机</h4>
            <p>在左侧导航点击 <strong>「主机管理」</strong> → 点击右上角 <el-tag type="success" size="small">+ 添加主机</el-tag> 按钮，填写以下信息：</p>
            <el-descriptions :column="1" border size="small" class="config-table">
              <el-descriptions-item label="主机名称" label-width="120">web01 — 自定义标识名</el-descriptions-item>
              <el-descriptions-item label="IP 地址" label-width="120">10.0.1.50 — 目标服务器 IP</el-descriptions-item>
              <el-descriptions-item label="SSH 端口" label-width="120">22 — 默认 SSH 端口</el-descriptions-item>
              <el-descriptions-item label="主机名（FQDN）" label-width="120">web01.example.com — 完整域名</el-descriptions-item>
              <el-descriptions-item label="SSH 用户" label-width="120">root — 用于探测和部署的登录用户</el-descriptions-item>
              <el-descriptions-item label="操作系统" label-width="120">Linux — 选择目标系统类型</el-descriptions-item>
              <el-descriptions-item label="标签" label-width="120">web,生产 — 可选，用于分类筛选</el-descriptions-item>
            </el-descriptions>
            <el-alert title="注意" type="warning" :closable="false" show-icon class="step-alert">
              SSH 用户需要能够登录目标服务器（建议使用 root 或有 sudo 权限的用户），系统将使用此用户进行后续的探测和部署操作。
            </el-alert>
          </div>

          <!-- Step 2 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 2</el-tag> 探测主机</h4>
            <p>在「主机管理」列表中找到刚添加的主机，点击右侧 <el-tag size="small">🔍 探测</el-tag> 按钮。系统将通过 SSH 连接目标服务器，自动获取：</p>
            <ul class="step-list">
              <li>主机名和操作系统类型/版本</li>
              <li>SSH 版本信息</li>
              <li><strong>主机公钥</strong> — 签发证书的关键信息</li>
              <li>是否已存在主机证书</li>
            </ul>
            <el-alert title="探测成功" type="success" :closable="false" class="step-alert">
              <template #default>
                <pre class="code-block code-inline"><code>探测结果 ✅
  主机名: web01.example.com
  系统: Linux Rocky 9.4
  SSH 版本: OpenSSH_8.7
  主机公钥: ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...
  已有证书: 否</code></pre>
              </template>
            </el-alert>
            <el-alert title="探测失败怎么办？" type="warning" :closable="false" show-icon class="step-alert">
              检查：① 主机 IP 和端口是否正确 ② 主机是否在线 ③ SSH 用户是否有权限登录 ④ 防火墙是否放行
            </el-alert>
          </div>

          <!-- Step 3 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 3</el-tag> 签发主机证书</h4>
            <p>探测成功后，主机的「签发证书」按钮变为可用。点击后弹窗配置：</p>
            <el-descriptions :column="1" border size="small" class="config-table">
              <el-descriptions-item label="Principal" label-width="140">web01.example.com,web01,10.0.1.50 — 允许连接的主机名/IP</el-descriptions-item>
              <el-descriptions-item label="有效期" label-width="140">365 天 — 证书有效时长</el-descriptions-item>
            </el-descriptions>
            <p><strong>关于 Principal：</strong></p>
            <ul class="step-list">
              <li>Principal 是证书中的"身份标签"，客户端连接时使用的主机名必须在其中</li>
              <li>建议包含 FQDN（完整域名）、短主机名、IP 地址</li>
              <li>例如：<code>web01.example.com,web01,10.0.1.50</code></li>
            </ul>
            <el-alert title="建议" type="info" :closable="false" show-icon class="step-alert">
              生产环境主机证书有效期建议 180~365 天。到期后需要重新签发。
            </el-alert>
          </div>

          <!-- Step 4 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 4</el-tag> 部署证书到目标服务器</h4>
            <p>签发成功后，点击 <el-tag size="small">🚀 部署</el-tag> 按钮，系统自动完成以下操作：</p>
            <ul class="step-list">
              <li>✅ 将 <strong>CA 公钥</strong> 复制到 <code>/etc/ssh/ca_user_key.pub</code></li>
              <li>✅ 将 <strong>主机证书</strong> 复制到 <code>/etc/ssh/ssh_host_ed25519_key-cert.pub</code></li>
              <li>✅ 修改 <code>sshd_config</code> 添加 CA 相关配置（HostCertificate、TrustedUserCAKeys 等）</li>
              <li>✅ 验证配置语法：<code>sshd -t</code></li>
              <li>✅ 重新加载 sshd 服务</li>
            </ul>
            <el-alert title="部署完成" type="success" :closable="false" class="step-alert">
              部署完成后，目标服务器已具备主机证书认证能力，客户端连接时将自动验证服务器身份。
            </el-alert>
          </div>

          <!-- Step 5 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 5</el-tag> 验证连接</h4>
            <p>在任意客户端上验证主机证书是否生效：</p>
            <pre class="code-block"><code># 1. 配置客户端信任 CA（在 ~/.ssh/known_hosts 中添加）
# 从 「CA 管理 → 查看 CA 公钥」 复制公钥内容
echo '@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...' >> ~/.ssh/known_hosts

# 2. 连接测试（不会出现主机确认提示）
ssh root@web01.example.com

# 3. 查看详细连接日志
ssh -v root@web01.example.com 2>&1 | grep "Host certificate"
# 预期输出:
# debug1: Server host certificate: ssh-ed25519-cert-v01@openssh.com ...
# debug1: Host 'web01.example.com' is known and matches the cert-authority.</code></pre>
            <el-alert title="验证重点" type="success" :closable="false" show-icon class="step-alert">
              <strong>成功标志：</strong>连接时 <u>没有</u> 出现 "The authenticity of host ... can't be established" 的交互确认提示，直接进入认证阶段。
            </el-alert>
          </div>
        </el-card>
      </section>

      <!-- ========== 第4章：用户证书配置（重点） ========== -->
      <section id="section-4" class="manual-section" ref="sectionRefs" data-index="section-4">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">4. 用户证书配置 <el-tag size="small" type="danger">重点</el-tag></h2>
          <p class="section-desc">用户证书让用户只需一个 CA 签名的证书就能登录所有受信任的服务器，无需在每台服务器上部署公钥。</p>
          <el-divider />

          <!-- 步骤条概览 -->
          <el-steps :active="6" align-center finish-status="success" class="workflow-steps">
            <el-step title="① 生成密钥对" description="用户本地操作" />
            <el-step title="② 创建用户" description="管理员添加" />
            <el-step title="③ 上传公钥" description="管理员配置" />
            <el-step title="④ 签发证书" description="CA 签名" />
            <el-step title="⑤ 下载证书" description="用户保存" />
            <el-step title="⑥ SSH 登录" description="验证成功" />
          </el-steps>

          <!-- Step 1 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 1</el-tag> 用户生成密钥对 <el-tag size="small" type="warning">用户操作</el-tag></h4>
            <p>用户在 <strong>自己的电脑上</strong> 执行以下命令：</p>
            <pre class="code-block"><code># 生成 Ed25519 密钥对（推荐）
ssh-keygen -t ed25519 -C "zhangsan@example.com"

# 输出:
# Your identification has been saved in /home/zhangsan/.ssh/id_ed25519
# Your public key has been saved in /home/zhangsan/.ssh/id_ed25519.pub

# 查看公钥内容（将提交给管理员）
cat ~/.ssh/id_ed25519.pub
# ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... zhangsan@example.com</code></pre>
            <el-alert title="安全提示" type="warning" :closable="false" show-icon class="step-alert">
              <strong>私钥（id_ed25519）绝对不要泄露给任何人！</strong>只提交公钥（id_ed25519.pub）给管理员用于签发证书。建议生成时设置密码保护私钥。
            </el-alert>
          </div>

          <!-- Step 2 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 2</el-tag> 管理员创建用户 <el-tag size="small" type="warning">管理员操作</el-tag></h4>
            <p>在左侧导航点击 <strong>「SSH 用户管理」</strong> → 点击右上角 <el-tag size="small" type="success">+ 添加 SSH 用户</el-tag>：</p>
            <el-descriptions :column="1" border size="small" class="config-table">
              <el-descriptions-item label="用户名" label-width="120">zhangsan — 登录使用的用户名</el-descriptions-item>
              <el-descriptions-item label="显示名" label-width="120">张三 — 用户真实姓名</el-descriptions-item>
              <el-descriptions-item label="邮箱" label-width="120">zhangsan@example.com</el-descriptions-item>
              <el-descriptions-item label="状态" label-width="120">活跃 — 启用状态</el-descriptions-item>
            </el-descriptions>
          </div>

          <!-- Step 3 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 3</el-tag> 管理员上传公钥 <el-tag size="small" type="warning">管理员操作</el-tag></h4>
            <el-alert title="⚠️ 重要：公钥从哪里来？" type="warning" :closable="false" show-icon class="step-alert">
              <p><strong>公钥不是管理系统生成的，也不是管理员生成的。</strong></p>
              <p>公钥来自 <strong>用户本人</strong>（即需要使用 SSH 登录的人）。用户在 <strong>自己的电脑上</strong> 执行 <code>ssh-keygen -t ed25519</code> 后，会得到一对密钥文件：</p>
              <pre class="code-block code-inline"><code>~/.ssh/
├── id_ed25519      🔒 私钥 → 用户自己保管，绝不能泄露
└── id_ed25519.pub  🔓 公钥 → 复制内容发给管理员</code></pre>
              <p>用户将 <code>id_ed25519.pub</code> 文件的内容（以 <code>ssh-ed25519</code> 开头的一串文本）通过邮件、即时消息等方式发送给管理员。</p>
            </el-alert>
            <p>管理员在用户列表中找到刚创建的用户，点击 <strong>编辑</strong>，在「公钥」文本框中填入用户发来的公钥内容：</p>
            <pre class="code-block"><code># 将用户提交的公钥内容完整粘贴到此处
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... zhangsan@example.com</code></pre>
            <el-alert title="注意" type="info" :closable="false" show-icon class="step-alert">
              填入公钥后保存，用户的状态会显示「有」公钥标签，此时才可以签发证书。
            </el-alert>
          </div>

          <!-- Step 4 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 4</el-tag> 签发用户证书 <el-tag size="small" type="warning">管理员操作</el-tag></h4>
            <p>在用户列表点击 <el-tag size="small">📜 签发证书</el-tag>，配置以下参数：</p>
            <el-descriptions :column="1" border size="small" class="config-table">
              <el-descriptions-item label="Principal" label-width="140">zhangsan,devops — 用户可用的身份标签</el-descriptions-item>
              <el-descriptions-item label="有效期（天）" label-width="140">30 — 建议短有效期</el-descriptions-item>
              <el-descriptions-item label="源 IP 限制" label-width="140">10.0.0.0/8 — 可选限制登录源</el-descriptions-item>
            </el-descriptions>

            <p><strong>Principal 详解：</strong></p>
            <pre class="code-block"><code>Principal 是证书中的"身份标签"，服务端通过它判断是否允许登录。

示例:
  "zhangsan,devops"
  表示用户 zhangsan 可以:
  - 以 zhangsan 身份登录
  - 以 devops 身份登录（需服务端授权 devops）

建议策略:
  策略 A: 仅使用用户名 "zhangsan"        → 简单直接
  策略 B: 用户名 + 角色 "zhangsan,devops" → 推荐，角色变更无需改服务器
  策略 C: 用户名 + 团队 + 角色            → 细粒度权限控制</code></pre>

            <el-alert title="有效期建议" type="info" :closable="false" show-icon class="step-alert">
              用户证书建议设置 <strong>7~30 天</strong> 短有效期，降低密钥泄露风险。到期后用户可以申请重新签发。
            </el-alert>

            <el-alert title="安全选项" type="warning" :closable="false" show-icon class="step-alert">
              <strong>源 IP 限制</strong> 可以有效提升安全性。建议限制用户只能从公司 VPN 或办公网 IP 段登录，即使证书泄露也无法从外部网络使用。
            </el-alert>
          </div>

          <!-- Step 5 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 5</el-tag> 下载证书 <el-tag size="small" type="warning">用户操作</el-tag></h4>
            <p>管理员将签发的证书内容复制给用户。用户在本地保存：</p>
            <pre class="code-block"><code># 将证书内容保存到 ~/.ssh/ 目录
# 方法一：直接保存为 id_ed25519-cert.pub（SSH 自动加载）
# 将管理员返回的证书内容复制到:
~/.ssh/id_ed25519-cert.pub

# 验证证书内容
ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub

# 预期输出:
# ~/.ssh/id_ed25519-cert.pub:
#         Type: ssh-ed25519-cert-v01@openssh.com
#         Signing CA: ED25519 SHA256:yyyyyyyy
#         Key ID: "user-zhangsan-20260630"
#         Serial: 202606300001
#         Valid: from 2026-06-30T00:00:00 to 2026-07-30T00:00:00
#         Principals:
#                 zhangsan
#                 devops
#         Extensions:
#                 permit-pty</code></pre>
          </div>

          <!-- Step 6 -->
          <div class="step-block">
            <h4><el-tag type="primary" size="small">Step 6</el-tag> SSH 登录验证 <el-tag size="small" type="warning">用户操作</el-tag></h4>
            <pre class="code-block"><code># 方式一：自动加载证书（推荐）
# 当证书名为 id_ed25519-cert.pub 且与私钥配对时，SSH 自动识别
ssh zhangsan@web01.example.com
# ✅ 直接登录成功，无需密码

# 方式二：显式指定证书文件
ssh -i ~/.ssh/id_ed25519 \
    -o "CertificateFile=~/.ssh/id_ed25519-cert.pub" \
    zhangsan@web01.example.com

# 查看认证详情
ssh -v zhangsan@web01.example.com 2>&1 | grep "Accepted certificate"
# debug1: Accepted certificate ID "user-zhangsan-20260630" signed by ED25519 CA ...</code></pre>
            <el-alert title="登录失败排查" type="danger" :closable="false" show-icon class="step-alert">
              <p><strong>Permission denied 的常见原因：</strong></p>
              <p>① 证书已过期 → <code>ssh-keygen -L -f cert.pub | grep Valid</code> 查看有效期</p>
              <p>② 服务器未信任该 CA → 检查服务器 <code>/etc/ssh/ca_user_key.pub</code></p>
              <p>③ Principal 不匹配 → 证书中的 principal 需在服务器 <code>/etc/ssh/auth_principals/&lt;用户&gt;</code> 中</p>
            </el-alert>
          </div>
        </el-card>
      </section>

      <!-- ========== 第5章：服务端配置 ========== -->
      <section id="section-5" class="manual-section" ref="sectionRefs" data-index="section-5">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">5. 服务端配置</h2>
          <p class="section-desc">服务端配置是让 SSH 服务器「信任 CA」的关键步骤。通过「主机管理 → 部署」一键完成，以下为手动配置参考。</p>
          <el-divider />

          <el-collapse v-model="activeServerConfig" class="config-collapse">
            <el-collapse-item title="sshd_config 关键配置项" name="sshd">
              <p>在 <code>/etc/ssh/sshd_config</code> 中添加以下配置：</p>
              <pre class="code-block"><code># 🔐 SSH CA 认证配置

# 主机证书路径 — 向客户端证明服务器身份
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub

# 信任的 CA 公钥 — 用于验证用户证书
TrustedUserCAKeys /etc/ssh/ca_user_key.pub

# Principal 授权文件 — 控制哪些用户可以登录
AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u

# 安全加固
PasswordAuthentication no    # 禁用密码登录
PubkeyAuthentication yes    # 启用密钥/证书认证
LogLevel VERBOSE           # 详细日志（便于审计）</code></pre>
            </el-collapse-item>

            <el-collapse-item title="Principal 授权文件配置" name="principal">
              <p>为每个用户创建 principal 授权文件，控制其可以使用的身份标签：</p>
              <pre class="code-block"><code># 创建授权文件
cat > /etc/ssh/auth_principals/zhangsan << 'EOF'
zhangsan
devops
EOF

chmod 644 /etc/ssh/auth_principals/zhangsan

# 说明:
# 文件中的每个条目对应证书中的 principal
# 只有当证书 principal 与此文件中的条目匹配时，才允许登录</code></pre>
            </el-collapse-item>

            <el-collapse-item title="CA 公钥部署" name="cakey">
              <p>将 CA 公钥部署到服务器，用于验证用户证书签名：</p>
              <pre class="code-block"><code># 从管理系统「CA 管理 → 查看 CA 公钥」复制公钥内容
cat > /etc/ssh/ca_user_key.pub << 'EOF'
ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI... (CA 公钥内容)
EOF
chmod 644 /etc/ssh/ca_user_key.pub</code></pre>
            </el-collapse-item>

            <el-collapse-item title="验证配置" name="verify">
              <p>修改配置后，验证语法并重载 sshd：</p>
              <pre class="code-block"><code># 1. 验证配置文件语法
sshd -t
# 无输出 = 配置正确 ✅

# 2. 重载 sshd 服务
systemctl reload sshd

# 3. 确认配置生效
sshd -T | grep -E "(trustedusercakeys|hostcertificate|authorizedprincipals)"
# 预期输出:
# trustedusercakeys /etc/ssh/ca_user_key.pub
# hostcertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
# authorizedprincipalsfile /etc/ssh/auth_principals/%u</code></pre>
            </el-collapse-item>
          </el-collapse>
        </el-card>
      </section>

      <!-- ========== 第6章：客户端配置 ========== -->
      <section id="section-6" class="manual-section" ref="sectionRefs" data-index="section-6">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">6. 客户端配置</h2>
          <p class="section-desc">客户端配置让 SSH 客户端信任 CA 签发的主机证书，并自动加载用户证书。</p>
          <el-divider />

          <h3>6.1 配置主机证书信任（消除首次连接提示）</h3>
          <p>在客户端的 <code>~/.ssh/known_hosts</code> 中添加 CA 公钥：</p>
          <pre class="code-block"><code># 格式: @cert-authority &lt;域名模式&gt; &lt;CA 公钥&gt;
# CA 公钥从 「CA 管理」 页面获取

echo '@cert-authority *.example.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI...' >> ~/.ssh/known_hosts

# 现在连接服务器不再有确认提示
ssh root@web01.example.com
# 不再出现 "The authenticity of host ... can't be established"</code></pre>

          <el-alert title="说明" type="info" :closable="false" show-icon class="section-alert">
            <code>@cert-authority</code> 配置表示：对于匹配 <code>*.example.com</code> 的所有主机，信任由该 CA 签发的任何主机证书。这是与手动确认单个主机指纹完全不同的机制。
          </el-alert>

          <h3>6.2 配置 SSH Config 自动加载证书</h3>
          <p>编辑 <code>~/.ssh/config</code>：</p>
          <pre class="code-block"><code># 默认配置 — 自动加载 id_ed25519 证书
Host *
    IdentityFile ~/.ssh/id_ed25519
    # 如果证书名为 id_ed25519-cert.pub，SSH 自动加载
    # 否则使用 CertificateFile 显式指定
    CertificateFile ~/.ssh/id_ed25519-cert.pub

# 登录堡垒机
Host bastion
    HostName bastion.example.com
    User zhangsan

# 登录内部服务器（通过堡垒机跳转）
Host *.internal.example.com
    User zhangsan
    ProxyJump bastion</code></pre>

          <h3>6.3 证书自动加载机制</h3>
          <p>OpenSSH 的证书自动加载规则：</p>
          <ul class="step-list">
            <li>当使用 <code>ssh user@host</code> 连接时，SSH 会查找 <code>~/.ssh/id_ed25519-cert.pub</code></li>
            <li>如果该文件存在且由信任的 CA 签名，SSH 自动使用它进行认证</li>
            <li>证书文件名必须与私钥文件名配对：<code>id_ed25519</code> + <code>id_ed25519-cert.pub</code></li>
            <li>如果证书在其他路径，使用 <code>ssh -o CertificateFile=path</code> 指定</li>
          </ul>
        </el-card>
      </section>

      <!-- ========== 第7章：完整场景示例 ========== -->
      <section id="section-7" class="manual-section" ref="sectionRefs" data-index="section-7">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">7. 完整场景示例</h2>
          <p class="section-desc">以下演示一个完整场景：<strong>公司新入职运维工程师 + 新上线一台 Web 服务器</strong>，从零开始完成 SSH CA 配置。</p>
          <el-divider />

          <el-timeline>
            <el-timeline-item timestamp="阶段一：初始化 CA" placement="top" size="large">
              <el-card shadow="hover" class="timeline-card">
                <p><el-tag>管理员</el-tag> 在管理系统执行一次（仅需一次）：</p>
                <pre class="code-block code-sm"><code># 服务器上执行
cd /opt/codes/ssh-ca
make init-ca    # 生成 CA 密钥对

# 或通过 Web 界面: CA 管理 → 初始化 CA</code></pre>
                <el-alert title="完成标志" type="success" :closable="false" show-icon class="step-alert">
                  CA 管理页面显示「CA 已就绪」，绿色标签，展示公钥指纹信息。
                </el-alert>
              </el-card>
            </el-timeline-item>

            <el-timeline-item timestamp="阶段二：服务器配置" placement="top" size="large">
              <el-card shadow="hover" class="timeline-card">
                <p><el-tag>管理员</el-tag> 在 Web UI 中操作：</p>
                <pre class="code-block code-sm"><code>1. 主机管理 → 添加主机
   - 主机名: web01
   - IP: 10.0.1.50
   - SSH 用户: root

2. 主机管理 → 探测
   - 等待系统 SSH 连接并获取主机公钥

3. 主机管理 → 签发证书
   - Principal: web01.example.com,web01,10.0.1.50
   - 有效期: 365 天

4. 主机管理 → 部署
   - 一键部署 CA 公钥 + 主机证书 + sshd 配置
   - 完成标志: 部署成功 ✅</code></pre>
              </el-card>
            </el-timeline-item>

            <el-timeline-item timestamp="阶段三：用户开通" placement="top" size="large">
              <el-card shadow="hover" class="timeline-card">
                <p><el-tag>管理员</el-tag> + <el-tag type="success">新员工</el-tag> 协作：</p>
                <pre class="code-block code-sm"><code>新员工在本地电脑:
  1. ssh-keygen -t ed25519        # 生成密钥对
  2. cat ~/.ssh/id_ed25519.pub    # 将公钥发给管理员

管理员在 Web UI:
  3. SSH 用户管理 → 添加用户 (zhangsan)
  4. SSH 用户管理 → 编辑 → 填入公钥
  5. SSH 用户管理 → 签发证书
     - Principal: zhangsan,devops
     - 有效期: 30 天
     - 源 IP 限制: 10.0.0.0/8
  6. 将签发的证书内容返还给新员工

新员工:
  7. 保存证书到 ~/.ssh/id_ed25519-cert.pub
  8. ssh zhangsan@web01.example.com  # 登录验证</code></pre>
              </el-card>
            </el-timeline-item>

            <el-timeline-item timestamp="阶段四：验证" placement="top" size="large">
              <el-card shadow="hover" class="timeline-card">
                <p><el-tag type="warning">双方验证</el-tag></p>
                <pre class="code-block code-sm"><code>新员工验证（客户端）:
  ssh -v zhangsan@web01.example.com 2>&1 | grep "Accepted certificate"
  # debug1: Accepted certificate ID "user-zhangsan-20260630" ...

管理员验证（审计）:
  Web UI → 审计日志 → 查看证书签发和登录记录</code></pre>
                <el-alert title="已完成" type="success" :closable="false" show-icon class="step-alert">
                  新员工已可凭证书登录服务器，无需密码，无需在服务器上单独配置公钥。后续新服务器加入只需重复阶段二，新员工入职只需重复阶段三。
                </el-alert>
              </el-card>
            </el-timeline-item>
          </el-timeline>
        </el-card>
      </section>

      <!-- ========== 第8章：常见问题 ========== -->
      <section id="section-8" class="manual-section" ref="sectionRefs" data-index="section-8">
        <el-card shadow="never" class="section-card">
          <h2 class="section-title">8. 常见问题</h2>
          <el-divider />

          <el-collapse v-model="activeFaq" class="config-collapse">
            <el-collapse-item title="主机探测失败" name="faq1">
              <p><strong>现象：</strong>点击探测后提示连接失败</p>
              <p><strong>排查步骤：</strong></p>
              <ol class="step-list">
                <li>确认主机 IP 地址和 SSH 端口填写正确</li>
                <li>确认主机已在运行状态（<code>ping</code> 测试）</li>
                <li>确认主机上 SSH 服务已启动（<code>systemctl status sshd</code>）</li>
                <li>确认管理机的 IP 在目标主机的防火墙白名单中</li>
                <li>确认在「主机管理 → 编辑」中已配置正确的 SSH 用户</li>
                <li>确认管理机与目标主机之间的 SSH 密钥认证已配置</li>
              </ol>
            </el-collapse-item>

            <el-collapse-item title="证书签发失败" name="faq2">
              <p><strong>现象：</strong>点击签发证书后提示错误</p>
              <p><strong>可能原因：</strong></p>
              <ul class="step-list">
                <li><strong>主机证书：</strong>主机公钥为空（未探测或探测失败）→ 需要先成功探测</li>
                <li><strong>用户证书：</strong>用户未上传公钥 → 在编辑中填入公钥内容</li>
                <li><strong>CA 未初始化：</strong>CA 私钥不存在 → 在「CA 管理」中初始化</li>
              </ul>
            </el-collapse-item>

            <el-collapse-item title="部署证书失败" name="faq3">
              <p><strong>现象：</strong>部署到目标服务器时提示错误</p>
              <p><strong>排查步骤：</strong></p>
              <ol class="step-list">
                <li>先点击「探测」确认能 SSH 连接到目标服务器</li>
                <li>确认目标服务器的 SSH 用户有 root 权限</li>
                <li>点击「检查」查看当前主机配置状态</li>
                <li>手动登录服务器排查 <code>sshd -t</code> 语法检查</li>
              </ol>
            </el-collapse-item>

            <el-collapse-item title='SSH 登录提示 "Permission denied"' name="faq4">
              <p><strong>现象：</strong>持有有效证书但登录被拒绝</p>
              <p><strong>排查步骤：</strong></p>
              <ol class="step-list">
                <li><strong>检查证书是否过期</strong>
                  <pre class="code-block code-inline"><code>ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Valid"</code></pre>
                </li>
                <li><strong>检查服务器是否信任了正确的 CA</strong>
                  <pre class="code-block code-inline"><code># 在服务器上检查 CA 公钥内容
cat /etc/ssh/ca_user_key.pub
# 与管理系统「CA 管理」中的公钥对比</code></pre>
                </li>
                <li><strong>检查 Principal 授权</strong>
                  <pre class="code-block code-inline"><code># 在服务器上检查
cat /etc/ssh/auth_principals/&lt;用户名&gt;
# 证书中的 principal 必须在此文件中存在</code></pre>
                </li>
                <li><strong>查看服务端日志</strong>
                  <pre class="code-block code-inline"><code>journalctl -u sshd -n 20 | grep "Failed"
# 或
tail -f /var/log/auth.log | grep sshd</code></pre>
                </li>
              </ol>
            </el-collapse-item>

            <el-collapse-item title='主机证书不匹配 "Host certificate mismatch"' name="faq5">
              <p><strong>现象：</strong>SSH 连接时提示主机证书不匹配</p>
              <p><strong>原因：</strong>客户端连接使用的主机名不在证书的 Principal 列表中</p>
              <p><strong>解决方法：</strong></p>
              <ol class="step-list">
                <li>查看证书支持的 Principal：
                  <pre class="code-block code-inline"><code>ssh-keygen -L -f /etc/ssh/ssh_host_ed25519_key-cert.pub | grep "Principals" -A 5</code></pre>
                </li>
                <li>使用证书中列出的主机名连接</li>
                <li>或重新签发证书，添加更多 Principal（建议包含 FQDN、短主机名、IP）</li>
              </ol>
            </el-collapse-item>

            <el-collapse-item title="证书已过期" name="faq6">
              <p><strong>现象：</strong>登录时提示 "Certificate is expired"</p>
              <p><strong>原因：</strong>证书超过了设定的有效期</p>
              <p><strong>解决方法：</strong></p>
              <ul class="step-list">
                <li><strong>主机证书：</strong>在「主机管理」重新签发并部署</li>
                <li><strong>用户证书：</strong>在「SSH 用户管理」重新签发</li>
                <li>建议设置自动化提醒，在证书到期前 30 天通知续期</li>
              </ul>
            </el-collapse-item>

            <el-collapse-item title="私钥密码遗忘" name="faq7">
              <p><strong>现象：</strong>用户忘记生成密钥对时设置的密码</p>
              <p><strong>解决方法：</strong></p>
              <ol class="step-list">
                <li>在本地重新生成密钥对：<code>ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519</code></li>
                <li>将新公钥提交给管理员</li>
                <li>管理员更新公钥并重新签发证书</li>
                <li>管理员撤销旧证书</li>
              </ol>
            </el-collapse-item>

            <el-collapse-item title="Principal 不匹配" name="faq8">
              <p><strong>现象：</strong>登录时提示 principal 不被允许</p>
              <p><strong>原因：</strong>证书中的 principal 不在服务器 <code>/etc/ssh/auth_principals/&lt;用户&gt;</code> 文件中</p>
              <p><strong>排查步骤：</strong></p>
              <ol class="step-list">
                <li>查看证书包含的 principal：
                  <pre class="code-block code-inline"><code>ssh-keygen -L -f ~/.ssh/id_ed25519-cert.pub | grep "Principals" -A 5</code></pre>
                </li>
                <li>查看服务器允许的 principal：
                  <pre class="code-block code-inline"><code>cat /etc/ssh/auth_principals/&lt;用户名&gt;</code></pre>
                </li>
                <li>在服务器授权文件中添加缺失的 principal，或重新签发证书</li>
              </ol>
              <el-alert title="调试命令" type="info" :closable="false" class="step-alert">
                <code>ssh -v user@host 2>&1 | grep "principal"</code> 可以查看实际认证使用的 principal。
              </el-alert>
            </el-collapse-item>
          </el-collapse>
        </el-card>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick } from 'vue'

// TOC 目录项定义
const tocItems = [
  { id: 'section-1', label: '1. 系统简介' },
  { id: 'section-2', label: '2. 快速上手' },
  { id: 'section-3', label: '3. 主机证书配置' },
  { id: 'section-4', label: '4. 用户证书配置' },
  { id: 'section-5', label: '5. 服务端配置' },
  { id: 'section-6', label: '6. 客户端配置' },
  { id: 'section-7', label: '7. 完整场景示例' },
  { id: 'section-8', label: '8. 常见问题' },
]

// 当前高亮章节
const activeSection = ref('section-1')
// TOC 折叠状态
const tocCollapsed = ref(false)
// 服务端配置折叠面板
const activeServerConfig = ref(['sshd'])
// FAQ 折叠面板（默认展开第一个）
const activeFaq = ref(['faq1'])

// 术语表
const termData = [
  { term: 'CA', desc: 'Certificate Authority，证书颁发机构，负责签名和撤销证书' },
  { term: '主机证书', desc: '由 CA 签名的主机公钥，用于向客户端证明服务器身份' },
  { term: '用户证书', desc: '由 CA 签名的用户公钥，用于向服务器证明用户身份' },
  { term: 'Principal', desc: '证书中的"身份标签"，服务端通过它判断是否允许登录' },
  { term: 'KRL', desc: 'Key Revocation List，密钥撤销列表，记录已撤销的证书' },
  { term: '探测', desc: '系统通过 SSH 连接主机并获取主机公钥和环境信息' },
  { term: '部署', desc: '将证书和 CA 配置下发到目标服务器并重载 sshd' },
]

// 界面导航表
const navData = [
  { module: '📊 仪表盘', desc: '系统概览、主机/用户/证书统计数据' },
  { module: '🖥️ 主机管理', desc: '管理 SSH 服务器、探测、签发和部署主机证书' },
  { module: '👥 系统用户', desc: '管理管理系统的登录账号（管理员/审计员）' },
  { module: '👤 SSH 用户', desc: '管理 SSH 登录用户、上传公钥、签发用户证书' },
  { module: '🔑 证书管理', desc: '查看、撤销所有已签发的证书' },
  { module: '⚙️ CA 管理', desc: '查看 CA 状态、公钥、Principal 配置' },
  { module: '📋 审计日志', desc: '所有操作记录（登录、签发、部署、撤销等）' },
  { module: '📖 使用手册', desc: '当前页面，完整的操作指南' },
]

// 架构表
const archData = [
  { layer: '管理端', component: 'Web UI + Go API', desc: 'CA 密钥管理、证书签发/撤销、主机管理、用户管理、审计日志' },
  { layer: '服务端', component: '目标 SSH 服务器', desc: '部署 CA 公钥、主机证书、sshd_config 配置' },
  { layer: '客户端', component: '用户本地终端', desc: '持有 CA 签名的用户证书，SSH 登录受信任服务器' },
]

// IntersectionObserver 实现滚动高亮
let observer: IntersectionObserver | null = null

function setupObserver() {
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          const id = entry.target.getAttribute('data-index')
          if (id) {
            activeSection.value = id
          }
        }
      }
    },
    {
      rootMargin: '-80px 0px -60% 0px',
      threshold: 0,
    }
  )

  const sections = document.querySelectorAll('.manual-section')
  sections.forEach((section) => observer?.observe(section))
}

// 平滑滚动到指定章节
function scrollTo(id: string) {
  const element = document.getElementById(id)
  if (element) {
    element.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}

onMounted(() => {
  nextTick(() => {
    setupObserver()
  })
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>

<style scoped>
.manual-page {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  max-width: 1200px;
  margin: 0 auto;
  min-height: calc(100vh - 80px);
}

/* ===== TOC 侧边栏 ===== */
.manual-toc {
  width: 220px;
  flex-shrink: 0;
  position: sticky;
  top: 60px;
  background: #fff;
  border-radius: 8px;
  padding: 16px 0;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
  max-height: calc(100vh - 100px);
  overflow-y: auto;
  transition: width 0.2s;
}

.manual-toc.collapsed {
  width: 80px;
}

.toc-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px 12px;
  border-bottom: 1px solid #f0f0f0;
  margin-bottom: 8px;
}

.toc-title {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.toc-toggle {
  font-size: 12px;
  color: #909399;
}

.toc-items {
  padding: 0 8px;
}

.toc-item {
  padding: 8px 12px;
  margin: 2px 0;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  border-radius: 6px;
  transition: all 0.2s;
  line-height: 1.4;
}

.toc-item:hover {
  background: #f5f7fa;
  color: #409eff;
}

.toc-item.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 500;
}

/* ===== 右侧内容区 ===== */
.manual-content {
  flex: 1;
  min-width: 0;
  max-width: 900px;
}

.manual-section {
  margin-bottom: 20px;
  scroll-margin-top: 70px;
}

.section-card {
  border-radius: 8px;
}

.section-title {
  font-size: 20px;
  color: #303133;
  margin: 0;
}

.section-desc {
  color: #909399;
  font-size: 14px;
  margin-top: 8px;
}

.section-alert {
  margin-top: 12px;
}

.config-table {
  margin: 12px 0;
  max-width: 680px;
}

.term-table {
  margin: 12px 0;
  max-width: 700px;
}

/* ===== 步骤块 ===== */
.step-block {
  margin-top: 24px;
  padding: 16px;
  background: #fafafa;
  border-radius: 8px;
  border: 1px solid #f0f0f0;
}

.step-block h4 {
  margin: 0 0 12px 0;
  font-size: 15px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.step-block p {
  margin: 8px 0;
  line-height: 1.7;
  color: #303133;
}

.step-list {
  padding-left: 20px;
  line-height: 1.8;
  color: #303133;
}

.step-list li {
  margin: 4px 0;
}

.step-alert {
  margin-top: 12px;
}

/* ===== 工作流步骤条 ===== */
.workflow-steps {
  margin: 20px 0;
  padding: 20px;
  background: #fafafa;
  border-radius: 8px;
}

/* ===== 代码块 ===== */
.code-block {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 14px 18px;
  border-radius: 6px;
  font-family: 'Consolas', 'Courier New', monospace;
  font-size: 13px;
  overflow-x: auto;
  line-height: 1.6;
  margin: 12px 0;
  white-space: pre-wrap;
  word-break: break-all;
}

.code-block.code-inline {
  padding: 8px 12px;
  font-size: 12px;
  margin: 4px 0;
}

.code-block.code-sm {
  font-size: 12px;
  padding: 10px 14px;
}

/* ===== 折叠面板 ===== */
.config-collapse {
  margin: 12px 0;
}

/* ===== 时间线卡片 ===== */
.timeline-card {
  margin-bottom: 8px;
}

/* ===== 通用内联代码 ===== */
:deep(code) {
  background: #f5f7fa;
  color: #476582;
  padding: 2px 6px;
  border-radius: 4px;
  font-family: 'Consolas', 'Courier New', monospace;
  font-size: 0.9em;
}

/* ===== 响应式 ===== */
@media (max-width: 768px) {
  .manual-page {
    flex-direction: column;
  }

  .manual-toc {
    display: none;
  }

  .manual-content {
    max-width: 100%;
  }
}

/* ===== 滚动条美化 ===== */
.manual-toc::-webkit-scrollbar {
  width: 4px;
}

.manual-toc::-webkit-scrollbar-thumb {
  background: #e0e0e0;
  border-radius: 2px;
}
</style>
