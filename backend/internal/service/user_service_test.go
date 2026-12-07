package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

type mockRoleRepo struct {
	roles map[uint64]model.SysRole
}

func (m *mockRoleRepo) List(context.Context, dto.RoleQuery) ([]model.SysRole, int64, error) {
	return nil, 0, nil
}
func (m *mockRoleRepo) ListAllEnabled(context.Context) ([]model.SysRole, error) { return nil, nil }
func (m *mockRoleRepo) GetByID(_ context.Context, id uint64) (*model.SysRole, error) {
	r, ok := m.roles[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return &r, nil
}
func (m *mockRoleRepo) GetByCode(context.Context, string) (*model.SysRole, error) {
	return nil, gorm.ErrRecordNotFound
}
func (m *mockRoleRepo) FindByIDs(_ context.Context, ids []uint64) ([]model.SysRole, error) {
	out := make([]model.SysRole, 0, len(ids))
	for _, id := range ids {
		if r, ok := m.roles[id]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *mockRoleRepo) FindByCodes(context.Context, []string) ([]model.SysRole, error) { return nil, nil }
func (m *mockRoleRepo) ExistsByCode(context.Context, string, uint64) (bool, error)     { return false, nil }
func (m *mockRoleRepo) Create(context.Context, *model.SysRole) error                   { return nil }
func (m *mockRoleRepo) Update(context.Context, *model.SysRole) error                   { return nil }
func (m *mockRoleRepo) SoftDelete(context.Context, uint64, string) error               { return nil }
func (m *mockRoleRepo) CountBoundUsers(context.Context, uint64) (int64, error)         { return 0, nil }
func (m *mockRoleRepo) GetMenuIDs(context.Context, uint64) ([]uint64, error)           { return nil, nil }
func (m *mockRoleRepo) ReplaceMenus(context.Context, uint64, []uint64) error           { return nil }
func (m *mockRoleRepo) GetUserIDsByRoleID(context.Context, uint64) ([]uint64, error)   { return nil, nil }

func TestUserService_BusinessRulesAndCacheInvalidation(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepo()
	userRepo.seed(&model.SysUser{
		SoftDeleteModel: model.SoftDeleteModel{ID: 1},
		Username:        "admin",
		Status:          1,
	})
	userRepo.seed(&model.SysUser{
		SoftDeleteModel: model.SoftDeleteModel{ID: 5},
		Username:        "bob",
		Status:          1,
	})

	roleRepo := &mockRoleRepo{
		roles: map[uint64]model.SysRole{
			2: {SoftDeleteModel: model.SoftDeleteModel{ID: 2}, Code: "operator", Name: "操作员"},
		},
	}
	memCache := cache.NewMemoryCache()
	svc := NewUserService(userRepo, roleRepo, memCache)

	// 1. 用户名冲突返回 30001
	_, err := svc.Create(ctx, dto.CreateUserReq{Username: "bob", Password: "Password@1"})
	assert.True(t, errors.Is(err, errcode.ErrUsernameExists))

	// 2. 保护超级管理员不被删除或禁用 (30002)
	err = svc.Delete(ctx, 1, 99)
	assert.True(t, errors.Is(err, errcode.ErrProtectedUser))

	err = svc.UpdateStatus(ctx, 1, 0, 99)
	assert.True(t, errors.Is(err, errcode.ErrProtectedUser))

	// 3. 禁止用户删除自己 (30002)
	err = svc.Delete(ctx, 5, 5)
	assert.True(t, errors.Is(err, errcode.ErrProtectedUser))

	// 4. 分配不存在的角色返回 10002
	err = svc.AssignRoles(ctx, 5, dto.AssignRolesReq{RoleIDs: []uint64{999}})
	assert.True(t, errors.Is(err, errcode.ErrNotFound))

	// 5. 分配合法角色后自动失效该用户的 Redis 权限缓存
	permKey := cache.RBACPermsKey(5)
	require.NoError(t, memCache.Set(ctx, permKey, `["sys:user:list"]`, time.Minute))
	exists, _ := memCache.Exists(ctx, permKey)
	require.True(t, exists)

	require.NoError(t, svc.AssignRoles(ctx, 5, dto.AssignRolesReq{RoleIDs: []uint64{2}}))
	exists, _ = memCache.Exists(ctx, permKey)
	assert.False(t, exists, "user permission cache must be invalidated after role assignment")
}
