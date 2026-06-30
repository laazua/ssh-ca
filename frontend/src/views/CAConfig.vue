<template>
  <div>
    <el-row :gutter="16">
      <!-- CA 状态 -->
      <el-col :span="14">
        <el-card shadow="never" style="border-radius: 8px; margin-bottom: 16px;">
          <template #header>
            <span style="font-weight: 600;">CA 状态</span>
          </template>

          <div v-if="!caInfo?.ca_exists" style="text-align: center; padding: 40px 0; color: #999;">
            <el-icon style="font-size: 48px; color: #e6a23c;"><WarningFilled /></el-icon>
            <p style="margin-top: 12px;">CA 尚未初始化</p>
            <p style="font-size: 12px; margin-bottom: 16px;">点击下方按钮一键初始化 CA，或参考文档手动搭建：</p>
            <div style="display: flex; gap: 8px; justify-content: center;">
              <el-button type="primary" :loading="initLoading" @click="handleInitCA">
                <el-icon><Key /></el-icon> 初始化 CA
              </el-button>
              <el-button link @click="showRef = true">查看参考文档</el-button>
            </div>
          </div>

          <div v-else>
            <el-descriptions :column="1" border>
              <el-descriptions-item label="CA 状态">
                <el-tag type="success" size="small">已就绪</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="算法">
                {{ caInfo.ca_algorithm }}
              </el-descriptions-item>
              <el-descriptions-item label="公钥指纹">
                <code style="font-size: 12px; word-break: break-all;">{{ caInfo.ca_pub_key_fp }}</code>
              </el-descriptions-item>
              <el-descriptions-item label="证书文件">
                <code style="font-size: 12px;">{{ caInfo.ca_cert_file }}</code>
              </el-descriptions-item>
              <el-descriptions-item label="已签发证书">
                {{ caInfo.cert_issued || 0 }} (活跃: {{ caInfo.cert_active || 0 }}, 已撤销: {{ caInfo.cert_revoked || 0 }})
              </el-descriptions-item>
            </el-descriptions>

            <!-- 证书详情 -->
            <el-collapse style="margin-top: 16px;">
              <el-collapse-item title="CA 证书详情" name="1">
                <pre style="font-size: 12px; background: #f5f7fa; padding: 12px; border-radius: 4px; overflow-x: auto; white-space: pre-wrap;">{{ caInfo.ca_cert_info || '暂无' }}</pre>
              </el-collapse-item>
            </el-collapse>
          </div>
        </el-card>

        <!-- KRL 信息 -->
        <el-card shadow="never" style="border-radius: 8px;">
          <template #header>
            <span style="font-weight: 600;">密钥撤销列表 (KRL)</span>
          </template>
          <div v-if="krlInfo !== null">
            <pre style="font-size: 12px; background: #f5f7fa; padding: 12px; border-radius: 4px; max-height: 200px; overflow-y: auto;">{{ krlInfo }}</pre>
          </div>
          <div v-else style="color: #999; font-size: 13px;">加载中...</div>
        </el-card>
      </el-col>

      <!-- 快速操作 -->
      <el-col :span="10">
        <el-card shadow="never" style="border-radius: 8px; margin-bottom: 16px;">
          <template #header>
            <span style="font-weight: 600;">快速操作</span>
          </template>

          <div style="display: flex; flex-direction: column; gap: 12px;">
            <div>
              <el-button type="primary" style="width: 100%;" @click="showPubKey = true">
                <el-icon><Document /></el-icon> 查看 CA 公钥
              </el-button>
            </div>
            <div>
              <el-input v-model="principalUser" placeholder="输入用户名查看 Principal 配置" style="margin-bottom: 8px;" />
              <el-button style="width: 100%;" :disabled="!principalUser" @click="checkPrincipal">
                <el-icon><Document /></el-icon> 查看 Principal 配置
              </el-button>
            </div>
            <div>
              <el-button style="width: 100%;" @click="refreshStatus">
                <el-icon><Refresh /></el-icon> 刷新 CA 状态
              </el-button>
            </div>
            <div>
              <el-button type="warning" style="width: 100%;" :loading="syncingAllKRL" @click="handleSyncKRLToAll">
                <el-icon><Refresh /></el-icon> 同步 KRL 到所有主机
              </el-button>
            </div>
            <el-divider />
            <div style="color: #999; font-size: 12px;">
              <p>💡 CA 公钥需要部署到所有 SSH 服务器</p>
              <p>💡 Principal 文件需要部署到 /etc/ssh/auth_principals/ 目录</p>
              <p>💡 KRL 需要定时同步到各服务器 /etc/ssh/krl/revoked_keys</p>
            </div>
          </div>
        </el-card>

        <!-- 证书统计 -->
        <el-card shadow="never" style="border-radius: 8px;">
          <template #header>
            <span style="font-weight: 600;">证书统计</span>
          </template>
          <el-row :gutter="12">
            <el-col :span="8" v-for="item in certStats" :key="item.label" style="text-align: center; padding: 12px 0;">
              <div style="font-size: 24px; font-weight: 700; color: item.color">{{ item.count }}</div>
              <div style="font-size: 12px; color: #999;">{{ item.label }}</div>
            </el-col>
          </el-row>
        </el-card>
      </el-col>
    </el-row>

    <!-- CA 公钥对话框 -->
    <el-dialog v-model="showPubKey" title="CA 公钥" width="600px">
      <div v-if="pubKeyContent">
        <div style="margin-bottom: 8px; font-weight: 600;">CA 公钥指纹：</div>
        <el-tag>{{ caInfo?.ca_pub_key_fp }}</el-tag>
        <div style="margin: 16px 0 8px; font-weight: 600;">服务端配置（/etc/ssh/ca_user_key.pub）：</div>
        <el-input type="textarea" :rows="3" :model-value="pubKeyContent" readonly />
        <el-button style="margin-top: 8px;" @click="copyText(pubKeyContent)">复制公钥</el-button>
      </div>
      <div v-else style="color: #999; text-align: center; padding: 20px;">
        请从 CA 服务器获取公钥：cat /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub
      </div>
    </el-dialog>

    <!-- Principal 配置对话框 -->
    <el-dialog v-model="showPrincipal" title="Principal 配置" width="600px">
      <div v-if="principalContent">
        <div style="margin-bottom: 8px; font-weight: 600;">文件路径：</div>
        <el-tag>/etc/ssh/auth_principals/{{ principalUser }}</el-tag>
        <div style="margin: 16px 0 8px; font-weight: 600;">文件内容：</div>
        <el-input type="textarea" :rows="6" :model-value="principalContent" readonly />
        <div style="margin-top: 8px; font-size: 12px; color: #999;">
          将此文件部署到目标服务器的 /etc/ssh/auth_principals/{{ principalUser }}
        </div>
      </div>
    </el-dialog>

    <!-- 参考文档 -->
    <el-dialog v-model="showRef" title="CA 搭建参考" width="700px">
      <div style="line-height: 1.8;">
        <h4>快速搭建 CA</h4>
        <pre style="background: #f5f7fa; padding: 12px; border-radius: 4px; font-size: 12px;">
# 1. 生成 CA 密钥对
mkdir -p /etc/ssh/ca/intermediate_ca
ssh-keygen -t ed25519 -f /etc/ssh/ca/intermediate_ca/intermediate_ca_key -N ""

# 2. 创建证书和 KRL 目录
mkdir -p /etc/ssh/ca/certs/hosts /etc/ssh/ca/certs/users /etc/ssh/ca/krl

# 3. 初始化 KRL
ssh-keygen -k -f /etc/ssh/ca/krl/revoked_keys -s /etc/ssh/ca/intermediate_ca/intermediate_ca_key

# 4. 查看 CA 公钥（用于配置服务端）
ssh-keygen -lf /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub
cat /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub
        </pre>
        <p style="color: #999; font-size: 12px; margin-top: 12px;">
          详细步骤请参考 <code>docs/SPEC-CA-SETUP.md</code>
        </p>
      </div>
    </el-dialog>

    <!-- KRL 批量同步结果 -->
    <el-dialog v-model="showKRLSyncResult" title="KRL 批量同步结果" width="650px">
      <div v-if="krlSyncResults.length > 0">
        <el-alert
          :type="krlSyncSuccessCount === krlSyncResults.length ? 'success' : 'warning'"
          :closable="false"
          style="margin-bottom: 16px;"
        >
          <template #title>
            {{ krlSyncMessage }}
          </template>
        </el-alert>
        <el-table :data="krlSyncResults" stripe size="small" style="width: 100%">
          <el-table-column prop="name" label="主机名" width="140" />
          <el-table-column prop="ip" label="IP" width="140" />
          <el-table-column prop="status" label="状态" width="80">
            <template #default="{ row }">
              <el-tag :type="row.status === 'success' ? 'success' : 'danger'" size="small">
                {{ row.status === 'success' ? '成功' : '失败' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="error" label="错误信息" show-overflow-tooltip />
        </el-table>
      </div>
      <div v-else style="text-align: center; padding: 20px; color: #999;">
        正在同步中，请稍候...
      </div>
      <template #footer>
        <el-button @click="showKRLSyncResult = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { caApi, certApi, hostApi } from '@/api'
import type { CAInfo } from '@/types'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Document, Refresh, Key, WarningFilled } from '@element-plus/icons-vue'

const caInfo = ref<CAInfo | null>(null)
const krlInfo = ref<string | null>(null)
const pubKeyContent = ref('')
const principalUser = ref('')
const principalContent = ref('')
const showPubKey = ref(false)
const showPrincipal = ref(false)
const showRef = ref(false)
const certStats = ref<{ label: string; count: number; color: string }[]>([])
const initLoading = ref(false)

onMounted(() => {
  refreshStatus()
})

async function refreshStatus() {
  try {
    const res = await caApi.status()
    caInfo.value = res.ca
    krlInfo.value = res.krl_info
  } catch {
    ElMessage.error('获取 CA 状态失败')
  }

  try {
    const stats = await certApi.stats()
    certStats.value = [
      { label: '总计', count: stats.total || 0, color: '#409eff' },
      { label: '活跃', count: stats.active || 0, color: '#67c23a' },
      { label: '即将过期', count: stats.expiring || 0, color: '#e6a23c' },
    ]
  } catch {
    // ignore
  }
}

async function handleInitCA() {
  try {
    await ElMessageBox.confirm(
      '即将初始化 CA（证书颁发机构），该操作将生成 CA 密钥对。\n\n请确保：\n1. 当前服务器安全可靠\n2. 操作者有管理员权限\n\n确认继续？',
      '初始化 CA',
      { confirmButtonText: '确认初始化', cancelButtonText: '取消', type: 'warning' }
    )
    initLoading.value = true
    await caApi.init()
    ElMessage.success('CA 初始化成功')
    await refreshStatus()
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(err?.error || 'CA 初始化失败')
    }
  } finally {
    initLoading.value = false
  }
}

async function checkPrincipal() {
  if (!principalUser.value) return
  try {
    const res = await caApi.principal(principalUser.value)
    principalContent.value = res.file_content
    showPrincipal.value = true
  } catch {
    ElMessage.error('获取 Principal 配置失败')
  }
}

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(() => ElMessage.success('已复制'))
}

// ====== KRL 批量同步 ======

const syncingAllKRL = ref(false)
const showKRLSyncResult = ref(false)
const krlSyncResults = ref<{ id: number; name: string; ip: string; status: string; error?: string }[]>([])
const krlSyncMessage = ref('')
const krlSyncSuccessCount = computed(() => krlSyncResults.value.filter(r => r.status === 'success').length)

async function handleSyncKRLToAll() {
  try {
    await ElMessageBox.confirm(
      '确定要将 KRL 同步到所有主机吗？该操作可能需要较长时间。',
      '批量同步 KRL',
      { confirmButtonText: '确认同步', cancelButtonText: '取消', type: 'warning' }
    )
    syncingAllKRL.value = true
    const res = await hostApi.batchSyncKRL()
    krlSyncResults.value = res.results || []
    krlSyncMessage.value = res.message || '同步完成'
    showKRLSyncResult.value = true
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(err?.error || '批量同步失败')
    }
  } finally {
    syncingAllKRL.value = false
  }
}
</script>
