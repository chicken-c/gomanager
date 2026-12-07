package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/response"
)

const wildcardPermission = "*:*:*"

// PermissionProvider 提供用户权限码列表（带缓存）
type PermissionProvider interface {
	GetUserPermissions(ctx context.Context, userID uint64) ([]string, error)
}

// RequirePerm RBAC 接口级权限码鉴权中间件
func RequirePerm(provider PermissionProvider, permCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := CurrentUserID(c)
		if userID == 0 {
			response.AbortFail(c, errcode.ErrUnauthorized)
			return
		}

		perms, err := provider.GetUserPermissions(c.Request.Context(), userID)
		if err != nil {
			response.AbortFail(c, errcode.ErrInternalServer.Wrap(err))
			return
		}

		for _, p := range perms {
			if p == wildcardPermission || p == permCode {
				c.Next()
				return
			}
		}

		response.AbortFail(c, errcode.ErrForbidden)
	}
}
