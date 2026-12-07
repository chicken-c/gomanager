package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type CronHandler struct {
	cronSvc service.CronService
}

func NewCronHandler(cronSvc service.CronService) *CronHandler {
	return &CronHandler{cronSvc: cronSvc}
}

// List 分页查询定时任务及可用处理器列表
// @Summary 定时任务列表
// @Tags 定时任务
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "关键词"
// @Param status query int false "状态 1=启用 0=暂停"
// @Success 200 {object} response.Body{data=dto.CronJobListResp}
// @Router /api/v1/cron-jobs [get]
func (h *CronHandler) List(c *gin.Context) {
	var q dto.CronJobQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	resp, err := h.cronSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// Create 新增定时任务
// @Summary 新增定时任务
// @Tags 定时任务
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateCronJobReq true "任务配置"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/cron-jobs [post]
func (h *CronHandler) Create(c *gin.Context) {
	var req dto.CreateCronJobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.cronSvc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// Update 编辑定时任务
// @Summary 编辑定时任务
// @Tags 定时任务
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "任务 ID"
// @Param body body dto.UpdateCronJobReq true "任务配置"
// @Success 200 {object} response.Body
// @Router /api/v1/cron-jobs/{id} [put]
func (h *CronHandler) Update(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateCronJobReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.cronSvc.Update(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除定时任务
// @Summary 删除定时任务
// @Tags 定时任务
// @Security BearerAuth
// @Produce json
// @Param id path int true "任务 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/cron-jobs/{id} [delete]
func (h *CronHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.cronSvc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// UpdateStatus 启用/暂停定时任务
// @Summary 启停定时任务
// @Tags 定时任务
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "任务 ID"
// @Param body body dto.UpdateCronStatusReq true "状态参数"
// @Success 200 {object} response.Body
// @Router /api/v1/cron-jobs/{id}/status [put]
func (h *CronHandler) UpdateStatus(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateCronStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.cronSvc.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// RunNow 立即执行一次定时任务
// @Summary 手动触发定时任务
// @Tags 定时任务
// @Security BearerAuth
// @Produce json
// @Param id path int true "任务 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/cron-jobs/{id}/run [post]
func (h *CronHandler) RunNow(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.cronSvc.RunNow(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"triggered": true})
}

// ListLogs 分页查询任务执行日志
// @Summary 定时任务执行日志
// @Tags 定时任务
// @Security BearerAuth
// @Produce json
// @Param id path int true "任务 ID"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/cron-jobs/{id}/logs [get]
func (h *CronHandler) ListLogs(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var q dto.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.cronSvc.ListLogs(c.Request.Context(), id, q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}
