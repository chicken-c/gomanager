## 变更摘要

<!-- 简要描述本次 PR 解决的问题、新增的功能或重构内容 -->

- 关联 Issue / 需求文档：#

## 变更类型

- [ ] `feat`: 新功能
- [ ] `fix`: 缺陷修复
- [ ] `refactor`: 代码重构（非功能变动）
- [ ] `perf`: 性能优化
- [ ] `test`: 补充或修改测试
- [ ] `docs`: 文档更新
- [ ] `chore`: 构建/依赖/配置调整

## 影响范围与数据库/配置变更

- [ ] 包含数据库 Schema 变更（已提供可回滚迁移脚本 `migrations/*.sql`）
- [ ] 包含新增或修改配置项（已同步 `config.dev/test/prod.yaml`）
- [ ] 包含新增权限码或 API 契约变动（已更新 `docs/API.md` 及 Swagger 注释）

## 自测与验证清单

- [ ] `cd backend && go vet ./...` 通过
- [ ] `cd backend && go test -race -cover ./...` 通过
- [ ] `cd frontend && npm run build` 通过（如涉及前端改动）
- [ ] 确认无 `handler -> repository` 跨层调用
- [ ] 确认敏感字段（密码/Token/密钥）不会出现在响应体和日志中
- [ ] 确认写操作已配置审计日志中间件与合理错误码

## 截图或日志证据（可选）

<!-- 贴入接口返回示例、测试覆盖率输出或前端界面截图 -->
