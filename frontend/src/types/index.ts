// ====== 通用响应类型 ======

export interface PageResult<T> {
  data: T[]
  total: number
  page: number
  pageSize: number
}

export interface ApiResponse<T = any> {
  data?: T
  error?: string
  message?: string
  [key: string]: any
}

// ====== 认证 ======

export interface LoginForm {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: UserInfo
  must_change_password: boolean
}

export interface UserInfo {
  id: number
  username: string
  role: string
}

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

// ====== 主机管理 ======

export interface Host {
  id: number
  name: string
  ip: string
  ssh_port: number
  os_type: string
  os_version: string
  hostname: string
  tags: string
  role: string
  status: string
  has_cert: boolean
  cert_serial: number
  cert_expiry: string | null
  public_key: string
  ssh_user: string
  target_user: string
  deploy_status: string
  remark: string
  created_at: string
  updated_at: string
}

export interface HostForm {
  name: string
  ip: string
  ssh_port?: number
  os_type?: string
  role?: string
  hostname?: string
  tags?: string
  remark?: string
  ssh_user?: string
  ssh_key_path?: string
  ssh_password?: string
  target_user?: string
}

export interface ProbeResult {
  online: boolean
  hostname?: string
  os?: string
  os_type?: string
  os_version?: string
  ssh_version?: string
  has_host_cert?: boolean
  error?: string
}

export interface ServerStatus {
  has_ca_key: boolean
  has_host_cert: boolean
  sshd_configured: boolean
  has_krl: boolean
  password_auth_enabled: boolean
  online: boolean
  error?: string
}

// ====== 证书管理 ======

export interface Certificate {
  id: number
  serial: number
  key_id: string
  cert_type: string
  username: string
  principals: string
  ca_pub_key_fp: string
  valid_after: string
  valid_before: string
  status: string
  revoke_reason: string
  issued_by: string
  cert_content?: string
  created_at: string
  revoked_at: string | null
}

// ====== CA 管理 ======

export interface CAInfo {
  ca_exists: boolean
  ca_pub_key_fp: string
  ca_algorithm: string
  ca_cert_file: string
  ca_cert_info: string
  cert_issued: number
  cert_active: number
  cert_revoked: number
}

// ====== 审计日志 ======

export interface AuditLog {
  id: number
  timestamp: string
  operator: string
  action: string
  target_type: string
  target_id: string
  target_name: string
  detail: string
  status: string
  source_ip: string
}

// ====== 仪表盘 ======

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
