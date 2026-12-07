# GoManager 24 天后端源码精读与实践指南

> 本项目已一次性交付 P0 + P1 + P2 完整代码与测试。建议按以下 **24 天节奏**逐层拆读、打断点调试并完成每日动手作业，彻底内化 Go 生产级单体工程能力。

---

## 第一周（Day 1–6）：工程底座与数据访问层

### Day 1–3：配置、日志、错误码与统一响应
- **精读源码**：
  - `backend/internal/config/config.go`（Viper 多环境 YAML + `GM_*` 环境变量覆盖）
  - `backend/pkg/logger/logger.go`（Zap 多 Core 输出 + Lumberjack 轮转 + Context 传递 `trace_id`）
  - `backend/pkg/errcode/errcode.go` & `backend/pkg/response/response.go`
  - `backend/internal/middleware/{trace,recovery,logger,cors}.go`
- **动手作业**：新增一个测试接口故意触发 `panic("test")`，观察 `Recovery` 中间件输出的带 `trace_id` 堆栈日志及统一 `500 / 10500` JSON 响应。

### Day 4–6：GORM 建模、SQL 迁移与 Repository 封装
- **精读源码**：
  - `backend/migrations/000001_init_schema.up.sql` & `000002_seed_data.up.sql`
  - `backend/cmd/migrate/main.go`
  - `backend/internal/model/*.go` & `backend/internal/repository/{pagination,user,role,menu}.go`
- **动手作业**：尝试回答「为什么 `UserRepository.SoftDelete` 在软删除前要归档重命名 `username`？如果采用生成列虚拟索引（MySQL 8.0）方案该如何写 SQL？」

---

## 第二周（Day 7–14）：P0 核心认证鉴权与 P1 横切能力

### Day 7–8：JWT 双令牌与 Redis 黑名单
- **精读源码**：
  - `backend/pkg/jwt/jwt.go` & `backend/pkg/jwt/jwt_test.go`
  - `backend/internal/service/auth.go` & `backend/internal/middleware/auth.go`
  - 对照前端 `frontend/src/utils/request.ts` 中的 `isRefreshing` + `pendingQueue` 并发锁实现。
- **动手作业**：将 `config.dev.yaml` 中 `access_expire_minutes` 临时调为 `1` 分钟，在浏览器 Network 面板观察 Access Token 过期后前端如何静默刷新并重放请求。

### Day 9–10：RBAC 权限码模型与缓存失效
- **精读源码**：
  - `backend/internal/middleware/rbac.go`
  - `backend/internal/service/{user,role,menu}.go`
- **动手作业**：用 `operator` 登录后台，再用 `admin` 在角色管理中为 `operator` 勾选 `sys:user:create` 权限，验证缓存失效后 `operator` 无需重新登录即可调用创建接口。

### Day 11–12：树形菜单构建与审计日志脱敏
- **精读源码**：
  - `backend/internal/service/menu.go`（`buildMenuTree` 与 `isDescendant` 环检测）
  - `backend/internal/middleware/audit.go`（请求体写回防 EOF + `SanitizeJSONBody` 递归脱敏 + 4KB 截断）
- **动手作业**：扩展 `sensitiveKeys`，为假设的 `id_card` 字段增加部分掩码规则（保留前 4 后 4）。

### Day 13–14：数据字典与 Cache-Aside 缓存一致性
- **精读源码**：
  - `backend/pkg/cache/cache.go`（Redis 与 MemoryCache 双实现）
  - `backend/internal/service/dict.go` & `backend/internal/service/dict_service_test.go`
- **动手作业**：思考并实现在缓存未命中时使用 `golang.org/x/sync/singleflight` 防止热点字典 Key 缓存击穿。

---

## 第三周（Day 15–20）：文件存储、Excel 与 P2 高阶业务

### Day 15–17：Storage 抽象与 Excel 流式导入导出
- **精读源码**：
  - `backend/pkg/storage/storage.go`（`LocalStorage` / `S3Storage`）
  - `backend/internal/service/file.go`
  - `backend/internal/service/user_excel.go`（`StreamWriter` 流式导出 + 行级校验导入）
- **动手作业**：使用 `docker compose --profile oss up -d` 启动 MinIO，将后端 `GM_STORAGE_DRIVER` 切为 `s3`，验证零业务代码改动完成对象存储切换。

### Day 18–20：公告状态机、Cron 动态调度与看板聚合
- **精读源码**：
  - `backend/internal/service/notice.go` & `backend/internal/repository/notice.go`（`clause.OnConflict` 幂等已读）
  - `backend/internal/scheduler/scheduler.go` & `backend/internal/service/cron.go`
  - `backend/internal/service/dashboard.go`
- **动手作业**：在 `scheduler.go` 中注册第 4 个自定义定时处理器（如 `clean_orphan_files`），并通过前端界面配置每小时运行与手动触发验证日志。

---

## 第四周（Day 21–24）：测试、文档、容器化与工程交付

### Day 21–22：Mock 单元测试与端到端集成测试
- **精读源码**：
  - `backend/internal/service/*_test.go` & `backend/internal/middleware/rbac_test.go`
  - `backend/tests/integration/e2e_test.go`
- **动手作业**：为 `NoticeService` 补充状态机单元测试，并使用 `go test -coverprofile=coverage.txt ./... && go tool cover -html=coverage.txt` 查看覆盖率热力图。

### Day 23–24：优雅停机、Docker 多阶段构建与协作演练
- **精读源码**：
  - `backend/cmd/server/main.go`（`SIGINT/SIGTERM` 停机顺序：HTTP → Cron → Redis/MySQL）
  - `backend/Dockerfile`、`frontend/Dockerfile`、`docker-compose.yml`
  - `docs/GIT_WORKFLOW.md` & `.github/pull_request_template.md`
- **毕业实战**：基于 `feat/rate-limiter` 分支，为 `/api/v1/auth/login` 增加基于 Redis 的登录 IP 限流中间件，补全单测与错误码文档，提交一份符合 PR 模板规范的 Pull Request。
