<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
        <el-select v-model="actionFilter" placeholder="操作类型" clearable style="width: 130px;" @change="loadData">
          <el-option label="全部" value="" />
          <el-option label="登录" value="login" />
          <el-option label="添加主机" value="add_host" />
          <el-option label="删除主机" value="delete_host" />
          <el-option label="签发主机证书" value="sign_host" />
          <el-option label="签发用户证书" value="sign_user" />
          <el-option label="部署证书" value="deploy_cert" />
          <el-option label="撤销证书" value="revoke_cert" />
        </el-select>
        <el-input v-model="operatorFilter" placeholder="操作人" clearable style="width: 120px;" @clear="loadData" @keyup.enter="loadData" />
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          style="width: 240px;"
          @change="loadData"
        />
        <el-button @click="loadData"><el-icon><Search /></el-icon> 搜索</el-button>
        <el-button @click="handleRefresh"><el-icon><Refresh /></el-icon> 刷新</el-button>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="logs" v-loading="loading" stripe size="small">
        <el-table-column prop="timestamp" label="时间" width="170">
          <template #default="{ row }">
            {{ row.timestamp ? new Date(row.timestamp).toLocaleString('zh-CN') : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" width="100" />
        <el-table-column prop="action" label="操作" width="120">
          <template #default="{ row }">
            <el-tag :type="actionTagType(row.action)" size="small">
              {{ actionLabel(row.action) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="target_type" label="目标类型" width="80">
          <template #default="{ row }">
            <el-tag type="info" size="small">{{ targetTypeLabel(row.target_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="target_name" label="目标" width="120" />
        <el-table-column prop="detail" label="详情" min-width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="结果" width="70">
          <template #default="{ row }">
            <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
              {{ row.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="source_ip" label="来源 IP" width="130" />
      </el-table>

      <div style="display: flex; justify-content: flex-end; margin-top: 16px;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          small
          @change="loadData"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { auditApi } from '@/api'
import type { AuditLog } from '@/types'
import { ElMessage } from 'element-plus'
import { Search, Refresh } from '@element-plus/icons-vue'

const logs = ref<AuditLog[]>([])
const loading = ref(false)
const actionFilter = ref('')
const operatorFilter = ref('')
const dateRange = ref<[string, string] | null>(null)
const page = ref(1)
const pageSize = ref(30)
const total = ref(0)

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await auditApi.list({
      action: actionFilter.value || undefined,
      operator: operatorFilter.value || undefined,
      start_date: dateRange.value?.[0] || undefined,
      end_date: dateRange.value?.[1] || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    logs.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载审计日志失败')
  } finally {
    loading.value = false
  }
}

function handleRefresh() {
  loadData()
  ElMessage.success('已刷新')
}

function actionLabel(action: string) {
  const labels: Record<string, string> = {
    login: '登录', add_host: '添加主机', delete_host: '删除主机',
    sign_host: '签发主机证书', sign_user: '签发用户证书',
    deploy_cert: '部署证书', revoke_cert: '撤销证书',
  }
  return labels[action] || action
}

function actionTagType(action: string) {
  const types: Record<string, string> = {
    login: '', add_host: 'success', delete_host: 'danger',
    sign_host: 'warning', sign_user: 'warning',
    deploy_cert: 'primary', revoke_cert: 'danger',
  }
  return types[action] || ''
}

function targetTypeLabel(type: string) {
  const labels: Record<string, string> = {
    host: '主机', user: '用户', certificate: '证书', system: '系统',
  }
  return labels[type] || type
}
</script>
