package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gomanager/gomanager/pkg/response"
)

type stubPermProvider struct {
	perms map[uint64][]string
}

func (s *stubPermProvider) GetUserPermissions(_ context.Context, userID uint64) ([]string, error) {
	return s.perms[userID], nil
}

func TestRequirePerm_Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	provider := &stubPermProvider{
		perms: map[uint64][]string{
			1: {"*:*:*"},
			2: {"sys:user:list", "sys:dict:list"},
		},
	}

	buildRouter := func(uid uint64, required string) *gin.Engine {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			if uid > 0 {
				c.Set(ContextKeyUserID, uid)
			}
			c.Next()
		})
		r.GET("/test", RequirePerm(provider, required), func(c *gin.Context) {
			response.OK(c, gin.H{"ok": true})
		})
		return r
	}

	t.Run("超管通配符 *:*:* 放行任意权限", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		buildRouter(1, "sys:user:delete").ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("精确权限码命中放行", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		buildRouter(2, "sys:user:list").ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("缺失权限码返回 403 与业务码 20004", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		buildRouter(2, "sys:user:create").ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)

		var body response.Body
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		assert.Equal(t, 20004, body.Code)
	})
}

func TestSanitizeJSONBody_RecursiveMasking(t *testing.T) {
	raw := []byte(`{"username":"admin","password":"Secret123","nested":{"old_password":"a","new_password":"b","refresh_token":"tok","keep":"ok"}}`)
	sanitized := SanitizeJSONBody(raw)

	assert.NotContains(t, sanitized, "Secret123")
	assert.NotContains(t, sanitized, `"tok"`)
	assert.Contains(t, sanitized, `"username":"admin"`)
	assert.Contains(t, sanitized, `"keep":"ok"`)
	assert.Contains(t, sanitized, `"password":"******"`)
	assert.Contains(t, sanitized, `"refresh_token":"******"`)
}
