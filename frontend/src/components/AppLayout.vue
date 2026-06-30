<template>
  <el-container style="height: 100vh">
    <!-- 侧边栏 -->
    <el-menu
      :default-active="activeMenu"
      :collapse="appStore.sidebarCollapsed"
      background-color="#001529"
      text-color="#ffffff99"
      active-text-color="#ffffff"
      router
      style="border-right: none; overflow-y: auto;"
      :style="{ width: appStore.sidebarCollapsed ? '64px' : '220px' }"
    >
      <div style="height: 64px; display: flex; align-items: center; justify-content: center; border-bottom: 1px solid #ffffff1a;">
        <span v-if="!appStore.sidebarCollapsed" style="color: #fff; font-size: 18px; font-weight: 600; letter-spacing: 1px;">
          🔐 SSH CA
        </span>
        <span v-else style="color: #fff; font-size: 20px;">🔐</span>
      </div>

      <el-menu-item index="/dashboard">
        <el-icon><Odometer /></el-icon>
        <template #title>仪表盘</template>
      </el-menu-item>
      <el-menu-item index="/hosts">
        <el-icon><Monitor /></el-icon>
        <template #title>主机管理</template>
      </el-menu-item>
      <el-menu-item index="/system-users">
        <el-icon><User /></el-icon>
        <template #title>系统用户</template>
      </el-menu-item>
      <el-menu-item index="/ssh-users">
        <el-icon><UserFilled /></el-icon>
        <template #title>SSH 用户</template>
      </el-menu-item>
      <el-menu-item index="/certs">
        <el-icon><Key /></el-icon>
        <template #title>证书管理</template>
      </el-menu-item>
      <el-menu-item index="/ca">
        <el-icon><Setting /></el-icon>
        <template #title>CA 管理</template>
      </el-menu-item>
      <el-menu-item index="/audit">
        <el-icon><List /></el-icon>
        <template #title>审计日志</template>
      </el-menu-item>
      <el-menu-item index="/manual">
        <el-icon><Document /></el-icon>
        <template #title>使用手册</template>
      </el-menu-item>
    </el-menu>

    <!-- 主区域 -->
    <el-container>
      <!-- 顶部栏 -->
      <el-header style="height: 48px; background: #fff; border-bottom: 1px solid #e8e8e8; display: flex; align-items: center; justify-content: space-between; padding: 0 20px;">
        <div style="display: flex; align-items: center;">
          <el-button link @click="appStore.toggleSidebar" style="margin-right: 12px; font-size: 18px;">
            <el-icon><Fold v-if="!appStore.sidebarCollapsed" /><Expand v-else /></el-icon>
          </el-button>
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="currentTitle">{{ currentTitle }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <el-dropdown trigger="click">
          <div style="display: flex; align-items: center; cursor: pointer;">
            <el-icon style="margin-right: 6px; font-size: 18px;"><UserFilled /></el-icon>
            <span>{{ appStore.user?.username || '用户' }}</span>
            <el-icon style="margin-left: 4px;"><ArrowDown /></el-icon>
          </div>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item disabled>
                角色: {{ appStore.user?.role === 'admin' ? '管理员' : '普通用户' }}
              </el-dropdown-item>
              <el-dropdown-item @click="router.push('/change-password')">修改密码</el-dropdown-item>
              <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>

      <!-- 内容区 -->
      <el-main style="background: #f0f2f5; padding: 16px; overflow-y: auto;">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { ArrowDown, UserFilled, Fold, Expand, Document } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const activeMenu = computed(() => route.path)
const currentTitle = computed(() => route.meta?.title as string)

function handleLogout() {
  appStore.logout()
  router.push('/login')
}
</script>
