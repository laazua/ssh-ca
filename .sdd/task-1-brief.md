# Task 1: 配置结构变更 + go.mod 依赖更新

## 目标
将配置结构从 SQLite 改为 PostgreSQL 连接参数，更新 go.mod 依赖

## 修改文件
- `backend/internal/config/config.go`
- `backend/go.mod`

## 操作步骤

### Step 1: 修改 DatabaseConfig
将 `config.go` 中 `DatabaseConfig` 从：
```go
type DatabaseConfig struct {
    Path string `yaml:"path"`
}
```
改为：
```go
type DatabaseConfig struct {
    Host     string `yaml:"host"`
    Port     int    `yaml:"port"`
    User     string `yaml:"user"`
    Password string `yaml:"password"`
    DBName   string `yaml:"dbname"`
    SSLMode  string `yaml:"sslmode"`
}
```

### Step 2: 更新 defaultConfig 和环境变量
在 `defaultConfig()` 中设置：
```go
Database: DatabaseConfig{
    Host:    "127.0.0.1",
    Port:    5432,
    User:    "sshca",
    Password: "sshca",
    DBName:  "sshca",
    SSLMode: "disable",
},
```

在 `Load()` 中添加环境变量覆盖（需要 import "strconv"）：
- SSHCA_DB_HOST → cfg.Database.Host
- SSHCA_DB_PORT → cfg.Database.Port (strconv.Atoi)
- SSHCA_DB_USER → cfg.Database.User  
- SSHCA_DB_PASS → cfg.Database.Password
- SSHCA_DB_NAME → cfg.Database.DBName
- SSHCA_DB_SSLMODE → cfg.Database.SSLMode

### Step 3: 更新 resolvePaths 和 EnsureDirs
移除 `cfg.DBPath = cfg.Database.Path`。`EnsureDirs()` 中移除对 Database.Path 相关目录创建的依赖。

### Step 4: 更新 go.mod
```bash
cd /opt/codes/ssh-ca/backend
go get gorm.io/driver/postgres@v1.5.7
go mod tidy
```
确认 go.mod 中移除 `gorm.io/driver/sqlite` 和 `github.com/mattn/go-sqlite3`。

## 验证方法
```bash
cd /opt/codes/ssh-ca/backend && go build ./cmd/server/
```
编译成功且不报 sqlite 相关错误即为通过。

## 注意
- 需在 config.go 的 imports 中添加 `"strconv"`
- `DBPath` 运行时字段可以移除
- `LogConfig` 和环境变量中的 SSHCA_DB_PATH 需要移除或改为仅做日志提示
