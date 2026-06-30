# Web 使用手册 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a complete "使用手册" page to the SSH CA management system frontend.

**Architecture:** Single new Vue component (`Manual.vue`) with 8 sections of operation guide content, rendered using Element Plus components. No backend changes needed. Manual content is embedded in the component.

**Tech Stack:** Vue 3 + TypeScript + Element Plus (el-steps, el-timeline, el-collapse, el-card, el-alert, el-tag)

## Global Constraints

- No new npm packages — use only Element Plus components already in `package.json`
- Manual content embedded in `Manual.vue`, no backend API calls
- Use Chinese for all content
- Focus on host certificate and user certificate SSH CA configuration workflow
- All file paths relative to `/opt/codes/ssh-ca/`

---

### Task 1: Create Manual.vue — Page Structure & Styles

**Files:**
- Create: `frontend/src/views/Manual.vue`

**Interfaces:**
- Consumes: Element Plus icons (`Document`, `ArrowRight`) via imports
- Produces: A Vue component that renders the manual page with TOC navigation + 8 content sections

- [ ] **Step 1: Create the file with template, script and style skeleton**

The page layout has:
- Left TOC sidebar (220px, sticky at top)
- Right content area (max-width 900px)
- Responsive: hide TOC on screens < 768px

The component must handle:
- `IntersectionObserver` on each section to highlight the active TOC item
- `scrollIntoView({ behavior: 'smooth' })` on TOC item click
- Reactive `activeSection` ref to track which section is visible

Write to `frontend/src/views/Manual.vue` with the complete structural skeleton and styles. Content sections will be added in Task 2.

- [ ] **Step 2: Commit**

```bash
git add frontend/src/views/Manual.vue
git commit -m "feat(web): add Manual.vue page skeleton with TOC navigation and styles"
```

---

### Task 2: Add Manual Content — All 8 Sections

**Files:**
- Modify: `frontend/src/views/Manual.vue`

**Interfaces:**
- Consumes: TOC navigation + scroll/highlight logic from Task 1
- Produces: Complete manual content covering all 8 sections

- [ ] **Step 1: Add all 8 content sections to the template**

Each section is an `el-card` with `id="section-N"` and contains specific content:

1. **系统简介** — SSH CA 认证原理说明（文字描述）、关键术语表（el-table 或自定义表格）、系统架构说明
2. **快速上手** — 访问地址和默认账号、界面导览描述
3. **主机证书配置** — el-steps 展示5步流程（添加→探测→签发→部署→验证），每步包含页面位置说明、参数表格、el-alert 提示
4. **用户证书配置** — el-steps 展示6步流程（生成密钥→添加用户→上传公钥→签发→下载→登录），每步包含角色说明、操作路径
5. **服务端配置** — el-collapse 展示 sshd_config、principal 文件、CA 公钥部署、配置验证
6. **客户端配置** — known_hosts 配置方式、ssh_config 示例、证书自动加载
7. **完整场景示例** — el-timeline 展示从零开始的完整流程
8. **常见问题** — el-collapse 展示8个典型问题及排查方案

Write the complete template content using Element Plus components.

- [ ] **Step 2: Commit**

```bash
git add frontend/src/views/Manual.vue
git commit -m "feat(web): add all 8 sections of manual content"
```

---

### Task 3: Add Route and Menu Item

**Files:**
- Modify: `frontend/src/router/index.ts`
- Modify: `frontend/src/components/AppLayout.vue`

- [ ] **Step 1: Add `/manual` route**

In `frontend/src/router/index.ts`, add after the audit route (line 57):

```typescript
{
  path: 'manual',
  name: 'Manual',
  component: () => import('@/views/Manual.vue'),
  meta: { title: '使用手册', icon: 'Document' },
},
```

- [ ] **Step 2: Add menu item to sidebar**

In `frontend/src/components/AppLayout.vue`, add after the audit menu item (after line 48):

```html
<el-menu-item index="/manual">
  <el-icon><Document /></el-icon>
  <template #title>使用手册</template>
</el-menu-item>
```

Also import `Document` icon in the script section.

- [ ] **Step 3: Verify build**

Run:
```bash
cd /opt/codes/ssh-ca/frontend
npm run build
```
Expected: Build succeeds with no errors.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/router/index.ts frontend/src/components/AppLayout.vue
git commit -m "feat(web): add /manual route and sidebar menu item"
```
