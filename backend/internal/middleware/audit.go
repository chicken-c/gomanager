package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/logger"
	"github.com/gomanager/gomanager/pkg/response"
)

const (
	maxAuditBodyBytes = 4096
	truncatedSuffix   = "...(truncated)"
)

var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"old_password":  {},
	"new_password":  {},
	"refresh_token": {},
	"access_token":  {},
	"secret":        {},
}

// AuditLog 操作审计中间件：读取并还原请求体、递归脱敏敏感字段、截断超长载荷并在响应后安全落库
func AuditLog(auditSvc service.AuditService, module, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		reqBody := captureAndSanitizeBody(c)

		c.Next()

		if auditSvc == nil {
			return
		}

		bizCode := 0
		if v, ok := c.Get(response.ContextKeyBizCode); ok {
			if code, ok := v.(int); ok {
				bizCode = code
			}
		}
		errMsg := ""
		if v, ok := c.Get(response.ContextKeyErrorMsg); ok {
			if s, ok := v.(string); ok {
				errMsg = s
			}
		}

		ua := c.Request.UserAgent()
		if len(ua) > 255 {
			ua = ua[:255]
		}
		if len(errMsg) > 512 {
			errMsg = errMsg[:512]
		}

		entry := &model.SysAuditLog{
			TraceID:     logger.TraceIDFromContext(c.Request.Context()),
			UserID:      CurrentUserID(c),
			Username:    CurrentUsername(c),
			Module:      module,
			Action:      action,
			Method:      c.Request.Method,
			Path:        c.Request.URL.Path,
			ClientIP:    c.ClientIP(),
			UserAgent:   ua,
			RequestBody: reqBody,
			StatusCode:  c.Writer.Status(),
			BizCode:     bizCode,
			LatencyMs:   time.Since(start).Milliseconds(),
			ErrorMsg:    errMsg,
		}
		auditSvc.Record(c.Request.Context(), entry)
	}
}

func captureAndSanitizeBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}
	contentType := strings.ToLower(c.GetHeader("Content-Type"))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return "[multipart/form-data]"
	}

	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}
	// 关键：将原始 Body 完整写回，防止后续 Handler ShouldBindJSON 读到 EOF
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))

	if len(raw) == 0 {
		return ""
	}

	sanitized := SanitizeJSONBody(raw)
	if len(sanitized) > maxAuditBodyBytes {
		return sanitized[:maxAuditBodyBytes] + truncatedSuffix
	}
	return sanitized
}

// SanitizeJSONBody 递归将 JSON 中的敏感字段值脱敏为 ******
func SanitizeJSONBody(raw []byte) string {
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return string(raw)
	}
	maskSensitive(parsed)
	out, err := json.Marshal(parsed)
	if err != nil {
		return string(raw)
	}
	return string(out)
}

func maskSensitive(v any) {
	switch val := v.(type) {
	case map[string]any:
		for k, child := range val {
			if _, isSensitive := sensitiveKeys[strings.ToLower(k)]; isSensitive {
				val[k] = "******"
			} else {
				maskSensitive(child)
			}
		}
	case []any:
		for _, item := range val {
			maskSensitive(item)
		}
	}
}
