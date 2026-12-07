package middleware

import (
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/logger"
	"github.com/gomanager/gomanager/pkg/response"
)

// Recovery 捕获业务 Panic，输出带 trace_id 与堆栈的结构化错误日志，并返回统一 500 JSON 响应
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.FromContext(c.Request.Context()).Error("http handler panic recovered",
					zap.Any("panic", rec),
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("stack", string(debug.Stack())),
				)
				response.AbortFail(c, errcode.ErrInternalServer)
			}
		}()
		c.Next()
	}
}
