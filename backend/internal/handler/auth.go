package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/middleware"
	"github.com/gomanager/gomanager/internal/service"
	"github.com/gomanager/gomanager/pkg/response"
	"github.com/gomanager/gomanager/pkg/validator"
)

type AuthHandler struct {
	authSvc service.AuthService
}

func NewAuthHandler(authSvc service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// Login 账密登录
// @Summary 用户登录
// @Tags 认证管理
// @Accept json
// @Produce json
// @Param body body dto.LoginReq true "登录参数"
// @Success 200 {object} response.Body{data=dto.LoginResp}
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}

	resp, err := h.authSvc.Login(c.Request.Context(), req, c.ClientIP())
	if err != nil {
		response.Fail(c, err)
		return
	}
	// 将登录用户名写入上下文供审计日志记录
	c.Set(middleware.ContextKeyUserID, resp.User.ID)
	c.Set(middleware.ContextKeyUsername, resp.User.Username)
	response.OK(c, resp)
}

// Refresh 刷新令牌对
// @Summary 刷新令牌
// @Tags 认证管理
// @Accept json
// @Produce json
// @Param body body dto.RefreshTokenReq true "刷新令牌参数"
// @Success 200 {object} response.Body{data=dto.TokenResp}
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}

	resp, err := h.authSvc.Refresh(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// Logout 登出并拉黑令牌
// @Summary 用户登出
// @Tags 认证管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.LogoutReq false "可选传入 refresh_token 一并吊销"
// @Success 200 {object} response.Body
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutReq
	_ = c.ShouldBindJSON(&req)

	if err := h.authSvc.Logout(c.Request.Context(), middleware.CurrentClaims(c), req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"logged_out": true})
}

// Me 获取当前登录用户信息
// @Summary 获取当前用户信息
// @Tags 认证管理
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Body{data=dto.CurrentUserResp}
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	resp, err := h.authSvc.GetCurrentUser(c.Request.Context(), middleware.CurrentUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// ChangePassword 修改本人密码
// @Summary 修改本人密码
// @Tags 认证管理
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.ChangePasswordReq true "密码修改参数"
// @Success 200 {object} response.Body
// @Router /api/v1/auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, validator.TranslateError(err))
		return
	}
	if err := h.authSvc.ChangePassword(c.Request.Context(), middleware.CurrentUserID(c), middleware.CurrentClaims(c), req); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"updated": true})
}
