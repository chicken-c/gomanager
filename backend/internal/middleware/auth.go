package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/jwt"
	"github.com/gomanager/gomanager/pkg/response"
)

const (
	ContextKeyUserID   = "auth_user_id"
	ContextKeyUsername = "auth_username"
	ContextKeyClaims   = "auth_claims"
)

// TokenBlacklistChecker 校验令牌是否已在 Redis 黑名单中
type TokenBlacklistChecker interface {
	IsTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

// JWTAuth 解析并校验 Access Token，同时检查登出/密码修改黑名单
func JWTAuth(jwtMgr *jwt.Manager, checker TokenBlacklistChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.AbortFail(c, errcode.ErrUnauthorized)
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.AbortFail(c, errcode.ErrUnauthorized)
			return
		}

		claims, err := jwtMgr.Parse(strings.TrimSpace(parts[1]), jwt.TokenTypeAccess)
		if err != nil {
			response.AbortFail(c, errcode.ErrUnauthorized)
			return
		}

		if checker != nil {
			blacklisted, err := checker.IsTokenBlacklisted(c.Request.Context(), claims.ID)
			if err != nil || blacklisted {
				response.AbortFail(c, errcode.ErrUnauthorized)
				return
			}
		}

		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUsername, claims.Username)
		c.Set(ContextKeyClaims, claims)
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) uint64 {
	if v, ok := c.Get(ContextKeyUserID); ok {
		if id, ok := v.(uint64); ok {
			return id
		}
	}
	return 0
}

func CurrentUsername(c *gin.Context) string {
	if v, ok := c.Get(ContextKeyUsername); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func CurrentClaims(c *gin.Context) *jwt.Claims {
	if v, ok := c.Get(ContextKeyClaims); ok {
		if claims, ok := v.(*jwt.Claims); ok {
			return claims
		}
	}
	return nil
}
