package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type FileHandler struct {
	fileSvc service.FileService
}

func NewFileHandler(fileSvc service.FileService) *FileHandler {
	return &FileHandler{fileSvc: fileSvc}
}

// Upload 单文件上传
// @Summary 上传文件
// @Tags 文件管理
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "待上传文件"
// @Success 200 {object} response.Body{data=dto.FileResp}
// @Router /api/v1/files/upload [post]
func (h *FileHandler) Upload(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errcode.ErrInvalidFile.WithMessage("请通过表单字段 file 上传文件"))
		return
	}
	resp, err := h.fileSvc.Upload(c.Request.Context(), fh, middleware.CurrentUserID(c), middleware.CurrentUsername(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// List 分页查询文件列表
// @Summary 文件列表
// @Tags 文件管理
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "文件名或上传人"
// @Param storage_type query string false "存储驱动 local/s3"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/files [get]
func (h *FileHandler) List(c *gin.Context) {
	var q dto.FileQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.fileSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// Delete 删除文件及存储对象
// @Summary 删除文件
// @Tags 文件管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "文件 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/files/{id} [delete]
func (h *FileHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.fileSvc.Delete(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
