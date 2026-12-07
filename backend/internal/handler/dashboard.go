package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
)

type DashboardHandler struct {
	dashSvc service.DashboardService
}

func NewDashboardHandler(dashSvc service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashSvc: dashSvc}
}

// Overview 获取统计看板聚合数据
// @Summary 数据统计看板概览
// @Tags 数据看板
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Body{data=dto.DashboardOverviewResp}
// @Router /api/v1/dashboard/overview [get]
func (h *DashboardHandler) Overview(c *gin.Context) {
	resp, err := h.dashSvc.Overview(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}
