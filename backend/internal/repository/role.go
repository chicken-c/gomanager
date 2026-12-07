package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// RoleRepository 角色数据访问接口
type RoleRepository interface {
	List(ctx context.Context, q dto.RoleQuery) ([]model.SysRole, int64, error)
	ListAllEnabled(ctx context.Context) ([]model.SysRole, error)
	GetByID(ctx context.Context, id uint64) (*model.SysRole, error)
	GetByCode(ctx context.Context, code string) (*model.SysRole, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]model.SysRole, error)
	FindByCodes(ctx context.Context, codes []string) ([]model.SysRole, error)
	ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error)
	Create(ctx context.Context, role *model.SysRole) error
	Update(ctx context.Context, role *model.SysRole) error
	SoftDelete(ctx context.Context, id uint64, archivedCode string) error
	CountBoundUsers(ctx context.Context, roleID uint64) (int64, error)
	GetMenuIDs(ctx context.Context, roleID uint64) ([]uint64, error)
	ReplaceMenus(ctx context.Context, roleID uint64, menuIDs []uint64) error
	GetUserIDsByRoleID(ctx context.Context, roleID uint64) ([]uint64, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) List(ctx context.Context, q dto.RoleQuery) ([]model.SysRole, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysRole{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		tx = tx.Where("code LIKE ? OR name LIKE ? OR remark LIKE ?", like, like, like)
	}
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var roles []model.SysRole
	err := tx.Order("sort ASC, id ASC").Scopes(Paginate(q.PageQuery)).Find(&roles).Error
	return roles, total, err
}

func (r *roleRepository) ListAllEnabled(ctx context.Context) ([]model.SysRole, error) {
	var roles []model.SysRole
	err := r.db.WithContext(ctx).Where("status = 1").Order("sort ASC, id ASC").Find(&roles).Error
	return roles, err
}

func (r *roleRepository) GetByID(ctx context.Context, id uint64) (*model.SysRole, error) {
	var role model.SysRole
	if err := r.db.WithContext(ctx).First(&role, id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByCode(ctx context.Context, code string) (*model.SysRole, error) {
	var role model.SysRole
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.SysRole, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var roles []model.SysRole
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) FindByCodes(ctx context.Context, codes []string) ([]model.SysRole, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var roles []model.SysRole
	err := r.db.WithContext(ctx).Where("code IN ?", codes).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	var count int64
	tx := r.db.WithContext(ctx).Model(&model.SysRole{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id <> ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *roleRepository) Create(ctx context.Context, role *model.SysRole) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) Update(ctx context.Context, role *model.SysRole) error {
	return r.db.WithContext(ctx).Model(&model.SysRole{}).Where("id = ?", role.ID).Updates(map[string]any{
		"code":   role.Code,
		"name":   role.Name,
		"status": role.Status,
		"sort":   role.Sort,
		"remark": role.Remark,
	}).Error
}

func (r *roleRepository) SoftDelete(ctx context.Context, id uint64, archivedCode string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if archivedCode != "" {
			if err := tx.Model(&model.SysRole{}).Where("id = ?", id).Update("code", archivedCode).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("role_id = ?", id).Delete(&model.SysRoleMenu{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.SysRole{}, id).Error
	})
}

func (r *roleRepository) CountBoundUsers(ctx context.Context, roleID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("sys_user_roles").
		Joins("JOIN sys_users ON sys_users.id = sys_user_roles.user_id").
		Where("sys_user_roles.role_id = ? AND sys_users.deleted_at IS NULL", roleID).
		Count(&count).Error
	return count, err
}

func (r *roleRepository) GetMenuIDs(ctx context.Context, roleID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.SysRoleMenu{}).
		Where("role_id = ?", roleID).
		Pluck("menu_id", &ids).Error
	return ids, err
}

func (r *roleRepository) ReplaceMenus(ctx context.Context, roleID uint64, menuIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.SysRoleMenu{}).Error; err != nil {
			return err
		}
		if len(menuIDs) > 0 {
			rels := make([]model.SysRoleMenu, 0, len(menuIDs))
			for _, mid := range menuIDs {
				rels = append(rels, model.SysRoleMenu{RoleID: roleID, MenuID: mid})
			}
			if err := tx.Create(&rels).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *roleRepository) GetUserIDsByRoleID(ctx context.Context, roleID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).Model(&model.SysUserRole{}).
		Where("role_id = ?", roleID).
		Pluck("user_id", &ids).Error
	return ids, err
}
