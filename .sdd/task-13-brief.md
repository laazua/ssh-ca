# Task 13: 构建验证

## 目标
验证后端和前端均编译成功，无任何错误

## 操作步骤

### Step 1: 后端编译
```bash
cd /opt/codes/ssh-ca/backend
go build ./cmd/server/
echo "EXIT CODE: $?"
```
预期：编译成功，exit code 0，无任何错误输出。

### Step 2: 前端编译
```bash
cd /opt/codes/ssh-ca/frontend
npm run build 2>&1
echo "EXIT CODE: ${PIPESTATUS[0]}"
```
预期：构建成功，exit code 0，生成 dist/ 目录。

### Step 3: 检查关键文件是否存在
```bash
echo "=== Backend ==="
ls -la /opt/codes/ssh-ca/backend/server 2>/dev/null && echo "✅ 后端二进制存在" || echo "❌ 后端二进制不存在"
echo "=== Frontend ==="
ls -la /opt/codes/ssh-ca/frontend/dist/index.html 2>/dev/null && echo "✅ 前端构建产物存在" || echo "❌ 前端构建产物不存在"
echo "=== Model 文件 ==="
ls /opt/codes/ssh-ca/backend/internal/models/system_user.go /opt/codes/ssh-ca/backend/internal/models/ssh_user.go 2>/dev/null && echo "✅ 新模型文件存在" || echo "❌ 模型文件缺失"
echo "=== Handler 文件 ==="
ls /opt/codes/ssh-ca/backend/internal/handlers/system_user_handler.go /opt/codes/ssh-ca/backend/internal/handlers/ssh_user_handler.go 2>/dev/null && echo "✅ 新 handler 文件存在" || echo "❌ handler 文件缺失"
echo "=== 旧文件已删除 ==="
test -f /opt/codes/ssh-ca/backend/internal/models/user.go && echo "❌ 旧模型文件残留" || echo "✅ 旧模型已删除"
test -f /opt/codes/ssh-ca/backend/internal/handlers/user_handler.go && echo "❌ 旧 handler 残留" || echo "✅ 旧 handler 已删除"
test -f /opt/codes/ssh-ca/frontend/src/views/Users.vue && echo "❌ 旧页面残留" || echo "✅ 旧页面已删除"
```

## 验证通过标准
- [ ] 后端编译 exit code 0
- [ ] 前端构建 exit code 0
- [ ] 新模型文件存在
- [ ] 新 handler 文件存在
- [ ] 旧模型/旧 handler/旧页面已删除
