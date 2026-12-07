package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type RoleHandler struct {
	roleSvc service.RoleService
}

func NewRoleHandler(roleSvc service.RoleService) *RoleHandler {
	return &RoleHandler{roleSvc: roleSvc}
}

// List 分页查询角色
// @Summary 角色列表
// @Tags 角色管理
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "关键词"
// @Param status query int false "状态"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/roles [get]
func (h *RoleHandler) List(c *gin.Context) {
	var q dto.RoleQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.roleSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// ListAll 获取全部启用角色
// @Summary 全部启用角色下拉
// @Tags 角色管理
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Body{data=[]dto.RoleBrief}
// @Router /api/v1/roles/all [get]
func (h *RoleHandler) ListAll(c *gin.Context) {
	list, err := h.roleSvc.ListAllEnabled(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, list)
}

// Create 新增角色
// @Summary 新增角色
// @Tags 角色管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateRoleReq true "角色参数"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/roles [post]
func (h *RoleHandler) Create(c *gin.Context) {
	var req dto.CreateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.roleSvc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// Update 编辑角色
// @Summary 编辑角色
// @Tags 角色管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "角色 ID"
// @Param body body dto.UpdateRoleReq true "角色参数"
// @Success 200 {object} response.Body
// @Router /api/v1/roles/{id} [put]
func (h *RoleHandler) Update(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.roleSvc.Update(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除角色
// @Summary 删除角色
// @Tags 角色管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "角色 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/roles/{id} [delete]
func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.roleSvc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// GetMenus 获取角色绑定的菜单 ID 列表
// @Summary 获取角色菜单权限 ID
// @Tags 角色管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "角色 ID"
// @Success 200 {object} response.Body{data=[]uint64}
// @Router /api/v1/roles/{id}/menus [get]
func (h *RoleHandler) GetMenus(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	ids, err := h.roleSvc.GetMenuIDs(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, ids)
}

// AssignMenus 为角色分配菜单权限
// @Summary 为角色分配菜单权限
// @Tags 角色管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "角色 ID"
// @Param body body dto.AssignRoleMenusReq true "菜单 ID 集合"
// @Success 200 {object} response.Body
// @Router /api/v1/roles/{id}/menus [put]
func (h *RoleHandler) AssignMenus(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.AssignRoleMenusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.roleSvc.AssignMenus(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}
