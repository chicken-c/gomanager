package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/response"
)

// HealthHandler 健康探针处理器
type HealthHandler struct {
	db    *gorm.DB
	cache cache.Cache
}

func NewHealthHandler(db *gorm.DB, c cache.Cache) *HealthHandler {
	return &HealthHandler{db: db, cache: c}
}

// Healthz 存活探针
// @Summary 存活探针
// @Tags 系统健康
// @Produce json
// @Success 200 {object} response.Body
// @Router /healthz [get]
func (h *HealthHandler) Healthz(c *gin.Context) {
	response.OK(c, gin.H{"status": "alive", "time": time.Now().Format(time.RFC3339)})
}

// Readyz 就绪探针（检查 MySQL + Redis 连通性）
// @Summary 就绪探针
// @Tags 系统健康
// @Produce json
// @Success 200 {object} response.Body
// @Router /readyz [get]
func (h *HealthHandler) Readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	checks := gin.H{"database": "ok", "cache": "ok"}
	healthy := true

	if h.db != nil {
		if sqlDB, err := h.db.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
			checks["database"] = "error"
			healthy = false
		}
	}
	if h.cache != nil {
		if err := h.cache.Ping(ctx); err != nil {
			checks["cache"] = "error"
			healthy = false
		}
	}

	if !healthy {
		c.JSON(http.StatusServiceUnavailable, response.Body{
			Code:    errcode.ErrInternalServer.Code,
			Message: "service not ready",
			Data:    checks,
		})
		return
	}
	response.OK(c, gin.H{"status": "ready", "checks": checks})
}

func parseUint64Param(c *gin.Context, name string) (uint64, error) {
	raw := c.Param(name)
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, errcode.ErrInvalidParam.WithMessage("无效的路径参数: " + name)
	}
	return id, nil
}
