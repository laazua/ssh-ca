import axios from 'axios'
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

const http = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
})

// 请求拦截器 - 添加 JWT
http.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截器 - 处理 401
http.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/#/login'
    }
    return Promise.reject(err)
  }
)

// ====== 认证 ======

export const authApi = {
  login(data: LoginForm) {
    return http.post<LoginResponse>('/login', data).then(r => r.data)
  },
  profile() {
    return http.get('/profile').then(r => r.data)
  },
  changePassword(data: { old_password: string; new_password: string }) {
    return http.put<{ message: string }>('/change-password', data).then(r => r.data)
  },
}

// ====== 仪表盘 ======

export const dashboardApi = {
  overview() {
    return http.get<DashboardOverview>('/dashboard/overview').then(r => r.data)
  },
}

// ====== 主机管理 ======

export const hostApi = {
  list(params?: { keyword?: string; status?: string; role?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<Host>>('/hosts', { params }).then(r => r.data)
  },
  get(id: number) {
    return http.get<Host>(`/hosts/${id}`).then(r => r.data)
  },
  create(data: HostForm) {
    return http.post<Host>('/hosts', data).then(r => r.data)
  },
  update(id: number, data: Partial<HostForm>) {
    return http.put<Host>(`/hosts/${id}`, data).then(r => r.data)
  },
  delete(id: number) {
    return http.delete(`/hosts/${id}`).then(r => r.data)
  },
  probe(id: number) {
    return http.get<ProbeResult>(`/hosts/${id}/probe`).then(r => r.data)
  },
  signCert(id: number, data?: { validity_days?: number }) {
    return http.post<{ cert_content: string; host: string; principals: string; validity_days: number }>(`/hosts/${id}/sign-cert`, data).then(r => r.data)
  },
  renewCert(id: number, data?: { validity_days?: number; revoke_old?: boolean; deploy?: boolean; deploy_ca?: boolean; deploy_sshd_config?: boolean }) {
    return http.post<{ cert_content: string; serial: number; key_id: string; principals: string; validity_days: number; deploy_status: string }>(`/hosts/${id}/renew-cert`, data).then(r => r.data)
  },
  deployCert(id: number, data: { cert_content: string; ca_content?: string }) {
    return http.post<{ message: string; deploy_status: string }>(`/hosts/${id}/deploy-cert`, data).then(r => r.data)
  },
  checkConfig(id: number) {
    return http.get<ServerStatus>(`/hosts/${id}/check-config`).then(r => r.data)
  },
  deployClientConfig(id: number, data: { domain_pattern: string; target_user?: string }) {
    return http.post<{ message: string; deploy_status: string }>(`/hosts/${id}/deploy-client-config`, data).then(r => r.data)
  },
  batchProbe() {
    return http.post<{ id: number; name: string; ip: string; status: string }[]>('/hosts/batch-probe').then(r => r.data)
  },
  deployPrincipal(id: number, data: { username: string; principals: string }) {
    return http.post<{ message: string; deploy_status: string }>(`/hosts/${id}/deploy-principal`, data).then(r => r.data)
  },
  syncKRL(id: number) {
    return http.post<{ message: string; deploy_status: string }>(`/hosts/${id}/sync-krl`).then(r => r.data)
  },
  batchSyncKRL() {
    return http.post<{ message: string; results: { id: number; name: string; ip: string; status: string; error?: string }[] }>('/hosts/batch-sync-krl').then(r => r.data)
  },
  deployUserCert(id: number, data: { cert_content: string; target_user?: string; key_filename?: string }) {
    return http.post<{ message: string; deploy_status: string }>(`/hosts/${id}/deploy-user-cert`, data).then(r => r.data)
  },
  disablePasswordAuth(id: number) {
    return http.post<{ message: string }>(`/hosts/${id}/disable-password-auth`).then(r => r.data)
  },
}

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

export interface SSHUserDetail {
  id: number
  username: string
  display_name: string
  public_key: string
  status: string
  created_at: string
  updated_at: string
}

export const sshUserApi = {
  list(params?: { keyword?: string; status?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<SSHUserVO>>('/ssh-users', { params }).then(r => r.data)
  },
  get(id: number) {
    return http.get<SSHUserDetail>(`/ssh-users/${id}`).then(r => r.data)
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
  renewCert(id: number, data?: { validity_days?: number; revoke_old?: boolean }) {
    return http.post<{ cert_content: string; serial: number; key_id: string; principals: string; validity_days: number }>(`/ssh-users/${id}/renew-cert`, data).then(r => r.data)
  },
  getCerts(id: number) {
    return http.get<{ data: Certificate[]; total: number }>(`/ssh-users/${id}/certs`).then(r => r.data)
  },
}

// ====== 证书管理 ======

export const certApi = {
  list(params?: { type?: string; status?: string; keyword?: string; expiring?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<Certificate>>('/certs', { params }).then(r => r.data)
  },
  get(id: number) {
    return http.get<Certificate>(`/certs/${id}`).then(r => r.data)
  },
  revoke(id: number, reason?: string) {
    return http.post(`/certs/${id}/revoke`, { reason }).then(r => r.data)
  },
  renew(id: number, data?: { validity_days?: number; revoke_old?: boolean }) {
    return http.post(`/certs/${id}/renew`, data).then(r => r.data)
  },
  stats() {
    return http.get('/certs/stats').then(r => r.data)
  },
}

// ====== CA 管理 ======

export const caApi = {
  status() {
    return http.get<{ ca: CAInfo; krl_info: string }>('/ca/status').then(r => r.data)
  },
  publicKey() {
    return http.get('/ca/public-key').then(r => r.data)
  },
  principal(username: string) {
    return http.get(`/ca/principal/${username}`).then(r => r.data)
  },
  pubkeyContent() {
    return http.get('/ca/pubkey-content').then(r => r.data)
  },
  init() {
    return http.post<{ message: string }>('/ca/init').then(r => r.data)
  },
}

// ====== 审计日志 ======

export const auditApi = {
  list(params?: { action?: string; operator?: string; target_type?: string; start_date?: string; end_date?: string; page?: number; page_size?: number }) {
    return http.get<PageResult<AuditLog>>('/audit/logs', { params }).then(r => r.data)
  },
  stats() {
    return http.get<{ action: string; count: number }[]>('/audit/stats').then(r => r.data)
  },
}

export default http
