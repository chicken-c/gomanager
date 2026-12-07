package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type NoticeHandler struct {
	noticeSvc service.NoticeService
}

func NewNoticeHandler(noticeSvc service.NoticeService) *NoticeHandler {
	return &NoticeHandler{noticeSvc: noticeSvc}
}

// List 管理端分页查询公告
// @Summary 公告管理列表
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "关键词"
// @Param notice_type query int false "公告类型 1=通知 2=公告"
// @Param status query int false "状态 0=草稿 1=已发布 2=已撤回"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/notices [get]
func (h *NoticeHandler) List(c *gin.Context) {
	var q dto.NoticeQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.noticeSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// ListMy 获取个人可见的已发布公告列表及未读统计
// @Summary 我的公告列表
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Body{data=dto.MyNoticesListResp}
// @Router /api/v1/notices/my [get]
func (h *NoticeHandler) ListMy(c *gin.Context) {
	var q dto.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	resp, err := h.noticeSvc.ListMy(c.Request.Context(), middleware.CurrentUserID(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// Create 新增公告（草稿）
// @Summary 新增公告
// @Tags 通知公告
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateNoticeReq true "公告内容"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/notices [post]
func (h *NoticeHandler) Create(c *gin.Context) {
	var req dto.CreateNoticeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.noticeSvc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// Update 编辑公告
// @Summary 编辑公告
// @Tags 通知公告
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "公告 ID"
// @Param body body dto.UpdateNoticeReq true "公告内容"
// @Success 200 {object} response.Body
// @Router /api/v1/notices/{id} [put]
func (h *NoticeHandler) Update(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateNoticeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.noticeSvc.Update(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Publish 发布公告
// @Summary 发布公告
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param id path int true "公告 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/notices/{id}/publish [put]
func (h *NoticeHandler) Publish(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.noticeSvc.Publish(c.Request.Context(), id, middleware.CurrentUserID(c), middleware.CurrentUsername(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"published": true})
}

// Revoke 撤回公告
// @Summary 撤回公告
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param id path int true "公告 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/notices/{id}/revoke [put]
func (h *NoticeHandler) Revoke(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.noticeSvc.Revoke(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"revoked": true})
}

// Delete 删除公告
// @Summary 删除公告
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param id path int true "公告 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/notices/{id} [delete]
func (h *NoticeHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.noticeSvc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// MarkRead 标记公告已读
// @Summary 标记公告已读
// @Tags 通知公告
// @Security BearerAuth
// @Produce json
// @Param id path int true "公告 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/notices/{id}/read [post]
func (h *NoticeHandler) MarkRead(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.noticeSvc.MarkRead(c.Request.Context(), id, middleware.CurrentUserID(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"read": true})
}
