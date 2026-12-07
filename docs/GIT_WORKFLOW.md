# Git 协作工作流与 Code Review 规范

> 本规范示范研发团队日常协作软技能，配套 PR 模板位于 [.github/pull_request_template.md](../.github/pull_request_template.md)。

---

## 1. 分支管理模型（Trunk-Based / GitHub Flow 精简版）

| 分支类型 | 命名格式 | 说明 |
|---|---|---|
| 主干分支 | `main` | 随时可发布状态，禁止直接 `push`，仅接受通过 CI 与 Review 的 PR 合并 |
| 功能分支 | `feat/<模块>-<简述>` | 如 `feat/user-excel-import`，从 `main` 拉出，合入后删除 |
| 修复分支 | `fix/<问题简述>` | 如 `fix/jwt-refresh-race`，附带回归单元测试 |
| 运维/重构 | `chore/<简述>` / `refactor/<简述>` | 依赖升级、Docker 调整、代码结构优化 |

---

## 2. Conventional Commits 提交信息规范

格式：`<type>(<scope>): <subject>`

常用 `type`：
- `feat`：新增业务功能（如 `feat(rbac): add wildcard permission check for super_admin`）
- `fix`：修复缺陷（如 `fix(audit): restore request body after reading in middleware`）
- `refactor`：重构代码，不改变外部行为
- `perf`：性能优化（如缓存、索引优化）
- `test`：补充或完善测试
- `docs`：文档、注释或 Swagger 契约更新
- `chore`：构建脚本、Makefile、Docker、依赖维护

---

## 3. Code Review Checklist（评审清单）

### 架构与分层
- [ ] 是否严格遵守 `handler → service → repository → model` 单向依赖？无跨层调用？
- [ ] `service` 是否仅依赖接口，避免直接耦合底层 `*gorm.DB` 或具体第三方客户端？

### 数据安全与正确性
- [ ] 所有用户输入均已校验？错误消息对前端友好且未泄露内部 SQL / 堆栈？
- [ ] `password_hash`、密钥、Token 是否绝对不会出现在日志、审计表和 HTTP 响应体中？
- [ ] 多表写操作（如创建用户+角色、替换角色菜单）是否放在同一个数据库事务中？
- [ ] 缓存读写是否符合 Cache-Aside，所有写路径是否均正确失效关联 Key？
- [ ] 软删除与唯一索引并存的表，是否考虑了删除后同名重建的场景？

### 可观测性与稳定性
- [ ] 业务日志是否使用 `logger.FromContext(ctx)` 自动携带 `trace_id`？
- [ ] 新增写接口是否配置了 `RequirePerm` 权限码与 `AuditLog` 中间件？
- [ ] 后台 goroutine / 定时任务是否处理了 context 超时、并发防重入与 `recover()`？

### 测试与交付
- [ ] `go vet ./...` 与 `go test -race -cover ./...` 全部通过？
- [ ] 数据库变更是否提供了成对的 `.up.sql` / `.down.sql` 且幂等？
- [ ] 接口文档与前端页面是否同步更新？
