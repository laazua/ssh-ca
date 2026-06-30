<template>
  <div style="min-height: 100vh; display: flex; align-items: center; justify-content: center; background: linear-gradient(135deg, #1a1a2e 0%, #16213e 50%, #0f3460 100%);">
    <el-card style="width: 400px; padding: 20px; border-radius: 12px; box-shadow: 0 8px 40px rgba(0,0,0,0.3);">
      <div style="text-align: center; margin-bottom: 32px;">
        <div style="font-size: 48px; margin-bottom: 12px;">🔐</div>
        <h2 style="margin: 0; color: #1a1a2e; font-weight: 600;">SSH CA 管理系统</h2>
        <p style="margin: 8px 0 0; color: #999; font-size: 14px;">证书颁发认证登录管理平台</p>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        size="large"
        @keyup.enter="handleLogin"
      >
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="form.username"
            placeholder="请输入用户名"
            prefix-icon="User"
          />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="Lock"
            show-password
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            size="large"
            style="width: 100%;"
            :loading="loading"
            @click="handleLogin"
          >
            {{ loading ? '登录中...' : '登 录' }}
          </el-button>
        </el-form-item>
      </el-form>

      <div style="text-align: center; color: #999; font-size: 12px; margin-top: 16px;">
        <p style="margin: 0;">默认账号: admin / admin123</p>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { authApi } from '@/api'
import type { FormInstance } from 'element-plus'
import { ElMessage } from 'element-plus'

const router = useRouter()
const appStore = useAppStore()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

async function handleLogin() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const res = await authApi.login(form)
    localStorage.setItem('token', res.token)
    appStore.setUser(res.user)

    // 首次登录或使用默认密码，强制跳转到改密页面
    if (res.must_change_password) {
      ElMessage.warning('首次登录或使用默认密码，请立即修改密码')
      router.push('/change-password')
    } else {
      router.push('/dashboard')
    }
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>
