# Task 9: 更新前端 API 层

## 目标
将 userApi 替换为 systemUserApi + sshUserApi，更新 API 导入

## 修改文件
- `frontend/src/api/index.ts`

## 操作步骤

### 1. 更新 import 行

从：
```typescript
import type {
  LoginForm,
  LoginResponse,
  PageResult,
  Host,
  HostForm,
  ProbeResult,
  ServerStatus,
  UserVO,
  UserForm,
  Certificate,
  CAInfo,
  AuditLog,
  DashboardOverview,
  ApiResponse,
} from '@/types'
```

改为：
```typescript
import type {
  LoginForm,
  LoginResponse,
  PageResult,
  Host,
  HostForm,
  ProbeResult,
  ServerStatus,
  SSHUserVO,
  SSHUserForm,
  SystemUserVO,
  Certificate,
  CAInfo,
  AuditLog,
  DashboardOverview,
  ApiResponse,
} from '@/types'
```

### 2. 替换 userApi 为 systemUserApi + sshUserApi

**移除**整个 `// ====== 用户管理 ======` 段（约第 103-120 行的 userApi 对象）。

**新增**以下两个新 API 对象：

```typescript
// ====== 系统用户管理 ======

export const systemUserApi = {
  list(params?: { keyword?: string; role?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<SystemUserVO>>('/system-users', { params }).then(r => r.data)
  },
  create(data: { username: string; password: string; role?: string }) {
    return http.post('/system-users', data).then(r => r.data)
  },
  update(id: number, data: { role?: string; status?: string; password?: string }) {
    return http.put(`/system-users/${id}`, data).then(r => r.data)
  },
  delete(id: number) {
    return http.delete(`/system-users/${id}`).then(r => r.data)
  },
}

// ====== SSH 用户管理 ======

export const sshUserApi = {
  list(params?: { keyword?: string; status?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<SSHUserVO>>('/ssh-users', { params }).then(r => r.data)
  },
  create(data: { username: string; display_name?: string; public_key?: string }) {
    return http.post('/ssh-users', data).then(r => r.data)
  },
  update(id: number, data: SSHUserForm) {
    return http.put(`/ssh-users/${id}`, data).then(r => r.data)
  },
  delete(id: number) {
    return http.delete(`/ssh-users/${id}`).then(r => r.data)
  },
  signCert(id: number, data: { principals?: string; validity_days?: number; source_ip_restriction?: string }) {
    return http.post<{ cert_content: string; username: string; principals: string; validity_days: number }>(
      `/ssh-users/${id}/sign-cert`, data
    ).then(r => r.data)
  },
  getCerts(id: number) {
    return http.get<{ data: Certificate[]; total: number }>(`/ssh-users/${id}/certs`).then(r => r.data)
  },
}
```

## 验证方法
```bash
cd /opt/codes/ssh-ca/frontend && npx tsc --noEmit 2>&1 || true
```
预期：只有页面文件引用旧 userApi 的错误（后续任务处理）。
