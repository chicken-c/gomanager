package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type MenuHandler struct {
	menuSvc service.MenuService
}

func NewMenuHandler(menuSvc service.MenuService) *MenuHandler {
	return &MenuHandler{menuSvc: menuSvc}
}

// Tree 查询完整菜单树
// @Summary 完整菜单权限树
// @Tags 菜单管理
// @Security BearerAuth
// @Produce json
// @Param title query string false "标题关键字"
// @Param status query int false "状态"
// @Success 200 {object} response.Body{data=[]dto.MenuNode}
// @Router /api/v1/menus/tree [get]
func (h *MenuHandler) Tree(c *gin.Context) {
	var q dto.MenuQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	tree, err := h.menuSvc.ListTree(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, tree)
}

// My 获取当前用户动态菜单树与按钮权限码
// @Summary 我的动态菜单与权限码
// @Tags 菜单管理
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Body{data=dto.MyMenusResp}
// @Router /api/v1/menus/my [get]
func (h *MenuHandler) My(c *gin.Context) {
	resp, err := h.menuSvc.GetMyMenus(c.Request.Context(), middleware.CurrentUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// Create 新增菜单
// @Summary 新增菜单/目录/按钮权限
// @Tags 菜单管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateMenuReq true "菜单参数"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/menus [post]
func (h *MenuHandler) Create(c *gin.Context) {
	var req dto.CreateMenuReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.menuSvc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// Update 编辑菜单
// @Summary 编辑菜单
// @Tags 菜单管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "菜单 ID"
// @Param body body dto.UpdateMenuReq true "菜单参数"
// @Success 200 {object} response.Body
// @Router /api/v1/menus/{id} [put]
func (h *MenuHandler) Update(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateMenuReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.menuSvc.Update(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除菜单
// @Summary 删除菜单
// @Tags 菜单管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "菜单 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/menus/{id} [delete]
func (h *MenuHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.menuSvc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
