package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ====== 配置文件结构 ======

// Config 顶层配置
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	CA       CAConfig       `yaml:"ca"`
	Log      LogConfig      `yaml:"log"`

	// 以下为运行时计算字段（不由配置文件直接指定）
	CertsDir string
	KRLPath  string
	LogDir   string
}

type ServerConfig struct {
	Port      string `yaml:"port"`
	JWTSecret string `yaml:"jwt_secret"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type CAConfig struct {
	BaseDir  string `yaml:"base_dir"`
	CertsDir string `yaml:"certs_dir"`
	KRLPath  string `yaml:"krl_path"`
}

type LogConfig struct {
	Dir string `yaml:"dir"`
}

// ====== 加载配置 ======

// defaultConfig 返回代码内置默认值
func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:      "8443",
			JWTSecret: "sshca-change-me-in-production",
		},
		Database: DatabaseConfig{
			Host:     "127.0.0.1",
			Port:     5432,
			User:     "sshca",
			Password: "sshca",
			DBName:   "sshca",
			SSLMode:  "disable",
		},
		CA: CAConfig{
			BaseDir:  "./data/ca",
			CertsDir: "./data/ca/certs",
			KRLPath:  "./data/ca/krl/revoked_keys",
		},
		Log: LogConfig{
			Dir: "./data/ca/logs",
		},
	}
}

// Load 加载配置（按优先级：默认值 → 配置文件 → 环境变量）
func Load(configPath string) *Config {
	cfg := defaultConfig()

	// 1. 从配置文件加载
	if configPath != "" {
		if data, err := os.ReadFile(configPath); err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				fmt.Fprintf(os.Stderr, "[配置] 解析配置文件失败: %v\n", err)
			} else {
				fmt.Printf("[配置] 已加载配置文件: %s\n", configPath)
			}
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "[配置] 读取配置文件失败: %v\n", err)
		}
	}

	// 2. 检查默认凭据安全警告
	if cfg.Server.JWTSecret == "" || cfg.Server.JWTSecret == "sshca-change-me-in-production" {
		fmt.Fprintf(os.Stderr, "\n⚠️  [安全警告] JWT_SECRET 使用默认值！请通过环境变量 SSHCA_JWT_SECRET 设置强密钥\n\n")
	}
	if cfg.Database.Password == "" || cfg.Database.Password == "sshca" {
		fmt.Fprintf(os.Stderr, "⚠️  [安全警告] 数据库密码使用默认值！请通过环境变量 SSHCA_DB_PASS 设置\n\n")
	}

	// 3. 环境变量覆盖（仅覆盖非空值）
	if v := os.Getenv("SSHCA_PORT"); v != "" {
		cfg.Server.Port = v
	}
	if v := os.Getenv("SSHCA_JWT_SECRET"); v != "" {
		cfg.Server.JWTSecret = v
	}
	if v := os.Getenv("SSHCA_DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("SSHCA_DB_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = port
		}
	}
	if v := os.Getenv("SSHCA_DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("SSHCA_DB_PASS"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("SSHCA_DB_NAME"); v != "" {
		cfg.Database.DBName = v
	}
	if v := os.Getenv("SSHCA_DB_SSLMODE"); v != "" {
		cfg.Database.SSLMode = v
	}
	if v := os.Getenv("SSHCA_BASE_DIR"); v != "" {
		cfg.CA.BaseDir = v
	}
	if v := os.Getenv("SSHCA_CERTS_DIR"); v != "" {
		cfg.CA.CertsDir = v
	}
	if v := os.Getenv("SSHCA_KRL_PATH"); v != "" {
		cfg.CA.KRLPath = v
	}
	if v := os.Getenv("SSHCA_LOG_DIR"); v != "" {
		cfg.Log.Dir = v
	}

	// 3. 计算运行时路径（相对路径转为绝对路径）
	cfg.resolvePaths()

	// 4. 填充运行时字段
	cfg.CertsDir = cfg.CA.CertsDir
	cfg.KRLPath = cfg.CA.KRLPath
	cfg.LogDir = cfg.Log.Dir

	return cfg
}

// resolvePaths 将相对路径转为相对于工作目录的绝对路径
func (c *Config) resolvePaths() {
	c.CA.BaseDir = absPath(c.CA.BaseDir)
	c.CA.CertsDir = absPath(c.CA.CertsDir)
	c.CA.KRLPath = absPath(c.CA.KRLPath)
	c.Log.Dir = absPath(c.Log.Dir)
}

func absPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// Getter 方法（供外部使用）
func (c *Config) Port() string      { return c.Server.Port }
func (c *Config) JWTSecret() string { return c.Server.JWTSecret }

// EnsureDirs 确保所有必需的目录存在
func (c *Config) EnsureDirs() error {
	dirs := []string{
		c.CA.BaseDir,
		c.CertsDir,
		filepath.Join(c.CertsDir, "hosts"),
		filepath.Join(c.CertsDir, "users"),
		filepath.Dir(c.KRLPath),
		c.LogDir,
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("创建目录失败 %s: %w", d, err)
		}
	}
	return nil
}
