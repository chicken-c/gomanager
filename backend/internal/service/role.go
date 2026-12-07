package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

var roleCodeRegexp = regexp.MustCompile(`^[a-zA-Z0-9_]{2,64}$`)

// RoleService 角色与权限分配业务接口
type RoleService interface {
	List(ctx context.Context, q dto.RoleQuery) ([]dto.RoleResp, int64, error)
	ListAllEnabled(ctx context.Context) ([]dto.RoleBrief, error)
	Create(ctx context.Context, req dto.CreateRoleReq) (uint64, error)
	Update(ctx context.Context, id uint64, req dto.UpdateRoleReq) error
	Delete(ctx context.Context, id uint64) error
	GetMenuIDs(ctx context.Context, id uint64) ([]uint64, error)
	AssignMenus(ctx context.Context, id uint64, req dto.AssignRoleMenusReq) error
}

type roleService struct {
	roleRepo repository.RoleRepository
	menuRepo repository.MenuRepository
	cache    cache.Cache
}

func NewRoleService(roleRepo repository.RoleRepository, menuRepo repository.MenuRepository, c cache.Cache) RoleService {
	return &roleService{
		roleRepo: roleRepo,
		menuRepo: menuRepo,
		cache:    c,
	}
}

func (s *roleService) List(ctx context.Context, q dto.RoleQuery) ([]dto.RoleResp, int64, error) {
	roles, total, err := s.roleRepo.List(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.RoleResp, 0, len(roles))
	for _, r := range roles {
		res = append(res, dto.RoleResp{
			ID:        r.ID,
			Code:      r.Code,
			Name:      r.Name,
			Status:    r.Status,
			Sort:      r.Sort,
			Remark:    r.Remark,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		})
	}
	return res, total, nil
}

func (s *roleService) ListAllEnabled(ctx context.Context) ([]dto.RoleBrief, error) {
	roles, err := s.roleRepo.ListAllEnabled(ctx)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.RoleBrief, 0, len(roles))
	for _, r := range roles {
		res = append(res, dto.RoleBrief{ID: r.ID, Code: r.Code, Name: r.Name})
	}
	return res, nil
}

func (s *roleService) Create(ctx context.Context, req dto.CreateRoleReq) (uint64, error) {
	req.Code = strings.TrimSpace(req.Code)
	if !roleCodeRegexp.MatchString(req.Code) {
		return 0, errcode.ErrInvalidParam.WithMessage("角色编码仅允许 2-64 位字母、数字或下划线")
	}

	exists, err := s.roleRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return 0, errcode.ErrRoleCodeExists
	}

	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}

	role := &model.SysRole{
		Code:   req.Code,
		Name:   strings.TrimSpace(req.Name),
		Status: status,
		Sort:   req.Sort,
		Remark: strings.TrimSpace(req.Remark),
	}
	if err := s.roleRepo.Create(ctx, role); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	return role.ID, nil
}

func (s *roleService) Update(ctx context.Context, id uint64, req dto.UpdateRoleReq) error {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	req.Code = strings.TrimSpace(req.Code)
	if !roleCodeRegexp.MatchString(req.Code) {
		return errcode.ErrInvalidParam.WithMessage("角色编码仅允许 2-64 位字母、数字或下划线")
	}
	if role.Code == model.RoleCodeSuperAdmin {
		if req.Code != model.RoleCodeSuperAdmin || (req.Status != nil && *req.Status == 0) {
			return errcode.ErrRoleInUse.WithMessage("内置超级管理员角色不可禁用或修改编码")
		}
	}

	exists, err := s.roleRepo.ExistsByCode(ctx, req.Code, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return errcode.ErrRoleCodeExists
	}

	role.Code = req.Code
	role.Name = strings.TrimSpace(req.Name)
	role.Sort = req.Sort
	role.Remark = strings.TrimSpace(req.Remark)
	if req.Status != nil {
		role.Status = *req.Status
	}

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateRoleUsersCache(ctx, id)
	return nil
}

func (s *roleService) Delete(ctx context.Context, id uint64) error {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if role.Code == model.RoleCodeSuperAdmin {
		return errcode.ErrRoleInUse.WithMessage("内置超级管理员角色不可删除")
	}

	boundUsers, err := s.roleRepo.CountBoundUsers(ctx, id)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if boundUsers > 0 {
		return errcode.ErrRoleInUse
	}

	archivedCode := fmt.Sprintf("%s#del#%d", role.Code, time.Now().UnixNano())
	if len(archivedCode) > 64 {
		archivedCode = archivedCode[len(archivedCode)-64:]
	}
	if err := s.roleRepo.SoftDelete(ctx, id, archivedCode); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *roleService) GetMenuIDs(ctx context.Context, id uint64) ([]uint64, error) {
	if _, err := s.roleRepo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrNotFound
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	ids, err := s.roleRepo.GetMenuIDs(ctx, id)
	if err != nil {
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	if ids == nil {
		ids = []uint64{}
	}
	return ids, nil
}

func (s *roleService) AssignMenus(ctx context.Context, id uint64, req dto.AssignRoleMenusReq) error {
	if _, err := s.roleRepo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	menuIDs := dedupUint64(req.MenuIDs)
	if len(menuIDs) > 0 {
		menus, err := s.menuRepo.FindByIDs(ctx, menuIDs)
		if err != nil {
			return errcode.ErrInternalServer.Wrap(err)
		}
		if len(menus) != len(menuIDs) {
			return errcode.ErrNotFound.WithMessage("包含不存在的菜单权限 ID")
		}
	}

	if err := s.roleRepo.ReplaceMenus(ctx, id, menuIDs); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateRoleUsersCache(ctx, id)
	return nil
}

func (s *roleService) invalidateRoleUsersCache(ctx context.Context, roleID uint64) {
	if s.cache == nil {
		return
	}
	userIDs, err := s.roleRepo.GetUserIDsByRoleID(ctx, roleID)
	if err != nil || len(userIDs) == 0 {
		return
	}
	keys := make([]string, 0, len(userIDs))
	for _, uid := range userIDs {
		keys = append(keys, cache.RBACPermsKey(uid))
	}
	_ = s.cache.Del(ctx, keys...)
}
