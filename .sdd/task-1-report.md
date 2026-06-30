# Task 1 Report: 配置结构变更 + go.mod 依赖更新

## 实现内容

### 1. config.go - DatabaseConfig 重构为 PostgreSQL
- `DatabaseConfig` 从 `Path string` 改为 `Host/Port/User/Password/DBName/SSLMode` 六个字段
- `defaultConfig()` 设置为 PostgreSQL 默认值（127.0.0.1:5432, user/pass/dbname: sshca, sslmode: disable）
- 添加 `"strconv"` 导入用于端口号字符串转整数
- 环境变量从 `SSHCA_DB_PATH` 替换为 `SSHCA_DB_HOST/PORT/USER/PASS/NAME/SSLMODE` 六个变量
- 移除 `DBPath` 运行时字段
- `resolvePaths()` 中移除 `Database.Path` 的行
- `EnsureDirs()` 中移除 `filepath.Dir(c.DBPath)` 行

### 2. database.go - SQLite 切换为 PostgreSQL
- 导入从 `gorm.io/driver/sqlite` 改为 `gorm.io/driver/postgres`
- `Init(dbPath string)` 改为 `Init(dsn string)`
- `sqlite.Open(dbPath)` 改为 `postgres.Open(dsn)`

### 3. main.go - 适配新数据库配置
- `database.Init(cfg.DBPath)` 改为计算 PostgreSQL DSN 后传入
- 日志行从 `cfg.DBPath` 改为显示 `user@host:port/dbname` 格式

### 4. config.yaml - 配置文件更新
- `database.path` 替换为 `database.host/port/user/password/dbname/sslmode`

### 5. go.mod - 依赖更新
- 新增 `gorm.io/driver/postgres v1.5.7`
- 移除 `gorm.io/driver/sqlite` 和 `github.com/mattn/go-sqlite3`
- 新增 postgres 间接依赖：`github.com/jackc/pgx/v5`, `pgpassfile`, `pgservicefile`

## 修改的文件

| 文件 | 变更类型 |
|------|---------|
| `backend/internal/config/config.go` | 重构 - DatabaseConfig, 环境变量, 移除 DBPath |
| `backend/internal/database/database.go` | 重构 - sqlite -> postgres |
| `backend/cmd/server/main.go` | 适配 - DSN 生成, 日志修改 |
| `backend/config.yaml` | 更新 - PostgreSQL 配置字段 |
| `backend/go.mod` | 更新 - postgres driver 添加, sqlite 移除 |
| `backend/go.sum` | 自动更新 |

## 构建结果

`go build ./cmd/server/` 成功，零错误，零 warning，无 sqlite 相关错误。

## 潜在问题

1. **运行时依赖**: 系统需要运行 PostgreSQL 服务，不再支持 SQLite。后续 task 需确保 PostgreSQL 可用。
2. **go.sum 更新**: 已同步更新，无异常依赖。
