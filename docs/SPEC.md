# GoManager 后台管理系统 — 工程规格说明书（SPEC）

> **版本**：v1.0.0  
> **定位**：面向 Go 后端进阶学习（阶段 4 · 24 天单体实战）的生产级后台管理系统规格说明书  
> **状态**：已确认技术方案，待审阅后进入全量实现阶段

---

## 1. 项目概览与已确认技术决策

### 1.1 项目目标

构建一套功能完备、架构清晰、文档齐全的单体全栈后台管理系统 **GoManager**：
- **后端（学习核心）**：基于 `Go + Gin + GORM + MySQL 8.0 + Redis 7`，严格落地 `handler → service → repository → model` 四层架构与完整生产工程基建。
- **前端（配套演示）**：基于 `Vue 3 + TypeScript + Vite + Element Plus + Pinia + ECharts`，完整覆盖 P0/P1/P2 所有后端接口，开箱即用。
- **软技能示范**：随仓库交付需求拆解、API 契约、错误码手册、Git 工作流、PR 模板、Code Review Checklist、交付级 README 及 24 天代码导读指南。

### 1.2 已确认的核心技术决策

| 决策项 | 定稿方案 | 选型理由 |
|---|---|---|
| 交付节奏 | **一次性生成完整项目（P0 + P1 + P2）** | 完整工程一次就绪，配合 24 天导读手册按阶段精读与改造 |
| RBAC 权限模型 | **权限码模式（Permission Code）** | 如 `sys:user:create`，路由中间件与前端 `v-perm` 完全同构，直观易排查 |
| JWT 认证机制 | **Access Token (2h) + Refresh Token (7d) + Redis 黑名单登出** | 兼顾安全性与无感续期，覆盖真实业务中的主动登出与令牌吊销场景 |
| 文件存储 | **Storage 抽象接口：默认 Local + 可配置切换 S3 (MinIO)** | 零外部对象存储依赖即可跑通，同时掌握接口抽象与 S3 协议接入 |
| 数据库迁移 | **版本化 SQL 脚本 + 独立 migrate/seed 命令** | 生产级可回滚迁移实践，避免裸 `AutoMigrate` 带来的线上风险 |
| 测试数据库策略 | **Service 层接口 Mock 单测 + SQLite 内存 / 真实 MySQL 双模式集成测试** | 无外部环境也能秒级运行 `go test ./...`，同时支持对接真实 MySQL 验证 |

### 1.3 技术栈清单

| 维度 | 技术选型 | 说明 |
|---|---|---|
| 语言与运行时 | Go 1.24+（本机 Go 1.27.4） | 强类型、高并发后端运行时 |
| Web 框架 | `github.com/gin-gonic/gin` | 路由分组、中间件链、参数绑定 |
| ORM | `gorm.io/gorm` + `gorm.io/driver/mysql` | 关联查询、事务、软删除（测试支持 `glebarez/sqlite` 纯 Go SQLite） |
| 数据库 & 缓存 | MySQL 8.0 + Redis 7 (`github.com/redis/go-redis/v9`) | 业务持久化 + 权限/字典缓存 + JWT 黑名单 |
| 配置管理 | `github.com/spf13/viper` | 多环境 YAML（dev/test/prod）+ 环境变量覆盖 |
| 结构化日志 | `go.uber.org/zap` + `gopkg.in/natefinch/lumberjack.v2` | JSON 结构化日志 + 日志轮转 + 全链路 `trace_id` |
| 参数校验 | `github.com/go-playground/validator/v10` | 内置字段校验 + 中文错误翻译 |
| 鉴权与加密 | `github.com/golang-jwt/jwt/v5` + `golang.org/x/crypto/bcrypt` | 双令牌签发校验 + 密码哈希 |
| Excel 处理 | `github.com/xuri/excelize/v2` | 用户列表导出、导入模板生成、批量校验导入 |
| 对象存储 | `github.com/minio/minio-go/v7` | S3 兼容协议客户端（可选启用） |
| 定时任务 | `github.com/robfig/cron/v3` | 标准 5 位 Cron 表达式动态调度 |
| 接口文档 | `github.com/swaggo/swag` + `gin-swagger` | 注释驱动生成 OpenAPI / Swagger UI |
| 单元测试 | `github.com/stretchr/testify` | 断言与测试套件 |
| 配套前端 | Vue 3 + TypeScript + Vite + Element Plus + Pinia + Vue Router + Axios + ECharts | 现代化管理后台 UI |
| 容器编排 | Docker + Docker Compose | 一键启动 `mysql` + `redis` + `backend` + `frontend`（可选 `minio`） |

---

## 2. 功能需求规格（功能点 / 边界条件 / 异常分支）

> 本章节示范「软技能 · 需求文档」：将每个模块拆解为**功能点、边界条件与异常分支**。

### 2.1 P0 · 认证与会话管理（Auth）
- **功能点**：
  1. 用户名 + 密码登录，返回 `access_token`、`refresh_token`、过期时间及当前用户基础信息。
  2. 使用 `refresh_token` 换取全新令牌对（令牌轮换：旧 `refresh_token` 立即拉黑）。
  3. 登出：将当前 `access_token`（及可选传入的 `refresh_token`）的 `jti` 写入 Redis 黑名单，TTL 等于令牌剩余有效期。
  4. 获取当前登录用户信息（含角色列表与权限码集合）；修改本人密码。
- **边界条件**：
  - 用户名长度 `3-32` 字符（字母/数字/下划线）；密码长度 `6-64` 字符。
  - 登录成功后异步/同步更新 `last_login_at` 与 `last_login_ip`。
- **异常分支**：
  - 账号不存在或密码错误：统一返回 `20001`（不区分具体原因，防止用户名枚举）。
  - 账号状态为禁用（`status=0`）：拒绝登录与续期，返回 `20003`。
  - Token 缺失/签名错误/过期/命中黑名单：返回 HTTP `401` + 业务码 `20002`。
  - 修改密码时旧密码不匹配：返回 `30003`；修改成功后立即将当前 Token 拉黑强制重新登录。

### 2.2 P0 · 用户管理（User）
- **功能点**：
  1. 分页列表查询：支持 `keyword`（匹配用户名/昵称/手机号/邮箱）、`status`、`role_id`、`start_time`/`end_time` 组合筛选，支持分页（默认 `page=1, page_size=10`，上限 `100`）。
  2. 用户详情、新增用户（同时绑定初始角色）、编辑基本信息、软删除用户。
  3. 启用/禁用用户状态、管理员重置密码、单独分配角色（覆盖式事务更新）。
- **边界条件**：
  - `username` 全局唯一（在未软删除记录中唯一）；`email`/`phone` 若非空需校验格式。
  - 密码存储必须经过 `bcrypt`（cost=10），任何响应 JSON 严禁返回 `password_hash`。
- **异常分支**：
  - 用户名已存在：返回 `30001`。
  - 尝试删除或禁用内置超级管理员（`id=1` 或 `username="admin"`）或当前登录用户删除自己：返回 `30002`。
  - 分配的角色 ID 中存在无效角色：事务回滚，返回 `10002`。
  - 角色变更或禁用用户后，立即清除该用户的 Redis 权限缓存 `rbac:user:perms:{uid}`。

### 2.3 P0 · 角色与 RBAC 鉴权（Role & RBAC）
- **功能点**：
  1. 角色分页查询、全部启用角色下拉列表、新增/编辑/删除角色。
  2. 查询角色已绑定的菜单/权限 ID 集合、为角色分配菜单权限（事务覆盖写 `sys_role_menus`）。
  3. 接口级鉴权中间件 `RequirePerm("module:resource:action")`：自动校验用户是否拥有该权限码或拥有超管通配符 `*:*:*`。
- **边界条件**：
  - `role.code` 全局唯一（如 `super_admin`、`operator`、`auditor`），字母/数字/下划线组成。
  - 超级管理员角色 `super_admin` 默认拥有全量权限 `*:*:*`。
- **异常分支**：
  - 角色编码重复：返回 `40001`。
  - 禁止删除内置 `super_admin` 角色；若角色下仍绑定有未删除用户，禁止删除并返回 `40002`。
  - 角色权限变更后，批量失效该角色下所有用户的 Redis 权限缓存。
  - 无权限访问接口：返回 HTTP `403` + 业务码 `20004`。

### 2.4 P1 · 菜单与资源管理（Menu）
- **功能点**：
  1. 完整菜单树查询（支持按标题/状态筛选）、当前登录用户的动态菜单树与按钮权限码列表（`GET /menus/my`）。
  2. 新增/编辑/删除菜单节点；支持三种类型：`1=目录`、`2=菜单页面`、`3=按钮/接口权限`。
- **边界条件**：
  - 根节点 `parent_id = 0`；同级按 `sort ASC, id ASC` 排序。
  - `type=3` 时必须填写 `perms`（如 `sys:user:create`）；`type=2` 时需填写路由 `path` 与前端组件路径 `component`。
- **异常分支**：
  - 菜单存在子节点时禁止直接删除，返回 `40003`。
  - 编辑菜单时禁止将 `parent_id` 设为自身或其子孙节点（防止成环），返回 `10001`。
  - 菜单变更（尤其是 `perms` 或 `status` 变更）后失效全量用户权限缓存。

### 2.5 P1 · 操作审计日志（Audit Log）
- **功能点**：
  1. 通过 Gin 中间件自动拦截标记了审计元信息的写操作（登录、增删改、导入、发布、触发任务等），记录操作人、模块、动作、HTTP 方法与路径、客户端 IP、脱敏后的请求体、HTTP 状态码、业务错误码、耗时（ms）与 `trace_id`。
  2. 分页检索审计日志（支持按 `username`、`module`、`trace_id`、`status`、`start_time/end_time` 过滤）与查看单条详情。
- **边界条件**：
  - 请求体超过 `4096` 字节时自动截断并追加 `...(truncated)`，避免单条日志撑爆数据库。
  - 敏感字段（`password`、`old_password`、`new_password`、`refresh_token`、`access_token`、`secret`）在落库前递归替换为 `******`。
- **异常分支**：
  - 审计日志入库失败仅输出结构化 error 日志，**不得中断或覆盖主业务请求的成功响应**。

### 2.6 P1 · 数据字典（Dict）
- **功能点**：
  1. 字典类型 CRUD（如 `user_status`、`notice_type`、`job_status`）。
  2. 字典项 CRUD（标签、值、Element Plus Tag 样式 `success/warning/danger/info`、排序、状态）。
  3. 按 `type_code` 查询启用字典项（带 Redis 缓存 `dict:items:{type_code}`，TTL 30m），供前端下拉框和状态标签渲染。
- **边界条件**：
  - `dict_type.code` 唯一；同一 `type_code` 下 `dict_item.value` 唯一。
- **异常分支**：
  - 字典类型编码重复返回 `50001`；存在关联字典项时删除字典类型需先清理子项或提示拦截（本系统采取明确提示 `50004` 保护）。
  - 字典类型或字典项增删改后，主动删除对应 Redis Key，保证缓存一致性。

### 2.7 P1 · 文件上传与管理（File）
- **功能点**：
  1. 统一 `Storage` 抽象接口，支持 `local`（本地磁盘）与 `s3`（MinIO / 兼容 S3 对象存储）配置切换。
  2. 单文件上传（返回文件 ID、原始名、访问 URL、大小、MIME）、分页查询文件列表、删除文件（同时删除物理文件/对象与数据库元数据）。
- **边界条件**：
  - 单文件大小上限默认 `10MB`（可配置）。
  - 允许扩展名白名单：`.jpg .jpeg .png .gif .webp .pdf .doc .docx .xls .xlsx .csv .txt .zip`。
  - 存储文件名强制使用 `YYYY/MM/<uuid><ext>`，杜绝路径穿越与重名覆盖。
- **异常分支**：
  - 文件超限、空文件或扩展名/MIME 不在白名单：返回 `50002`。

### 2.8 P1 · Excel 导入导出（User Excel）
- **功能点**：
  1. 导出当前筛选条件下的用户列表为 `.xlsx`（流式写入，设置正确 `Content-Disposition` 与中文文件名编码）。
  2. 下载标准用户导入模板 `.xlsx`（含示例行与字段说明批注）。
  3. 批量上传 `.xlsx` 导入用户：逐行校验（必填项、用户名唯一性、邮箱/手机号格式、角色编码存在性），合法行入库，非法行收集行号与原因，返回汇总报告。
- **边界条件**：
  - 单次导入上限 `1000` 行；默认导入密码由模板列指定或使用系统默认初始密码 `Init@123456`。
- **异常分支**：
  - 非 `.xlsx` 文件、表头缺失或超过最大行数限制：返回 `50003`。
  - 部分行校验失败：返回成功数、失败数及逐行 `errors: [{ row, username, reason }]`，前端弹窗直观展示。

### 2.9 P2 · 通知公告（Notice）
- **功能点**：
  1. 后台管理：公告 CRUD、发布（草稿→已发布）、撤回（已发布→已撤回）、查看已读人数统计。
  2. 个人公告列表（仅展示已发布公告并标注当前用户是否已读）、标记单条已读。
- **边界条件**：
  - 状态机：`0=草稿` → `1=已发布` ↔ `2=已撤回`。
  - 同一用户重复标记已读幂等处理（联合唯一索引 `notice_id + user_id`）。
- **异常分支**：
  - 已发布状态不可直接编辑内容（需先撤回或返回 `60003`）；草稿状态不可执行撤回。

### 2.10 P2 · 定时任务（Cron Job）
- **功能点**：
  1. 任务 CRUD、启用/暂停（实时注册或移除内存 Cron Entry）、手动立即触发一次（异步执行并记录日志）、分页查看任务执行历史日志。
  2. 内置 3 个可运行的任务处理器（注册表白名单机制，安全可控）：
     - `clean_audit_logs`：按 `payload` 中 `retention_days`（默认 30）清理历史审计日志；
     - `health_check_ping`：探测 DB / Redis 延迟并输出健康报告；
     - `daily_stats_snapshot`：统计当前用户、角色、当日操作量摘要并写入执行输出。
- **边界条件**：
  - 采用标准 5 位 Cron 表达式（分 时 日 月 周，如 `*/5 * * * *`、`0 2 * * *`）。
  - 同一任务使用 `cron.SkipIfStillRunning` 包装，避免长耗时任务重叠执行。
- **异常分支**：
  - Cron 表达式语法错误：返回 `60001`。
  - `job_key` 不在内置注册表中：返回 `60002`。
  - 任务执行中发生 panic：由执行器内部 recover 捕获并记录为 `status=0` 失败日志，不得导致主进程崩溃。

### 2.11 P2 · 数据统计看板（Dashboard）
- **功能点**：
  1. 核心概览指标卡：总用户数（含启用数）、角色数、文件总数、今日操作次数、运行中定时任务数。
  2. 近 7 天每日操作审计趋势（折线图，自动补齐无数据日期为 0）。
  3. 近 30 天各模块操作分布（饼图/柱状图）。
  4. 最新已发布公告列表（前 5 条）与最近操作动态（前 10 条）。

---

## 3. 架构与分层规范

### 3.1 分层调用约束

```text
HTTP Request
   │
   ▼
[Middleware Chain]  TraceID → Recovery → AccessLog → CORS → JWTAuth → RequirePerm → AuditLog
   │
   ▼
[Handler Layer]     internal/handler/*     (参数绑定、校验错误翻译、调用 Service、输出 response.OK/Fail)
   │  (仅依赖 Service 接口)
   ▼
[Service Layer]     internal/service/*     (业务逻辑、事务协调、缓存读写失效、bcrypt/JWT/Excel)
   │  (仅依赖 Repository / Cache / Storage 接口)
   ▼
[Repository Layer]  internal/repository/*  (GORM 查询构建、分页、数据库错误转换)
   │
   ▼
[Model / DB]        internal/model/*  →  MySQL 8.0
```

### 3.2 目录结构规范

```text
goManager/
├── README.md
├── Makefile
├── docker-compose.yml
├── .gitignore
├── .github/pull_request_template.md
├── docs/
│   ├── SPEC.md                 # 本文档（完整工程规格书）
│   ├── PRD.md                  # 面向业务视角的精简需求与验收标准
│   ├── API.md                  # 接口对接规范与调用示例
│   ├── ERROR_CODES.md          # 全局错误码表与排障手册
│   ├── GIT_WORKFLOW.md         # 分支模型、Commit 规范、Code Review Checklist
│   └── LEARNING_GUIDE.md       # 24 天后端学习路线与每日实践作业
├── backend/
│   ├── cmd/
│   │   ├── server/main.go      # API 服务主入口（含平滑关闭）
│   │   └── migrate/main.go     # SQL 迁移与 Seed 执行器
│   ├── configs/
│   │   ├── config.dev.yaml
│   │   ├── config.test.yaml
│   │   └── config.prod.yaml
│   ├── migrations/
│   │   ├── 000001_init_schema.up.sql
│   │   ├── 000001_init_schema.down.sql
│   │   └── 000002_seed_data.up.sql
│   ├── internal/
│   │   ├── config/
│   │   ├── model/
│   │   ├── dto/
│   │   ├── repository/
│   │   ├── service/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── scheduler/
│   │   └── router/
│   ├── pkg/
│   │   ├── errcode/
│   │   ├── response/
│   │   ├── logger/
│   │   ├── jwt/
│   │   ├── validator/
│   │   ├── cache/
│   │   ├── storage/
│   │   └── database/
│   ├── docs/                   # Swagger 生成产物（swagger.json / swagger.yaml / docs.go）
│   ├── tests/integration/      # 关键链路端到端集成测试
│   ├── Dockerfile
│   └── go.mod
└── frontend/
    ├── src/{api,stores,router,directives,layouts,views,utils,types}
    ├── Dockerfile
    ├── nginx.conf
    ├── package.json
    └── vite.config.ts
```

---

## 4. 数据库详细设计（MySQL 8.0）

统一约定：
- 字符集 `utf8mb4`，排序规则 `utf8mb4_unicode_ci`，引擎 `InnoDB`。
- 所有主键为 `BIGINT UNSIGNED AUTO_INCREMENT`。
- 通用时间字段：`created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP`、`updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP`。
- 业务主实体（`sys_users`、`sys_roles`、`sys_menus`、`sys_notices`）支持 `deleted_at DATETIME NULL` 软删除。

### 4.1 表清单与核心结构

| 序号 | 表名 | 说明 | 核心索引 |
|---|---|---|---|
| 1 | `sys_users` | 用户表：`id, username, password_hash, nickname, email, phone, avatar, status, last_login_at, last_login_ip, created_at, updated_at, deleted_at` | `UNIQUE KEY uk_username (username)`、`KEY idx_status (status)`、`KEY idx_deleted_at (deleted_at)` |
| 2 | `sys_roles` | 角色表：`id, code, name, status, sort, remark, created_at, updated_at, deleted_at` | `UNIQUE KEY uk_code (code)`、`KEY idx_status (status)` |
| 3 | `sys_menus` | 菜单/权限表：`id, parent_id, title, type, path, component, perms, icon, sort, visible, status, created_at, updated_at, deleted_at` | `KEY idx_parent_sort (parent_id, sort)`、`KEY idx_perms (perms)` |
| 4 | `sys_user_roles` | 用户-角色关联表：`user_id, role_id, created_at` | `PRIMARY KEY (user_id, role_id)`、`KEY idx_role_id (role_id)` |
| 5 | `sys_role_menus` | 角色-菜单关联表：`role_id, menu_id, created_at` | `PRIMARY KEY (role_id, menu_id)`、`KEY idx_menu_id (menu_id)` |
| 6 | `sys_dict_types` | 字典类型表：`id, code, name, status, remark, created_at, updated_at` | `UNIQUE KEY uk_code (code)` |
| 7 | `sys_dict_items` | 字典项表：`id, type_id, type_code, label, value, tag_type, sort, status, remark, created_at, updated_at` | `UNIQUE KEY uk_type_value (type_code, value)`、`KEY idx_type_sort (type_id, sort)` |
| 8 | `sys_audit_logs` | 操作审计日志表：`id, trace_id, user_id, username, module, action, method, path, client_ip, user_agent, request_body, status_code, biz_code, latency_ms, error_msg, created_at` | `KEY idx_trace_id (trace_id)`、`KEY idx_user_time (user_id, created_at)`、`KEY idx_module_time (module, created_at)` |
| 9 | `sys_files` | 文件元数据表：`id, orig_name, storage_key, storage_type, mime_type, size, url, uploader_id, uploader_name, created_at` | `UNIQUE KEY uk_storage_key (storage_key)`、`KEY idx_uploader (uploader_id)` |
| 10 | `sys_notices` | 通知公告表：`id, title, content, notice_type, status, publisher_id, publisher_name, published_at, created_at, updated_at, deleted_at` | `KEY idx_status_pub (status, published_at)` |
| 11 | `sys_notice_reads` | 公告已读记录表：`notice_id, user_id, read_at` | `PRIMARY KEY (notice_id, user_id)`、`KEY idx_user_id (user_id)` |
| 12 | `sys_cron_jobs` | 定时任务表：`id, name, job_key, cron_expr, payload, status, remark, last_run_at, created_at, updated_at` | `UNIQUE KEY uk_name (name)`、`KEY idx_status (status)` |
| 13 | `sys_cron_job_logs` | 定时任务执行日志：`id, job_id, job_name, job_key, status, output, error_msg, duration_ms, started_at, finished_at` | `KEY idx_job_started (job_id, started_at)` |

### 4.2 初始化 Seed 数据规格

迁移脚本 `000002_seed_data.up.sql` 幂等初始化以下演示数据：
- **默认账号**：
  - `admin` / `Admin@123`：绑定角色 `super_admin`（超级管理员，拥有 `*:*:*` 全部权限）
  - `operator` / `Operator@123`：绑定角色 `operator`（运维操作员，仅拥有看板、用户查看、字典查看、文件查看、公告查看权限，便于直观演示 RBAC 权限裁剪与 `403` 拦截）
- **默认角色**：`super_admin`（超级管理员）、`operator`（普通运营/操作员）、`auditor`（审计只读员）。
- **默认菜单树**：覆盖看板、系统管理（用户/角色/菜单/字典）、运维监控（审计日志/文件管理/定时任务）、消息中心（通知公告）及全部对应按钮权限码。
- **默认字典**：`common_status`（启用/禁用）、`notice_type`（通知/公告）、`notice_status`（草稿/已发布/已撤回）、`menu_type`（目录/菜单/按钮）、`job_log_status`（成功/失败）。
- **默认定时任务**：3 条内置演示任务（默认 1 条启用 `health_check_ping`，2 条暂停待手动测试）。

---

## 5. 统一协议、错误码表与日志/缓存规范

### 5.1 统一响应格式

```json
// 成功（单对象）
{
  "code": 0,
  "message": "ok",
  "data": { "id": 1, "username": "admin" },
  "trace_id": "7b2e1f9a-5d2c-4e8a-9f11-0a2b3c4d5e6f"
}

// 成功（分页列表）
{
  "code": 0,
  "message": "ok",
  "data": {
    "list": [],
    "total": 42,
    "page": 1,
    "page_size": 10
  },
  "trace_id": "7b2e1f9a-5d2c-4e8a-9f11-0a2b3c4d5e6f"
}

// 失败
{
  "code": 10001,
  "message": "参数校验失败: username长度必须至少为3个字符",
  "data": null,
  "trace_id": "7b2e1f9a-5d2c-4e8a-9f11-0a2b3c4d5e6f"
}
```

### 5.2 全局错误码表

| 业务码 | HTTP 状态码 | 含义 | 常见触发场景 |
|---|---|---|---|
| `0` | 200 | 成功 | 正常响应 |
| `10001` | 400 | 参数校验失败 | JSON 格式错误、字段不满足 validator 约束 |
| `10002` | 404 | 资源不存在 | 查询/更新/删除的 ID 不存在 |
| `10003` | 409 | 数据冲突 | 唯一键冲突或状态并发冲突 |
| `10500` | 500 | 服务器内部错误 | 未预期异常、DB/Redis 连接故障或 panic 恢复 |
| `20001` | 401 | 用户名或密码错误 | 登录凭证校验失败 |
| `20002` | 401 | 未登录或令牌已失效 | 缺少 Token、签名错误、过期或已登出拉黑 |
| `20003` | 403 | 账号已被禁用 | 登录或刷新令牌时用户 `status=0` |
| `20004` | 403 | 无权访问该接口 | RBAC 权限码校验不通过 |
| `20005` | 401 | 刷新令牌无效或已过期 | `refresh_token` 非法、类型不匹配或已轮换失效 |
| `30001` | 409 | 用户名已存在 | 新增用户或 Excel 导入用户名重复 |
| `30002` | 400 | 禁止操作受保护账号 | 删除/禁用超级管理员或删除自己 |
| `30003` | 400 | 原密码不正确 | 修改个人密码时旧密码比对失败 |
| `40001` | 409 | 角色编码已存在 | 新增/更新角色时 `code` 冲突 |
| `40002` | 400 | 角色仍有关联用户不可删除 | 删除仍绑定用户的角色或内置超管角色 |
| `40003` | 400 | 菜单存在子节点不可删除 | 删除含有子菜单/按钮的父节点 |
| `50001` | 409 | 字典编码或键值重复 | 字典类型 `code` 或同类型下字典项 `value` 冲突 |
| `50002` | 400 | 文件不合法或超过大小限制 | 文件为空、超 10MB 或扩展名不在白名单 |
| `50003` | 400 | Excel 文件格式或内容错误 | 非 `.xlsx`、表头缺失、超过 1000 行 |
| `50004` | 400 | 字典类型下存在字典项不可删除 | 删除仍有字典项的字典类型 |
| `60001` | 400 | Cron 表达式无效 | 不符合标准 5 位 Cron 语法 |
| `60002` | 400 | 未知的定时任务处理器 | `job_key` 未在调度器注册 |
| `60003` | 400 | 当前公告状态不允许该操作 | 如编辑已发布公告、撤回草稿公告 |

### 5.3 日志与 Trace ID 规范
- 请求进入时从 Header 读取 `X-Trace-ID`，无则生成 UUIDv4；写入 `context.Context`、`gin.Context` 与响应 Header `X-Trace-ID`。
- 业务日志统一调用 `logger.FromContext(ctx).Info(...)`，自动携带 `trace_id` 字段。
- 生产环境输出 JSON 格式（便于 ELK/Loki 采集），开发环境输出易读的 Console 彩色格式。

### 5.4 Redis 缓存键规范

| Key 模式 | 值类型 | TTL | 清理时机 |
|---|---|---|---|
| `gm:auth:bl:{jti}` | `"1"` | 令牌剩余过期时间 | 自动过期 |
| `gm:rbac:perms:{user_id}` | JSON `[]string` | 15 分钟 | 分配用户角色、修改角色菜单、增删改菜单 |
| `gm:dict:{type_code}` | JSON `[]DictItemDTO` | 30 分钟 | 增删改对应字典类型或字典项 |

---

## 6. 全量 API 契约清单（`/api/v1`）

### 6.1 公共与认证（无需或仅需登录态）

| 方法 | 路径 | 权限要求 | 审计 | 说明 |
|---|---|---|---|---|
| `GET` | `/healthz` | 公开 | 否 | 存活探针 |
| `GET` | `/readyz` | 公开 | 否 | 就绪探针（校验 MySQL + Redis 连通性） |
| `POST` | `/api/v1/auth/login` | 公开 | 是 | 账密登录，签发双令牌 |
| `POST` | `/api/v1/auth/refresh` | 公开（携带 RefreshToken） | 否 | 刷新令牌对（轮换失效旧 RefreshToken） |
| `POST` | `/api/v1/auth/logout` | 已登录 | 是 | 登出并将令牌加入 Redis 黑名单 |
| `GET` | `/api/v1/auth/me` | 已登录 | 否 | 获取当前用户资料、角色与权限码 |
| `PUT` | `/api/v1/auth/password` | 已登录 | 是 | 修改本人密码并吊销当前令牌 |
| `GET` | `/api/v1/menus/my` | 已登录 | 否 | 获取当前用户的动态路由菜单树与按钮权限码 |
| `GET` | `/api/v1/notices/my` | 已登录 | 否 | 获取已发布公告及当前用户已读状态 |
| `POST` | `/api/v1/notices/:id/read` | 已登录 | 否 | 标记指定公告为已读 |
| `GET` | `/api/v1/dict/items/:typeCode` | 已登录 | 否 | 获取某类型启用字典项（走 Redis 缓存） |

### 6.2 P0 · 用户与角色管理

| 方法 | 路径 | 权限码 | 审计 | 说明 |
|---|---|---|---|---|
| `GET` | `/api/v1/users` | `sys:user:list` | 否 | 分页搜索用户列表 |
| `GET` | `/api/v1/users/:id` | `sys:user:list` | 否 | 查询用户详情及已分配角色 |
| `POST` | `/api/v1/users` | `sys:user:create` | 是 | 新增用户 |
| `PUT` | `/api/v1/users/:id` | `sys:user:update` | 是 | 编辑用户信息 |
| `DELETE` | `/api/v1/users/:id` | `sys:user:delete` | 是 | 软删除用户 |
| `PUT` | `/api/v1/users/:id/status` | `sys:user:update` | 是 | 启用/禁用用户 |
| `PUT` | `/api/v1/users/:id/reset-password` | `sys:user:reset-pwd` | 是 | 管理员重置用户密码 |
| `PUT` | `/api/v1/users/:id/roles` | `sys:user:assign-role` | 是 | 分配用户角色 |
| `GET` | `/api/v1/roles` | `sys:role:list` | 否 | 分页查询角色 |
| `GET` | `/api/v1/roles/all` | `sys:role:list` | 否 | 获取全部启用角色（下拉框） |
| `POST` | `/api/v1/roles` | `sys:role:create` | 是 | 新增角色 |
| `PUT` | `/api/v1/roles/:id` | `sys:role:update` | 是 | 编辑角色 |
| `DELETE` | `/api/v1/roles/:id` | `sys:role:delete` | 是 | 删除角色 |
| `GET` | `/api/v1/roles/:id/menus` | `sys:role:list` | 否 | 获取角色绑定的菜单 ID 列表 |
| `PUT` | `/api/v1/roles/:id/menus` | `sys:role:assign-menu` | 是 | 为角色分配菜单权限 |

### 6.3 P1 · 菜单、审计日志、字典、文件与 Excel

| 方法 | 路径 | 权限码 | 审计 | 说明 |
|---|---|---|---|---|
| `GET` | `/api/v1/menus/tree` | `sys:menu:list` | 否 | 获取完整菜单权限树 |
| `POST` | `/api/v1/menus` | `sys:menu:create` | 是 | 新增菜单/目录/按钮权限 |
| `PUT` | `/api/v1/menus/:id` | `sys:menu:update` | 是 | 编辑菜单 |
| `DELETE` | `/api/v1/menus/:id` | `sys:menu:delete` | 是 | 删除菜单 |
| `GET` | `/api/v1/audit-logs` | `sys:audit:list` | 否 | 分页检索审计日志 |
| `GET` | `/api/v1/audit-logs/:id` | `sys:audit:list` | 否 | 查看审计日志详情 |
| `GET` | `/api/v1/dict/types` | `sys:dict:list` | 否 | 分页查询字典类型 |
| `POST` | `/api/v1/dict/types` | `sys:dict:create` | 是 | 新增字典类型 |
| `PUT` | `/api/v1/dict/types/:id` | `sys:dict:update` | 是 | 编辑字典类型 |
| `DELETE` | `/api/v1/dict/types/:id` | `sys:dict:delete` | 是 | 删除字典类型 |
| `GET` | `/api/v1/dict/types/:typeId/items` | `sys:dict:list` | 否 | 查询指定类型下所有字典项（含禁用） |
| `POST` | `/api/v1/dict/items` | `sys:dict:create` | 是 | 新增字典项 |
| `PUT` | `/api/v1/dict/items/:id` | `sys:dict:update` | 是 | 编辑字典项 |
| `DELETE` | `/api/v1/dict/items/:id` | `sys:dict:delete` | 是 | 删除字典项 |
| `POST` | `/api/v1/files/upload` | `sys:file:upload` | 是 | 上传文件（multipart/form-data） |
| `GET` | `/api/v1/files` | `sys:file:list` | 否 | 分页查询文件列表 |
| `DELETE` | `/api/v1/files/:id` | `sys:file:delete` | 是 | 删除文件及存储对象 |
| `GET` | `/api/v1/users/export` | `sys:user:export` | 是 | 按筛选条件导出用户 Excel |
| `GET` | `/api/v1/users/import-template` | `sys:user:import` | 否 | 下载用户导入模板 `.xlsx` |
| `POST` | `/api/v1/users/import` | `sys:user:import` | 是 | 批量上传 Excel 导入用户 |

### 6.4 P2 · 通知公告、定时任务与数据统计看板

| 方法 | 路径 | 权限码 | 审计 | 说明 |
|---|---|---|---|---|
| `GET` | `/api/v1/notices` | `sys:notice:list` | 否 | 分页管理公告 |
| `POST` | `/api/v1/notices` | `sys:notice:create` | 是 | 新增公告（草稿） |
| `PUT` | `/api/v1/notices/:id` | `sys:notice:update` | 是 | 编辑公告 |
| `PUT` | `/api/v1/notices/:id/publish` | `sys:notice:publish` | 是 | 发布公告 |
| `PUT` | `/api/v1/notices/:id/revoke` | `sys:notice:publish` | 是 | 撤回公告 |
| `DELETE` | `/api/v1/notices/:id` | `sys:notice:delete` | 是 | 删除公告 |
| `GET` | `/api/v1/cron-jobs` | `sys:job:list` | 否 | 分页查询定时任务及可用处理器列表 |
| `POST` | `/api/v1/cron-jobs` | `sys:job:create` | 是 | 新增定时任务 |
| `PUT` | `/api/v1/cron-jobs/:id` | `sys:job:update` | 是 | 编辑定时任务（热更新调度器） |
| `DELETE` | `/api/v1/cron-jobs/:id` | `sys:job:delete` | 是 | 删除定时任务 |
| `PUT` | `/api/v1/cron-jobs/:id/status` | `sys:job:update` | 是 | 启用/暂停定时任务 |
| `POST` | `/api/v1/cron-jobs/:id/run` | `sys:job:run` | 是 | 手动立即执行一次 |
| `GET` | `/api/v1/cron-jobs/:id/logs` | `sys:job:list` | 否 | 分页查询任务执行日志 |
| `GET` | `/api/v1/dashboard/overview` | `sys:dashboard:view` | 否 | 获取统计看板全量聚合数据 |

---

## 7. Vue 3 配套前端规格

前端保持轻量化、无过度封装，专注把后端每一个能力清晰可视化：

- **认证与自动续期**：Axios 响应拦截器检测到 `401`（业务码 `20002`）且本地存在 `refresh_token` 时，加并发锁静默请求 `/auth/refresh`，成功后重放队列中的失败请求；若续期失败则清空状态跳回 `/login`。
- **动态菜单与按钮权限**：登录后调用 `/menus/my` 动态渲染左侧导航与路由；注册全局指令 `v-perm="'sys:user:create'"`，无权限时移除对应操作按钮。
- **核心页面（11 个）**：
  1. `LoginView`：登录页（附带测试账号快捷填充提示：`admin` / `operator`）
  2. `DashboardView`：指标卡 + ECharts 近 7 天操作趋势折线图 + 模块分布图 + 最新公告
  3. `UserView`：分页多条件搜索、CRUD 弹窗、状态切换、重置密码、分配角色、Excel 导出/模板下载/批量导入（含错误行结果表格）
  4. `RoleView`：角色 CRUD + 树形菜单权限勾选抽屉
  5. `MenuView`：树形表格 CRUD（目录/菜单/按钮权限）
  6. `DictView`：左右分栏（左侧字典类型 CRUD + 右侧字典项 CRUD）
  7. `FileView`：拖拽/点击上传、图片预览、下载链接复制、删除
  8. `AuditLogView`：多条件检索（含 `trace_id` 精确查）、请求体脱敏详情弹窗
  9. `NoticeView`：公告管理（发布/撤回/已读人数）+ 顶栏小铃铛个人未读通知抽屉
  10. `CronJobView`：任务列表 CRUD、启用/暂停开关、立即执行按钮、执行日志抽屉
  11. `ProfileView`：个人信息展示与修改密码

---

## 8. 测试、部署与软技能交付规格

### 8.1 自动化测试覆盖矩阵

- **单元测试（`pkg/` + `internal/service/`）**：
  - JWT 双令牌签发、类型隔离（禁止用 Refresh Token 直接当 Access Token）、过期校验；
  - `AuthService`：登录成功、密码错误、禁用拦截、Refresh 轮换与黑名单校验、登出拉黑；
  - `UserService`：用户名冲突、超管删除保护、角色分配后缓存失效；
  - `RBAC` 中间件：`*:*:*` 放行、精确权限码放行、缺失权限码返回 `403/20004`；
  - `DictService`：Cache-Aside 命中与写后失效；
  - `CronService`：Cron 表达式与 `job_key` 校验。
- **关键流程集成测试（`backend/tests/integration/e2e_test.go`）**：
  - 完整拉起 Gin Router + 内存 SQLite（或 `TEST_MYSQL_DSN`）+ 内存 Cache（或真实 Redis）；
  - 全链路验证：`admin` 登录 → 创建用户与角色 → 分配受限权限 → 用受限用户登录访问无权限接口得 `403` → 访问有权限接口得 `200` → 刷新令牌 → 登出后旧令牌访问得 `401` → 查询审计日志确认上述写操作均带 `trace_id` 落库且密码已脱敏。

### 8.2 Docker Compose 编排拓扑

| 服务名 | 镜像/构建 | 端口映射 | 健康检查与依赖 |
|---|---|---|---|
| `mysql` | `mysql:8.0` | `3306:3306` | `mysqladmin ping`，自动挂载初始化字符集配置 |
| `redis` | `redis:7-alpine` | `6379:6379` | `redis-cli ping` |
| `backend` | `./backend/Dockerfile` | `8080:8080` | 依赖 `mysql` & `redis` healthy；启动前自动执行迁移与 Seed |
| `frontend` | `./frontend/Dockerfile` | `8088:80` | Nginx 托管静态资源并反代 `/api`、`/uploads`、`/swagger` 到 `backend:8080` |
| `minio` *(可选 profile: `oss`)* | `minio/minio` | `9000` / `9001` | 需要演练对象存储时通过 `--profile oss` 一键启用 |

### 8.3 24 天后端学习拆解规划（将在 `docs/LEARNING_GUIDE.md` 详述）

- **Day 1-3**：读通项目骨架、配置加载（Viper）、Zap 日志 + `trace_id` 中间件、统一响应与错误码设计
- **Day 4-6**：掌握 GORM 建模、版本化 SQL 迁移、Repository 分页封装与事务传递
- **Day 7-10**：精读 P0 核心：JWT 双令牌 + Redis 黑名单 + RBAC 权限码模型 + 用户/角色 CRUD
- **Day 11-14**：精读 P1 进阶：树形菜单构建、审计日志中间件与字段脱敏、数据字典 Cache-Aside 缓存
- **Day 15-17**：精读 P1 文件与导入导出：`Storage` 接口抽象（Local/S3）与 `excelize` 流式导出/行级校验导入
- **Day 18-20**：精读 P2 高阶：公告状态机、Cron 动态任务调度器与防并发重入、看板 SQL 聚合查询
- **Day 21-22**：手写/扩展单元测试与集成测试、调试 Swagger OpenAPI 文档
- **Day 23-24**：Docker 多阶段构建部署、演练 Git 分支/PR/Code Review 流程并完成扩展小作业
