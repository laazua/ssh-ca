import { createRouter, createWebHashHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录', noAuth: true },
  },
  {
    path: '/',
    component: () => import('@/components/AppLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '仪表盘', icon: 'Odometer' },
      },
      {
        path: 'hosts',
        name: 'Hosts',
        component: () => import('@/views/Hosts.vue'),
        meta: { title: '主机管理', icon: 'Monitor' },
      },
      {
        path: 'system-users',
        name: 'SystemUsers',
        component: () => import('@/views/SystemUsers.vue'),
        meta: { title: '系统用户管理', icon: 'User' },
      },
      {
        path: 'ssh-users',
        name: 'SSHUsers',
        component: () => import('@/views/SSHUsers.vue'),
        meta: { title: 'SSH 用户管理', icon: 'UserFilled' },
      },
      {
        path: 'certs',
        name: 'Certs',
        component: () => import('@/views/Certs.vue'),
        meta: { title: '证书管理', icon: 'Key' },
      },
      {
        path: 'ca',
        name: 'CAConfig',
        component: () => import('@/views/CAConfig.vue'),
        meta: { title: 'CA 管理', icon: 'Setting' },
      },
      {
        path: 'audit',
        name: 'Audit',
        component: () => import('@/views/Audit.vue'),
        meta: { title: '审计日志', icon: 'List' },
      },
      {
        path: 'manual',
        name: 'Manual',
        component: () => import('@/views/Manual.vue'),
        meta: { title: '使用手册', icon: 'Document' },
      },
      {
        path: 'change-password',
        name: 'ChangePassword',
        component: () => import('@/views/ChangePassword.vue'),
        meta: { title: '修改密码' },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  document.title = `${to.meta.title} - SSH CA 管理系统`
  const token = localStorage.getItem('token')
  if (to.meta.noAuth) {
    next()
  } else if (!token) {
    next('/login')
  } else {
    next()
  }
})

export default router
