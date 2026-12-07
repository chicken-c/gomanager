.PHONY: help tidy vet build run migrate seed test test-race swagger frontend-dev frontend-build docker-up docker-up-oss docker-down clean

APP_ENV ?= dev
BACKEND_DIR := backend
FRONTEND_DIR := frontend

help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

tidy: ## 整理 Go 模块依赖
	cd $(BACKEND_DIR) && go mod tidy

vet: ## 运行 Go 静态检查
	cd $(BACKEND_DIR) && go vet ./...

build: ## 编译后端 server 与 migrate 二进制
	cd $(BACKEND_DIR) && mkdir -p bin && go build -o bin/server ./cmd/server && go build -o bin/migrate ./cmd/migrate

run: ## 本地启动后端服务（默认 dev 环境）
	cd $(BACKEND_DIR) && APP_ENV=$(APP_ENV) go run ./cmd/server

migrate: ## 执行数据库迁移
	cd $(BACKEND_DIR) && APP_ENV=$(APP_ENV) go run ./cmd/migrate -action=up

seed: ## 执行数据库迁移并写入初始化演示数据
	cd $(BACKEND_DIR) && APP_ENV=$(APP_ENV) go run ./cmd/migrate -action=seed

migrate-down: ## 回滚数据库迁移
	cd $(BACKEND_DIR) && APP_ENV=$(APP_ENV) go run ./cmd/migrate -action=down

test: ## 运行后端全部单元与集成测试
	cd $(BACKEND_DIR) && go test -v -cover ./...

test-race: ## 开启竞态检测运行后端测试并生成覆盖率
	cd $(BACKEND_DIR) && go test -v -race -coverprofile=coverage.txt ./...

swagger: ## 重新生成 Swagger OpenAPI 文档（需已安装 swag CLI）
	cd $(BACKEND_DIR) && swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

frontend-dev: ## 启动前端本地开发服务器
	cd $(FRONTEND_DIR) && npm run dev

frontend-build: ## 构建前端生产产物
	cd $(FRONTEND_DIR) && npm run build

docker-up: ## 一键启动 MySQL + Redis + Backend + Frontend
	docker compose up -d --build

docker-up-oss: ## 一键启动含 MinIO 对象存储的全量环境
	docker compose --profile oss up -d --build

docker-down: ## 停止并清理 Docker Compose 服务
	docker compose down

clean: ## 清理构建产物
	rm -rf $(BACKEND_DIR)/bin $(BACKEND_DIR)/coverage.txt $(FRONTEND_DIR)/dist
