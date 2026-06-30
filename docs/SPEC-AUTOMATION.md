# SPEC-AUTOMATION: SSH CA 自动化运维规范

> **版本**: 1.0 | **更新日期**: 2026-06-29 | **优先级**: P2

---

## 1. 概述

### 1.1 目标
建立 SSH CA 全套自动化运维体系，包括：证书自动签发、批量部署、状态监控、到期提醒、以及灾难恢复。目标是让人工干预最小化，同时保持安全性。

### 1.2 自动化范围

| 模块 | 自动化程度 | 实现优先级 |
|------|-----------|-----------|
| 主机证书签发 | ★★★★★ | P0 |
| 主机证书部署 | ★★★★★ | P0 |
| 用户证书自助申请 | ★★★★☆ | P1 |
| KRL 同步 | ★★★★★ | P0 |
| 证书到期提醒 | ★★★★★ | P1 |
| CA 健康检查 | ★★★★☆ | P2 |
| 日志审计 | ★★★★★ | P1 |
| 灾难恢复 | ★★★☆☆ | P2 |

### 1.3 架构图

```
+---------------------+       +---------------------+
|     用户自助 CLI     |       |   配置管理 (Ansible)  |
| sshca apply-cert    |       |   inventory/hosts    |
+--------+-----------+       +----------+----------+
         |                              |
         v                              v
+--------+----------------------------------+------+
|                CA 自动化平台                    |
|  +-------------------+  +------------------+   |
|  |  证书签发模块      |  |   KRL 管理模块    |   |
|  |  - 主机证书签发    |  |  - 证书撤销       |   |
|  |  - 用户证书签发    |  |  - KRL 发布       |   |
|  |  - 证书查询        |  |  - 同步监控       |   |
|  +-------------------+  +------------------+   |
|  +-------------------+  +------------------+   |
|  |  证书数据库        |  |  日志审计模块      |   |
|  |  - PostgreSQL |  |  - 操作日志       |   |
|  |  - 证书状态跟踪    |  |  - 审计报告       |   |
|  +-------------------+  +------------------+   |
+-----------------------+------------------------+
                        |
          +-------------+-------------+
          |                           |
          v                           v
+------------------+        +------------------+
| SSH 服务端集群     |        |  KRL 发布服务     |
| (自动部署证书)     |        | (rsync/API推送)   |
+------------------+        +------------------+
```

---

## 2. 基础设施即代码

### 2.1 项目目录结构

```
ssh-ca/
├── README.md
├── AGENTS.md                    # 入口文件
├── CLAUDE.md                    # AI 开发规范
├── docs/
│   ├── SPEC-ARCH.md             # 架构规范
│   ├── SPEC-CA-SETUP.md         # CA 搭建规范
│   ├── SPEC-HOST-CERT.md        # 主机证书规范
│   ├── SPEC-USER-CERT.md        # 用户证书规范
│   ├── SPEC-SERVER-CFG.md       # 服务端配置规范
│   ├── SPEC-CLIENT-CFG.md       # 客户端配置规范
│   ├── SPEC-REVOCATION.md       # 撤销规范
│   └── SPEC-AUTOMATION.md       # 自动化规范
├── cmd/
│   └── sshca/                   # Go CLI 工具
│       └── main.go
├── internal/
│   ├── ca/                      # CA 操作核心逻辑
│   │   ├── cert.go              # 证书签发
│   │   ├── revoke.go            # 证书撤销
│   │   └── verify.go            # 证书验证
│   ├── server/                  # API 服务
│   │   ├── api.go
│   │   ├── middleware.go
│   │   └── handler.go
│   └── db/                      # 数据持久化
│       ├── models.go
│       └── store.go
├── scripts/
│   ├── init-ca.sh               # CA 初始化脚本
│   ├── batch-sign-hosts.sh      # 批量签发主机证书
│   ├── deploy-certs.sh          # 批量部署证书
│   ├── sync-krl.sh              # KRL 同步脚本
│   ├── check-expiry.sh          # 到期检查
│   └── emergency-revoke.sh      # 紧急撤销
├── deploy/
│   ├── ansible/                 # Ansible 剧本
│   │   ├── site.yml
│   │   ├── roles/
│   │   │   ├── ssh-ca-server/
│   │   │   └── ssh-ca-client/
│   │   └── inventory/
│   │       ├── production.yml
│   │       └── staging.yml
│   ├── docker/                  # Docker/容器化
│   │   └── Dockerfile
│   └── systemd/                 # systemd 服务
│       ├── sshca-api.service
│       └── sync-krl.timer
├── web/                         # Web 管理前端（Vue + TypeScript）
│   ├── src/
│   │   ├── views/
│   │   │   ├── Dashboard.vue
│   │   │   ├── CertList.vue
│   │   │   ├── CertApply.vue
│   │   │   └── AuditLog.vue
│   │   ├── api/
│   │   │   └── sshca.ts
│   │   └── types/
│   │       └── index.ts
│   ├── package.json
│   └── vite.config.ts
├── go.mod
├── go.sum
└── Makefile
```

---

## 3. Go 工具设计

### 3.1 CLI 接口规范

```go
// cmd/sshca/main.go
// SSH CA 自动化管理 CLI 工具

package main

import (
    "fmt"
    "os"
    "github.com/urfave/cli/v2"
)

func main() {
    app := &cli.App{
        Name:    "sshca",
        Usage:   "SSH CA 自动化管理工具",
        Version: "1.0.0",
        Commands: []*cli.Command{
            {
                Name:  "sign",
                Usage: "签发证书",
                Subcommands: []*cli.Command{
                    {
                        Name:  "host",
                        Usage: "签发主机证书",
                        Flags: []cli.Flag{
                            &cli.StringFlag{Name: "hostname", Required: true, Usage: "主机名"},
                            &cli.StringFlag{Name: "principals", Usage: "有效主体列表"},
                            &cli.StringFlag{Name: "validity", Value: "365d", Usage: "有效期"},
                            &cli.StringFlag{Name: "pubkey", Required: true, Usage: "公钥文件路径"},
                            &cli.StringFlag{Name: "ca-key", Usage: "CA 私钥路径"},
                        },
                        Action: func(c *cli.Context) error {
                            // 调用内部 cert.SignHostCert()
                            return nil
                        },
                    },
                    {
                        Name:  "user",
                        Usage: "签发用户证书",
                        Flags: []cli.Flag{
                            &cli.StringFlag{Name: "username", Required: true},
                            &cli.StringFlag{Name: "principals", Required: true},
                            &cli.StringFlag{Name: "validity", Value: "30d"},
                            &cli.StringFlag{Name: "pubkey", Required: true},
                            &cli.StringFlag{Name: "source-address", Usage: "源 IP 限制"},
                        },
                        Action: func(c *cli.Context) error {
                            // 调用内部 cert.SignUserCert()
                            return nil
                        },
                    },
                },
            },
            {
                Name:  "revoke",
                Usage: "撤销证书",
                Flags: []cli.Flag{
                    &cli.StringFlag{Name: "serial", Usage: "证书序列号"},
                    &cli.StringFlag{Name: "reason", Usage: "撤销原因"},
                },
                Action: func(c *cli.Context) error {
                    // 调用内部 revoke.RevokeCert()
                    return nil
                },
            },
            {
                Name:  "list",
                Usage: "列出证书",
                Subcommands: []*cli.Command{
                    {
                        Name:  "hosts",
                        Usage: "列出主机证书",
                    },
                    {
                        Name:  "users",
                        Usage: "列出用户证书",
                    },
                    {
                        Name:  "revoked",
                        Usage: "列出已撤销证书",
                    },
                },
            },
            {
                Name:  "verify",
                Usage: "验证证书",
                Flags: []cli.Flag{
                    &cli.StringFlag{Name: "cert", Required: true},
                },
            },
            {
                Name:  "deploy",
                Usage: "部署证书到远程服务器",
                Flags: []cli.Flag{
                    &cli.StringFlag{Name: "host", Required: true},
                    &cli.StringFlag{Name: "cert", Required: true},
                },
            },
        },
    }

    if err := app.Run(os.Args); err != nil {
        fmt.Fprintf(os.Stderr, "错误: %v\n", err)
        os.Exit(1)
    }
}
```

### 3.2 核心签发逻辑

```go
// internal/ca/cert.go

package ca

import (
    "fmt"
    "os/exec"
    "time"
)

// CertConfig 证书签发配置
type CertConfig struct {
    CAPrivateKey string   // CA 私钥路径
    Identity     string   // 证书标识
    Principals   []string // 有效主体
    PubKey       string   // 待签名公钥
    CertType     string   // host / user
    Validity     string   // 有效期, 如 "30d"
    Serial       int64    // 序列号
    Extensions   []string // 扩展项
}

// SignCert 调用 ssh-keygen 签发证书
func SignCert(cfg *CertConfig) (string, error) {
    args := []string{
        "-s", cfg.CAPrivateKey,
        "-I", cfg.Identity,
        "-n", joinPrincipals(cfg.Principals),
        "-V", fmt.Sprintf("+0d:+%s", cfg.Validity),
        "-z", fmt.Sprintf("%d", cfg.Serial),
    }

    // 主机证书需要 -h 标志
    if cfg.CertType == "host" {
        args = append(args, "-h")
    }

    // 添加扩展
    for _, ext := range cfg.Extensions {
        args = append(args, "-O", ext)
    }

    // 待签名公钥文件
    args = append(args, cfg.PubKey)

    cmd := exec.Command("ssh-keygen", args...)
    output, err := cmd.CombinedOutput()
    if err != nil {
        return "", fmt.Errorf("ssh-keygen 执行失败: %w\n输出: %s", err, output)
    }

    certFile := cfg.PubKey + "-cert.pub"
    return certFile, nil
}

// SignHostCert 签发主机证书
func SignHostCert(hostname string, pubKey string) error {
    cfg := &CertConfig{
        CAPrivateKey: "/etc/ssh/ca/intermediate_ca/intermediate_ca_key",
        Identity:     fmt.Sprintf("host-%s-%s", hostname, time.Now().Format("20060102")),
        Principals:   []string{hostname},
        PubKey:       pubKey,
        CertType:     "host",
        Validity:     "365d",
        Serial:       time.Now().Unix(),
        Extensions:   []string{"permit-pty"},
    }

    certPath, err := SignCert(cfg)
    if err != nil {
        return fmt.Errorf("主机证书签发失败: %w", err)
    }

    fmt.Printf("✅ 主机证书已签发: %s\n", certPath)
    return nil
}

// SignUserCert 签发用户证书
func SignUserCert(username string, pubKey string, validity string) error {
    cfg := &CertConfig{
        CAPrivateKey: "/etc/ssh/ca/intermediate_ca/intermediate_ca_key",
        Identity:     fmt.Sprintf("user-%s-%s", username, time.Now().Format("20060102")),
        Principals:   []string{username, "developer"},
        PubKey:       pubKey,
        CertType:     "user",
        Validity:     validity,
        Serial:       time.Now().Unix(),
        Extensions: []string{
            "permit-pty",
            "source-address=10.0.0.0/8,172.16.0.0/12",
        },
    }

    certPath, err := SignCert(cfg)
    if err != nil {
        return fmt.Errorf("用户证书签发失败: %w", err)
    }

    fmt.Printf("✅ 用户证书已签发: %s\n", certPath)
    return nil
}

func joinPrincipals(p []string) string {
    result := ""
    for i, v := range p {
        if i > 0 {
            result += ","
        }
        result += v
    }
    return result
}
```

### 3.3 REST API 设计

```go
// internal/server/api.go

package server

import (
    "encoding/json"
    "net/http"
)

// API 路由表
func SetupRoutes() http.Handler {
    mux := http.NewServeMux()

    // 证书操作
    mux.HandleFunc("POST /api/v1/certs/sign/host", handleSignHostCert)
    mux.HandleFunc("POST /api/v1/certs/sign/user", handleSignUserCert)
    mux.HandleFunc("POST /api/v1/certs/revoke", handleRevokeCert)
    mux.HandleFunc("GET /api/v1/certs/{serial}", handleGetCert)

    // 证书查询
    mux.HandleFunc("GET /api/v1/certs", handleListCerts)
    mux.HandleFunc("GET /api/v1/certs/expiring", handleListExpiringCerts)

    // KRL 管理
    mux.HandleFunc("GET /api/v1/krl", handleGetKRL)
    mux.HandleFunc("POST /api/v1/krl/sync", handleSyncKRL)

    // 审计
    mux.HandleFunc("GET /api/v1/audit", handleAuditLog)

    return withAuth(mux)
}

// API 认证中间件
func withAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" || !validateToken(token) {
            http.Error(w, "未授权", http.StatusUnauthorized)
            return
        }
        next.ServeHTTP(w, r)
    })
}

// 证书申请请求体
type SignUserCertRequest struct {
    Username    string   `json:"username"`
    PublicKey   string   `json:"public_key"`
    Principals  []string `json:"principals"`
    Validity    string   `json:"validity"` // 默认 30d
    SourceIP    string   `json:"source_ip_restriction"`
    RequesterID string   `json:"requester_id"`
    Reason      string   `json:"reason"`
}
```

### 3.4 数据库模型

```go
// internal/db/models.go

package db

import "time"

// Certificate 证书记录
type Certificate struct {
    ID          int64     `json:"id" gorm:"primaryKey"`
    Serial      int64     `json:"serial" gorm:"uniqueIndex"`
    KeyID       string    `json:"key_id"`
    CertType    string    `json:"cert_type"` // host / user
    Username    string    `json:"username"`
    Principals  string    `json:"principals"`
    Fingerprint string    `json:"fingerprint"`
    CAPubKey    string    `json:"ca_pub_key_fingerprint"`
    ValidAfter  time.Time `json:"valid_after"`
    ValidBefore time.Time `json:"valid_before"`
    Status      string    `json:"status"` // active / revoked / expired
    RevokeReason string   `json:"revoke_reason,omitempty"`
    IssuedBy    string    `json:"issued_by"`
    IssuedAt    time.Time `json:"issued_at"`
    RevokedAt   *time.Time `json:"revoked_at,omitempty"`
}

// AuditLog 审计日志
type AuditLog struct {
    ID          int64     `json:"id" gorm:"primaryKey"`
    Timestamp   time.Time `json:"timestamp" gorm:"index"`
    Operator    string    `json:"operator"`
    Action      string    `json:"action"` // issue / revoke / renew
    TargetSerial int64    `json:"target_serial"`
    TargetUser  string    `json:"target_user"`
    Reason      string    `json:"reason"`
    SourceIP    string    `json:"source_ip"`
    Status      string    `json:"status"` // success / failure
    Detail      string    `json:"detail,omitempty"`
}

// CAConfig CA 配置
type CAConfig struct {
    ID             int64  `json:"id"`
    Name           string `json:"name"`
    PrivateKeyPath string `json:"private_key_path"`
    PublicKeyPath  string `json:"public_key_path"`
    Status         string `json:"status"` // active / archived / compromised
    Fingerprint    string `json:"fingerprint"`
    IssuedBy       string `json:"issued_by"`
    RotationDate   time.Time `json:"rotation_date"`
}
```

---

## 4. Ansible 部署

### 4.1 服务端部署剧本

```yaml
---
# deploy/ansible/site.yml
- name: 初始化 SSH CA 服务器
  hosts: ca-servers
  become: yes
  tasks:
    - name: 创建 CA 目录结构
      file:
        path: "{{ item }}"
        state: directory
        mode: 0750
      loop:
        - /etc/ssh/ca/intermediate_ca
        - /etc/ssh/ca/certs/hosts
        - /etc/ssh/ca/certs/users
        - /etc/ssh/ca/krl
        - /etc/ssh/ca/logs

    - name: 部署 CA 密钥（从安全存储复制）
      copy:
        src: "files/ca/{{ item }}"
        dest: "/etc/ssh/ca/intermediate_ca/{{ item }}"
        mode: 0600
      loop:
        - intermediate_ca_key
        - intermediate_ca_key.pub
        - intermediate_ca_key-cert.pub
      when: deploy_ca_keys | default(false)

    - name: 安装 CA 管理工具
      copy:
        src: "bin/sshca"
        dest: "/usr/local/bin/sshca"
        mode: 0755

- name: 部署 SSH CA 服务端配置
  hosts: all:!ca-servers
  become: yes
  tasks:
    - name: 创建目录
      file:
        path: "{{ item }}"
        state: directory
        mode: 0755
      loop:
        - /etc/ssh/auth_principals
        - /etc/ssh/krl

    - name: 部署 CA 公钥
      copy:
        src: "files/ca/ca_user_key.pub"
        dest: /etc/ssh/ca_user_key.pub
        mode: 0644

    - name: 部署主机证书
      copy:
        src: "files/certs/hosts/{{ inventory_hostname }}-cert.pub"
        dest: /etc/ssh/ssh_host_ed25519_key-cert.pub
        mode: 0600

    - name: 配置 sshd
      lineinfile:
        path: /etc/ssh/sshd_config
        regexp: "^{{ item.key }}"
        line: "{{ item.key }} {{ item.value }}"
      loop:
        - {key: "HostCertificate", value: "/etc/ssh/ssh_host_ed25519_key-cert.pub"}
        - {key: "TrustedUserCAKeys", value: "/etc/ssh/ca_user_key.pub"}
        - {key: "AuthorizedPrincipalsFile", value: "/etc/ssh/auth_principals/%u"}

    - name: 验证配置
      command: sshd -t

    - name: 重启 sshd
      systemd:
        name: sshd
        state: reloaded

- name: 部署 KRL 同步
  hosts: all:!ca-servers
  become: yes
  tasks:
    - name: 部署同步脚本
      copy:
        src: scripts/sync-krl.sh
        dest: /usr/local/bin/sync-krl
        mode: 0755

    - name: 配置定时同步
      cron:
        name: "sync-ssh-krl"
        job: "/usr/local/bin/sync-krl"
        minute: "*/30"
```

### 4.2 环境清单

```yaml
# deploy/ansible/inventory/production.yml
all:
  children:
    ca-servers:
      hosts:
        ca01.internal.example.com:
          ca_role: primary
        ca02.internal.example.com:
          ca_role: standby
    web-servers:
      hosts:
        web01.example.com:
          host_role: web
        web02.example.com:
          host_role: web
    db-servers:
      hosts:
        db01.example.com:
          host_role: db
    bastion:
      hosts:
        bastion.example.com:
          host_role: bastion
```

---

## 5. systemd 服务

### 5.1 CA API 服务

```ini
# deploy/systemd/sshca-api.service
[Unit]
Description=SSH CA API Service
After=network.target

[Service]
Type=simple
User=sshca
Group=sshca
ExecStart=/usr/local/bin/sshca api --listen :8443 --ca-dir /etc/ssh/ca
Restart=on-failure
RestartSec=5
LimitNOFILE=65536
ProtectHome=yes
ProtectSystem=full
PrivateTmp=yes
NoNewPrivileges=yes

# 安全限制
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
ReadWritePaths=/etc/ssh/ca

[Install]
WantedBy=multi-user.target
```

### 5.2 KRL 同步定时器

```ini
# deploy/systemd/sync-krl.timer
[Unit]
Description=SSH KRL 同步定时器
Requires=sync-krl.service

[Timer]
OnCalendar=*-*-* *:0/30:00
Persistent=true

[Install]
WantedBy=timers.target
```

```ini
# deploy/systemd/sync-krl.service
[Unit]
Description=SSH KRL 同步服务
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/sync-krl
User=root
```

---

## 6. 监控与告警

### 6.1 健康检查端点

```go
// 健康检查 API
func healthHandler(w http.ResponseWriter, r *http.Request) {
    checks := map[string]string{
        "ca_key_exists":  fileExists("/etc/ssh/ca/intermediate_ca/intermediate_ca_key"),
        "ca_cert_valid":  isCertValid("/etc/ssh/ca/intermediate_ca/intermediate_ca_key-cert.pub"),
        "krl_updated":    isKRLRecent("/etc/ssh/ca/krl/user_krl", 1*time.Hour),
        "api_reachable":  true,
    }

    allHealthy := true
    for name, ok := range checks {
        if !ok {
            allHealthy = false
            break
        }
    }

    status := http.StatusOK
    if !allHealthy {
        status = http.StatusServiceUnavailable
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status":  status,
        "healthy": allHealthy,
        "checks":  checks,
    })
}
```

### 6.2 Prometheus 指标

```go
// 暴露 Prometheus 指标
var (
    certIssuedTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "sshca_certificates_issued_total",
            Help: "签发的证书总数",
        },
        []string{"type"}, // host, user
    )
    certRevokedTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "sshca_certificates_revoked_total",
            Help: "撤销的证书总数",
        },
        []string{"reason"},
    )
    activeCertCount = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "sshca_active_certificates",
            Help: "当前活跃证书数",
        },
        []string{"type", "status"},
    )
    krlSize = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "sshca_krl_size_bytes",
            Help: "KRL 文件大小",
        },
    )
)
```

### 6.3 Grafana 告警规则

```yaml
# 告警规则示例
groups:
  - name: sshca
    rules:
      - alert: CAKeyExpiring
        expr: sshca_ca_cert_expiry_days < 90
        for: 1h
        labels:
          severity: critical
        annotations:
          summary: "CA 证书将在 {{ $value }} 天后过期"

      - alert: KRLSyncStale
        expr: time() - sshca_krl_last_update_timestamp > 3600
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "KRL 已超过 1 小时未更新"

      - alert: MassRevocation
        expr: rate(sshca_certificates_revoked_total[5m]) > 10
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "检测到批量撤销（每分钟超过 10 个证书）"
```

---

## 7. CI/CD 集成

### 7.1 Makefile

```makefile
# Makefile
.PHONY: all build test clean deploy

APP_NAME := sshca
BUILD_DIR := build
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

all: build

build:
	@echo "构建 $(APP_NAME) v$(VERSION)..."
	go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/sshca

test:
	@echo "运行测试..."
	go test -v -race -cover ./...

lint:
	@echo "代码检查..."
	golangci-lint run ./...

# 签发测试主机证书
test-sign-host:
	ssh-keygen -t ed25519 -N "" -f /tmp/test_host_key -C "test" 2>/dev/null
	./$(BUILD_DIR)/sshca sign host \
		--hostname test.example.com \
		--pubkey /tmp/test_host_key.pub \
		--validity 1d

# 部署到测试环境
deploy-staging:
	ansible-playbook -i deploy/ansible/inventory/staging.yml \
		deploy/ansible/site.yml

# 部署到生产环境
deploy-production:
	ansible-playbook -i deploy/ansible/inventory/production.yml \
		deploy/ansible/site.yml --ask-vault-pass

# 签发所有主机证书（迭代生产清单）
sign-all-hosts: build
	ansible-inventory -i deploy/ansible/inventory/production.yml --list 2>/dev/null | \
		python3 scripts/auto-sign-hosts.py $(BUILD_DIR)/sshca

# Docker 构建
docker-build:
	docker build -t $(APP_NAME):$(VERSION) -f deploy/docker/Dockerfile .

clean:
	rm -rf $(BUILD_DIR)/
```

### 7.2 Docker 部署

```dockerfile
# deploy/docker/Dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/sshca ./cmd/sshca

FROM alpine:3.19
RUN apk add --no-cache openssh-client openssh-server ca-certificates
COPY --from=builder /app/sshca /usr/local/bin/sshca
COPY deploy/systemd/ /etc/systemd/system/

EXPOSE 8443
ENTRYPOINT ["/usr/local/bin/sshca"]
CMD ["api", "--listen", ":8443"]
```

---

## 8. 验证方法

### 8.1 验证自动化工具

```bash
# 编译和安装
make build
sudo cp build/sshca /usr/local/bin/

# 测试签发
ssh-keygen -t ed25519 -N "" -f /tmp/test_key -C "test"
sshca sign host --hostname test.example.com --pubkey /tmp/test_key.pub --validity 1d

# 查看结果
ssh-keygen -L -f /tmp/test_key-cert.pub
```

### 8.2 验证自动部署

```bash
# 运行 Ansible 剧本进行验证
ansible-playbook deploy/ansible/site.yml --check --diff

# 查看影响的主机数和变更
ansible-playbook deploy/ansible/site.yml --list-hosts
```

### 8.3 验证监控指标

```bash
# 查看健康检查
curl https://ca.internal.example.com:8443/health
# 预期输出: {"status":200,"healthy":true,"checks":{...}}

# 查看指标
curl https://ca.internal.example.com:8443/metrics | grep sshca
```

### 8.4 端到端测试

```bash
#!/bin/bash
# E2E 测试脚本
set -euo pipefail

echo "========== SSH CA E2E 测试 =========="

# 1. 生成测试密钥
echo "1. 生成测试密钥..."
ssh-keygen -t ed25519 -N "" -f /tmp/e2e_host_key -C "e2e-test-host" 2>/dev/null
ssh-keygen -t ed25519 -N "" -f /tmp/e2e_user_key -C "e2e-test-user" 2>/dev/null

# 2. 通过 API 签发主机证书
echo "2. 签发主机证书..."
sshca sign host \
    --hostname e2e-test.example.com \
    --pubkey /tmp/e2e_host_key.pub \
    --validity 1d

# 3. 通过 API 签发用户证书
echo "3. 签发用户证书..."
sshca sign user \
    --username e2e-user \
    --pubkey /tmp/e2e_user_key.pub \
    --principals "e2e-user,developer" \
    --validity 7d

# 4. 验证证书
echo "4. 验证证书..."
ssh-keygen -L -f /tmp/e2e_host_key-cert.pub | grep -q "Valid:" && echo "✅ 主机证书有效"
ssh-keygen -L -f /tmp/e2e_user_key-cert.pub | grep -q "Valid:" && echo "✅ 用户证书有效"

# 5. 测试撤销
echo "5. 测试证书撤销..."
SERIAL=$(ssh-keygen -L -f /tmp/e2e_user_key-cert.pub | grep "Serial:" | awk '{print $2}')
sshca revoke --serial "$SERIAL" --reason "e2e test"

# 6. 清理
rm -f /tmp/e2e_*
echo ""
echo "🎉 E2E 测试完成"
```

---

## 9. 灾难恢复

### 9.1 备份策略

```bash
#!/bin/bash
# /etc/cron.daily/backup-ca
# CA 数据备份脚本

BACKUP_DIR="/backup/sshca"
DATE=$(date +%Y%m%d)
BACKUP_FILE="${BACKUP_DIR}/sshca-${DATE}.tar.gz.gpg"

mkdir -p "${BACKUP_DIR}"

# 备份以下数据
# - 中间 CA 私钥（加密后备份）
# - 证书数据库（PostgreSQL dump）
# - KRL 文件
# - 审计日志

tar czf - \
    /etc/ssh/ca/intermediate_ca/intermediate_ca_key \
    /etc/ssh/ca/intermediate_ca/intermediate_ca_key.pub \
    /etc/ssh/ca/krl/ \
    /etc/ssh/ca/logs/ \
    /etc/ssh/ca/db/ \
    /etc/ssh/ca/cert_log.csv \
    | gpg --symmetric --cipher-algo AES256 \
        --passphrase-file /root/.ca-backup-passphrase \
        -o "${BACKUP_FILE}"

# 上传到远程备份存储
rclone copy "${BACKUP_FILE}" "backup-s3:sshca-backup/"

# 保留最近 90 天备份
find "${BACKUP_DIR}" -name "sshca-*.tar.gz.gpg" -mtime +90 -delete

echo "✅ CA 备份完成: ${BACKUP_FILE}"
```

### 9.2 恢复步骤

```bash
#!/bin/bash
# 灾难恢复脚本
# 用法: ./restore-ca.sh <backup_file>

BACKUP_FILE="${1:-}"

if [[ -z "$BACKUP_FILE" || ! -f "$BACKUP_FILE" ]]; then
    echo "用法: $0 <backup_file.gpg>"
    exit 1
fi

echo "🔴 正在恢复 CA 数据..."
echo "当前时间: $(date)"

# 解密并解压到临时目录
TEMP_DIR=$(mktemp -d)
gpg --decrypt "${BACKUP_FILE}" | tar xzf - -C "${TEMP_DIR}"

# 停止 CA 服务
systemctl stop sshca-api

# 恢复文件
cp -r "${TEMP_DIR}/etc/ssh/ca/"* /etc/ssh/ca/

# 恢复文件权限
chmod 600 /etc/ssh/ca/intermediate_ca/intermediate_ca_key
chmod 644 /etc/ssh/ca/intermediate_ca/*.pub
chmod 755 /etc/ssh/ca/certs
chmod 644 /etc/ssh/ca/certs/**/*.pub

# 启动 CA 服务
systemctl start sshca-api

# 验证恢复
ssh-keygen -L -f /etc/ssh/ca/intermediate_ca/intermediate_ca_key-cert.pub | head -5

echo "✅ CA 数据恢复完成"
echo "请验证:"
echo "  1. CA 服务状态: systemctl status sshca-api"
echo "  2. 签发测试证书: sshca sign host ..."
echo "  3. KRL 验证: ssh-keygen -k -f /etc/ssh/ca/krl/user_krl -Q"
```

---

## 10. 相关文档

| 文档 | 关系 |
|------|------|
| [SPEC-ARCH.md](SPEC-ARCH.md) | 自动化工具的架构设计基础 |
| [SPEC-CA-SETUP.md](SPEC-CA-SETUP.md) | CA 搭建是自动化的前提 |
| [SPEC-HOST-CERT.md](SPEC-HOST-CERT.md) | 主机证书签发自动化实现 |
| [SPEC-USER-CERT.md](SPEC-USER-CERT.md) | 用户证书自助申请流程 |
| [SPEC-SERVER-CFG.md](SPEC-SERVER-CFG.md) | Ansible 自动部署目标 |
| [SPEC-CLIENT-CFG.md](SPEC-CLIENT-CFG.md) | 客户端自动配置目标 |
| [SPEC-REVOCATION.md](SPEC-REVOCATION.md) | 自动撤销与 KRL 同步 |
