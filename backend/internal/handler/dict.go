package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type DictHandler struct {
	dictSvc service.DictService
}

func NewDictHandler(dictSvc service.DictService) *DictHandler {
	return &DictHandler{dictSvc: dictSvc}
}

// ListTypes 分页查询字典类型
// @Summary 字典类型列表
// @Tags 数据字典
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "关键词"
// @Param status query int false "状态"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/dict/types [get]
func (h *DictHandler) ListTypes(c *gin.Context) {
	var q dto.DictTypeQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.dictSvc.ListTypes(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// CreateType 新增字典类型
// @Summary 新增字典类型
// @Tags 数据字典
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateDictTypeReq true "字典类型参数"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/dict/types [post]
func (h *DictHandler) CreateType(c *gin.Context) {
	var req dto.CreateDictTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.dictSvc.CreateType(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// UpdateType 编辑字典类型
// @Summary 编辑字典类型
// @Tags 数据字典
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "字典类型 ID"
// @Param body body dto.UpdateDictTypeReq true "字典类型参数"
// @Success 200 {object} response.Body
// @Router /api/v1/dict/types/{id} [put]
func (h *DictHandler) UpdateType(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateDictTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.dictSvc.UpdateType(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteType 删除字典类型
// @Summary 删除字典类型
// @Tags 数据字典
// @Security BearerAuth
// @Produce json
// @Param id path int true "字典类型 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/dict/types/{id} [delete]
func (h *DictHandler) DeleteType(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.dictSvc.DeleteType(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ListItemsByTypeID 查询指定类型下全部字典项
// @Summary 按类型 ID 查字典项
// @Tags 数据字典
// @Security BearerAuth
// @Produce json
// @Param typeId path int true "字典类型 ID"
// @Success 200 {object} response.Body{data=[]dto.DictItemResp}
// @Router /api/v1/dict/types/{typeId}/items [get]
func (h *DictHandler) ListItemsByTypeID(c *gin.Context) {
	typeID, err := parseUint64Param(c, "typeId")
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, err := h.dictSvc.ListItemsByTypeID(c.Request.Context(), typeID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// ListItemsByCode 获取某类型启用字典项（带缓存）
// @Summary 按编码查启用字典项
// @Tags 数据字典
// @Security BearerAuth
// @Produce json
// @Param typeCode path string true "字典类型编码"
// @Success 200 {object} response.Body{data=[]dto.DictItemResp}
// @Router /api/v1/dict/items/{typeCode} [get]
func (h *DictHandler) ListItemsByCode(c *gin.Context) {
	typeCode := c.Param("typeCode")
	items, err := h.dictSvc.ListEnabledByCode(c.Request.Context(), typeCode)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// CreateItem 新增字典项
// @Summary 新增字典项
// @Tags 数据字典
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateDictItemReq true "字典项参数"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/dict/items [post]
func (h *DictHandler) CreateItem(c *gin.Context) {
	var req dto.CreateDictItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.dictSvc.CreateItem(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// UpdateItem 编辑字典项
// @Summary 编辑字典项
// @Tags 数据字典
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "字典项 ID"
// @Param body body dto.UpdateDictItemReq true "字典项参数"
// @Success 200 {object} response.Body
// @Router /api/v1/dict/items/{id} [put]
func (h *DictHandler) UpdateItem(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateDictItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.dictSvc.UpdateItem(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// DeleteItem 删除字典项
// @Summary 删除字典项
// @Tags 数据字典
// @Security BearerAuth
// @Produce json
// @Param id path int true "字典项 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/dict/items/{id} [delete]
func (h *DictHandler) DeleteItem(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.dictSvc.DeleteItem(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
