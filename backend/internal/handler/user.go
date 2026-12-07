package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type UserHandler struct {
	userSvc  service.UserService
	excelSvc service.UserExcelService
}

func NewUserHandler(userSvc service.UserService, excelSvc service.UserExcelService) *UserHandler {
	return &UserHandler{userSvc: userSvc, excelSvc: excelSvc}
}

// List 分页查询用户
// @Summary 用户列表
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param keyword query string false "关键词（用户名/昵称/手机/邮箱）"
// @Param status query int false "状态 1=启用 0=禁用"
// @Param role_id query int false "角色 ID"
// @Success 200 {object} response.Body{data=response.PageData}
// @Router /api/v1/users [get]
func (h *UserHandler) List(c *gin.Context) {
	var q dto.UserQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	q.Normalize()

	list, total, err := h.userSvc.List(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKPage(c, list, total, q.Page, q.PageSize)
}

// GetByID 查询用户详情
// @Summary 用户详情
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "用户 ID"
// @Success 200 {object} response.Body{data=dto.UserResp}
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	user, err := h.userSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, user)
}

// Create 新增用户
// @Summary 新增用户
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.CreateUserReq true "用户信息"
// @Success 200 {object} response.Body{data=dto.IDResp}
// @Router /api/v1/users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	id, err := h.userSvc.Create(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, dto.IDResp{ID: id})
}

// Update 编辑用户
// @Summary 编辑用户
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户 ID"
// @Param body body dto.UpdateUserReq true "用户信息"
// @Success 200 {object} response.Body
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.userSvc.Update(c.Request.Context(), id, req, middleware.CurrentUserID(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Delete 删除用户
// @Summary 删除用户
// @Tags 用户管理
// @Security BearerAuth
// @Produce json
// @Param id path int true "用户 ID"
// @Success 200 {object} response.Body
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.userSvc.Delete(c.Request.Context(), id, middleware.CurrentUserID(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// UpdateStatus 启用/禁用用户
// @Summary 修改用户状态
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户 ID"
// @Param body body dto.UpdateUserStatusReq true "状态参数"
// @Success 200 {object} response.Body
// @Router /api/v1/users/{id}/status [put]
func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.UpdateUserStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.userSvc.UpdateStatus(c.Request.Context(), id, req.Status, middleware.CurrentUserID(c)); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// ResetPassword 管理员重置用户密码
// @Summary 重置用户密码
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户 ID"
// @Param body body dto.ResetPasswordReq true "新密码"
// @Success 200 {object} response.Body
// @Router /api/v1/users/{id}/reset-password [put]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.ResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.userSvc.ResetPassword(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// AssignRoles 分配用户角色
// @Summary 分配用户角色
// @Tags 用户管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户 ID"
// @Param body body dto.AssignRolesReq true "角色 ID 集合"
// @Success 200 {object} response.Body
// @Router /api/v1/users/{id}/roles [put]
func (h *UserHandler) AssignRoles(c *gin.Context) {
	id, err := parseUint64Param(c, "id")
	if err != nil {
		response.Fail(c, err)
		return
	}
	var req dto.AssignRolesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.userSvc.AssignRoles(c.Request.Context(), id, req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}

// Export 导出当前筛选条件下的用户 Excel
// @Summary 导出用户 Excel
// @Tags 用户管理
// @Security BearerAuth
// @Produce application/octet-stream
// @Param keyword query string false "关键词"
// @Param status query int false "状态"
// @Param role_id query int false "角色 ID"
// @Success 200 {file} file
// @Router /api/v1/users/export [get]
func (h *UserHandler) Export(c *gin.Context) {
	var q dto.UserQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	f, err := h.excelSvc.ExportUsers(c.Request.Context(), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer f.Close()

	filename := fmt.Sprintf("用户列表_%s.xlsx", time.Now().Format("20060102_150405"))
	writeExcelResponse(c, f, filename)
}

// DownloadImportTemplate 下载用户导入标准模板
// @Summary 下载用户导入模板
// @Tags 用户管理
// @Security BearerAuth
// @Produce application/octet-stream
// @Success 200 {file} file
// @Router /api/v1/users/import-template [get]
func (h *UserHandler) DownloadImportTemplate(c *gin.Context) {
	f, err := h.excelSvc.BuildImportTemplate()
	if err != nil {
		response.Fail(c, err)
		return
	}
	defer f.Close()

	writeExcelResponse(c, f, "用户导入模板.xlsx")
}

// Import 批量上传 Excel 导入用户
// @Summary 批量导入用户 Excel
// @Tags 用户管理
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true ".xlsx 文件"
// @Success 200 {object} response.Body{data=dto.UserImportResp}
// @Router /api/v1/users/import [post]
func (h *UserHandler) Import(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errcode.ErrInvalidExcel.WithMessage("请通过表单字段 file 上传 .xlsx 文件"))
		return
	}
	src, err := fh.Open()
	if err != nil {
		response.Fail(c, errcode.ErrInvalidExcel.WithMessage("读取上传文件失败"))
		return
	}
	defer src.Close()

	resp, err := h.excelSvc.ImportUsers(c.Request.Context(), fh.Filename, src)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

func writeExcelResponse(c *gin.Context, f *excelize.File, filename string) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		response.Fail(c, errcode.ErrInternalServer.Wrap(err))
		return
	}
	encoded := url.PathEscape(filename)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="export.xlsx"; filename*=UTF-8''%s`, encoded))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}
