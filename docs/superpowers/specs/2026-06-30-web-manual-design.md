# SSH CA Web 使用手册 - 设计文档

> **版本**: 1.0 | **日期**: 2026-06-30 | **状态**: 已审批

---

## 1. 概述

为 SSH CA 管理系统前端添加一个「使用手册」页面，在 Web UI 中提供完整的可视化操作指南，重点涵盖主机证书和用户证书的配置与使用全流程。

### 1.1 目标

- 在管理系统 Web 界面中提供可查阅的完整操作手册
- 重点描述**主机证书**和**用户证书**的 SSH CA 登录配置与使用
- 采用 Vue 富组件呈现，交互友好，内容可视化

### 1.2 非目标

- 不引入外部 Markdown 渲染依赖
- 不改变后端逻辑
- 不添加新的 API 端点
- 不影响现有 7 个功能页面

---

## 2. 架构

### 2.1 组件树

```
AppLayout.vue
  └── Manual.vue                    ← 新增
        ├── ManualToc.vue           ← 左侧目录导航
        └── el-card × 8             ← 右侧内容卡片
              ├── SectionIntro      ← 系统简介
              ├── SectionQuickStart ← 快速上手
              ├── SectionHostCert   ← 主机证书配置 ⭐
              ├── SectionUserCert   ← 用户证书配置 ⭐
              ├── SectionServerCfg  ← 服务端配置
              ├── SectionClientCfg  ← 客户端配置
              ├── SectionScenario   ← 完整场景示例
              └── SectionFAQ        ← 常见问题
```

### 2.2 目录结构变更

```
frontend/src/
├── views/
│   └── Manual.vue              ← 新增页面组件
├── router/
│   └── index.ts                ← 新增 /manual 路由
```

Manual.vue 为单文件组件，所有内容内聚于此，不拆分子组件。

---

## 3. 页面设计

### 3.1 布局

- **左侧 TOC 栏**: 固定宽度 220px，`position: sticky; top: 60px` 跟随滚动
  - 展示章节标题层级列表
  - 点击平滑滚动到对应锚点 (`scroll-behavior: smooth`)
  - 滚动时通过 `IntersectionObserver` 高亮当前章节
- **右侧内容区**: `flex: 1`，`padding: 20px`

### 3.2 章节内容

#### 3.2.1 系统简介
- SSH CA 认证原理框图（纯文本/字符画）
- 关键术语表：CA、证书、Principal、KRL、探测、部署
- 系统架构说明（管理端 + 服务端 + 客户端）

#### 3.2.2 快速上手
- 访问地址、默认账号密码
- 界面导览：左侧导航各模块功能说明
- `el-alert` 提示首次操作建议顺序

#### 3.2.3 主机证书配置（重点 ⭐）
使用 `el-steps` 步骤条展示 5 步流程：

| 步骤 | 操作 | 页面位置 | 详细说明 |
|------|------|---------|---------|
| Step 1 | 添加主机 | 主机管理 → 添加主机 | 填写主机名、IP、SSH 端口、SSH 用户 |
| Step 2 | 探测主机 | 主机列表 → 探测 | 自动获取主机公钥和系统信息 |
| Step 3 | 签发证书 | 主机列表 → 签发证书 | 设置 Principal 和有效期 |
| Step 4 | 部署证书 | 主机列表 → 部署 | 一键部署 CA 公钥 + 主机证书 + sshd 配置 |
| Step 5 | 验证连接 | 客户端 `ssh -v` | 确认主机证书认证成功 |

每步配操作截图占位和参数说明。

#### 3.2.4 用户证书配置（重点 ⭐）
使用 `el-steps` 步骤条展示 6 步流程：

| 步骤 | 操作 | 角色 | 详细说明 |
|------|------|------|---------|
| Step 1 | 生成密钥对 | 用户 | 本地 `ssh-keygen -t ed25519` |
| Step 2 | 添加用户 | 管理员 | 管理系统 → 添加 SSH 用户 |
| Step 3 | 上传公钥 | 管理员 | 编辑用户 → 填入公钥内容 |
| Step 4 | 签发证书 | 管理员 | 设置 Principal、有效期、源 IP 限制 |
| Step 5 | 下载证书 | 用户 | 保存到 `~/.ssh/id_ed25519-cert.pub` |
| Step 6 | 登录验证 | 用户 | `ssh user@server` 无密码登录 |

#### 3.2.5 服务端配置
- `el-collapse` 折叠面板展示：
  - sshd_config 关键配置项说明
  - Principal 文件配置方法
  - CA 公钥部署
  - 配置验证 (`sshd -t` + `systemctl reload sshd`)

#### 3.2.6 客户端配置
- `@cert-authority` 配置 known_hosts
- `~/.ssh/config` 示例
- 证书自动加载机制说明

#### 3.2.7 完整场景示例
使用 `el-timeline` 时间线展示从零开始的完整流程：

```
场景: 公司新入职运维工程师 + 新上线一台 Web 服务器
```

时间线节点展示每一步操作的角色、页面路径和命令。

#### 3.2.8 常见问题
- `el-collapse` 折叠面板，8 个典型问题：
  1. 探测失败排查
  2. 证书签发失败
  3. 部署失败
  4. Permission denied（最详细）
  5. 证书不匹配
  6. 证书过期
  7. 私钥密码遗忘
  8. Principal 不匹配

---

## 4. 路由配置

在 `frontend/src/router/index.ts` 中新增：

```typescript
{
  path: '/manual',
  name: 'Manual',
  component: () => import('@/views/Manual.vue'),
  meta: { title: '使用手册', icon: 'Document' }
}
```

在 AppLayout 侧边栏菜单中新增菜单项「使用手册」。

### 4.1 菜单顺序

菜单项插在「审计日志」之后，作为最后一个导航项：

```
仪表盘 → 主机管理 → 系统用户 → SSH 用户 → 证书管理 → CA 管理 → 审计日志 → 📖 使用手册
```

---

## 5. 交互设计

| 交互 | 实现方式 |
|------|---------|
| TOC 章节高亮 | `IntersectionObserver` 监听各章节的可见性 |
| 点击跳转 | `document.getElementById(id).scrollIntoView({ behavior: 'smooth' })` |
| 代码块复制 | 统一 CSS 样式，深色背景 + 圆角 |
| 步骤条 | `el-steps` + `el-step`，水平排列 |
| FAQ | `el-collapse` + `el-collapse-item`，一次展开一个 |
| 时间线 | `el-timeline` + `el-timeline-item` |
| 提示 | `el-alert` 不同类型（info/warning/success/error） |

---

## 6. 样式约定

- **内容区最大宽度**: 900px，保持可读性
- **代码块**: 背景 `#1e1e1e`，文字 `#d4d4d4`，等宽字体 `'Consolas', 'Courier New', monospace`
- **章节间距**: 每章节 `margin-bottom: 32px`
- **TOC 高亮**: 背景 `#ecf5ff`，文字 `#409eff`
- **响应式**: 屏幕 < 768px 时隐藏左侧 TOC

---

## 7. 实施计划

### 阶段 1：编写手册内容

在 Manual.vue 中编写完整的 8 章节内容，使用 Element Plus 组件构建可视化展示。

### 阶段 2：页面结构搭建

- 左侧 TOC 导航（锚点 + 高亮）
- 右侧内容框架
- 交互行为（平滑滚动、IntersectionObserver）

### 阶段 3：集成到路由

- 新增 `/manual` 路由
- 侧边栏菜单添加「使用手册」项
- 确认导航、权限、切换正常

### 阶段 4：样式优化

- 代码块样式
- 内容排版
- 响应式适配

### 阶段 5：验证

- `npm run build` 无报错
- 页面渲染正常
- 导航跳转正常
- TOC 高亮正常

---

## 8. 附录

### 8.1 不依赖项

本设计不引入新的 npm 包，仅使用项目已有的 Element Plus 组件。

### 8.2 维护方式

手册内容直接编写在 `Manual.vue` 组件中。如需更新内容，直接修改该文件。内容与代码耦合，适合当前单一维护者场景。
