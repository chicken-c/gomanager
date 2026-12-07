package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/logger"
)

const (
	ContextKeyBizCode  = "biz_code"
	ContextKeyErrorMsg = "error_msg"
)

// Body 统一 HTTP JSON 响应体
type Body struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	TraceID string `json:"trace_id"`
}

// PageData 统一分页响应结构
type PageData struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// OK 成功响应
func OK(c *gin.Context, data any) {
	c.Set(ContextKeyBizCode, 0)
	c.JSON(http.StatusOK, Body{
		Code:    0,
		Message: "ok",
		Data:    data,
		TraceID: logger.TraceIDFromContext(c.Request.Context()),
	})
}

// OKPage 分页成功响应
func OKPage(c *gin.Context, list any, total int64, page, pageSize int) {
	OK(c, PageData{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// Fail 根据 error 自动映射 HTTP 状态码与业务错误码
func Fail(c *gin.Context, err error) {
	appErr := errcode.AsAppError(err)
	c.Set(ContextKeyBizCode, appErr.Code)
	c.Set(ContextKeyErrorMsg, appErr.Message)
	c.JSON(appErr.HTTPCode, Body{
		Code:    appErr.Code,
		Message: appErr.Message,
		Data:    nil,
		TraceID: logger.TraceIDFromContext(c.Request.Context()),
	})
}

// AbortFail 在中间件中中断请求并返回标准失败体
func AbortFail(c *gin.Context, err error) {
	appErr := errcode.AsAppError(err)
	c.Set(ContextKeyBizCode, appErr.Code)
	c.Set(ContextKeyErrorMsg, appErr.Message)
	c.AbortWithStatusJSON(appErr.HTTPCode, Body{
		Code:    appErr.Code,
		Message: appErr.Message,
		Data:    nil,
		TraceID: logger.TraceIDFromContext(c.Request.Context()),
	})
}
