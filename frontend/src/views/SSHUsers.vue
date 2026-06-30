<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索用户" clearable style="width: 200px;"
            @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="statusFilter" placeholder="状态" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="活跃" value="active" />
            <el-option label="已禁用" value="disabled" />
          </el-select>
        </div>
        <el-button type="primary" @click="showAdd = true">
          <el-icon><Plus /></el-icon> 添加 SSH 用户
        </el-button>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="users" v-loading="loading" stripe size="small">
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="display_name" label="显示名" width="120" />
        <el-table-column prop="has_pub_key" label="公钥" width="60">
          <template #default="{ row }">
            <el-tag :type="row.has_pub_key ? 'success' : 'info'" size="small">
              {{ row.has_pub_key ? '有' : '无' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="70">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small">
              {{ row.status === 'active' ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ new Date(row.created_at).toLocaleString() }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button link type="primary" size="small" :disabled="!row.has_pub_key" @click="handleSignCert(row)">签发证书</el-button>
            <el-button v-if="row.has_pub_key" link type="primary" size="small" @click="handleRenewCert(row)">续签证书</el-button>
            <el-popconfirm title="此操作不可恢复，确定删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button link type="danger" size="small">删除</el-button>
              </template>
            </el-popconfirm>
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

    <!-- 添加 SSH 用户 -->
    <el-dialog v-model="showAdd" title="添加 SSH 用户" width="480px">
      <el-form :model="addForm" label-width="100px">
        <el-form-item label="用户名" required>
          <el-input v-model="addForm.username" placeholder="SSH 登录名" />
        </el-form-item>
        <el-form-item label="显示名">
          <el-input v-model="addForm.display_name" placeholder="中英文名" />
        </el-form-item>
        <el-form-item label="公钥">
          <el-input v-model="addForm.public_key" type="textarea" :rows="3" placeholder="ssh-ed25519 AAA...（可选，后续可上传）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAdd = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑 SSH 用户 -->
    <el-dialog v-model="showEdit" :title="'编辑 SSH 用户 - ' + editUser?.username" width="520px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="显示名">
          <el-input v-model="editForm.display_name" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="editForm.status">
            <el-option label="正常" value="active" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="公钥">
          <el-input v-model="editForm.public_key" type="textarea" :rows="3" placeholder="ssh-ed25519 AAA... 用户公钥" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="confirmEdit">确认更新</el-button>
      </template>
    </el-dialog>

    <!-- 签发证书 -->
    <el-dialog v-model="showCert" title="签发 SSH 用户证书" width="500px">
      <el-form label-width="120px">
        <el-form-item label="用户">
          <el-tag>{{ certUser?.username }}</el-tag>
        </el-form-item>
        <el-form-item label="Principal">
          <el-input v-model="certPrincipals" placeholder="用户名,角色" />
          <div style="font-size: 12px; color: #999; margin-top: 4px;">证书主体名称，以逗号分隔</div>
        </el-form-item>
        <el-form-item label="有效期（天）">
          <el-input-number v-model="certValidity" :min="1" :max="365" />
        </el-form-item>
        <el-form-item label="源 IP 限制">
          <el-input v-model="certSourceIP" placeholder="如 10.0.0.0/8" />
          <div style="font-size: 12px; color: #999; margin-top: 4px;">限制登录源 IP 段（可选）</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCert = false">取消</el-button>
        <el-button type="primary" @click="confirmCert" :loading="signing">签发证书</el-button>
      </template>

      <div v-if="certResult" style="margin-top: 16px;">
        <el-alert type="success" :closable="false">
          <template #title>证书签发成功！</template>
        </el-alert>
        <el-input type="textarea" :rows="4" :model-value="certResult" readonly style="margin-top: 12px;" />
        <div style="margin-top: 8px; display: flex; gap: 8px;">
          <el-button @click="copyText(certResult)">复制证书内容</el-button>
          <el-button type="primary" @click="openDeployDialog">部署到主机</el-button>
        </div>
      </div>
    </el-dialog>

    <!-- 部署用户证书到主机 -->
    <el-dialog v-model="showDeploy" title="部署用户证书到主机" width="500px">
      <el-form label-width="100px">
        <el-form-item label="SSH 用户">
          <el-tag>{{ certUser?.username }}</el-tag>
        </el-form-item>
        <el-form-item label="目标主机" required>
          <el-select v-model="deployHostId" placeholder="选择主机" style="width: 100%;" filterable>
            <el-option
              v-for="h in hosts"
              :key="h.id"
              :label="`${h.name} (${h.ip})`"
              :value="h.id"
            >
              <span>{{ h.name }}</span>
              <span style="color: #999; margin-left: 8px;">{{ h.ip }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="目标用户">
          <el-input v-model="deployTargetUser" placeholder="默认与 SSH 用户名相同" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">远程主机的系统用户名，不存在则自动创建</div>
        </el-form-item>
        <el-form-item label="密钥文件名">
          <el-input v-model="deployKeyFilename" placeholder="id_ed25519" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">对应私钥文件名（不含 -cert.pub 后缀）</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDeploy = false">取消</el-button>
        <el-button type="primary" @click="confirmDeploy" :loading="deploying">确认部署</el-button>
      </template>
    </el-dialog>

    <!-- 续签证书对话框 -->
    <el-dialog v-model="showRenewCert" title="续签用户证书" width="480px">
      <el-form label-width="120px">
        <el-form-item label="用户">
          <el-tag>{{ renewCertUser?.username }}</el-tag>
        </el-form-item>
        <el-form-item label="有效期（天）" required>
          <el-input-number v-model="renewCertValidity" :min="1" :max="365" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="撤销旧证书">
          <el-switch v-model="renewCertRevokeOld" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showRenewCert = false">取消</el-button>
        <el-button type="primary" @click="confirmRenewCert" :loading="renewingCert">确认续签</el-button>
      </template>

      <div v-if="renewCertResult" style="margin-top: 16px;">
        <el-alert type="success" :closable="false">
          <template #title>证书续签成功！</template>
        </el-alert>
        <el-input type="textarea" :rows="4" :model-value="renewCertResult" readonly style="margin-top: 12px;" />
        <div style="margin-top: 8px; display: flex; gap: 8px;">
          <el-button @click="copyText(renewCertResult)">复制证书内容</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { sshUserApi, hostApi } from '@/api'
import type { SSHUserVO, Host } from '@/types'
import { ElMessage } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'

const users = ref<SSHUserVO[]>([])
const loading = ref(false)
const search = ref('')
const statusFilter = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const showAdd = ref(false)
const addForm = reactive({ username: '', display_name: '', public_key: '' })

const showEdit = ref(false)
const editUser = ref<SSHUserVO>()
const editForm = reactive({ display_name: '', status: 'active', public_key: '' })

const showCert = ref(false)
const certUser = ref<SSHUserVO>()
const certPrincipals = ref('')
const certValidity = ref(30)
const certSourceIP = ref('')
const certResult = ref('')
const signing = ref(false)

const showDeploy = ref(false)
const hosts = ref<Host[]>([])
const deployHostId = ref<number>()
const deployTargetUser = ref('')
const deployKeyFilename = ref('id_ed25519')
const deploying = ref(false)

// 续签证书
const showRenewCert = ref(false)
const renewCertUser = ref<SSHUserVO>()
const renewCertValidity = ref(30)
const renewCertRevokeOld = ref(false)
const renewingCert = ref(false)
const renewCertResult = ref('')

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await sshUserApi.list({
      keyword: search.value || undefined,
      status: statusFilter.value || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    users.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载 SSH 用户列表失败')
  } finally {
    loading.value = false
  }
}

async function confirmAdd() {
  try {
    await sshUserApi.create(addForm)
    ElMessage.success('添加成功')
    showAdd.value = false
    Object.assign(addForm, { username: '', display_name: '', public_key: '' })
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '添加失败')
  }
}

async function handleEdit(row: SSHUserVO) {
  editUser.value = row
  editForm.display_name = row.display_name
  editForm.status = row.status
  editForm.public_key = ''
  showEdit.value = true
  // 异步获取用户公钥
  try {
    const detail = await sshUserApi.get(row.id)
    editForm.public_key = detail.public_key || ''
  } catch {
    // 获取失败使用空值
  }
}

async function confirmEdit() {
  if (!editUser.value) return
  try {
    await sshUserApi.update(editUser.value.id, {
      display_name: editForm.display_name,
      status: editForm.status,
      public_key: editForm.public_key || undefined,
    })
    ElMessage.success('已更新')
    showEdit.value = false
    loadData()
  } catch {
    ElMessage.error('更新失败')
  }
}

function handleSignCert(row: SSHUserVO) {
  certUser.value = row
  certPrincipals.value = row.username
  certValidity.value = 30
  certSourceIP.value = ''
  certResult.value = ''
  showCert.value = true
}

async function confirmCert() {
  if (!certUser.value) return
  signing.value = true
  try {
    const res = await sshUserApi.signCert(certUser.value.id, {
      principals: certPrincipals.value,
      validity_days: certValidity.value,
      source_ip_restriction: certSourceIP.value || undefined,
    })
    certResult.value = res.cert_content
    ElMessage.success('证书签发成功')
  } catch (err: any) {
    ElMessage.error(err?.error || '签发失败')
  } finally {
    signing.value = false
  }
}

async function handleDelete(id: number) {
  try {
    await sshUserApi.delete(id)
    ElMessage.success('已删除')
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '删除失败')
  }
}

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(() => ElMessage.success('已复制'))
}

async function openDeployDialog() {
  deployHostId.value = undefined
  deployTargetUser.value = certUser.value?.username || ''
  deployKeyFilename.value = 'id_ed25519'
  showDeploy.value = true
  if (hosts.value.length === 0) {
    try {
      const res = await hostApi.list({ page: 1, page_size: 200, role: 'client' })
      hosts.value = res.data
    } catch {
      ElMessage.error('加载主机列表失败')
    }
  }
}

async function confirmDeploy() {
  if (!deployHostId.value) {
    ElMessage.warning('请选择目标主机')
    return
  }
  if (!certResult.value) {
    ElMessage.warning('请先签发证书')
    return
  }
  deploying.value = true
  try {
    await hostApi.deployUserCert(deployHostId.value, {
      cert_content: certResult.value,
      target_user: deployTargetUser.value || undefined,
      key_filename: deployKeyFilename.value || 'id_ed25519',
    })
    ElMessage.success('用户证书部署完成')
    showDeploy.value = false
  } catch (err: any) {
    ElMessage.error(err?.error || '部署失败')
  } finally {
    deploying.value = false
  }
}

function handleRenewCert(row: SSHUserVO) {
  renewCertUser.value = row
  renewCertValidity.value = 30
  renewCertRevokeOld.value = false
  renewCertResult.value = ''
  showRenewCert.value = true
}

async function confirmRenewCert() {
  if (!renewCertUser.value) return
  renewingCert.value = true
  try {
    const res = await sshUserApi.renewCert(renewCertUser.value.id, {
      validity_days: renewCertValidity.value,
      revoke_old: renewCertRevokeOld.value || undefined,
    })
    renewCertResult.value = res.cert_content
    ElMessage.success('证书续签成功')
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || err?.error || '续签失败')
  } finally {
    renewingCert.value = false
  }
}
</script>
