# Task 11: 前端 SSHUsers 页面

## 目标
创建 SSH 用户管理页面 SSHUsers.vue，包含公钥上传和签发证书功能

## 修改文件
- Create: `frontend/src/views/SSHUsers.vue`

由于文件较大，请使用 `/opt/codes/ssh-ca/docs/superpowers/plans/2026-06-29-user-split-pg-migration.md` 中 **Task 12** 的完整代码。

从 plan 文件的 Task 12 的 Step 1 复制完整的 SSHUsers.vue 代码到你创建的文件中。

## 验证方法
```bash
cd /opt/codes/ssh-ca/frontend && npx vue-tsc --noEmit 2>&1 | head -20 || true
```
文件自身不应有类型错误。如因 Icon 组件未导入导致的警告属于正常环境问题。
