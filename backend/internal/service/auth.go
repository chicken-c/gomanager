package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/jwt"
)

const (
	SuperAdminWildcardPerm = "*:*:*"
	rbacPermsCacheTTL      = 15 * time.Minute
)

// AuthService 认证、双令牌管理与权限聚合接口
type AuthService interface {
	Login(ctx context.Context, req dto.LoginReq, clientIP string) (*dto.LoginResp, error)
	Refresh(ctx context.Context, req dto.RefreshTokenReq) (*dto.TokenResp, error)
	Logout(ctx context.Context, accessClaims *jwt.Claims, req dto.LogoutReq) error
	GetCurrentUser(ctx context.Context, userID uint64) (*dto.CurrentUserResp, error)
	ChangePassword(ctx context.Context, userID uint64, accessClaims *jwt.Claims, req dto.ChangePasswordReq) error
	GetUserPermissions(ctx context.Context, userID uint64) ([]string, error)
	IsTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

type authService struct {
	userRepo repository.UserRepository
	menuRepo repository.MenuRepository
	cache    cache.Cache
	jwtMgr   *jwt.Manager
}

func NewAuthService(
	userRepo repository.UserRepository,
	menuRepo repository.MenuRepository,
	c cache.Cache,
	jwtMgr *jwt.Manager,
) AuthService {
	return &authService{
		userRepo: userRepo,
		menuRepo: menuRepo,
		cache:    c,
		jwtMgr:   jwtMgr,
	}
}

func (s *authService) Login(ctx context.Context, req dto.LoginReq, clientIP string) (*dto.LoginResp, error) {
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrInvalidCredentials
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errcode.ErrInvalidCredentials
	}

	if user.Status == 0 {
		return nil, errcode.ErrAccountDisabled
	}

	pair, err := s.jwtMgr.GeneratePair(user.ID, user.Username)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	now := time.Now()
	_ = s.userRepo.UpdateLoginInfo(ctx, user.ID, clientIP, now)
	user.LastLoginAt = &now
	user.LastLoginIP = clientIP

	perms, err := s.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResp{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresAt:    pair.ExpiresAt,
		ExpiresIn:    pair.ExpiresIn,
		User:         buildCurrentUserResp(user, perms),
	}, nil
}

func (s *authService) Refresh(ctx context.Context, req dto.RefreshTokenReq) (*dto.TokenResp, error) {
	claims, err := s.jwtMgr.Parse(req.RefreshToken, jwt.TokenTypeRefresh)
	if err != nil {
		return nil, errcode.ErrInvalidRefreshTok
	}

	blacklisted, err := s.IsTokenBlacklisted(ctx, claims.ID)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	if blacklisted {
		return nil, errcode.ErrInvalidRefreshTok
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrInvalidRefreshTok
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	if user.Status == 0 {
		return nil, errcode.ErrAccountDisabled
	}

	// 令牌轮换：旧 refresh_token 立即加入黑名单，防止重放攻击
	if err := s.blacklistToken(ctx, claims); err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	pair, err := s.jwtMgr.GeneratePair(user.ID, user.Username)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	return &dto.TokenResp{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresAt:    pair.ExpiresAt,
		ExpiresIn:    pair.ExpiresIn,
	}, nil
}

func (s *authService) Logout(ctx context.Context, accessClaims *jwt.Claims, req dto.LogoutReq) error {
	if accessClaims != nil {
		if err := s.blacklistToken(ctx, accessClaims); err != nil {
			return errcode.ErrInternalServer.Wrap(err)
		}
	}
	if req.RefreshToken != "" {
		if refreshClaims, err := s.jwtMgr.Parse(req.RefreshToken, jwt.TokenTypeRefresh); err == nil {
			_ = s.blacklistToken(ctx, refreshClaims)
		}
	}
	return nil
}

func (s *authService) GetCurrentUser(ctx context.Context, userID uint64) (*dto.CurrentUserResp, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrUnauthorized
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	if user.Status == 0 {
		return nil, errcode.ErrAccountDisabled
	}

	perms, err := s.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := buildCurrentUserResp(user, perms)
	return &resp, nil
}

func (s *authService) ChangePassword(ctx context.Context, userID uint64, accessClaims *jwt.Claims, req dto.ChangePasswordReq) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return errcode.ErrWrongOldPwd
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.userRepo.UpdatePassword(ctx, userID, string(hashed)); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}

	// 修改密码后强制吊销当前 Access Token
	if accessClaims != nil {
		_ = s.blacklistToken(ctx, accessClaims)
	}
	return nil
}

func (s *authService) GetUserPermissions(ctx context.Context, userID uint64) ([]string, error) {
	key := cache.RBACPermsKey(userID)
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, key); err == nil {
			var cached []string
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return cached, nil
			}
		} else if !errors.Is(err, cache.ErrCacheMiss) {
			// 缓存异常时降级回源数据库，不阻断业务
		}
	}

	roles, err := s.menuRepo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}

	var perms []string
	for _, r := range roles {
		if r.Code == model.RoleCodeSuperAdmin {
			perms = []string{SuperAdminWildcardPerm}
			break
		}
	}

	if len(perms) == 0 {
		menus, err := s.menuRepo.ListByUserID(ctx, userID)
		if err != nil {
			return nil, errcode.ErrInternalServer.Wrap(err)
		}
		seen := make(map[string]struct{}, len(menus))
		perms = make([]string, 0, len(menus))
		for _, m := range menus {
			if m.Perms == "" {
				continue
			}
			if _, ok := seen[m.Perms]; !ok {
				seen[m.Perms] = struct{}{}
				perms = append(perms, m.Perms)
			}
		}
	}

	if s.cache != nil {
		if b, err := json.Marshal(perms); err == nil {
			_ = s.cache.Set(ctx, key, string(b), rbacPermsCacheTTL)
		}
	}
	return perms, nil
}

func (s *authService) IsTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	if s.cache == nil || jti == "" {
		return false, nil
	}
	return s.cache.Exists(ctx, cache.AuthBlacklistKey(jti))
}

func (s *authService) blacklistToken(ctx context.Context, claims *jwt.Claims) error {
	if s.cache == nil || claims == nil || claims.ID == "" {
		return nil
	}
	ttl := jwt.RemainingTTL(claims)
	if ttl <= 0 {
		return nil
	}
	return s.cache.Set(ctx, cache.AuthBlacklistKey(claims.ID), "1", ttl)
}

func buildCurrentUserResp(u *model.SysUser, perms []string) dto.CurrentUserResp {
	roles := make([]dto.RoleBrief, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, dto.RoleBrief{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		})
	}
	if perms == nil {
		perms = []string{}
	}
	return dto.CurrentUserResp{
		ID:          u.ID,
		Username:    u.Username,
		Nickname:    u.Nickname,
		Email:       u.Email,
		Phone:       u.Phone,
		Avatar:      u.Avatar,
		Status:      u.Status,
		LastLoginAt: u.LastLoginAt,
		LastLoginIP: u.LastLoginIP,
		Roles:       roles,
		Permissions: perms,
	}
}
