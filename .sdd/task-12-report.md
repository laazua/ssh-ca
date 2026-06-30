# Task 12 Report: 更新前端路由、侧边栏、仪表盘 + 删除旧文件

## Status: Complete

## Changes Made

### 1. router/index.ts
- Removed the single `users` route pointing to `Users.vue`
- Added `system-users` route pointing to `SystemUsers.vue` (meta: { title: '系统用户管理', icon: 'User' })
- Added `ssh-users` route pointing to `SSHUsers.vue` (meta: { title: 'SSH 用户管理', icon: 'UserFilled' })

### 2. AppLayout.vue
- Replaced sidebar menu item `/users` (用户管理) with two items: `/system-users` (系统用户) and `/ssh-users` (SSH 用户)
- Changed top-bar user display from `appStore.user?.display_name || appStore.user?.username || '用户'` to `appStore.user?.username || '用户'` (UserInfo no longer has `display_name`)

### 3. Dashboard.vue
- Split the single "用户总数" card into two separate cards: "系统用户" and "SSH 用户"
- Data sources: `overview?.users.system_users.total/active` and `overview?.users.ssh_users.total/active`
- Moved "已撤销证书" card to its own row (Row 2, `:span="6"`)
- Row 1 now has 4 even cards (`:span="6"` each): 主机, 系统用户, SSH 用户, 证书
- Added `UserFilled` icon import

### 4. Deleted
- `/opt/codes/ssh-ca/frontend/src/views/Users.vue` (old single user management page)

## Build Result
- `npm run build` completed successfully in 10.89s
- No errors, only a non-blocking chunk size warning (pre-existing)

## Files Changed
- `/opt/codes/ssh-ca/frontend/src/router/index.ts`
- `/opt/codes/ssh-ca/frontend/src/components/AppLayout.vue`
- `/opt/codes/ssh-ca/frontend/src/views/Dashboard.vue`
- `/opt/codes/ssh-ca/frontend/src/views/Users.vue` (deleted)
