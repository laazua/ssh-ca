# Task 10: 前端 SystemUsers 页面

## 目标
创建系统用户管理页面 SystemUsers.vue

## 修改文件
- Create: `frontend/src/views/SystemUsers.vue`

## 完整代码

文件路径：`/opt/codes/ssh-ca/frontend/src/views/SystemUsers.vue`

```vue
<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px; border-radius: 8px;">
      <div style="display: flex; align-items: center; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          <el-input v-model="search" placeholder="搜索用户名" clearable style="width: 200px;"
            @clear="loadData" @keyup.enter="loadData">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="roleFilter" placeholder="角色" clearable style="width: 120px;" @change="loadData">
            <el-option label="全部" value="" />
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </div>
        <el-button type="danger" @click="showAdd = true">
          <el-icon><Plus /></el-icon> 添加系统用户
        </el-button>
      </div>
    </el-card>

    <el-card shadow="never" style="border-radius: 8px;">
      <el-table :data="users" v-loading="loading" stripe size="small">
        <el-table-column prop="username" label="用户名" width="150" />
        <el-table-column prop="role" label="角色" width="80">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'warning'" size="small">
              {{ row.role === 'admin' ? '管理员' : '审计员' }}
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
        <el-table-column prop="last_login" label="最后登录" width="160">
          <template #default="{ row }">
            {{ row.last_login ? new Date(row.last_login).toLocaleString() : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ new Date(row.created_at).toLocaleString() }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="handleEdit(row)">编辑</el-button>
            <el-popconfirm title="确定删除此系统用户？" @confirm="handleDelete(row.id)">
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

    <!-- 添加用户 -->
    <el-dialog v-model="showAdd" title="添加系统用户" width="420px">
      <el-form :model="addForm" label-width="100px">
        <el-form-item label="用户名" required>
          <el-input v-model="addForm.username" placeholder="英文名" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="addForm.role">
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="addForm.password" type="password" show-password placeholder="至少 8 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAdd = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 编辑用户 -->
    <el-dialog v-model="showEdit" :title="'编辑系统用户 - ' + editUser?.username" width="420px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="角色">
          <el-select v-model="editForm.role">
            <el-option label="管理员" value="admin" />
            <el-option label="审计员" value="auditor" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="editForm.status">
            <el-option label="正常" value="active" />
            <el-option label="禁用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="editForm.password" type="password" show-password placeholder="留空则不修改，至少 8 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="confirmEdit">确认更新</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { systemUserApi } from '@/api'
import type { SystemUserVO } from '@/types'
import { ElMessage } from 'element-plus'
import { Search, Plus } from '@element-plus/icons-vue'

const users = ref<SystemUserVO[]>([])
const loading = ref(false)
const search = ref('')
const roleFilter = ref('')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const showAdd = ref(false)
const addForm = reactive({ username: '', role: 'admin', password: '' })

const showEdit = ref(false)
const editUser = ref<SystemUserVO>()
const editForm = reactive({ role: 'admin', status: 'active', password: '' })

onMounted(() => loadData())

async function loadData() {
  loading.value = true
  try {
    const res = await systemUserApi.list({
      keyword: search.value || undefined,
      role: roleFilter.value || undefined,
      page: page.value,
      page_size: pageSize.value,
    })
    users.value = res.data
    total.value = res.total
  } catch {
    ElMessage.error('加载系统用户列表失败')
  } finally {
    loading.value = false
  }
}

async function confirmAdd() {
  if (addForm.password.length < 8) {
    ElMessage.error('密码长度不能少于 8 位')
    return
  }
  try {
    await systemUserApi.create(addForm)
    ElMessage.success('添加成功')
    showAdd.value = false
    Object.assign(addForm, { username: '', role: 'admin', password: '' })
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '添加失败')
  }
}

function handleEdit(row: SystemUserVO) {
  editUser.value = row
  editForm.role = row.role
  editForm.status = row.status
  editForm.password = ''
  showEdit.value = true
}

async function confirmEdit() {
  if (!editUser.value) return
  const data: any = { role: editForm.role, status: editForm.status }
  if (editForm.password) {
    if (editForm.password.length < 8) {
      ElMessage.error('密码长度不能少于 8 位')
      return
    }
    data.password = editForm.password
  }
  try {
    await systemUserApi.update(editUser.value.id, data)
    ElMessage.success('已更新')
    showEdit.value = false
    loadData()
  } catch {
    ElMessage.error('更新失败')
  }
}

async function handleDelete(id: number) {
  try {
    await systemUserApi.delete(id)
    ElMessage.success('已删除')
    loadData()
  } catch (err: any) {
    ElMessage.error(err?.error || '删除失败')
  }
}
</script>
```

## 验证方法
创建文件后：
```bash
cd /opt/codes/ssh-ca/frontend && npx vue-tsc --noEmit 2>&1 | head -20 || true
```
SystemUsers.vue 自身不应有类型错误（其模板中的 `v-for` 可能会产生 vue-tsc 的环境报错，但源于未引入的 Icon 组件或 Vue 版本配置问题，与代码本身无关）。
