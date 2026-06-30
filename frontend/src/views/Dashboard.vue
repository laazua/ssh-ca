<template>
  <div>
    <!-- 统计卡片 -->
    <el-row :gutter="16" style="margin-bottom: 16px;">
      <el-col :span="6">
        <el-card shadow="hover" style="border-radius: 8px;">
          <div style="display: flex; align-items: center; justify-content: space-between;">
            <div>
              <div style="color: #999; font-size: 13px;">主机总数</div>
              <div style="font-size: 28px; font-weight: 700; color: #409eff; margin-top: 4px;">
                {{ overview?.hosts.total || 0 }}
              </div>
              <div style="font-size: 12px; color: #999; margin-top: 4px;">
                在线: {{ overview?.hosts.online || 0 }} / 已配置: {{ overview?.hosts.configured || 0 }}
              </div>
            </div>
            <el-icon style="font-size: 40px; color: #409eff20;"><Monitor /></el-icon>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" style="border-radius: 8px;">
          <div style="display: flex; align-items: center; justify-content: space-between;">
            <div>
              <div style="color: #999; font-size: 13px;">系统用户</div>
              <div style="font-size: 28px; font-weight: 700; color: #67c23a; margin-top: 4px;">
                {{ overview?.users.system_users.total || 0 }}
              </div>
              <div style="font-size: 12px; color: #999; margin-top: 4px;">
                活跃: {{ overview?.users.system_users.active || 0 }}
              </div>
            </div>
            <el-icon style="font-size: 40px; color: #67c23a20;"><User /></el-icon>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" style="border-radius: 8px;">
          <div style="display: flex; align-items: center; justify-content: space-between;">
            <div>
              <div style="color: #999; font-size: 13px;">SSH 用户</div>
              <div style="font-size: 28px; font-weight: 700; color: #409eff; margin-top: 4px;">
                {{ overview?.users.ssh_users.total || 0 }}
              </div>
              <div style="font-size: 12px; color: #999; margin-top: 4px;">
                活跃: {{ overview?.users.ssh_users.active || 0 }}
              </div>
            </div>
            <el-icon style="font-size: 40px; color: #409eff20;"><UserFilled /></el-icon>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" style="border-radius: 8px;">
          <div style="display: flex; align-items: center; justify-content: space-between;">
            <div>
              <div style="color: #999; font-size: 13px;">证书总数</div>
              <div style="font-size: 28px; font-weight: 700; color: #e6a23c; margin-top: 4px;">
                {{ overview?.certificates.total || 0 }}
              </div>
              <div style="font-size: 12px; color: #999; margin-top: 4px;">
                活跃: {{ overview?.certificates.active || 0 }} / 即将过期: {{ overview?.certificates.expiring || 0 }}
              </div>
            </div>
            <el-icon style="font-size: 40px; color: #e6a23c20;"><Key /></el-icon>
          </div>
        </el-card>
      </el-col>
    </el-row>
    <el-row :gutter="16" style="margin-bottom: 16px;">
      <el-col :span="6">
        <el-card shadow="hover" style="border-radius: 8px;">
          <div style="display: flex; align-items: center; justify-content: space-between;">
            <div>
              <div style="color: #999; font-size: 13px;">已撤销证书</div>
              <div style="font-size: 28px; font-weight: 700; color: #f56c6c; margin-top: 4px;">
                {{ overview?.certificates.revoked || 0 }}
              </div>
              <div style="font-size: 12px; color: #999; margin-top: 4px;">
                离线主机: {{ overview?.hosts.offline || 0 }}
              </div>
            </div>
            <el-icon style="font-size: 40px; color: #f56c6c20;"><WarningFilled /></el-icon>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16">
      <!-- 最近活动 -->
      <el-col :span="14">
        <el-card shadow="never" style="border-radius: 8px;">
          <template #header>
            <span style="font-weight: 600;">最近活动</span>
          </template>
          <el-table :data="overview?.recent_activities || []" size="small" max-height="320">
            <el-table-column prop="timestamp" label="时间" width="160">
              <template #default="{ row }">
                {{ formatTime(row.timestamp) }}
              </template>
            </el-table-column>
            <el-table-column prop="operator" label="操作人" width="100" />
            <el-table-column prop="action" label="操作" width="100">
              <template #default="{ row }">
                <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
                  {{ actionLabel(row.action) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="detail" label="详情" min-width="200" show-overflow-tooltip />
          </el-table>
        </el-card>
      </el-col>

      <!-- 即将过期证书 -->
      <el-col :span="10">
        <el-card shadow="never" style="border-radius: 8px;">
          <template #header>
            <span style="font-weight: 600; color: #e6a23c;">即将过期证书 (14 天内)</span>
          </template>
          <div v-if="(overview?.expiring_certs || []).length === 0" style="text-align: center; padding: 40px 0; color: #999;">
            暂无即将过期的证书
          </div>
          <div v-for="cert in overview?.expiring_certs || []" :key="cert.id"
            style="display: flex; align-items: center; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid #f0f0f0;">
            <div>
              <div style="font-weight: 500; font-size: 13px;">{{ cert.username }}</div>
              <div style="font-size: 12px; color: #999;">{{ cert.cert_type === 'host' ? '主机' : '用户' }}证书</div>
            </div>
            <div>
              <el-tag :type="getExpiryTag(cert.valid_before)" size="small">
                剩余 {{ getRemainingDays(cert.valid_before) }} 天
              </el-tag>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { dashboardApi } from '@/api'
import type { DashboardOverview } from '@/types'
import { ElMessage } from 'element-plus'
import { UserFilled } from '@element-plus/icons-vue'

const overview = ref<DashboardOverview>()

onMounted(() => loadData())

async function loadData() {
  try {
    overview.value = await dashboardApi.overview()
  } catch (err) {
    ElMessage.error('加载仪表盘数据失败')
  }
}

function formatTime(t: string) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN', {
    month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit',
  })
}

function actionLabel(action: string) {
  const labels: Record<string, string> = {
    login: '登录', add_host: '添加主机', delete_host: '删除主机',
    sign_host: '签发主机证书', sign_user: '签发用户证书',
    deploy_cert: '部署证书', revoke_cert: '撤销证书',
  }
  return labels[action] || action
}

function getExpiryTag(date: string) {
  const days = getRemainingDays(date)
  if (days <= 3) return 'danger'
  if (days <= 7) return 'warning'
  return 'info'
}

function getRemainingDays(date: string) {
  const end = new Date(date).getTime()
  const now = Date.now()
  return Math.max(0, Math.ceil((end - now) / 86400000))
}
</script>
