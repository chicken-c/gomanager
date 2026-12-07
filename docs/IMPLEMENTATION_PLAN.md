# GoManager 后台管理系统 — 实施计划（Implementation Plan）

> **关联规格书**：[SPEC.md](./SPEC.md)  
> **定位**：定义如何将 `SPEC.md` 中的静态需求与架构设计，按依赖顺序、分阶段、可验证地落盘为完整工程代码。

---

## 1. 实施总策略与依赖拓扑

本项目采用 **自底向上（Bottom-Up）+ 垂直切片验证** 的施工顺序：先搭稳基础设施与数据层，再按 `P0 → P1 → P2` 依次实现业务链路，随后补齐测试与配套前端，最后做容器化编排与交付文档收口。

```mermaid
flowchart TD
    P1["Phase 1: 工程骨架 & 基础设施 & SQL迁移"] --> P2["Phase 2: P0 核心业务\n(Auth / User / Role / Menu RBAC)"]
    P2 --> P3["Phase 3: P1 进阶业务\n(Audit / Dict / File / Excel)"]
    P3 --> P4["Phase 4: P2 高阶业务\n(Notice / Cron / Dashboard) & Swagger"]
    P4 --> P5["Phase 5: 单元测试 & 端到端集成测试"]
    P4 --> P6["Phase 6: Vue 3 配套管理后台"]
    P5 --> P7["Phase 7: Docker Compose 编排 & 软技能交付文档"]
    P6 --> P7
```

---

## 2. 分阶段施工清单与验收门禁

### Phase 1：工程骨架、基础设施与数据库迁移

**目标**：搭好可编译、可配置、可观测的 Go 底座，确保后续业务模块只需关注业务逻辑。

- **交付文件**：
  - 根工程文件：`.gitignore`、`Makefile`、`.github/pull_request_template.md`
  - 后端配置与入口：`backend/go.mod`、`backend/configs/config.{dev,test,prod}.yaml`、`backend/internal/config/config.go`
  - 基础设施包 `backend/pkg/`：
    - `errcode/errcode.go`（全量错误码常量 + `AppError`）
    - `response/response.go`（统一 `{code, message, data, trace_id}` 输出）
    - `logger/logger.go`（Zap + Lumberjack + Context 透传 `trace_id`）
    - `validator/validator.go`（`go-playground/validator` 中文翻译）
    - `jwt/jwt.go`（Access + Refresh 双令牌签发、类型校验与解析）
    - `cache/cache.go`（`Cache` 接口 + Redis 实现 + 测试用内存实现）
    - `storage/storage.go`（`Storage` 接口 + `LocalStorage` + `S3Storage`）
    - `database/mysql.go`（GORM 初始化、连接池与日志适配）
  - 迁移脚本与工具：
    - `backend/migrations/000001_init_schema.up.sql` / `.down.sql`
    - `backend/migrations/000002_seed_data.up.sql`
    - `backend/cmd/migrate/main.go`
  - 公共中间件：`backend/internal/middleware/{trace,recovery,logger,cors}.go`
- **阶段验收门禁**：
  - `cd backend && go vet ./pkg/... ./internal/config/... ./internal/middleware/...` 零告警通过。

---

### Phase 2：P0 核心业务（认证、用户、角色、菜单与 RBAC）

**目标**：打通完整认证鉴权闭环（登录 → 双令牌刷新 → 权限码校验 → 登出拉黑）与核心管理模块。

- **交付文件**：
  - 数据模型与 DTO：
    - `backend/internal/model/{base,user,role,menu}.go`
    - `backend/internal/dto/{common,auth,user,role,menu}.go`
  - 数据访问层：`backend/internal/repository/{pagination,user,role,menu}.go`
  - 业务逻辑层：`backend/internal/service/{auth,user,role,menu}.go`
  - 鉴权中间件：`backend/internal/middleware/{auth,rbac}.go`
  - 控制器层：`backend/internal/handler/{health,auth,user,role,menu}.go`
- **实现要点**：
  - `AuthService.Refresh` 实现 Refresh Token 轮换（旧 `jti` 写入 Redis 黑名单）。
  - `RBAC` 中间件先查 `gm:rbac:perms:{user_id}` 缓存，未命中回源 MySQL 并回写；超级管理员含 `*:*:*` 直接放行。
  - `UserService` 强制保护 `admin` 账号及当前登录人不被误删/禁用。
- **阶段验收门禁**：
  - 全部 P0 包可独立编译，无 `handler → repository` 跨层依赖。

---

### Phase 3：P1 进阶业务（审计日志、数据字典、文件上传、Excel 导入导出）

**目标**：落地生产项目高频横切能力与文件/报表处理能力。

- **交付文件**：
  - 模型与 DTO：`backend/internal/model/{audit,dict,file}.go`、`backend/internal/dto/{audit,dict,file}.go`
  - Repository：`backend/internal/repository/{audit,dict,file}.go`
  - Service：`backend/internal/service/{audit,dict,file,user_excel}.go`
  - 中间件：`backend/internal/middleware/audit.go`（捕获写操作请求体、递归脱敏敏感字段、异步安全入库）
  - Handler：`backend/internal/handler/{audit,dict,file}.go`（并在 `user.go` 挂载导入导出接口）
- **实现要点**：
  - `DictService.ListEnabledByCode` 严格执行 Cache-Aside，所有字典写操作自动失效 `gm:dict:{type_code}`。
  - `FileService` 严格校验大小上限、扩展名白名单与 `YYYY/MM/<uuid><ext>` 安全路径。
  - `UserExcelService` 导入时逐行校验并聚合行级错误明细，避免脏数据入库。
- **阶段验收门禁**：
  - `go build ./...` 编译通过，审计中间件不影响业务错误码透传。

---

### Phase 4：P2 高阶业务（公告、定时任务、统计看板）与路由/Swagger 组装

**目标**：补齐完整业务闭环，串联全部路由、定时调度器与 OpenAPI 文档。

- **交付文件**：
  - 模型与 DTO：`backend/internal/model/{notice,cron}.go`、`backend/internal/dto/{notice,cron,dashboard}.go`
  - Repository：`backend/internal/repository/{notice,cron,dashboard}.go`
  - 定时任务调度引擎：`backend/internal/scheduler/scheduler.go`（注册 `clean_audit_logs`、`health_check_ping`、`daily_stats_snapshot`，封装 `SkipIfStillRunning` + `recover`）
  - Service & Handler：`backend/internal/service/{notice,cron,dashboard}.go`、`backend/internal/handler/{notice,cron,dashboard}.go`
  - 路由与主入口：`backend/internal/router/router.go`、`backend/cmd/server/main.go`（含 `SIGINT/SIGTERM` 优雅停机：先停 HTTP Server，再停 Cron 调度器，最后关闭 DB/Redis）
  - Swagger 文档：`backend/docs/{docs.go,swagger.json,swagger.yaml}`
- **阶段验收门禁**：
  - `cd backend && go build ./cmd/server && go build ./cmd/migrate` 成功；Swagger 文档完整覆盖全部接口。

---

### Phase 5：自动化测试体系建设

**目标**：建立不依赖外部环境即可秒级运行的质量保障网。

- **交付文件**：
  - 单元测试：
    - `backend/pkg/jwt/jwt_test.go`
    - `backend/internal/service/auth_service_test.go`
    - `backend/internal/service/user_service_test.go`
    - `backend/internal/service/dict_service_test.go`
    - `backend/internal/service/cron_service_test.go`
    - `backend/internal/middleware/rbac_test.go`
  - 端到端集成测试：
    - `backend/tests/integration/e2e_test.go`（覆盖：登录 → 权限裁剪 → 403 拦截 → 用户 CRUD → 字典缓存一致性 → 刷新令牌轮换 → 登出 401 失效 → 审计日志脱敏校验）
- **阶段验收门禁**：
  - `cd backend && go test -v -race -cover ./...` 100% 通过且无数据竞争。

---

### Phase 6：Vue 3 配套管理后台

**目标**：构建轻量、美观、零多余封装的管理端，完整呈现所有后端能力。

- **交付文件**：
  - 工程配置：`frontend/{package.json,tsconfig.json,vite.config.ts,index.html,nginx.conf,Dockerfile}`
  - 基础设施：`frontend/src/utils/request.ts`（Token 注入 + 401 并发锁无感刷新 + `X-Trace-ID` 提示）、`frontend/src/directives/perm.ts`
  - 状态与路由：`frontend/src/stores/{auth,dict}.ts`、`frontend/src/router/index.ts`、`frontend/src/layouts/MainLayout.vue`
  - API 模块：`frontend/src/api/{auth,user,role,menu,dict,file,audit,notice,cron,dashboard}.ts`
  - 11 个业务页面：`frontend/src/views/{login,dashboard,user,role,menu,dict,file,audit,notice,cron,profile}/index.vue`
- **阶段验收门禁**：
  - `cd frontend && npm install && npm run build` 零报错生成生产产物。

---

### Phase 7：容器化编排与软技能文档收口

**目标**：确保任何人拿到仓库，仅凭文档即可一键跑起服务、看懂架构并按规范协作。

- **交付文件**：
  - 容器编排：`backend/Dockerfile`、`docker-compose.yml`（`mysql` + `redis` + `backend` + `frontend` + 可选 `minio` profile）
  - 软技能与交付文档：
    - `README.md`（快速启动、本地调试、测试命令、默认账号、常见坑排查）
    - `docs/PRD.md`（业务视角需求拆解）
    - `docs/API.md`（第三方对接指南 + Swagger 说明）
    - `docs/ERROR_CODES.md`（错误码排查手册）
    - `docs/GIT_WORKFLOW.md`（分支命名、Commit 规范、Code Review Checklist）
    - `docs/LEARNING_GUIDE.md`（24 天学习路线与每日实践作业）
- **阶段验收门禁**：
  - 全仓库静态检查、后端测试、前端构建均绿灯通过，生成最终交付 Walkthrough 总结。

---

## 3. 关键技术风险与规避措施

| 风险点 | 潜在问题 | 规避方案 |
|---|---|---|
| **GORM 软删除与唯一索引冲突** | 删除用户 `alice` 后再新建同名 `alice` 触发 MySQL `uk_username` 报错 | 在 Service 层校验未删除记录，并在软删除时将 `username` 或查询逻辑做明确处理（或在注释中讲解“软删除+唯一索引”的经典生产坑与两种解法） |
| **Token 并发刷新风暴** | 前端同页并发发出 3 个请求同时遇到 Access Token 过期，触发多次 `/auth/refresh` 导致后续请求被旧 Refresh Token 黑名单拦截 | 前端 Axios 拦截器使用 `isRefreshing` + `pendingQueue` 队列锁，同一时刻只发一次刷新请求，其余请求挂起复用新 Token |
| **审计中间件读取 Request Body 导致 Handler 读空** | `c.Request.Body` 是单次读取流，中间件读完后 Gin `ShouldBindJSON` 会报 EOF | 审计中间件读取后必须用 `io.NopCloser(bytes.NewBuffer(bodyBytes))` 写回 `c.Request.Body` |
| **Cron 任务长耗时重叠或 Panic** | 任务未跑完又触发下一次，或单个任务 panic 导致整个 API 进程退出 | 调度器统一用 `cron.SkipIfStillRunning` + 自定义 `recover()` 包装，异常仅记入 `sys_cron_job_logs` |
| **Docker 容器启动竞态** | `backend` 比 `mysql` 启动快，连接数据库直接退出 | `docker-compose.yml` 为 `mysql`/`redis` 配置 `healthcheck`，`backend` 使用 `depends_on: condition: service_healthy` 并内置启动重试 |

---

## 4. 总体验证命令清单

施工全部完成后统一执行以下检查：

```bash
# 1. 后端静态检查与编译
cd backend && go vet ./... && go build ./...

# 2. 后端单元测试 + 集成测试（含竞态检测与覆盖率）
cd backend && go test -v -race -cover ./...

# 3. 前端类型检查与生产构建
cd frontend && npm install && npm run build

# 4. 本机一键启动（需在宿主机具备 Docker 环境执行）
docker compose up -d --build
```
