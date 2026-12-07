package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type AuditHandler struct {
	auditSvc service.AuditService
}

func NewAuditHandler(auditSvc service.AuditService) *AuditHandler {
	return &AuditHandler{auditSvc: auditSvc}
}

// List 分页检索操作审计日志
// @Summary 审计日志列表
// @Tags 审计日志
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param username query string false "操作人用户名"
// @Param module query string false "业务模块"
// @Param trace_id query string false "Trace ID 精确查询"
// @Param status query int false "结果状态 1=成功 0=失败"
// @Param start_time query string false "开始时间"
// @Param end_time query string false "结束时间"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/audit-logs [get]
func (h *AuditHandler) List(c *gin.Context) {
	var q dto.AuditLogQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.auditSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// GetByID 查看审计日志详情
// @Summary 审计日志详情
// @Tags 审计日志
// @Security BearerAuth
// @Produce json
// @Param id path int true "日志 ID"
// @Success 200 {object} response.Body{data=dto.AuditLogResp}
// @Router /api/v1/audit-logs/{id} [get]
func (h *AuditHandler) GetByID(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	item, err := h.auditSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}
