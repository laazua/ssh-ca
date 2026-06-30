# SSH CA 管理系统 - Makefile
.PHONY: build build-backend build-frontend start server frontend init-ca clean test help

BACKEND_DIR := backend
FRONTEND_DIR := frontend
BUILD_DIR := backend/build
BINARY := ${BUILD_DIR}/sshca-server

help: ## 显示帮助
	@printf "\033[36mSSH CA 管理系统 - 命令帮助\033[0m\n"
	@printf "---------------------------------\n"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[33m%-20s\033[0m %s\n", $$1, $$2}'

build-backend: ## 编译后端
	cd ${BACKEND_DIR} && go build -o build/sshca-server ./cmd/server/

build-frontend: ## 编译前端
	cd ${FRONTEND_DIR} && npm run build

build: build-backend build-frontend ## 编译全部

start: build-frontend ## 启动全部服务（后端 + 前端生产模式）
	@echo "启动后端服务..."
	@${BINARY} -config ${BACKEND_DIR}/config.yaml &
	@sleep 2
	@echo "启动前端生产服务（端口 ${SSHCA_FRONTEND_PORT:-3000}）..."
	@cd ${FRONTEND_DIR} && SSHCA_FRONTEND_PORT=${SSHCA_FRONTEND_PORT:-3000} npm run preview

server: ## 启动后端服务
	@${BINARY} -config ${BACKEND_DIR}/config.yaml

frontend: build-frontend ## 启动前端生产服务（先编译，再启动 preview）
	cd ${FRONTEND_DIR} && SSHCA_FRONTEND_PORT=${SSHCA_FRONTEND_PORT:-3000} npm run preview

init-ca: ## 初始化 CA（无需 root，默认在 data/ca 下）
	mkdir -p data/ca/{intermediate_ca,certs/{hosts,users},krl,logs}
	ssh-keygen -t ed25519 -f data/ca/intermediate_ca/intermediate_ca_key -N "" -C "SSH CA Intermediate Key"
	chmod 600 data/ca/intermediate_ca/intermediate_ca_key
	chmod 644 data/ca/intermediate_ca/intermediate_ca_key.pub
	@echo "✅ CA 初始化完成！"
	@ssh-keygen -lf data/ca/intermediate_ca/intermediate_ca_key.pub

clean: ## 清理构建产物
	rm -rf ${BUILD_DIR}
	rm -rf ${FRONTEND_DIR}/dist

test: ## 运行后端测试
	cd ${BACKEND_DIR} && go test ./...
