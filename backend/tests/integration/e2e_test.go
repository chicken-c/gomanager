package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/config"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/router"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/database"
	"github.com/gomanager/gomanager/pkg/storage"
)

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

func setupTestApp(t *testing.T) (*router.App, *gorm.DB) {
	t.Helper()

	dbCfg := config.DatabaseConfig{
		Driver:       "sqlite",
		DSN:          fmt.Sprintf("file:gomanager_e2e_%d?mode=memory&cache=shared", time.Now().UnixNano()),
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		LogLevel:     "silent",
	}
	if mysqlDSN := os.Getenv("TEST_MYSQL_DSN"); mysqlDSN != "" {
		dbCfg.Driver = "mysql"
		dbCfg.DSN = mysqlDSN
		dbCfg.MaxOpenConns = 10
		dbCfg.MaxIdleConns = 5
	}

	db, err := database.New(dbCfg)
	require.NoError(t, err)

	require.NoError(t, db.AutoMigrate(
		&model.SysUser{},
		&model.SysRole{},
		&model.SysMenu{},
		&model.SysUserRole{},
		&model.SysRoleMenu{},
		&model.SysDictType{},
		&model.SysDictItem{},
		&model.SysAuditLog{},
		&model.SysFile{},
		&model.SysNotice{},
		&model.SysNoticeRead{},
		&model.SysCronJob{},
		&model.SysCronJobLog{},
	))

	seedMinimalData(t, db)

	tmpDir := t.TempDir()
	store, err := storage.NewLocalStorage(tmpDir, "/uploads")
	require.NoError(t, err)

	cfg := &config.Config{
		App: config.AppConfig{
			Name:             "GoManager-E2E",
			Env:              "test",
			Mode:             "test",
			CORSAllowOrigins: []string{"*"},
		},
		JWT: config.JWTConfig{
			Secret:              "e2e-integration-test-secret-key-32bytes!",
			Issuer:              "gomanager-e2e",
			AccessExpireMinutes: 60,
			RefreshExpireHours:  24,
		},
		Storage: config.StorageConfig{
			Driver:    "local",
			MaxSizeMB: 10,
			Local: config.LocalStorageConfig{
				BaseDir:   tmpDir,
				URLPrefix: "/uploads",
			},
		},
		Excel: config.ExcelConfig{
			MaxImportRows:   1000,
			DefaultPassword: "Init@123456",
		},
	}

	app := router.Build(cfg, db, cache.NewMemoryCache(), store)
	t.Cleanup(func() {
		app.Scheduler.Stop()
	})
	return app, db
}

func seedMinimalData(t *testing.T, db *gorm.DB) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("Admin@123"), bcrypt.MinCost)
	require.NoError(t, err)

	admin := model.SysUser{
		SoftDeleteModel: model.SoftDeleteModel{ID: 1},
		Username:        "admin",
		PasswordHash:    string(hash),
		Nickname:        "超级管理员",
		Status:          1,
	}
	require.NoError(t, db.Create(&admin).Error)

	superRole := model.SysRole{
		SoftDeleteModel: model.SoftDeleteModel{ID: 1},
		Code:            model.RoleCodeSuperAdmin,
		Name:            "超级管理员",
		Status:          1,
		Sort:            1,
	}
	require.NoError(t, db.Create(&superRole).Error)
	require.NoError(t, db.Create(&model.SysUserRole{UserID: 1, RoleID: 1}).Error)

	menus := []model.SysMenu{
		{SoftDeleteModel: model.SoftDeleteModel{ID: 1}, ParentID: 0, Title: "看板", Type: 2, Path: "/dashboard", Component: "views/dashboard/index", Perms: "sys:dashboard:view", Visible: 1, Status: 1, Sort: 1},
		{SoftDeleteModel: model.SoftDeleteModel{ID: 2}, ParentID: 0, Title: "用户管理", Type: 2, Path: "/system/users", Component: "views/user/index", Perms: "sys:user:list", Visible: 1, Status: 1, Sort: 2},
		{SoftDeleteModel: model.SoftDeleteModel{ID: 3}, ParentID: 2, Title: "新增用户", Type: 3, Perms: "sys:user:create", Visible: 0, Status: 1, Sort: 1},
	}
	require.NoError(t, db.Create(&menus).Error)

	dictType := model.SysDictType{
		BaseModel: model.BaseModel{ID: 1},
		Code:      "common_status",
		Name:      "通用状态",
		Status:    1,
	}
	require.NoError(t, db.Create(&dictType).Error)
	require.NoError(t, db.Create(&model.SysDictItem{
		TypeID:   1,
		TypeCode: "common_status",
		Label:    "启用",
		Value:    "1",
		TagType:  "success",
		Status:   1,
	}).Error)
}

func doJSON(t *testing.T, handler http.Handler, method, path, token string, body any) (*httptest.ResponseRecorder, apiResp) {
	t.Helper()
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reqBody = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	var resp apiResp
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), "raw body: %s", w.Body.String())
	return w, resp
}

func TestFullEndToEndWorkflow(t *testing.T) {
	app, _ := setupTestApp(t)
	h := app.Engine

	// 1. 健康探针 + X-Trace-ID 透传校验
	w, resp := doJSON(t, h, http.MethodGet, "/healthz", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, resp.Code)
	assert.NotEmpty(t, w.Header().Get("X-Trace-ID"))
	assert.Equal(t, w.Header().Get("X-Trace-ID"), resp.TraceID)

	w, resp = doJSON(t, h, http.MethodGet, "/readyz", "", nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, resp.Code)

	// 2. admin 登录
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": "Admin@123",
	})
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 0, resp.Code)
	var adminLogin struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &adminLogin))
	require.NotEmpty(t, adminLogin.AccessToken)

	// 3. 创建受限角色 viewer 并只分配 menu 1(看板) & 2(用户查看)
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/roles", adminLogin.AccessToken, map[string]any{
		"code":   "viewer",
		"name":   "只读观察员",
		"remark": "仅允许查看用户和看板",
	})
	require.Equal(t, http.StatusOK, w.Code)
	var createdRole struct {
		ID uint64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &createdRole))

	w, resp = doJSON(t, h, http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/menus", createdRole.ID), adminLogin.AccessToken, map[string]any{
		"menu_ids": []uint64{1, 2},
	})
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 0, resp.Code)

	// 4. 创建受限用户 alice 并绑定 viewer 角色
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/users", adminLogin.AccessToken, map[string]any{
		"username": "alice",
		"password": "Alice@123",
		"nickname": "爱丽丝",
		"email":    "alice@example.com",
		"role_ids": []uint64{createdRole.ID},
	})
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 0, resp.Code)

	// 5. alice 登录：访问有权限接口 GET /users 得 200；访问无权限接口 POST /users 得 403 + 20004
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "alice",
		"password": "Alice@123",
	})
	require.Equal(t, http.StatusOK, w.Code)
	var aliceLogin struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &aliceLogin))

	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/users?page=1&page_size=10", aliceLogin.AccessToken, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, resp.Code)

	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/users", aliceLogin.AccessToken, map[string]any{
		"username": "blocked_user",
		"password": "Password@1",
	})
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, 20004, resp.Code)

	// 6. 数据字典缓存一致性验证
	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/dict/items/common_status", aliceLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var dictItems []map[string]any
	require.NoError(t, json.Unmarshal(resp.Data, &dictItems))
	assert.Len(t, dictItems, 1)

	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/dict/items", adminLogin.AccessToken, map[string]any{
		"type_id":  1,
		"label":    "禁用",
		"value":    "0",
		"tag_type": "danger",
	})
	require.Equal(t, http.StatusOK, w.Code)

	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/dict/items/common_status", aliceLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(resp.Data, &dictItems))
	assert.Len(t, dictItems, 2, "dict cache should be invalidated after creating new item")

	// 7. 通知公告状态机与已读幂等验证
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/notices", adminLogin.AccessToken, map[string]any{
		"title":       "系统升级公告",
		"content":     "今晚 23:00 进行例行维护。",
		"notice_type": 2,
	})
	require.Equal(t, http.StatusOK, w.Code)
	var createdNotice struct {
		ID uint64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &createdNotice))

	// 发布公告
	w, resp = doJSON(t, h, http.MethodPut, fmt.Sprintf("/api/v1/notices/%d/publish", createdNotice.ID), adminLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)

	// 已发布公告不可直接编辑 -> 60003
	w, resp = doJSON(t, h, http.MethodPut, fmt.Sprintf("/api/v1/notices/%d", createdNotice.ID), adminLogin.AccessToken, map[string]any{
		"title":       "修改标题",
		"content":     "修改正文",
		"notice_type": 2,
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, 60003, resp.Code)

	// alice 标记已读两次（验证幂等）
	for i := 0; i < 2; i++ {
		w, resp = doJSON(t, h, http.MethodPost, fmt.Sprintf("/api/v1/notices/%d/read", createdNotice.ID), aliceLogin.AccessToken, nil)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// 8. 文件上传与删除
	var uploadBuf bytes.Buffer
	mw := multipart.NewWriter(&uploadBuf)
	fw, err := mw.CreateFormFile("file", "hello.txt")
	require.NoError(t, err)
	_, err = fw.Write([]byte("hello gomanager"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	uploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/files/upload", &uploadBuf)
	uploadReq.Header.Set("Content-Type", mw.FormDataContentType())
	uploadReq.Header.Set("Authorization", "Bearer "+adminLogin.AccessToken)
	uw := httptest.NewRecorder()
	h.ServeHTTP(uw, uploadReq)
	require.Equal(t, http.StatusOK, uw.Code)
	var uploadResp apiResp
	require.NoError(t, json.Unmarshal(uw.Body.Bytes(), &uploadResp))
	var uploadedFile struct {
		ID uint64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(uploadResp.Data, &uploadedFile))
	require.Greater(t, uploadedFile.ID, uint64(0))

	w, _ = doJSON(t, h, http.MethodDelete, fmt.Sprintf("/api/v1/files/%d", uploadedFile.ID), adminLogin.AccessToken, nil)
	assert.Equal(t, http.StatusOK, w.Code)

	// 9. Excel 批量导入（1 条合法 + 1 条用户名重复错误行）与导出
	excelFile := excelize.NewFile()
	_ = excelFile.SetSheetRow("Sheet1", "A1", &[]string{"用户名*", "昵称", "邮箱", "手机号", "初始密码", "角色编码"})
	_ = excelFile.SetSheetRow("Sheet1", "A2", &[]string{"import_ok", "导入成功", "ok@example.com", "13900001234", "", "viewer"})
	_ = excelFile.SetSheetRow("Sheet1", "A3", &[]string{"alice", "重名失败", "dup@example.com", "", "", "viewer"})
	excelBuf, err := excelFile.WriteToBuffer()
	require.NoError(t, err)

	var importBody bytes.Buffer
	imw := multipart.NewWriter(&importBody)
	ifw, err := imw.CreateFormFile("file", "users.xlsx")
	require.NoError(t, err)
	_, err = ifw.Write(excelBuf.Bytes())
	require.NoError(t, err)
	require.NoError(t, imw.Close())

	impReq := httptest.NewRequest(http.MethodPost, "/api/v1/users/import", &importBody)
	impReq.Header.Set("Content-Type", imw.FormDataContentType())
	impReq.Header.Set("Authorization", "Bearer "+adminLogin.AccessToken)
	iw := httptest.NewRecorder()
	h.ServeHTTP(iw, impReq)
	require.Equal(t, http.StatusOK, iw.Code)
	var impResp apiResp
	require.NoError(t, json.Unmarshal(iw.Body.Bytes(), &impResp))
	var impResult struct {
		SuccessCount int `json:"success_count"`
		FailedCount  int `json:"failed_count"`
	}
	require.NoError(t, json.Unmarshal(impResp.Data, &impResult))
	assert.Equal(t, 1, impResult.SuccessCount)
	assert.Equal(t, 1, impResult.FailedCount)

	// 10. 定时任务创建 + 手动执行 + 查看日志
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/cron-jobs", adminLogin.AccessToken, map[string]any{
		"name":      "e2e健康巡检",
		"job_key":   "health_check_ping",
		"cron_expr": "*/5 * * * *",
	})
	require.Equal(t, http.StatusOK, w.Code)
	var createdJob struct {
		ID uint64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &createdJob))

	w, _ = doJSON(t, h, http.MethodPost, fmt.Sprintf("/api/v1/cron-jobs/%d/run", createdJob.ID), adminLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	// 等待异步任务落日志
	time.Sleep(100 * time.Millisecond)

	w, resp = doJSON(t, h, http.MethodGet, fmt.Sprintf("/api/v1/cron-jobs/%d/logs", createdJob.ID), adminLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var logPage struct {
		Total int64 `json:"total"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &logPage))
	assert.GreaterOrEqual(t, logPage.Total, int64(1))

	// 11. 看板聚合接口
	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/dashboard/overview", adminLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var overview struct {
		AuditTrend7D []map[string]any `json:"audit_trend_7d"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &overview))
	assert.Len(t, overview.AuditTrend7D, 7)

	// 12. Refresh 令牌轮换 + 登出拉黑验证
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{
		"refresh_token": aliceLogin.RefreshToken,
	})
	require.Equal(t, http.StatusOK, w.Code)
	var aliceRefreshed struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &aliceRefreshed))

	// 重放旧 refresh_token 必须返回 401 + 20005
	w, resp = doJSON(t, h, http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{
		"refresh_token": aliceLogin.RefreshToken,
	})
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, 20005, resp.Code)

	// alice 登出后旧 access_token 访问 /auth/me 返回 401 + 20002
	w, _ = doJSON(t, h, http.MethodPost, "/api/v1/auth/logout", aliceRefreshed.AccessToken, map[string]string{
		"refresh_token": aliceRefreshed.RefreshToken,
	})
	require.Equal(t, http.StatusOK, w.Code)

	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/auth/me", aliceRefreshed.AccessToken, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, 20002, resp.Code)

	// 13. 审计日志落库与密码脱敏校验
	w, resp = doJSON(t, h, http.MethodGet, "/api/v1/audit-logs?module=auth&page_size=20", adminLogin.AccessToken, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var auditPage struct {
		Total int64 `json:"total"`
		List  []struct {
			TraceID     string `json:"trace_id"`
			Action      string `json:"action"`
			RequestBody string `json:"request_body"`
		} `json:"list"`
	}
	require.NoError(t, json.Unmarshal(resp.Data, &auditPage))
	require.GreaterOrEqual(t, auditPage.Total, int64(2))

	foundLoginAudit := false
	for _, item := range auditPage.List {
		assert.NotEmpty(t, item.TraceID)
		if item.Action == "login" {
			foundLoginAudit = true
			assert.NotContains(t, item.RequestBody, "Admin@123", "password must be masked in audit log")
			assert.NotContains(t, item.RequestBody, "Alice@123", "password must be masked in audit log")
			assert.Contains(t, item.RequestBody, `"password":"******"`)
		}
	}
	assert.True(t, foundLoginAudit, "login audit log should exist")
}
