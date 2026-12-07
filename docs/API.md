# GoManager API 对接指南

> **Base URL（本地开发）**：`http://localhost:8080`  
> **Base URL（Docker 编排）**：`http://localhost:8088`（由 Nginx 反代 `/api`、`/uploads`、`/swagger`）  
> **在线交互式文档**：`/swagger/index.html`（OpenAPI 定义位于 [swagger.json](../backend/docs/swagger.json) 与 [swagger.yaml](../backend/docs/swagger.yaml)）

---

## 1. 通用协议约定

### 1.1 请求头
- `Content-Type: application/json`（文件上传与 Excel 导入使用 `multipart/form-data`）
- `Authorization: Bearer <access_token>`（除登录、刷新令牌与健康探针外均需携带）
- `X-Trace-ID: <uuid>`（可选，未传时服务端自动生成并在响应头与 JSON 体中透传）

### 1.2 统一响应体

```json
{
  "code": 0,
  "message": "ok",
  "data": {},
  "trace_id": "7b2e1f9a-5d2c-4e8a-9f11-0a2b3c4d5e6f"
}
```

分页响应 `data` 格式：

```json
{
  "list": [],
  "total": 42,
  "page": 1,
  "page_size": 10
}
```

---

## 2. 常用接口 cURL 调用示例

### 2.1 登录获取双令牌

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"Admin@123"}'
```

### 2.2 刷新令牌对（轮换失效旧 Refresh Token）

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<REFRESH_TOKEN>"}'
```

### 2.3 分页检索用户列表

```bash
curl -s "http://localhost:8080/api/v1/users?page=1&page_size=10&keyword=admin" \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

### 2.4 新增用户并绑定角色

```bash
curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "dev_zhang",
    "password": "User@123456",
    "nickname": "张开发",
    "email": "zhang@example.com",
    "role_ids": [2]
  }'
```

### 2.5 上传文件

```bash
curl -s -X POST http://localhost:8080/api/v1/files/upload \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -F "file=@./README.md"
```

### 2.6 按 Trace ID 精确检索审计日志

```bash
curl -s "http://localhost:8080/api/v1/audit-logs?trace_id=<TRACE_ID>" \
  -H "Authorization: Bearer <ACCESS_TOKEN>"
```

### 2.7 导出与批量导入用户 Excel

```bash
# 下载导入模板
curl -L "http://localhost:8080/api/v1/users/import-template" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" -o template.xlsx

# 导出当前筛选用户
curl -L "http://localhost:8080/api/v1/users/export?status=1" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" -o users.xlsx

# 上传批量导入
curl -s -X POST http://localhost:8080/api/v1/users/import \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -F "file=@./template.xlsx"
```

### 2.8 登出并拉黑令牌

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<REFRESH_TOKEN>"}'
```

---

## 3. 全量接口速查

全量 60 个端点的路径、参数与所需权限码请直接查看：
- 静态契约：[SPEC.md 第 6 章](./SPEC.md#6-全量-api-契约清单apiv1)
- 在线调试：`http://localhost:8080/swagger/index.html`（点击右上角 **Authorize** 输入 `Bearer <access_token>` 即可在线 Try it out）
