<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索用户/主机" clearable style="width: 200px;" @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="typeFilter" placeholder="类型" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="主机证书" value="host" />
            <el-option label="用户证书" value="user" />
          </el-select>
          <el-select v-model="statusFilter" placeholder="状态" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="活跃" value="active" />
            <el-option label="已撤销" value="revoked" />
            <el-option label="已过期" value="expired" />
          </el-select>
          <el-button :type="showExpiring ? 'warning' : 'default'" @click="showExpiring = !showExpiring; loadData()">
            即将过期
          </el-button>
        </div>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="certs" v-loading="loading" stripe size="small">
        <el-table-column prop="serial" label="序列号" width="120" />
        <el-table-column prop="key_id" label="ID" width="200" show-overflow-tooltip />
        <el-table-column prop="cert_type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.cert_type === 'host' ? 'primary' : 'success'" size="small">
              {{ row.cert_type === 'host' ? '主机' : '用户' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="username" label="所属用户/主机" width="120" />
        <el-table-column prop="principals" label="Principal" width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : row.status === 'revoked' ? 'danger' : 'info'" size="small">
              {{ row.status === 'active' ? '活跃' : row.status === 'revoked' ? '已撤销' : '已过期' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="有效期" width="200">
          <template #default="{ row }">
            <div style="font-size: 12px;">
              {{ row.valid_after ? row.valid_after.substring(0, 10) : '-' }}
              ~ {{ row.valid_before ? row.valid_before.substring(0, 10) : '-' }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleView(row)">
              查看
            </el-button>
            <el-button v-if="row.status === 'active'" link type="danger" size="small" @click="handleRevoke(row)">
              撤销
            </el-button>
            <el-tag v-else type="info" size="small">已处理</el-tag>
          </template>
        </el-table-column>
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

    <!-- 撤销对话框 -->
    <el-dialog v-model="showRevoke" title="撤销证书" width="400px">
      <p>确定撤销序列号为 <strong>{{ revokeCert?.serial }}</strong> 的证书吗？</p>
      <el-input v-model="revokeReason" placeholder="撤销原因（可选）" />
      <template #footer>
        <el-button @click="showRevoke = false">取消</el-button>
        <el-button type="danger" @click="confirmRevoke" :loading="revoking">确认撤销</el-button>
      </template>
    </el-dialog>

    <!-- 证书详情对话框 -->
    <el-dialog v-model="showDetail" title="证书详情" width="700px">
      <div v-if="detailCert" style="font-size: 13px;">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="序列号" :span="2">
            <code>{{ detailCert.serial }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="Key ID" :span="2">
            <code>{{ detailCert.key_id }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="类型">
            <el-tag :type="detailCert.cert_type === 'host' ? 'primary' : 'success'" size="small">
              {{ detailCert.cert_type === 'host' ? '主机证书' : '用户证书' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="detailCert.status === 'active' ? 'success' : detailCert.status === 'revoked' ? 'danger' : 'info'" size="small">
              {{ detailCert.status === 'active' ? '活跃' : detailCert.status === 'revoked' ? '已撤销' : '已过期' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="所属用户/主机">{{ detailCert.username }}</el-descriptions-item>
          <el-descriptions-item label="签发者">{{ detailCert.issued_by }}</el-descriptions-item>
          <el-descriptions-item label="CA 指纹" :span="2">
            <code style="font-size: 11px;">{{ detailCert.ca_pub_key_fp }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="Principal" :span="2">
            <code>{{ detailCert.principals }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="有效期">
            {{ detailCert.valid_after?.substring(0, 10) }} ~ {{ detailCert.valid_before?.substring(0, 10) }}
          </el-descriptions-item>
          <el-descriptions-item label="撤销原因" v-if="detailCert.revoke_reason">
            {{ detailCert.revoke_reason }}
          </el-descriptions-item>
        </el-descriptions>

        <!-- 证书内容 -->
        <el-collapse style="margin-top: 16px;">
          <el-collapse-item title="证书文件内容（OpenSSH 格式）" name="content">
            <div style="position: relative;">
              <el-button size="small" style="position: absolute; top: 0; right: 0; z-index: 1;" @click="copyText(detailCertContent)">
                复制
              </el-button>
              <pre style="font-size: 11px; background: #f5f7fa; padding: 12px; border-radius: 4px; overflow-x: auto; white-space: pre-wrap; margin-top: 0;">{{ detailCertContent || '无法读取证书内容' }}</pre>
            </div>
          </el-collapse-item>
        </el-collapse>

        <!-- 续签按钮 -->
        <div v-if="detailCert?.status === 'active'" style="margin-top: 16px; text-align: right;">
          <el-button type="primary" @click="openRenewDialog">续签</el-button>
        </div>
      </div>
      <div v-else style="text-align: center; padding: 20px; color: #999;">
        加载中...
      </div>
    </el-dialog>

    <!-- 续签对话框 -->
    <el-dialog v-model="showRenew" title="续签证书" width="420px">
      <el-form label-width="120px">
        <el-form-item label="证书">
          <el-tag>{{ renewCertInfo?.key_id }}</el-tag>
        </el-form-item>
        <el-form-item label="有效期（天）" required>
          <el-input-number v-model="renewValidity" :min="1" :max="3650" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="撤销旧证书">
          <el-switch v-model="renewRevokeOld" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">开启后将撤销原证书，注意正在使用旧证书的会话可能受影响</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showRenew = false">取消</el-button>
        <el-button type="primary" @click="confirmRenew" :loading="renewing">确认续签</el-button>
      </template>
    </el-dialog>

    <!-- 续签成功 -->
    <el-dialog v-model="showRenewResult" title="续签成功" width="600px">
      <el-alert type="success" :closable="false" style="margin-bottom: 16px;">
        <template #title>证书续签成功！新证书信息如下：</template>
      </el-alert>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="新序列号" :span="2"><code>{{ renewResult?.serial }}</code></el-descriptions-item>
        <el-descriptions-item label="Key ID" :span="2"><code>{{ renewResult?.key_id }}</code></el-descriptions-item>
        <el-descriptions-item label="有效期">
          {{ renewResult?.validity_days }} 天
        </el-descriptions-item>
        <el-descriptions-item label="旧证书">
          <el-tag type="warning" size="small">{{ renewRevokeOld ? '已撤销' : '保留' }}</el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="showRenewResult = false; showDetail = false; loadData()">完成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { certApi } from '@/api'
import type { Certificate } from '@/types'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'

const certs = ref<Certificate[]>([])
const loading = ref(false)
const search = ref('')
const typeFilter = ref('')
const statusFilter = ref('')
const showExpiring = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

// 撤销
const showRevoke = ref(false)
const revokeCert = ref<Certificate>()
const revokeReason = ref('')
const revoking = ref(false)

// 详情
const showDetail = ref(false)
const detailCert = ref<Certificate>()
const detailCertContent = ref('')

// 续签
const showRenew = ref(false)
const renewCertInfo = ref<Certificate>()
const renewValidity = ref(30)
const renewRevokeOld = ref(false)
const renewing = ref(false)
const showRenewResult = ref(false)
const renewResult = ref<any>({})

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await certApi.list({
      keyword: search.value || undefined,
      type: typeFilter.value || undefined,
      status: statusFilter.value || undefined,
      expiring: showExpiring.value ? 'true' : undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    certs.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载证书列表失败')
  } finally {
    loading.value = false
  }
}

function handleRevoke(row: Certificate) {
  revokeCert.value = row
  revokeReason.value = ''
  showRevoke.value = true
}

async function confirmRevoke() {
  if (!revokeCert.value) return
  revoking.value = true
  try {
    await certApi.revoke(revokeCert.value.id, revokeReason.value)
    ElMessage.success('证书已撤销')
    showRevoke.value = false
    loadData()
  } catch {
    ElMessage.error('撤销失败')
  } finally {
    revoking.value = false
  }
}

async function handleView(row: Certificate) {
  detailCert.value = row
  detailCertContent.value = ''
  showDetail.value = true
  try {
    const res = await certApi.get(row.id)
    detailCertContent.value = res.cert_content || ''
  } catch {
    detailCertContent.value = '无法读取证书内容'
  }
}

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(() => ElMessage.success('已复制'))
}

function openRenewDialog() {
  if (!detailCert.value) return
  renewCertInfo.value = detailCert.value
  const validDays = Math.ceil((new Date(detailCert.value.valid_before).getTime() - new Date(detailCert.value.valid_after).getTime()) / (1000 * 60 * 60 * 24))
  renewValidity.value = validDays > 0 ? validDays : 30
  renewRevokeOld.value = false
  renewResult.value = {}
  showRenew.value = true
}

async function confirmRenew() {
  if (!renewCertInfo.value) return
  renewing.value = true
  try {
    const res = await certApi.renew(renewCertInfo.value.id, {
      validity_days: renewValidity.value,
      revoke_old: renewRevokeOld.value || undefined,
    })
    renewResult.value = res
    showRenew.value = false
    showRenewResult.value = true
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '续签失败')
  } finally {
    renewing.value = false
  }
}
</script>
