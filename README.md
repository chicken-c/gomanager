# GoManager — 生产级 Go + Vue 3 单体后台管理系统

GoManager 是一套结构清晰、测试完备、开箱即用的后台管理系统工程，面向 Go 后端进阶学习（阶段 4 · 24 天单体实战）与中小型企业管理后台底座。

- **后端**：`Go 1.24+` / `Gin` / `GORM` / `MySQL 8.0` / `Redis 7` / `Viper` / `Zap + Lumberjack` / `JWT (Access+Refresh)` / `excelize` / `robfig/cron` / `MinIO S3` / `Swagger`
- **前端**：`Vue 3` / `TypeScript` / `Vite` / `Element Plus` / `Pinia` / `Axios（401 并发锁无感刷新）` / `ECharts`
- **架构**：严格分层 `middleware → handler → service → repository → model`，零跨层依赖

---

## 一、核心功能一览（P0 / P1 / P2 全覆盖）

| 优先级 | 模块 | 核心能力 |
|---|---|---|
| **P0** | 认证与会话 | Access(2h) + Refresh(7d) 双令牌、Refresh 令牌轮换、Redis 黑名单登出与改密强制下线 |
| **P0** | 用户管理 | 多条件分页搜索、CRUD、软删除用户名归档防唯一索引冲突、状态启停、超管/自身保护、重置密码、分配角色 |
| **P0** | 角色与 RBAC | 权限码模式（`sys:user:create` / `*:*:*`）、角色菜单事务覆盖写、权限变更精准失效 Redis 缓存 |
| **P1** | 菜单与资源 | 目录/菜单/按钮三类节点树、动态路由与按钮权限下发、编辑父节点防成环检测 |
| **P1** | 操作审计日志 | 写操作自动拦截、请求体写回防 EOF、敏感字段递归脱敏（`******`）、超 4KB 自动截断、`trace_id` 精确检索 |
| **P1** | 数据字典 | 字典类型/字典项 CRUD、Cache-Aside 30 分钟缓存、写后主动失效、防误删保护 |
| **P1** | 文件管理 | `Storage` 抽象接口（默认 Local，一键切换 MinIO/S3）、白名单与大小校验、`YYYY/MM/<uuid><ext>` 安全路径 |
| **P1** | Excel 导入导出 | 流式导出当前筛选用户、标准导入模板下载、逐行校验批量导入与错误明细报告 |
| **P2** | 通知公告 | `草稿 → 已发布 ↔ 已撤回` 状态机、已读人数统计、个人未读小铃铛抽屉、幂等已读标记 |
| **P2** | 定时任务 | 标准 5 位 Cron 动态热加载、`SkipIfStillRunning` + `recover` 防崩溃、手动触发、执行历史日志 |
| **P2** | 数据统计看板 | 核心指标卡、近 7 天操作趋势折线图、近 30 天模块分布图、最新公告与操作动态 |

---

## 二、快速启动

### 方式 A：Docker Compose 一键全栈启动（推荐）

```bash
# 启动 MySQL + Redis + Backend（自动迁移与 Seed）+ Frontend
docker compose up -d --build

# 如需同时演练 MinIO S3 对象存储
docker compose --profile oss up -d --build
```

启动完成后访问：
- **管理后台前端**：http://localhost:8088
- **Swagger API 文档**：http://localhost:8088/swagger/index.html（或 http://localhost:8080/swagger/index.html）
- **健康探针**：http://localhost:8080/healthz 与 http://localhost:8080/readyz

### 方式 B：本地源码开发调试

1. 准备本地 MySQL 8.0（创建库 `CREATE DATABASE gomanager DEFAULT CHARSET utf8mb4;`）与 Redis 7，按需修改 `backend/configs/config.dev.yaml`（也支持 `GM_*` 环境变量覆盖）。
2. 初始化表结构与演示数据：
   ```bash
   make seed
   ```
3. 启动后端服务（端口 `8080`）：
   ```bash
   make run
   ```
4. 启动前端开发服务（端口 `5173`，自动代理 `/api` 到 `8080`）：
   ```bash
   cd frontend && npm install && npm run dev
   ```

---

## 三、默认测试账号

| 用户名 | 密码 | 角色 | 权限说明 |
|---|---|---|---|
| `admin` | `Admin@123` | `super_admin` | 超级管理员，拥有 `*:*:*` 全部菜单与接口权限 |
| `operator` | `Operator@123` | `operator` | 运维操作员，仅拥有看板/用户/字典/文件/公告只读权限（适合演示 `v-perm` 隐藏与 `403` 拦截） |

---

## 四、自动化测试（无需外部 MySQL / Redis 即可秒跑）

```bash
# 后端静态检查 + 编译
make vet && make build

# 后端全量单元测试 + 端到端集成测试（带竞态检测与覆盖率）
make test-race

# 可选：对接真实 MySQL 执行集成测试
cd backend && TEST_MYSQL_DSN="root:root_password@tcp(127.0.0.1:3306)/gomanager_test?charset=utf8mb4&parseTime=True&loc=Local" go test -v ./tests/integration/...

# 前端类型检查与生产构建
make frontend-build
```

---

## 五、项目文档导航

- [工程规格说明书（SPEC）](./docs/SPEC.md)
- [实施计划（Implementation Plan）](./docs/IMPLEMENTATION_PLAN.md)
- [产品需求与验收标准（PRD）](./docs/PRD.md)
- [API 对接指南与调用示例](./docs/API.md)
- [全局错误码与排障手册](./docs/ERROR_CODES.md)
- [Git 工作流与 Code Review 规范](./docs/GIT_WORKFLOW.md)
- [24 天后端源码精读与实践指南](./docs/LEARNING_GUIDE.md)

---

## 六、常见问题排查

1. **后端启动报 `connect database failed`**：确认 MySQL 8.0 已启动且 `config.dev.yaml` 中的账号密码/库名正确；Docker 模式下 `backend` 会等待 `mysql` 健康检查通过后自动重试连接。
2. **想切换为 MinIO / S3 对象存储**：启用 `docker compose --profile oss up -d`，并将环境变量 `GM_STORAGE_DRIVER=s3`、`GM_STORAGE_S3_ENDPOINT=minio:9000` 注入后端即可。
3. **无本地 Redis 如何调试**：将 `config.dev.yaml` 中 `redis.enabled` 改为 `false`，后端将自动降级为内置线程安全的 `MemoryCache`。
