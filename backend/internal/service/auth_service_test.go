package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
	"github.com/gomanager/gomanager/pkg/jwt"
)

// --- Mock Repositories for Auth & User Service Unit Tests ---

type mockUserRepo struct {
	byID       map[uint64]*model.SysUser
	byUsername map[string]*model.SysUser
	nextID     uint64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		byID:       make(map[uint64]*model.SysUser),
		byUsername: make(map[string]*model.SysUser),
		nextID:     10,
	}
}

func (m *mockUserRepo) seed(u *model.SysUser) {
	cp := *u
	m.byID[cp.ID] = &cp
	m.byUsername[cp.Username] = &cp
}

func (m *mockUserRepo) List(_ context.Context, _ dto.UserQuery) ([]model.SysUser, int64, error) {
	list := make([]model.SysUser, 0, len(m.byID))
	for _, u := range m.byID {
		list = append(list, *u)
	}
	return list, int64(len(list)), nil
}

func (m *mockUserRepo) ListAllForExport(ctx context.Context, q dto.UserQuery) ([]model.SysUser, error) {
	list, _, err := m.List(ctx, q)
	return list, err
}

func (m *mockUserRepo) GetByID(_ context.Context, id uint64) (*model.SysUser, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (*model.SysUser, error) {
	u, ok := m.byUsername[username]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) ExistsByUsername(_ context.Context, username string, excludeID uint64) (bool, error) {
	u, ok := m.byUsername[username]
	return ok && u.ID != excludeID, nil
}

func (m *mockUserRepo) CreateWithRoles(_ context.Context, user *model.SysUser, _ []uint64) error {
	m.nextID++
	user.ID = m.nextID
	m.seed(user)
	return nil
}

func (m *mockUserRepo) UpdateWithRoles(_ context.Context, user *model.SysUser, _ []uint64, _ bool) error {
	m.seed(user)
	return nil
}

func (m *mockUserRepo) UpdateStatus(_ context.Context, id uint64, status int8) error {
	if u, ok := m.byID[id]; ok {
		u.Status = status
	}
	return nil
}

func (m *mockUserRepo) UpdatePassword(_ context.Context, id uint64, passwordHash string) error {
	if u, ok := m.byID[id]; ok {
		u.PasswordHash = passwordHash
	}
	return nil
}

func (m *mockUserRepo) UpdateLoginInfo(_ context.Context, id uint64, ip string, loginAt time.Time) error {
	if u, ok := m.byID[id]; ok {
		u.LastLoginIP = ip
		u.LastLoginAt = &loginAt
	}
	return nil
}

func (m *mockUserRepo) ReplaceRoles(_ context.Context, _ uint64, _ []uint64) error { return nil }

func (m *mockUserRepo) SoftDelete(_ context.Context, id uint64, _ string) error {
	if u, ok := m.byID[id]; ok {
		delete(m.byUsername, u.Username)
		delete(m.byID, id)
	}
	return nil
}

type mockMenuRepo struct {
	roles map[uint64][]model.SysRole
	menus map[uint64][]model.SysMenu
}

func (m *mockMenuRepo) List(context.Context, dto.MenuQuery) ([]model.SysMenu, error) { return nil, nil }
func (m *mockMenuRepo) ListAllEnabled(context.Context) ([]model.SysMenu, error)      { return nil, nil }
func (m *mockMenuRepo) ListByUserID(_ context.Context, uid uint64) ([]model.SysMenu, error) {
	return m.menus[uid], nil
}
func (m *mockMenuRepo) GetUserRoles(_ context.Context, uid uint64) ([]model.SysRole, error) {
	return m.roles[uid], nil
}
func (m *mockMenuRepo) GetByID(context.Context, uint64) (*model.SysMenu, error)    { return nil, gorm.ErrRecordNotFound }
func (m *mockMenuRepo) CountChildren(context.Context, uint64) (int64, error)       { return 0, nil }
func (m *mockMenuRepo) FindByIDs(context.Context, []uint64) ([]model.SysMenu, error) { return nil, nil }
func (m *mockMenuRepo) Create(context.Context, *model.SysMenu) error               { return nil }
func (m *mockMenuRepo) Update(context.Context, *model.SysMenu) error               { return nil }
func (m *mockMenuRepo) SoftDelete(context.Context, uint64) error                   { return nil }

func TestAuthService_LoginRefreshLogoutFlow(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepo()
	hash, err := bcrypt.GenerateFromPassword([]byte("Pass@123"), bcrypt.MinCost)
	require.NoError(t, err)

	userRepo.seed(&model.SysUser{
		SoftDeleteModel: model.SoftDeleteModel{ID: 1},
		Username:        "admin",
		PasswordHash:    string(hash),
		Nickname:        "管理员",
		Status:          1,
		Roles:           []model.SysRole{{Code: model.RoleCodeSuperAdmin, Name: "超管"}},
	})
	userRepo.seed(&model.SysUser{
		SoftDeleteModel: model.SoftDeleteModel{ID: 2},
		Username:        "locked",
		PasswordHash:    string(hash),
		Status:          0,
	})

	menuRepo := &mockMenuRepo{
		roles: map[uint64][]model.SysRole{
			1: {{Code: model.RoleCodeSuperAdmin}},
		},
	}
	memCache := cache.NewMemoryCache()
	jwtMgr := jwt.NewManager("test-secret-key-at-least-32-bytes!", "gomanager", time.Hour, 24*time.Hour)
	svc := NewAuthService(userRepo, menuRepo, memCache, jwtMgr)

	// 1. 密码错误统一返回 20001
	_, err = svc.Login(ctx, dto.LoginReq{Username: "admin", Password: "wrong"}, "127.0.0.1")
	assert.True(t, errors.Is(err, errcode.ErrInvalidCredentials))

	// 2. 不存在用户统一返回 20001
	_, err = svc.Login(ctx, dto.LoginReq{Username: "ghost", Password: "Pass@123"}, "127.0.0.1")
	assert.True(t, errors.Is(err, errcode.ErrInvalidCredentials))

	// 3. 禁用账号拦截返回 20003
	_, err = svc.Login(ctx, dto.LoginReq{Username: "locked", Password: "Pass@123"}, "127.0.0.1")
	assert.True(t, errors.Is(err, errcode.ErrAccountDisabled))

	// 4. 正常登录，超管拿到 *:*:* 权限
	loginResp, err := svc.Login(ctx, dto.LoginReq{Username: "admin", Password: "Pass@123"}, "10.0.0.1")
	require.NoError(t, err)
	assert.Contains(t, loginResp.User.Permissions, SuperAdminWildcardPerm)

	// 5. Refresh 轮换成功，且旧 Refresh Token 被拉黑不能复用
	refreshed, err := svc.Refresh(ctx, dto.RefreshTokenReq{RefreshToken: loginResp.RefreshToken})
	require.NoError(t, err)
	assert.NotEqual(t, loginResp.RefreshToken, refreshed.RefreshToken)

	_, err = svc.Refresh(ctx, dto.RefreshTokenReq{RefreshToken: loginResp.RefreshToken})
	assert.True(t, errors.Is(err, errcode.ErrInvalidRefreshTok))

	// 6. 登出后 Access Token 进入黑名单
	claims, err := jwtMgr.Parse(refreshed.AccessToken, jwt.TokenTypeAccess)
	require.NoError(t, err)
	require.NoError(t, svc.Logout(ctx, claims, dto.LogoutReq{RefreshToken: refreshed.RefreshToken}))

	blacklisted, err := svc.IsTokenBlacklisted(ctx, claims.ID)
	require.NoError(t, err)
	assert.True(t, blacklisted)

	// 被登出一并拉黑的 Refresh Token 也失效
	_, err = svc.Refresh(ctx, dto.RefreshTokenReq{RefreshToken: refreshed.RefreshToken})
	assert.True(t, errors.Is(err, errcode.ErrInvalidRefreshTok))
}
