package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gomanager/gomanager/pkg/logger"
)

const HeaderTraceID = "X-Trace-ID"

// TraceID 注入全链路追踪 ID，优先复用上游传入的 X-Trace-ID，否则生成 UUIDv4
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader(HeaderTraceID)
		if traceID == "" {
			traceID = uuid.NewString()
		}
		ctx := logger.WithTraceID(c.Request.Context(), traceID)
		c.Request = c.Request.WithContext(ctx)
		c.Set("trace_id", traceID)
		c.Header(HeaderTraceID, traceID)
		c.Next()
	}
}
