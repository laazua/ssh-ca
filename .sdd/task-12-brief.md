# Task 12: 更新前端路由、侧边栏、仪表盘 + 删除旧文件

## 目标
1. 更新路由注册（system-users + ssh-users）
2. 更新侧边栏菜单（AppLayout.vue）
3. 更新仪表盘用户统计（Dashboard.vue）
4. 删除旧的 Users.vue

## 修改文件
- Modify: `frontend/src/router/index.ts`
- Modify: `frontend/src/components/AppLayout.vue`
- Modify: `frontend/src/views/Dashboard.vue`
- Delete: `frontend/src/views/Users.vue`

## 具体改动

### 1. 更新 router/index.ts

将旧的路由：
```typescript
{
  path: 'users',
  name: 'Users',
  component: () => import('@/views/Users.vue'),
  meta: { title: '用户管理', icon: 'User' },
},
```
替换为两条新路由：
```typescript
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
```

### 2. 更新 AppLayout.vue

**a)** 将侧边栏菜单中的：
```html
<el-menu-item index="/users">
  <el-icon><User /></el-icon>
  <template #title>用户管理</template>
</el-menu-item>
```
替换为：
```html
<el-menu-item index="/system-users">
  <el-icon><User /></el-icon>
  <template #title>系统用户</template>
</el-menu-item>
<el-menu-item index="/ssh-users">
  <el-icon><UserFilled /></el-icon>
  <template #title>SSH 用户</template>
</el-menu-item>
```

**b)** 将顶栏中显示用户名的代码：
```html
<span>{{ appStore.user?.display_name || appStore.user?.username || '用户' }}</span>
```
改为：
```html
<span>{{ appStore.user?.username || '用户' }}</span>
```
（因为 UserInfo 中不再有 display_name 字段）

### 3. 更新 Dashboard.vue

将第二个统计卡片（用户总数）的代码：
```html
<el-col :span="6">
  <el-card shadow="hover" style="border-radius: 8px;">
    ...
      <div style="color: #999; font-size: 13px;">用户总数</div>
      <div style="font-size: 28px; font-weight: 700; color: #67c23a; margin-top: 4px;">
        {{ overview?.users.total || 0 }}
      </div>
      <div style="font-size: 12px; color: #999; margin-top: 4px;">
        活跃: {{ overview?.users.active || 0 }}
      </div>
    ...
    <el-icon style="font-size: 40px; color: #67c23a20;"><User /></el-icon>
  </el-card>
</el-col>
```
替换为两个卡片，一个系统用户一个 SSH 用户：
```html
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
```

然后在 Dashboard.vue 的 `<script>` 部分 import 中添加 `UserFilled`。

注意：Dashboard 目前每行 4 个卡片（各占 `:span="6"`），替换后变为 5 个卡片。需要将前两个卡片的布局调整为：
- 第一个（主机） `:span="6"` 不变
- 第二个（系统用户） `:span="5"`
- 第三个（SSH 用户） `:span="5"`
- 第四个（证书） `:span="4"`
- 第五个（已撤销） `:span="4"`

或者改为两行：第一行 `:span="6"`（主机）+ `:span="6"`（系统用户）+ `:span="6"`（SSH 用户）+ `:span="6"`（证书），第二行放已撤销。

选择第二方案（每行4个，均匀分布）：
- 主机：`:span="6"`
- 系统用户：`:span="6"`
- SSH 用户：`:span="6"`
- 证书：`:span="6"`
- 已撤销移至第二行单独的卡片

### 4. 删除旧文件

```bash
rm /opt/codes/ssh-ca/frontend/src/views/Users.vue
```

## 验证方法
```bash
cd /opt/codes/ssh-ca/frontend && npm run build
```
预期：编译成功。
