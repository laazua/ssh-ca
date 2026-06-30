<template>
  <div>
    <!-- 工具栏 -->
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索主机名 / IP" clearable style="width: 240px;" @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="statusFilter" placeholder="状态" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="在线" value="online" />
            <el-option label="离线" value="offline" />
            <el-option label="未知" value="unknown" />
          </el-select>
          <el-select v-model="roleFilter" placeholder="角色" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="服务器" value="server" />
            <el-option label="客户端" value="client" />
          </el-select>
          <el-button @click="batchProbe" :loading="probing">
            <el-icon><Connection /></el-icon> 批量探测
          </el-button>
        </div>
        <el-button type="primary" @click="showAdd = true">
          <el-icon><Plus /></el-icon> 添加主机
        </el-button>
      </div>
    </el-card>

    <!-- 主机列表 -->
    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="hosts" v-loading="loading" stripe size="small" style="width: 100%">
        <el-table-column prop="name" label="名称" width="140" />
        <el-table-column prop="ip" label="IP 地址" width="140" />
        <el-table-column prop="ssh_port" label="端口" width="70" />
        <el-table-column prop="os_type" label="系统" width="80" />
        <el-table-column prop="hostname" label="主机名" width="150" show-overflow-tooltip />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="{ row }">
            <el-tag :type="row.role === 'client' ? 'warning' : 'primary'" size="small" style="cursor: pointer;" @click="handleToggleRole(row)">
              {{ row.role === 'client' ? '客户端' : '服务器' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'online' ? 'success' : row.status === 'offline' ? 'danger' : 'info'" size="small">
              {{ row.status === 'online' ? '在线' : row.status === 'offline' ? '离线' : '未知' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="has_cert" label="证书" width="60">
          <template #default="{ row }">
            <el-tag :type="row.has_cert ? 'success' : 'info'" size="small">
              {{ row.has_cert ? '有' : '无' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="deploy_status" label="部署状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.deploy_status === 'success' ? 'success' : row.deploy_status === 'failed' ? 'danger' : 'warning'" size="small">
              {{ row.deploy_status === 'success' ? '已部署' : row.deploy_status === 'failed' ? '失败' : '待部署' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="520" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleProbe(row)">探测</el-button>

            <!-- 服务器操作 -->
            <template v-if="row.role !== 'client'">
              <el-button link type="primary" size="small" :disabled="!row.public_key" @click="handleSignCert(row)">签发证书</el-button>
              <el-button v-if="row.has_cert" link type="primary" size="small" @click="handleRenewCert(row)">续签证书</el-button>
              <el-button link type="primary" size="small" @click="handleDeploy(row)">部署</el-button>
              <el-button link type="primary" size="small" @click="handleDeployPrincipal(row)">部署 Principal</el-button>
              <el-button link type="primary" size="small" @click="handleCheckConfig(row)">检查</el-button>
              <el-button
                link type="danger" size="small"
                :disabled="row.deploy_status !== 'success'"
                @click="handleDisablePasswordAuth(row)"
              >关闭密码</el-button>
            </template>

            <!-- 客户端操作 -->
            <template v-if="row.role === 'client'">
              <el-tooltip content="推送 @cert-authority 到客户端 known_hosts" placement="top">
                <el-button link type="primary" size="small" @click="handleDeployClientConfig(row)">部署信任</el-button>
              </el-tooltip>
            </template>

            <!-- 编辑 -->
            <el-button link type="primary" size="small" @click="handleEdit(row)">编辑</el-button>

            <!-- KRL 同步（所有角色） -->
            <el-button link type="primary" size="small" :loading="syncingKRL" @click="handleSyncKRL(row)">同步 KRL</el-button>

            <el-popconfirm title="确定删除该主机？" @confirm="handleDelete(row)">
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

    <!-- 添加主机对话框 -->
    <el-dialog v-model="showAdd" title="添加主机" width="520px">
      <el-form :model="hostForm" label-width="100px">
        <el-form-item label="主机名称" required>
          <el-input v-model="hostForm.name" placeholder="如 web01" />
        </el-form-item>
        <el-form-item label="IP 地址" required>
          <el-input v-model="hostForm.ip" placeholder="如 10.0.1.50" />
        </el-form-item>
        <el-form-item label="SSH 端口">
          <el-input-number v-model="hostForm.ssh_port" :min="1" :max="65535" :step="1" />
        </el-form-item>
        <el-form-item label="主机名">
          <el-input v-model="hostForm.hostname" placeholder="FQDN，如 web01.example.com" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="hostForm.role">
            <el-option label="服务器" value="server" />
            <el-option label="客户端" value="client" />
          </el-select>
        </el-form-item>
        <el-form-item label="SSH 用户">
          <el-input v-model="hostForm.ssh_user" placeholder="如 root" />
        </el-form-item>
        <el-form-item label="SSH 密钥路径">
          <el-input v-model="hostForm.ssh_key_path" placeholder="如 /root/.ssh/id_ed25519">
            <template #append>
              <el-tooltip content="留空则使用管理系统默认密钥" placement="top">
                <el-icon><InfoFilled /></el-icon>
              </el-tooltip>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="SSH 密码">
          <el-input v-model="hostForm.ssh_password" type="password" show-password placeholder="密钥认证失败时尝试用密码" />
        </el-form-item>
        <el-form-item label="目标用户">
          <el-input v-model="hostForm.target_user" placeholder="root" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">
            部署信任配置时的默认目标系统用户
          </div>
        </el-form-item>
        <el-form-item label="操作系统">
          <el-select v-model="hostForm.os_type">
            <el-option label="Linux" value="linux" />
            <el-option label="macOS" value="macos" />
          </el-select>
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="hostForm.tags" placeholder="逗号分隔" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="hostForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAdd = false">取消</el-button>
        <el-button type="primary" @click="handleAdd">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑主机对话框 -->
    <el-dialog v-model="showEdit" title="编辑主机" width="520px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="主机名称" required>
          <el-input v-model="editForm.name" placeholder="如 web01" />
        </el-form-item>
        <el-form-item label="IP 地址" required>
          <el-input v-model="editForm.ip" placeholder="如 10.0.1.50" />
        </el-form-item>
        <el-form-item label="SSH 端口">
          <el-input-number v-model="editForm.ssh_port" :min="1" :max="65535" :step="1" />
        </el-form-item>
        <el-form-item label="主机名">
          <el-input v-model="editForm.hostname" placeholder="FQDN，如 web01.example.com" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="editForm.role">
            <el-option label="服务器" value="server" />
            <el-option label="客户端" value="client" />
          </el-select>
        </el-form-item>
        <el-form-item label="SSH 用户">
          <el-input v-model="editForm.ssh_user" placeholder="如 root" />
        </el-form-item>
        <el-form-item label="SSH 密钥路径">
          <el-input v-model="editForm.ssh_key_path" placeholder="如 /root/.ssh/id_ed25519" />
        </el-form-item>
        <el-form-item label="SSH 密码">
          <el-input v-model="editForm.ssh_password" type="password" show-password placeholder="留空则不修改" />
        </el-form-item>
        <el-form-item label="目标用户">
          <el-input v-model="editForm.target_user" placeholder="root" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">
            部署信任配置时的默认目标系统用户
          </div>
        </el-form-item>
        <el-form-item label="操作系统">
          <el-select v-model="editForm.os_type">
            <el-option label="Linux" value="linux" />
            <el-option label="macOS" value="macos" />
          </el-select>
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="editForm.tags" placeholder="逗号分隔" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="editForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="confirmEdit" :loading="editing">确认修改</el-button>
      </template>
    </el-dialog>

    <!-- 部署对话框 -->
    <el-dialog v-model="showDeploy" title="部署证书到主机" width="600px">
      <div v-if="deployInfo">
        <el-alert type="info" :closable="false" style="margin-bottom: 16px;">
          <template #title>
            将部署证书到 {{ deployInfo.name }} ({{ deployInfo.ip }})
          </template>
        </el-alert>
        <div style="margin-bottom: 12px;">
          <div style="font-weight: 600; margin-bottom: 8px;">证书内容：</div>
          <el-input type="textarea" :rows="4" :model-value="deployCertContent" readonly />
        </div>
        <el-checkbox v-model="deployWithCA" label="同时部署 CA 公钥和配置 sshd" />
      </div>
      <template #footer>
        <el-button @click="showDeploy = false">取消</el-button>
        <el-button type="primary" @click="confirmDeploy" :loading="deploying">确认部署</el-button>
      </template>
    </el-dialog>

    <!-- 签发证书确认 -->
    <el-dialog v-model="showSignDialog" title="签发主机证书" width="420px">
      <el-form label-width="120px">
        <el-form-item label="有效期（天）" required>
          <el-input-number v-model="certValidity" :min="1" :max="3650" :step="1" style="width: 100%;" />
        </el-form-item>
        <el-form-item label="主机名">
          <span>{{ certHost?.name }} ({{ certHost?.ip }})</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showSignDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmSignCert" :loading="signing">确认签发</el-button>
      </template>
    </el-dialog>

    <!-- 证书内容展示 -->
    <el-dialog v-model="showCert" title="证书签发成功" width="700px">
      <el-alert type="success" :closable="false" style="margin-bottom: 16px;">
        <template #title>证书已签发！请复制以下内容并部署到目标主机。</template>
      </el-alert>

      <div style="margin-bottom: 8px; font-weight: 600;">主机证书：</div>
      <el-input type="textarea" :rows="3" :model-value="signResult.cert_content" readonly style="margin-bottom: 16px;" />

      <div style="margin-bottom: 8px; font-weight: 600;">主机名/Principal：</div>
      <el-tag>{{ signResult.principals }}</el-tag>

      <div style="margin-top: 16px;">
        <el-button type="primary" @click="showDeploy = true; deployCertContent = signResult.cert_content">部署到主机</el-button>
        <el-button @click="copyText(signResult.cert_content)">复制证书</el-button>
      </div>
    </el-dialog>

    <!-- 检查配置结果 -->
    <el-dialog v-model="showCheck" title="主机 CA 配置检查" width="500px">
      <div v-if="checkResult">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="在线状态">
            <el-tag :type="checkResult.online ? 'success' : 'danger'" size="small">
              {{ checkResult.online ? '在线' : '离线' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="CA 公钥">
            <el-tag :type="checkResult.has_ca_key ? 'success' : 'danger'" size="small">
              {{ checkResult.has_ca_key ? '已部署' : '未部署' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="主机证书">
            <el-tag :type="checkResult.has_host_cert ? 'success' : 'danger'" size="small">
              {{ checkResult.has_host_cert ? '已部署' : '未部署' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="sshd 配置">
            <el-tag :type="checkResult.sshd_configured ? 'success' : 'danger'" size="small">
              {{ checkResult.sshd_configured ? '已配置' : '未配置' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="KRL">
            <el-tag :type="checkResult.has_krl ? 'success' : 'info'" size="small">
              {{ checkResult.has_krl ? '已配置' : '未配置' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="密码认证">
            <el-tag :type="checkResult.password_auth_enabled ? 'warning' : 'success'" size="small">
              {{ checkResult.password_auth_enabled ? '开启 ⚠️' : '已关闭' }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>
      </div>
      <template #footer>
        <el-button @click="showCheck = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 客户端信任配置部署对话框 -->
    <el-dialog v-model="showClientConfig" title="部署客户端信任配置" width="520px">
      <div v-if="clientConfigHost">
        <el-alert type="info" :closable="false" style="margin-bottom: 16px;">
          <template #title>
            将配置 {{ clientConfigHost.name }} ({{ clientConfigHost.ip }}) 信任 CA 签发的主机证书
          </template>
        </el-alert>
        <el-form label-width="100px">
          <el-form-item label="域名模式" required>
            <el-input v-model="clientDomainPattern" placeholder="如 *.example.com 或 IP" />
            <div style="font-size: 12px; color: #909399; margin-top: 4px;">
              匹配的服务器主机名模式，支持通配符或 IP 地址
            </div>
          </el-form-item>
          <el-form-item label="目标用户" required>
            <el-input v-model="clientTargetUser" placeholder="root" />
            <div style="font-size: 12px; color: #909399; margin-top: 4px;">
              用户不存在时将自动创建，默认 root
            </div>
          </el-form-item>
        </el-form>
        <div style="background: #f5f7fa; padding: 12px; border-radius: 6px; font-size: 13px;">
          <div style="font-weight: 600; margin-bottom: 8px;">将写入以下内容到客户端 ~/.ssh/known_hosts：</div>
          <el-input type="textarea" :rows="2" readonly :model-value="previewCertAuthLine" />
        </div>
      </div>
      <template #footer>
        <el-button @click="showClientConfig = false">取消</el-button>
        <el-button type="primary" @click="confirmDeployClientConfig" :loading="deployingClientConfig">确认部署</el-button>
      </template>
    </el-dialog>

    <!-- Principal 部署对话框 -->
    <el-dialog v-model="showPrincipalDeploy" title="部署 Principal 配置" width="520px">
      <div v-if="principalDeployHost">
        <el-alert type="info" :closable="false" style="margin-bottom: 16px;">
          <template #title>
            将部署 Principal 文件到 {{ principalDeployHost.name }} ({{ principalDeployHost.ip }})
          </template>
        </el-alert>
        <el-form label-width="100px">
          <el-form-item label="用户名" required>
            <el-input v-model="principalDeployUsername" placeholder="如 zhangsan" />
          </el-form-item>
          <el-form-item label="Principals" required>
            <el-input
              v-model="principalDeployPrincipals"
              type="textarea"
              :rows="4"
              placeholder="每行一个 principal，如 developer,devops"
            />
            <div style="font-size: 12px; color: #909399; margin-top: 4px;">
              将写入远程主机 /etc/ssh/auth_principals/{{ principalDeployUsername }}
            </div>
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="showPrincipalDeploy = false">取消</el-button>
        <el-button type="primary" @click="confirmDeployPrincipal" :loading="deployingPrincipal">确认部署</el-button>
      </template>
    </el-dialog>

    <!-- 续签主机证书对话框 -->
    <el-dialog v-model="showRenewCert" title="续签主机证书" width="500px">
      <div v-if="renewCertHost">
        <el-alert type="info" :closable="false" style="margin-bottom: 16px;">
          <template #title>将续签 {{ renewCertHost.name }} ({{ renewCertHost.ip }}) 的证书并自动部署</template>
        </el-alert>
        <el-form label-width="130px">
          <el-form-item label="有效期（天）" required>
            <el-input-number v-model="renewCertValidity" :min="1" :max="3650" style="width: 100%;" />
          </el-form-item>
          <el-form-item label="撤销旧证书">
            <el-switch v-model="renewCertRevokeOld" />
          </el-form-item>
          <el-form-item label="自动部署">
            <el-switch v-model="renewCertDeploy" />
          </el-form-item>
          <template v-if="renewCertDeploy">
            <el-form-item label="部署 CA 公钥">
              <el-switch v-model="renewCertDeployCA" />
            </el-form-item>
            <el-form-item label="配置 sshd">
              <el-switch v-model="renewCertDeploySSHD" />
            </el-form-item>
          </template>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="showRenewCert = false">取消</el-button>
        <el-button type="primary" @click="confirmRenewCert" :loading="renewingCert">确认续签</el-button>
      </template>
    </el-dialog>

    <!-- 续签成功 -->
    <el-dialog v-model="showRenewCertResult" title="续签成功" width="600px">
      <el-alert type="success" :closable="false" style="margin-bottom: 16px;">
        <template #title>证书续签并部署成功！</template>
      </el-alert>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="新序列号" :span="2"><code>{{ renewCertResult?.serial }}</code></el-descriptions-item>
        <el-descriptions-item label="Key ID" :span="2"><code>{{ renewCertResult?.key_id }}</code></el-descriptions-item>
        <el-descriptions-item label="有效期">{{ renewCertResult?.validity_days }} 天</el-descriptions-item>
        <el-descriptions-item label="部署状态">
          <el-tag type="success" size="small">已部署</el-tag>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="showRenewCertResult = false; loadData()">完成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { hostApi, caApi } from '@/api'
import type { Host, HostForm, ServerStatus } from '@/types'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search, Plus, Connection } from '@element-plus/icons-vue'

/** 从 Axios 错误中提取服务端错误消息 */
function getApiError(err: any, fallback: string): string {
  if (err?.response?.data?.error) return err.response.data.error
  if (err?.response?.data?.message) return err.response.data.message
  if (typeof err === 'string') return err
  return fallback
}

const hosts = ref<Host[]>([])
const loading = ref(false)
const search = ref('')
const statusFilter = ref('')
const roleFilter = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const probing = ref(false)

// 添加
const showAdd = ref(false)
const hostForm = reactive<HostForm>({
  name: '', ip: '', ssh_port: 22, os_type: 'linux',
  role: 'server', hostname: '', tags: '', remark: '', ssh_user: '',
  ssh_key_path: '', ssh_password: '',
})

// 签发证书
const showSignDialog = ref(false)
const signing = ref(false)
const certHost = ref<Host>()
const certValidity = ref(365)
const showCert = ref(false)
const signResult = ref<any>({})

// 部署
const showDeploy = ref(false)
const deployHost = ref<Host>()
const deployCertContent = ref('')
const deployWithCA = ref(true)
const deploying = ref(false)
const deployInfo = ref<Host>()

// 编辑
const showEdit = ref(false)
const editing = ref(false)
const editingId = ref(0)
const editForm = reactive({
  name: '',
  ip: '',
  ssh_port: 22,
  hostname: '',
  role: 'server',
  ssh_user: '',
  ssh_key_path: '',
  ssh_password: '',
  target_user: '',
  os_type: 'linux',
  tags: '',
  remark: '',
})

// 检查
const showCheck = ref(false)
const checkResult = ref<ServerStatus>()

// 续签证书
const showRenewCert = ref(false)
const renewCertHost = ref<Host>()
const renewCertValidity = ref(365)
const renewCertRevokeOld = ref(false)
const renewCertDeploy = ref(true)
const renewCertDeployCA = ref(true)
const renewCertDeploySSHD = ref(true)
const renewingCert = ref(false)
const showRenewCertResult = ref(false)
const renewCertResult = ref<any>({})

// 客户端信任配置部署
const showClientConfig = ref(false)
const clientConfigHost = ref<Host>()
const clientDomainPattern = ref('*.example.com')
const clientTargetUser = ref('root')
const deployingClientConfig = ref(false)
const clientCAPubKey = ref('')
const previewCertAuthLine = computed(() => {
  if (!clientCAPubKey.value) return `@cert-authority ${clientDomainPattern.value} <CA_PUBLIC_KEY>`
  return `@cert-authority ${clientDomainPattern.value} ${clientCAPubKey.value}`
})

onMounted(() => {
  loadData()
  fetchCAPubKey()
})

async function fetchCAPubKey() {
  try {
    const res = await caApi.pubkeyContent()
    clientCAPubKey.value = res?.pubkey_content || ''
  } catch {
    // 静默失败，预览区用占位符
  }
}

async function loadData() {
  loading.value = true
  try {
    const res = await hostApi.list({
      keyword: search.value || undefined,
      status: statusFilter.value || undefined,
      role: roleFilter.value || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    hosts.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载主机列表失败')
  } finally {
    loading.value = false
  }
}

async function handleAdd() {
  try {
    await hostApi.create(hostForm)
    ElMessage.success('主机添加成功')
    showAdd.value = false
    Object.assign(hostForm, { name: '', ip: '', ssh_port: 22, os_type: 'linux', role: 'server', hostname: '', tags: '', remark: '', ssh_user: '', ssh_key_path: '', ssh_password: '', target_user: '' })
    loadData()
  } catch (err: any) {
    ElMessage.error(getApiError(err, '添加失败'))
  }
}

async function handleEdit(row: Host) {
  editingId.value = row.id
  editForm.name = row.name
  editForm.ip = row.ip
  editForm.ssh_port = row.ssh_port || 22
  editForm.hostname = row.hostname || ''
  editForm.role = row.role || 'server'
  editForm.ssh_user = row.ssh_user || ''
  editForm.ssh_key_path = ''
  editForm.ssh_password = ''
  editForm.target_user = row.target_user || ''
  editForm.os_type = row.os_type || 'linux'
  editForm.tags = row.tags || ''
  editForm.remark = row.remark || ''
  showEdit.value = true
}

async function confirmEdit() {
  editing.value = true
  try {
    await hostApi.update(editingId.value, editForm)
    ElMessage.success('主机修改成功')
    showEdit.value = false
    loadData()
  } catch (err: any) {
    ElMessage.error(getApiError(err, '修改失败'))
  } finally {
    editing.value = false
  }
}

async function handleProbe(row: Host) {
  try {
    const res = await hostApi.probe(row.id)
    if (res.online) {
      ElMessage.success(`${row.name} 探测成功: ${res.hostname || ''} ${res.os || ''}`)
    } else {
      ElMessage.warning(`${row.name} 探测失败: ${res.error}`)
    }
    loadData()
  } catch {
    ElMessage.error('探测失败')
  }
}

async function batchProbe() {
  probing.value = true
  try {
    const res = await hostApi.batchProbe()
    const online = res.filter(r => r.status === 'online').length
    const offline = res.filter(r => r.status === 'offline').length
    ElMessage.success(`批量探测完成: ${online} 在线, ${offline} 离线`)
    loadData()
  } catch {
    ElMessage.error('批量探测失败')
  } finally {
    probing.value = false
  }
}

function handleSignCert(row: Host) {
  certHost.value = row
  certValidity.value = 365
  showSignDialog.value = true
}

async function confirmSignCert() {
  if (!certHost.value) return
  signing.value = true
  try {
    const res = await hostApi.signCert(certHost.value.id, { validity_days: certValidity.value })
    signResult.value = res
    deployHost.value = certHost.value
    deployCertContent.value = res.cert_content
    showSignDialog.value = false
    showCert.value = true
    loadData()
  } catch (err: any) {
    ElMessage.error(getApiError(err, '签发失败'))
  } finally {
    signing.value = false
  }
}

function handleDeploy(row: Host) {
  deployHost.value = row
  deployInfo.value = row
  deployCertContent.value = signResult.value?.cert_content || ''
  showDeploy.value = true
}

async function confirmDeploy() {
  if (!deployHost.value) return
  deploying.value = true
  try {
    const res = await hostApi.deployCert(deployHost.value.id, {
      cert_content: deployCertContent.value,
      ca_content: deployWithCA.value ? 'auto' : undefined,
    })
    ElMessage.success(res.message || '部署完成')
    showDeploy.value = false
    loadData()
  } catch (err: any) {
    ElMessage.error(getApiError(err, '部署失败'))
  } finally {
    deploying.value = false
  }
}

async function handleCheckConfig(row: Host) {
  try {
    checkResult.value = await hostApi.checkConfig(row.id)
    showCheck.value = true
  } catch {
    ElMessage.error('检查失败')
  }
}

async function handleToggleRole(row: Host) {
  const newRole = row.role === 'client' ? 'server' : 'client'
  const label = newRole === 'client' ? '客户端' : '服务器'
  try {
    await hostApi.update(row.id, { role: newRole } as any)
    ElMessage.success(`已切换为${label}`)
    loadData()
  } catch {
    ElMessage.error('切换角色失败')
  }
}

async function handleDelete(row: Host) {
  try {
    await hostApi.delete(row.id)
    ElMessage.success('主机已删除')
    loadData()
  } catch {
    ElMessage.error('删除失败')
  }
}

function copyText(text: string) {
  navigator.clipboard.writeText(text).then(() => {
    ElMessage.success('已复制到剪贴板')
  })
}

// ====== 客户端信任配置部署 ======

async function handleDeployClientConfig(row: Host) {
  clientConfigHost.value = row
  clientDomainPattern.value = row.hostname || '*.example.com'
  clientTargetUser.value = row.target_user || 'root'
  showClientConfig.value = true
}

async function confirmDeployClientConfig() {
  if (!clientConfigHost.value || !clientDomainPattern.value) return
  deployingClientConfig.value = true
  try {
    const res = await hostApi.deployClientConfig(clientConfigHost.value.id, {
      domain_pattern: clientDomainPattern.value,
      target_user: clientTargetUser.value || 'root',
    })
    ElMessage.success(res.message || '客户端信任配置部署完成')
    showClientConfig.value = false
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || err?.message || '部署失败')
  } finally {
    deployingClientConfig.value = false
  }
}

// ====== Principal 部署 ======

const showPrincipalDeploy = ref(false)
const principalDeployHost = ref<Host>()
const principalDeployUsername = ref('')
const principalDeployPrincipals = ref('developer,devops')
const deployingPrincipal = ref(false)

function handleDeployPrincipal(row: Host) {
  principalDeployHost.value = row
  principalDeployUsername.value = ''
  principalDeployPrincipals.value = 'developer,devops'
  showPrincipalDeploy.value = true
}

async function confirmDeployPrincipal() {
  if (!principalDeployHost.value || !principalDeployUsername.value || !principalDeployPrincipals.value) {
    ElMessage.warning('请填写用户名和 principals')
    return
  }
  deployingPrincipal.value = true
  try {
    const res = await hostApi.deployPrincipal(principalDeployHost.value.id, {
      username: principalDeployUsername.value,
      principals: principalDeployPrincipals.value,
    })
    ElMessage.success(res.message || '部署完成')
    showPrincipalDeploy.value = false
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || err?.message || '部署失败')
  } finally {
    deployingPrincipal.value = false
  }
}

// ====== 关闭密码认证 ======

async function handleDisablePasswordAuth(row: Host) {
  try {
    await ElMessageBox.confirm(
      `⚠️  确定要关闭 ${row.name} (${row.ip}) 的密码认证吗？\n\n` +
      `关闭后，仅允许 SSH 证书登录！\n` +
      `请确认 CA 证书登录已经过验证。`,
      '关闭密码认证',
      { confirmButtonText: '确认关闭', cancelButtonText: '取消', type: 'error', confirmButtonClass: 'el-button--danger' }
    )
    const res = await hostApi.disablePasswordAuth(row.id)
    ElMessage.success(res.message || '操作成功')
    loadData()
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(err?.response?.data?.error || err?.message || '操作失败')
    }
  }
}

// ====== KRL 同步 ======

const syncingKRL = ref(false)

async function handleSyncKRL(row: Host) {
  try {
    await ElMessageBox.confirm(
      `确定要同步 KRL 到主机 ${row.name} (${row.ip}) 吗？`,
      '同步 KRL',
      { confirmButtonText: '确认', cancelButtonText: '取消', type: 'warning' }
    )
    syncingKRL.value = true
    const res = await hostApi.syncKRL(row.id)
    ElMessage.success(res.message || 'KRL 同步完成')
    loadData()
  } catch (err: any) {
    if (err !== 'cancel') {
      ElMessage.error(err?.response?.data?.error || err?.message || 'KRL 同步失败')
    }
  } finally {
    syncingKRL.value = false
  }
}

// ====== 续签证书 ======

function handleRenewCert(row: Host) {
  renewCertHost.value = row
  renewCertValidity.value = 365
  renewCertRevokeOld.value = false
  renewCertDeploy.value = true
  renewCertDeployCA.value = true
  renewCertDeploySSHD.value = true
  renewCertResult.value = {}
  showRenewCert.value = true
}

async function confirmRenewCert() {
  if (!renewCertHost.value) return
  renewingCert.value = true
  try {
    const res = await hostApi.renewCert(renewCertHost.value.id, {
      validity_days: renewCertValidity.value,
      revoke_old: renewCertRevokeOld.value || undefined,
      deploy: renewCertDeploy.value || undefined,
      deploy_ca: renewCertDeployCA.value || undefined,
      deploy_sshd_config: renewCertDeploySSHD.value || undefined,
    })
    renewCertResult.value = res
    showRenewCert.value = false
    showRenewCertResult.value = true
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '续签失败')
  } finally {
    renewingCert.value = false
  }
}
</script>
