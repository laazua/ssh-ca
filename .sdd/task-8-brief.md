# Task 8: 更新前端类型定义

## 目标
更新 TypeScript 类型定义：新增 SSHUser/SystemUser 类型，更新 DashboardOverview 和 UserInfo

## 修改文件
- `frontend/src/types/index.ts`

## 具体改动

在 `/opt/codes/ssh-ca/frontend/src/types/index.ts` 中：

### 1. 更新 UserInfo（登录响应）
```typescript
export interface UserInfo {
  id: number
  username: string
  role: string
}
```
移除 `display_name` 和 `email` 字段。

### 2. 替换旧的 UserVO/UserForm
**移除**：
```typescript
export interface UserVO {
  id: number
  username: string
  display_name: string
  email: string
  role: string
  status: string
  has_pub_key: boolean
  last_login: string | null
  created_at: string
}

export interface UserForm {
  username?: string
  display_name?: string
  email?: string
  role?: string
  status?: string
  password?: string
  public_key?: string
}
```

**新增**：
```typescript
// ====== SSH 用户管理 ======

export interface SSHUserVO {
  id: number
  username: string
  display_name: string
  has_pub_key: boolean
  status: string
  created_at: string
  updated_at: string
}

export interface SSHUserForm {
  username?: string
  display_name?: string
  public_key?: string
  status?: string
}

// ====== 系统用户管理 ======

export interface SystemUserVO {
  id: number
  username: string
  role: string
  status: string
  last_login: string | null
  created_at: string
}

export interface SystemUserForm {
  username?: string
  password?: string
  role?: string
  status?: string
}
```

### 3. 更新 DashboardOverview 的 users 字段
```typescript
export interface DashboardOverview {
  hosts: {
    total: number
    online: number
    configured: number
    offline: number
  }
  users: {
    system_users: {
      total: number
      active: number
    }
    ssh_users: {
      total: number
      active: number
    }
  }
  certificates: {
    total: number
    active: number
    revoked: number
    expiring: number
  }
  recent_activities: AuditLog[]
  expiring_certs: Certificate[]
  offline_hosts: Host[]
}
```

## 验证方法
```bash
cd /opt/codes/ssh-ca/frontend && npx tsc --noEmit
```
预期：类型检查通过，或仅有 API 未匹配的错误（后续任务处理）。
