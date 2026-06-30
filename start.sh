#!/bin/bash
# SSH CA 管理系统 - 启动脚本
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND_DIR="${SCRIPT_DIR}/backend"
FRONTEND_DIR="${SCRIPT_DIR}/frontend"
BUILD_DIR="${BACKEND_DIR}/build"
CA_DIR="${SSHCA_BASE_DIR:-/etc/ssh/ca}"

# 颜色
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_err() { echo -e "${RED}[ERROR]${NC} $1"; }

show_help() {
    cat << 'EOF'
SSH CA 管理系统 - 启动脚本

用法:
  ./start.sh <command>

命令:
  build        编译后端和前端
  server       启动后端 API 服务（默认端口 8443）
  frontend     启动前端开发服务（默认端口 3000）
  start        同时启动前后端
  stop         停止服务
  restart      重启服务
  init-ca      初始化 CA（生成密钥对）
  status       查看服务状态
  help         显示帮助

环境变量:
  SSHCA_PORT           API 服务端口（默认 8443）
  SSHCA_BASE_DIR       CA 数据目录（默认 /etc/ssh/ca）
  SSHCA_ADMIN_USER     管理员用户名（默认 admin）
  SSHCA_ADMIN_PASS     管理员密码（默认 admin123）
  SSHCA_JWT_SECRET     JWT 密钥（默认自动生成）

示例:
  ./start.sh build              # 编译项目
  sudo ./start.sh init-ca       # 初始化 CA
  ./start.sh start              # 启动服务
  SSHCA_PORT=8080 ./start.sh start  # 自定义端口
EOF
}

build_backend() {
    log_info "编译后端..."
    cd "${BACKEND_DIR}"
    go build -o "${BUILD_DIR}/sshca-server" ./cmd/server/
    log_info "后端编译完成: ${BUILD_DIR}/sshca-server"
}

build_frontend() {
    log_info "编译前端..."
    cd "${FRONTEND_DIR}"
    npm run build 2>/dev/null || (npm install && npm run build)
    log_info "前端编译完成: ${FRONTEND_DIR}/dist/"
}

start_server() {
    # 确保 CA 目录存在
    sudo mkdir -p "${CA_DIR}"/{intermediate_ca,certs/{hosts,users},krl,logs}

    log_info "启动后端服务..."
    cd "${BACKEND_DIR}"

    export SSHCA_PORT="${SSHCA_PORT:-8443}"
    export SSHCA_ADMIN_USER="${SSHCA_ADMIN_USER:-admin}"
    export SSHCA_ADMIN_PASS="${SSHCA_ADMIN_PASS:-admin123}"

    # 设置 JWT 密钥
    if [ -z "${SSHCA_JWT_SECRET:-}" ]; then
        SSHCA_JWT_SECRET="sshca-$(date +%s)-$(hostname)"
        export SSHCA_JWT_SECRET
    fi

    # 检查二进制
    if [ ! -f "${BUILD_DIR}/sshca-server" ]; then
        log_warn "后端未编译，正在编译..."
        build_backend
    fi

    # 使用普通用户运行（需要 sudo 先创建目录）
    exec "${BUILD_DIR}/sshca-server"
}

start_frontend() {
    # 检查 dist 是否存在，不存在则编译
    if [ ! -d "${FRONTEND_DIR}/dist" ]; then
        log_warn "前端未编译，正在编译..."
        build_frontend
    fi

    log_info "启动前端生产服务（端口 ${SSHCA_FRONTEND_PORT:-3000}）..."
    cd "${FRONTEND_DIR}"
    SSHCA_FRONTEND_PORT="${SSHCA_FRONTEND_PORT:-3000}" npm run preview
}

init_ca() {
    log_info "初始化 CA..."

    # 检查是否已存在
    if [ -f "${CA_DIR}/intermediate_ca/intermediate_ca_key" ]; then
        log_err "CA 私钥已存在: ${CA_DIR}/intermediate_ca/intermediate_ca_key"
        log_info "如需重新初始化，请先手动删除旧密钥"
        exit 1
    fi

    sudo mkdir -p "${CA_DIR}"/{intermediate_ca,certs/{hosts,users},krl,logs}

    # 生成 CA 密钥对
    sudo ssh-keygen -t ed25519 \
        -f "${CA_DIR}/intermediate_ca/intermediate_ca_key" \
        -N "" \
        -C "SSH CA Intermediate Key $(date +%Y-%m-%d)"

    # 设置权限
    sudo chmod 600 "${CA_DIR}/intermediate_ca/intermediate_ca_key"
    sudo chmod 644 "${CA_DIR}/intermediate_ca/intermediate_ca_key.pub"

    # 初始化 KRL
    sudo ssh-keygen -k \
        -f "${CA_DIR}/krl/revoked_keys" \
        -s "${CA_DIR}/intermediate_ca/intermediate_ca_key" 2>/dev/null || true

    # 显示 CA 指纹
    echo ""
    log_info "CA 初始化完成！"
    echo ""
    echo "CA 公钥指纹:"
    ssh-keygen -lf "${CA_DIR}/intermediate_ca/intermediate_ca_key.pub"
    echo ""
    echo "CA 公钥内容（用于配置服务端）:"
    cat "${CA_DIR}/intermediate_ca/intermediate_ca_key.pub"
    echo ""
    echo "请将此公钥配置到所有 SSH 服务器的 /etc/ssh/ca_user_key.pub"
}

check_status() {
    echo "========== SSH CA 管理系统状态 =========="
    echo ""

    # 检查后端
    if pgrep -f "sshca-server" > /dev/null 2>&1; then
        echo -e "后端服务:     ${GREEN}运行中${NC}"
        local port
        port=$(ps aux | grep sshca-server | grep -v grep | grep -oP ':?\d+' | head -1)
        echo "端口:         ${port:-8443}"
    else
        echo -e "后端服务:     ${RED}未运行${NC}"
    fi

    # 检查前端
    if pgrep -f "vite" > /dev/null 2>&1; then
        echo -e "前端服务:     ${GREEN}运行中${NC}"
    else
        echo -e "前端服务:     ${RED}未运行${NC}"
    fi

    # 检查 CA
    echo ""
    if [ -f "${CA_DIR}/intermediate_ca/intermediate_ca_key" ]; then
        echo -e "CA 状态:      ${GREEN}已初始化${NC}"
        ssh-keygen -lf "${CA_DIR}/intermediate_ca/intermediate_ca_key.pub" 2>/dev/null || echo "（无法读取）"
    else
        echo -e "CA 状态:      ${RED}未初始化${NC}"
    fi

    # 检查数据库
    if [ -f "${CA_DIR}/sshca.db" ]; then
        local size
        size=$(du -h "${CA_DIR}/sshca.db" | cut -f1)
        echo "数据库:       ${size}"
    else
        echo "数据库:       未创建（首次启动会自动创建）"
    fi
}

stop_services() {
    log_info "停止服务..."
    pkill -f "sshca-server" 2>/dev/null && log_info "后端已停止" || log_warn "后端未运行"
    pkill -f "vite" 2>/dev/null && log_info "前端已停止" || log_warn "前端未运行"
}

# ==== 主逻辑 ====
CMD="${1:-help}"

case "${CMD}" in
    build)
        build_backend
        build_frontend
        ;;
    server)
        start_server
        ;;
    frontend)
        start_frontend
        ;;
    start)
        # 以后台方式启动
        log_info "启动所有服务..."
        start_server &
        sleep 2
        start_frontend
        ;;
    stop)
        stop_services
        ;;
    restart)
        stop_services
        sleep 2
        start_server &
        sleep 2
        start_frontend
        ;;
    init-ca)
        init_ca
        ;;
    status)
        check_status
        ;;
    *)
        show_help
        ;;
esac
