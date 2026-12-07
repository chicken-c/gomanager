package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
	"github.com/gomanager/gomanager/internal/repository"
	"github.com/gomanager/gomanager/pkg/cache"
	"github.com/gomanager/gomanager/pkg/errcode"
)

var usernameRegexp = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

// UserService 用户管理业务接口
type UserService interface {
	List(ctx context.Context, q dto.UserQuery) ([]dto.UserResp, int64, error)
	GetByID(ctx context.Context, id uint64) (*dto.UserResp, error)
	Create(ctx context.Context, req dto.CreateUserReq) (uint64, error)
	Update(ctx context.Context, id uint64, req dto.UpdateUserReq, operatorID uint64) error
	Delete(ctx context.Context, id uint64, operatorID uint64) error
	UpdateStatus(ctx context.Context, id uint64, status int8, operatorID uint64) error
	ResetPassword(ctx context.Context, id uint64, req dto.ResetPasswordReq) error
	AssignRoles(ctx context.Context, id uint64, req dto.AssignRolesReq) error
}

type userService struct {
	userRepo repository.UserRepository
	roleRepo repository.RoleRepository
	cache    cache.Cache
}

func NewUserService(userRepo repository.UserRepository, roleRepo repository.RoleRepository, c cache.Cache) UserService {
	return &userService{
		userRepo: userRepo,
		roleRepo: roleRepo,
		cache:    c,
	}
}

func (s *userService) List(ctx context.Context, q dto.UserQuery) ([]dto.UserResp, int64, error) {
	users, total, err := s.userRepo.List(ctx, q)
	if err != nil {
		return nil, 0, errcode.ErrInternalServer.Wrap(err)
	}
	res := make([]dto.UserResp, 0, len(users))
	for i := range users {
		res = append(res, toUserResp(&users[i]))
	}
	return res, total, nil
}

func (s *userService) GetByID(ctx context.Context, id uint64) (*dto.UserResp, error) {
	u, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errcode.ErrNotFound
		}
		return nil, errcode.ErrInternalServer.Wrap(err)
	}
	resp := toUserResp(u)
	return &resp, nil
}

func (s *userService) Create(ctx context.Context, req dto.CreateUserReq) (uint64, error) {
	req.Username = strings.TrimSpace(req.Username)
	if !usernameRegexp.MatchString(req.Username) {
		return 0, errcode.ErrInvalidParam.WithMessage("用户名仅允许 3-32 位字母、数字或下划线")
	}

	exists, err := s.userRepo.ExistsByUsername(ctx, req.Username, 0)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	if exists {
		return 0, errcode.ErrUsernameExists
	}

	roleIDs := dedupUint64(req.RoleIDs)
	if err := s.validateRoleIDs(ctx, roleIDs); err != nil {
		return 0, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}

	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = req.Username
	}

	user := &model.SysUser{
		Username:     req.Username,
		PasswordHash: string(hashed),
		Nickname:     nickname,
		Email:        strings.TrimSpace(req.Email),
		Phone:        strings.TrimSpace(req.Phone),
		Avatar:       strings.TrimSpace(req.Avatar),
		Status:       status,
	}

	if err := s.userRepo.CreateWithRoles(ctx, user, roleIDs); err != nil {
		return 0, errcode.ErrInternalServer.Wrap(err)
	}
	return user.ID, nil
}

func (s *userService) Update(ctx context.Context, id uint64, req dto.UpdateUserReq, operatorID uint64) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	if req.Status != nil && *req.Status == 0 {
		if isProtectedUser(user) || user.ID == operatorID {
			return errcode.ErrProtectedUser
		}
		user.Status = 0
	} else if req.Status != nil {
		user.Status = *req.Status
	}

	user.Nickname = strings.TrimSpace(req.Nickname)
	user.Email = strings.TrimSpace(req.Email)
	user.Phone = strings.TrimSpace(req.Phone)
	user.Avatar = strings.TrimSpace(req.Avatar)

	replaceRoles := req.RoleIDs != nil
	var roleIDs []uint64
	if replaceRoles {
		roleIDs = dedupUint64(req.RoleIDs)
		if err := s.validateRoleIDs(ctx, roleIDs); err != nil {
			return err
		}
	}

	if err := s.userRepo.UpdateWithRoles(ctx, user, roleIDs, replaceRoles); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateUserPermCache(ctx, id)
	return nil
}

func (s *userService) Delete(ctx context.Context, id uint64, operatorID uint64) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if isProtectedUser(user) || user.ID == operatorID {
		return errcode.ErrProtectedUser
	}

	// 归档原 username 后再软删除，确保后续可再次创建同名用户而不触发 uk_username 冲突
	archivedUsername := fmt.Sprintf("%s#del#%d", user.Username, time.Now().UnixNano())
	if len(archivedUsername) > 64 {
		archivedUsername = archivedUsername[len(archivedUsername)-64:]
	}
	if err := s.userRepo.SoftDelete(ctx, id, archivedUsername); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateUserPermCache(ctx, id)
	return nil
}

func (s *userService) UpdateStatus(ctx context.Context, id uint64, status int8, operatorID uint64) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	if status == 0 && (isProtectedUser(user) || user.ID == operatorID) {
		return errcode.ErrProtectedUser
	}
	if err := s.userRepo.UpdateStatus(ctx, id, status); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateUserPermCache(ctx, id)
	return nil
}

func (s *userService) ResetPassword(ctx context.Context, id uint64, req dto.ResetPasswordReq) error {
	if _, err := s.userRepo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if err := s.userRepo.UpdatePassword(ctx, id, string(hashed)); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	return nil
}

func (s *userService) AssignRoles(ctx context.Context, id uint64, req dto.AssignRolesReq) error {
	if _, err := s.userRepo.GetByID(ctx, id); err != nil {
		if repository.IsNotFound(err) {
			return errcode.ErrNotFound
		}
		return errcode.ErrInternalServer.Wrap(err)
	}

	roleIDs := dedupUint64(req.RoleIDs)
	if err := s.validateRoleIDs(ctx, roleIDs); err != nil {
		return err
	}

	if err := s.userRepo.ReplaceRoles(ctx, id, roleIDs); err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	s.invalidateUserPermCache(ctx, id)
	return nil
}

func (s *userService) validateRoleIDs(ctx context.Context, roleIDs []uint64) error {
	if len(roleIDs) == 0 {
		return nil
	}
	roles, err := s.roleRepo.FindByIDs(ctx, roleIDs)
	if err != nil {
		return errcode.ErrInternalServer.Wrap(err)
	}
	if len(roles) != len(roleIDs) {
		return errcode.ErrNotFound.WithMessage("包含不存在的角色 ID")
	}
	return nil
}

func (s *userService) invalidateUserPermCache(ctx context.Context, userID uint64) {
	if s.cache != nil {
		_ = s.cache.Del(ctx, cache.RBACPermsKey(userID))
	}
}

func isProtectedUser(u *model.SysUser) bool {
	return u.ID == 1 || u.Username == "admin"
}

func toUserResp(u *model.SysUser) dto.UserResp {
	roles := make([]dto.RoleBrief, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, dto.RoleBrief{
			ID:   r.ID,
			Code: r.Code,
			Name: r.Name,
		})
	}
	return dto.UserResp{
		ID:          u.ID,
		Username:    u.Username,
		Nickname:    u.Nickname,
		Email:       u.Email,
		Phone:       u.Phone,
		Avatar:      u.Avatar,
		Status:      u.Status,
		LastLoginAt: u.LastLoginAt,
		LastLoginIP: u.LastLoginIP,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		Roles:       roles,
	}
}

func dedupUint64(in []uint64) []uint64 {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[uint64]struct{}, len(in))
	out := make([]uint64, 0, len(in))
	for _, v := range in {
		if v == 0 {
			continue
		}
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			out = append(out, v)
		}
	}
	return out
}
