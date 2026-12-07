package errcode

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 携带业务错误码与对应 HTTP 状态码的领域错误
type AppError struct {
	Code     int    `json:"code"`
	HTTPCode int    `json:"-"`
	Message  string `json:"message"`
	Cause    error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

// WithMessage 拷贝错误并附加更具体的可读提示
func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{
		Code:     e.Code,
		HTTPCode: e.HTTPCode,
		Message:  msg,
		Cause:    e.Cause,
	}
}

// WithMessagef 拷贝错误并格式化消息
func (e *AppError) WithMessagef(format string, args ...any) *AppError {
	return e.WithMessage(fmt.Sprintf(format, args...))
}

// Wrap 包装底层 cause（不会直接暴露给客户端）
func (e *AppError) Wrap(err error) *AppError {
	return &AppError{
		Code:     e.Code,
		HTTPCode: e.HTTPCode,
		Message:  e.Message,
		Cause:    err,
	}
}

// Is 支持 errors.Is 按业务码比较
func (e *AppError) Is(target error) bool {
	var t *AppError
	if errors.As(target, &t) {
		return e.Code == t.Code
	}
	return false
}

// AsAppError 将任意 error 转换为 *AppError；非 AppError 统一映射为 InternalError
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return ErrInternalServer.Wrap(err)
}

// 全局错误码定义（严格对应 docs/SPEC.md 5.2 节）
var (
	// 通用类 (10xxx)
	ErrInvalidParam   = &AppError{Code: 10001, HTTPCode: http.StatusBadRequest, Message: "参数校验失败"}
	ErrNotFound       = &AppError{Code: 10002, HTTPCode: http.StatusNotFound, Message: "资源不存在"}
	ErrConflict       = &AppError{Code: 10003, HTTPCode: http.StatusConflict, Message: "数据冲突"}
	ErrInternalServer = &AppError{Code: 10500, HTTPCode: http.StatusInternalServerError, Message: "服务器内部错误"}

	// 认证与鉴权类 (20xxx)
	ErrInvalidCredentials = &AppError{Code: 20001, HTTPCode: http.StatusUnauthorized, Message: "用户名或密码错误"}
	ErrUnauthorized       = &AppError{Code: 20002, HTTPCode: http.StatusUnauthorized, Message: "未登录或令牌已失效"}
	ErrAccountDisabled    = &AppError{Code: 20003, HTTPCode: http.StatusForbidden, Message: "账号已被禁用"}
	ErrForbidden          = &AppError{Code: 20004, HTTPCode: http.StatusForbidden, Message: "无权访问该接口"}
	ErrInvalidRefreshTok  = &AppError{Code: 20005, HTTPCode: http.StatusUnauthorized, Message: "刷新令牌无效或已过期"}

	// 用户管理类 (30xxx)
	ErrUsernameExists  = &AppError{Code: 30001, HTTPCode: http.StatusConflict, Message: "用户名已存在"}
	ErrProtectedUser   = &AppError{Code: 30002, HTTPCode: http.StatusBadRequest, Message: "禁止操作受保护账号"}
	ErrWrongOldPwd     = &AppError{Code: 30003, HTTPCode: http.StatusBadRequest, Message: "原密码不正确"}

	// 角色与菜单类 (40xxx)
	ErrRoleCodeExists  = &AppError{Code: 40001, HTTPCode: http.StatusConflict, Message: "角色编码已存在"}
	ErrRoleInUse       = &AppError{Code: 40002, HTTPCode: http.StatusBadRequest, Message: "角色仍有关联用户或为受保护角色，不可删除"}
	ErrMenuHasChildren = &AppError{Code: 40003, HTTPCode: http.StatusBadRequest, Message: "菜单存在子节点，不可删除"}

	// 字典、文件与 Excel 类 (50xxx)
	ErrDictDuplicate   = &AppError{Code: 50001, HTTPCode: http.StatusConflict, Message: "字典编码或键值重复"}
	ErrInvalidFile     = &AppError{Code: 50002, HTTPCode: http.StatusBadRequest, Message: "文件不合法或超过大小限制"}
	ErrInvalidExcel    = &AppError{Code: 50003, HTTPCode: http.StatusBadRequest, Message: "Excel 文件格式或内容错误"}
	ErrDictTypeHasItem = &AppError{Code: 50004, HTTPCode: http.StatusBadRequest, Message: "字典类型下存在字典项，不可删除"}

	// 定时任务与通知公告类 (60xxx)
	ErrInvalidCronExpr     = &AppError{Code: 60001, HTTPCode: http.StatusBadRequest, Message: "Cron 表达式无效"}
	ErrUnknownJobHandler   = &AppError{Code: 60002, HTTPCode: http.StatusBadRequest, Message: "未知的定时任务处理器"}
	ErrInvalidNoticeStatus = &AppError{Code: 60003, HTTPCode: http.StatusBadRequest, Message: "当前公告状态不允许该操作"}
)
