# 证书续签功能 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为 SSH CA 管理系统的主机证书和用户证书增加续签功能，包括后端 API 和前端 UI。

**Architecture:** 在现有 handlers 层新增 3 个续签端点（certs/:id/renew, hosts/:id/renew-cert, ssh-users/:id/renew-cert），复用 CAService.SignHostCert/SignUserCert 签名逻辑，签名后创建新证书记录、更新主机关联字段、自动部署至远程主机。

**Tech Stack:** Go 1.21+ / Gin / GORM / Vue 3 / TypeScript / Element Plus

## Global Constraints

- 不修改现有 Sign Cert / Revoke / Deploy 流程
- 不修改 models、services、middleware、database
- 所有续签端点需要 admin 权限
- 主机续签前强制 SSH 连通性检查
- 续签默认不撤销旧证书

---

### Task 1: 后端 CertHandler — 通用续签方法 Renew

**Files:**
- Modify: `backend/internal/handlers/cert_handler.go` (在 `Stats` 方法之后添加新方法)

**Interfaces:**
- Consumes: `CertHandler{DB, CAService}`, `models.Certificate`, `models.Host`, `models.SSHUser`
- Produces: `POST /api/v1/certs/:id/renew` 处理函数

- [ ] **Step 1: 在 cert_handler.go 末尾添加 Renew 方法**

在 `cert_handler.go` 的 `Stats` 方法之后（文件末尾，`}` 之前），添加：

```go
// Renew 续签证书
func (h *CertHandler) Renew(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays int  `json:"validity_days"`
		RevokeOld    bool `json:"revoke_old"`
	}
	c.ShouldBindJSON(&req)

	var oldCert models.Certificate
	if err := h.DB.First(&oldCert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "证书不存在"})
		return
	}

	if oldCert.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只能续签活跃状态的证书"})
		return
	}

	if req.ValidityDays <= 0 {
		req.ValidityDays = int(time.Until(oldCert.ValidBefore).Hours() / 24)
		if req.ValidityDays <= 0 {
			req.ValidityDays = 30
		}
	}

	var pubKey string
	var entityName string

	if oldCert.CertType == "host" {
		var host models.Host
		if err := h.DB.Where("name = ?", oldCert.Username).First(&host).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "关联的主机不存在"})
			return
		}
		if host.PublicKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "主机公钥为空，请先探测主机"})
			return
		}
		pubKey = host.PublicKey
		entityName = host.Name
	} else {
		var user models.SSHUser
		if err := h.DB.Where("username = ?", oldCert.Username).First(&user).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "关联的 SSH 用户不存在"})
			return
		}
		if user.PublicKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户公钥为空，请先上传公钥"})
			return
		}
		pubKey = user.PublicKey
		entityName = user.Username
	}

	var certResult *services.SignCertResult
	var err error

	if oldCert.CertType == "host" {
		certResult, err = h.CAService.SignHostCert(entityName, pubKey, oldCert.Principals, req.ValidityDays)
	} else {
		certResult, err = h.CAService.SignUserCert(entityName, pubKey, oldCert.Principals, req.ValidityDays, "")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书续签失败: %v", err)})
		return
	}

	now := time.Now()
	newCert := models.Certificate{
		CertType:    oldCert.CertType,
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    oldCert.Username,
		Principals:  oldCert.Principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&newCert)

	if oldCert.CertType == "host" {
		h.DB.Model(&models.Host{}).Where("name = ?", oldCert.Username).Updates(map[string]interface{}{
			"has_cert":    true,
			"cert_serial": certResult.Serial,
			"cert_expiry": now.AddDate(0, 0, req.ValidityDays),
		})
	}

	if req.RevokeOld {
		if err := h.CAService.RevokeCert(oldCert.Serial); err != nil {
			fmt.Printf("[Renew] KRL 撤销旧证书失败: %v\n", err)
		}
		h.DB.Model(&oldCert).Updates(map[string]interface{}{
			"status":      "revoked",
			"revoke_reason": "续签后主动撤销",
			"revoked_at":  &now,
		})
	}

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"renew_cert", "certificate",
		fmt.Sprintf("%d", newCert.ID), oldCert.Username,
		fmt.Sprintf("续签证书: %s, 原 serial=%d, 新 serial=%d, 有效期 %d 天", oldCert.KeyID, oldCert.Serial, certResult.Serial, req.ValidityDays),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_id":       newCert.ID,
		"serial":        certResult.Serial,
		"key_id":        certResult.KeyID,
		"cert_content":  certResult.Content,
		"principals":    oldCert.Principals,
		"validity_days": req.ValidityDays,
		"cert_type":     oldCert.CertType,
	})
}
```

- [ ] **Step 2: 验证编译通过**

```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```

Expected: 编译成功，无错误。

---

### Task 2: 后端 HostHandler — 主机续签方法 RenewCert

**Files:**
- Modify: `backend/internal/handlers/host_handler.go` (在 `BatchSyncKRL` 方法之后添加)

**Interfaces:**
- Consumes: `HostHandler{DB, CAService, SSHService, CryptoService}`, `models.Host`, `models.Certificate`
- Produces: `POST /api/v1/hosts/:id/renew-cert` 处理函数

- [ ] **Step 1: 在 host_handler.go 末尾添加 RenewCert 方法**

在 `BatchSyncKRL` 方法之后（文件末尾 `}` 之前），添加：

```go
// RenewCert 续签主机证书并自动部署
func (h *HostHandler) RenewCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays   int  `json:"validity_days"`
		RevokeOld      bool `json:"revoke_old"`
		Deploy         bool `json:"deploy"`
		DeployCA       bool `json:"deploy_ca"`
		DeploySSHDConfig bool `json:"deploy_sshd_config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Deploy = true
		req.DeployCA = true
		req.DeploySSHDConfig = true
	}
	if req.ValidityDays <= 0 {
		req.ValidityDays = 365
	}

	var host models.Host
	if err := h.DB.First(&host, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "主机不存在"})
		return
	}

	if host.PublicKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机公钥为空，请先探测主机"})
		return
	}

	// 1. 连通性前置检查
	sshCfg := &services.SSHConfig{
		Host:     host.IP,
		Port:     host.SSHPort,
		User:     host.SSHUser,
		KeyPath:  host.SSHKeyPath,
		Password: h.decryptPassword(host.SSHPassword),
	}
	checkStatus := h.SSHService.CheckStatus(sshCfg)
	if !checkStatus.Online {
		c.JSON(http.StatusBadRequest, gin.H{"error": "主机离线或 SSH 连接失败，请检查主机连通性后再续签"})
		return
	}

	// 2. 查找最新活跃证书
	var latestCert models.Certificate
	if err := h.DB.Where("username = ? AND cert_type = 'host' AND status = 'active'", host.Name).
		Order("created_at DESC").First(&latestCert).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该主机无活跃证书，请先签发证书"})
		return
	}

	// 3. 签发新证书
	principalName := host.Name
	if host.Hostname != "" {
		principalName = host.Hostname
	}
	principals := fmt.Sprintf("%s,%s,%s", principalName, host.Name, host.IP)

	certResult, err := h.CAService.SignHostCert(host.Name, host.PublicKey, principals, req.ValidityDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书续签失败: %v", err)})
		return
	}

	// 4. 创建新证书记录
	now := time.Now()
	newCert := models.Certificate{
		CertType:    "host",
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    host.Name,
		Principals:  principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&newCert)

	// 5. 更新主机字段
	h.DB.Model(&host).Updates(map[string]interface{}{
		"has_cert":    true,
		"cert_serial": certResult.Serial,
		"cert_expiry": now.AddDate(0, 0, req.ValidityDays),
	})

	// 6. 可选：撤销旧证书
	if req.RevokeOld {
		if err := h.CAService.RevokeCert(latestCert.Serial); err != nil {
			fmt.Printf("[RenewCert] KRL 撤销旧证书失败: %v\n", err)
		}
		h.DB.Model(&latestCert).Updates(map[string]interface{}{
			"status":       "revoked",
			"revoke_reason": "续签后主动撤销",
			"revoked_at":   &now,
		})
	}

	// 7. 自动部署
	if req.Deploy {
		caContent := ""
		if req.DeployCA {
			content, err := h.CAService.GetCAPublicKeyContent()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("获取 CA 公钥失败: %v", err)})
				return
			}
			caContent = content
		}

		if caContent != "" {
			if err := h.SSHService.DeployCACert(sshCfg, caContent); err != nil {
				h.DB.Model(&host).Update("deploy_status", "failed")
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("CA 公钥部署失败: %v", err)})
				return
			}
		}

		if err := h.SSHService.DeployHostCert(sshCfg, certResult.Content); err != nil {
			h.DB.Model(&host).Update("deploy_status", "failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书部署失败: %v", err)})
			return
		}

		if req.DeploySSHDConfig {
			if err := h.SSHService.ConfigSSHD(sshCfg); err != nil {
				h.DB.Model(&host).Update("deploy_status", "partial")
				c.JSON(http.StatusOK, gin.H{
					"message":       "证书已续签并部署，但 sshd 配置遇到问题",
					"error":         err.Error(),
					"deploy_status": "partial",
				})
				return
			}
		}

		h.DB.Model(&host).Update("deploy_status", "success")
	}

	// 8. 审计日志
	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"renew_cert", "host",
		fmt.Sprintf("%d", host.ID), host.Name,
		fmt.Sprintf("续签主机证书，有效期 %d 天，部署=%v", req.ValidityDays, req.Deploy),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_id":       newCert.ID,
		"serial":        certResult.Serial,
		"key_id":        certResult.KeyID,
		"cert_content":  certResult.Content,
		"principals":    principals,
		"validity_days": req.ValidityDays,
		"deploy_status": "success",
	})
}
```

- [ ] **Step 2: 验证编译通过**

```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```

Expected: 编译成功，无错误。

---

### Task 3: 后端 SSHUserHandler — 用户续签方法 RenewCert

**Files:**
- Modify: `backend/internal/handlers/ssh_user_handler.go` (在 `GetCerts` 方法之后添加)

**Interfaces:**
- Consumes: `SSHUserHandler{DB, CAService}`, `models.SSHUser`, `models.Certificate`
- Produces: `POST /api/v1/ssh-users/:id/renew-cert` 处理函数

- [ ] **Step 1: 在 ssh_user_handler.go 末尾添加 RenewCert 方法**

在 `GetCerts` 方法之后（文件末尾），添加：

```go
// RenewCert 续签用户证书
func (h *SSHUserHandler) RenewCert(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		ValidityDays int  `json:"validity_days"`
		RevokeOld    bool `json:"revoke_old"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ValidityDays = 30
	}
	if req.ValidityDays <= 0 {
		req.ValidityDays = 30
	}

	var user models.SSHUser
	if err := h.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "SSH 用户不存在"})
		return
	}

	if user.PublicKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户公钥为空，请先上传公钥"})
		return
	}

	// 查找最新活跃证书
	var latestCert models.Certificate
	if err := h.DB.Where("username = ? AND cert_type = 'user' AND status = 'active'", user.Username).
		Order("created_at DESC").First(&latestCert).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该用户无活跃证书，请先签发证书"})
		return
	}

	certResult, err := h.CAService.SignUserCert(user.Username, user.PublicKey, latestCert.Principals, req.ValidityDays, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("证书续签失败: %v", err)})
		return
	}

	now := time.Now()
	newCert := models.Certificate{
		CertType:    "user",
		Serial:      certResult.Serial,
		KeyID:       certResult.KeyID,
		Username:    user.Username,
		Principals:  latestCert.Principals,
		CAPubKeyFP:  certResult.CAPubKeyFP,
		ValidAfter:  now,
		ValidBefore: now.AddDate(0, 0, req.ValidityDays),
		Status:      "active",
		IssuedBy:    "system",
		CertContent: certResult.Content,
	}
	h.DB.Create(&newCert)

	if req.RevokeOld {
		if err := h.CAService.RevokeCert(latestCert.Serial); err != nil {
			fmt.Printf("[RenewCert] KRL 撤销旧证书失败: %v\n", err)
		}
		h.DB.Model(&latestCert).Updates(map[string]interface{}{
			"status":       "revoked",
			"revoke_reason": "续签后主动撤销",
			"revoked_at":   &now,
		})
	}

	username, _ := c.Get("username")
	services.NewAuditService().LogWithUser(
		username.(string),
		"renew_cert", "certificate",
		fmt.Sprintf("%d", newCert.ID), user.Username,
		fmt.Sprintf("续签用户证书: %s, 有效期 %d 天", latestCert.KeyID, req.ValidityDays),
		"success", c.ClientIP(),
	)

	c.JSON(http.StatusOK, gin.H{
		"cert_id":       newCert.ID,
		"serial":        certResult.Serial,
		"key_id":        certResult.KeyID,
		"cert_content":  certResult.Content,
		"principals":    latestCert.Principals,
		"validity_days": req.ValidityDays,
	})
}
```

- [ ] **Step 2: 验证编译通过**

```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```

Expected: 编译成功，无错误。

---

### Task 4: 后端路由 — 注册 3 个新端点

**Files:**
- Modify: `backend/internal/router/router.go`

**Interfaces:**
- Consumes: `certHandler.Renew`, `hostHandler.RenewCert`, `sshUserHandler.RenewCert`
- Produces: 3 条可访问的 REST API 路由

- [ ] **Step 1: 在 router.go 中 certs 分组添加 renew 路由**

将 `certs.POST("/:id/revoke", ...)` 所在行之后添加：
```go
certs.POST("/:id/renew", middleware.AdminRequired(), certHandler.Renew)
```

- [ ] **Step 2: 在 hosts 分组添加 renew-cert 路由**

在 `hosts.POST("/:id/sign-cert", ...)` 所在行之后添加：
```go
hosts.POST("/:id/renew-cert", middleware.AdminRequired(), hostHandler.RenewCert)
```

- [ ] **Step 3: 在 sshUsers 分组添加 renew-cert 路由**

在 `sshUsers.POST("/:id/sign-cert", ...)` 所在行之后添加：
```go
sshUsers.POST("/:id/renew-cert", middleware.AdminRequired(), sshUserHandler.RenewCert)
```

- [ ] **Step 4: 验证编译通过**

```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```

Expected: 编译成功，无错误。

---

### Task 5: 前端 API — 新增续签 API 调用

**Files:**
- Modify: `frontend/src/api/index.ts`

**Interfaces:**
- Consumes: 已有的 `axios` 实例
- Produces: `certApi.renew()`, `hostApi.renewCert()`, `sshUserApi.renewCert()`

- [ ] **Step 1: 在 certApi 中添加 renew 方法**

在 `certApi` 对象的 `revoke` 方法后添加：
```typescript
renew(id: number, data?: { validity_days?: number; revoke_old?: boolean }) {
  return http.post(`/certs/${id}/renew`, data).then(r => r.data)
},
```

- [ ] **Step 2: 在 hostApi 中添加 renewCert 方法**

在 `hostApi` 对象的 `signCert` 方法后添加：
```typescript
renewCert(id: number, data?: { validity_days?: number; revoke_old?: boolean; deploy?: boolean; deploy_ca?: boolean; deploy_sshd_config?: boolean }) {
  return http.post<{ cert_content: string; serial: number; key_id: string; principals: string; validity_days: number; deploy_status: string }>(`/hosts/${id}/renew-cert`, data).then(r => r.data)
},
```

- [ ] **Step 3: 在 sshUserApi 中添加 renewCert 方法**

在 `sshUserApi` 对象的 `signCert` 方法后添加：
```typescript
renewCert(id: number, data?: { validity_days?: number; revoke_old?: boolean }) {
  return http.post<{ cert_content: string; serial: number; key_id: string; principals: string; validity_days: number }>(`/ssh-users/${id}/renew-cert`, data).then(r => r.data)
},
```

- [ ] **Step 4: 验证前端编译**

```bash
cd /opt/codes/ssh-ca/frontend && npx vue-tsc --noEmit 2>/dev/null; npx vite build 2>&1 | tail -5
```

Expected: 构建成功，无 TS/构建错误。

---

### Task 6: 前端 Certs.vue — 证书详情页添加续签按钮

**Files:**
- Modify: `frontend/src/views/Certs.vue`

**Interfaces:**
- Consumes: `certApi.renew()`
- Produces: 证书详情对话框增加"续签"按钮

- [ ] **Step 1: 在模板中详情对话框底部添加续签按钮**

在 `Certs.vue` 的详情对话框 `<el-dialog v-model="showDetail">` 内，`</el-collapse>` 之后、`</div>` 和 `</el-dialog>` 之前，添加：

```html
<div v-if="detailCert?.status === 'active'" style="margin-top: 16px; text-align: right;">
  <el-button type="primary" @click="openRenewDialog">续签</el-button>
</div>
```

- [ ] **Step 2: 添加续签对话框**

在 `Certs.vue` 的详情对话框 `</el-dialog>` 之后，添加：

```html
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
```

- [ ] **Step 3: 添加续签成功展示对话框**

在续签对话框后添加：

```html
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
```

- [ ] **Step 4: 在 script 中添加状态变量和方法**

在 `script` 标签中，声明以下 ref：

```typescript
// 续签
const showRenew = ref(false)
const renewCertInfo = ref<Certificate>()
const renewValidity = ref(30)
const renewRevokeOld = ref(false)
const renewing = ref(false)
const showRenewResult = ref(false)
const renewResult = ref<any>({})
```

添加函数：

```typescript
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
```

- [ ] **Step 5: 验证前端编译**

```bash
cd /opt/codes/ssh-ca/frontend && npx vite build 2>&1 | tail -5
```

Expected: 构建成功。

---

### Task 7: 前端 Hosts.vue — 主机管理页添加续签证书功能

**Files:**
- Modify: `frontend/src/views/Hosts.vue`

**Interfaces:**
- Consumes: `hostApi.renewCert()`
- Produces: 主机操作列"续签证书"按钮 + 续签对话框

- [ ] **Step 1: 在模板操作列添加"续签证书"按钮**

在 `Hosts.vue` 的 `<template v-if="row.role !== 'client'">` 内，`签发证书` 按钮之后添加：

```html
<el-button v-if="row.has_cert" link type="primary" size="small" @click="handleRenewCert(row)">续签证书</el-button>
```

- [ ] **Step 2: 添加续签证书对话框**

在 `</el-dialog>` (Principal 部署对话框) 之后，添加：

```html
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
```

- [ ] **Step 3: 在 script 中添加状态变量和方法**

添加 ref 变量：

```typescript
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
```

添加函数：

```typescript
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
```

- [ ] **Step 4: 验证前端编译**

```bash
cd /opt/codes/ssh-ca/frontend && npx vite build 2>&1 | tail -5
```

Expected: 构建成功。

---

### Task 8: 前端 SSHUsers.vue — 用户管理页添加续签证书功能

**Files:**
- Modify: `frontend/src/views/SSHUsers.vue`

**Interfaces:**
- Consumes: `sshUserApi.renewCert()`
- Produces: 用户操作列"续签证书"按钮 + 续签对话框

- [ ] **Step 1: 在模板操作列添加"续签证书"按钮**

在 `SSHUsers.vue` 的 `签发证书` 按钮之后添加：
```html
<el-button v-if="row.has_pub_key" link type="primary" size="small" @click="handleRenewCert(row)">续签证书</el-button>
```

- [ ] **Step 2: 添加续签对话框和结果展示**

在部署对话框 `</el-dialog>` 之后添加：

```html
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
```

- [ ] **Step 3: 在 script 中添加状态变量和方法**

添加 ref 变量：

```typescript
// 续签证书
const showRenewCert = ref(false)
const renewCertUser = ref<SSHUserVO>()
const renewCertValidity = ref(30)
const renewCertRevokeOld = ref(false)
const renewingCert = ref(false)
const renewCertResult = ref('')
```

添加函数：

```typescript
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
```

- [ ] **Step 4: 验证前端编译**

```bash
cd /opt/codes/ssh-ca/frontend && npx vite build 2>&1 | tail -5
```

Expected: 构建成功。

---

## 验证清单

最终确认所有改动均正确：

```bash
# 后端编译
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/ && echo "后端编译 OK"

# 前端编译
cd /opt/codes/ssh-ca/frontend && npx vite build 2>&1 | tail -3 && echo "前端构建 OK"

# 检查 go vet
cd /opt/codes/ssh-ca/backend && go vet ./... 2>&1

# 检查改动范围（无意外改动）
cd /opt/codes/ssh-ca && git diff --stat
```
