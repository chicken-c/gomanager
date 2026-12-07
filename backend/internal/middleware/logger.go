package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/gomanager/gomanager/pkg/logger"
)

// AccessLog 记录每次 HTTP 请求的结构化访问日志（含耗时、状态码、客户端 IP 与 trace_id）
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		fields := []zap.Field{
			zap.Int("status", status),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.Int64("latency_ms", latency.Milliseconds()),
		}

		log := logger.FromContext(c.Request.Context())
		switch {
		case status >= 500:
			log.Error("http access", fields...)
		case status >= 400:
			log.Warn("http access", fields...)
		default:
			log.Info("http access", fields...)
		}
	}
}
