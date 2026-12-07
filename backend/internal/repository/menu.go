package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// MenuRepository 菜单与权限资源数据访问接口
type MenuRepository interface {
	List(ctx context.Context, q dto.MenuQuery) ([]model.SysMenu, error)
	ListAllEnabled(ctx context.Context) ([]model.SysMenu, error)
	ListByUserID(ctx context.Context, userID uint64) ([]model.SysMenu, error)
	GetUserRoles(ctx context.Context, userID uint64) ([]model.SysRole, error)
	GetByID(ctx context.Context, id uint64) (*model.SysMenu, error)
	CountChildren(ctx context.Context, parentID uint64) (int64, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]model.SysMenu, error)
	Create(ctx context.Context, menu *model.SysMenu) error
	Update(ctx context.Context, menu *model.SysMenu) error
	SoftDelete(ctx context.Context, id uint64) error
}

type menuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) List(ctx context.Context, q dto.MenuQuery) ([]model.SysMenu, error) {
	tx := r.db.WithContext(ctx).Model(&model.SysMenu{})
	if title := strings.TrimSpace(q.Title); title != "" {
		tx = tx.Where("title LIKE ?", "%"+title+"%")
	}
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}
	var menus []model.SysMenu
	err := tx.Order("sort ASC, id ASC").Find(&menus).Error
	return menus, err
}

func (r *menuRepository) ListAllEnabled(ctx context.Context) ([]model.SysMenu, error) {
	var menus []model.SysMenu
	err := r.db.WithContext(ctx).Where("status = 1").Order("sort ASC, id ASC").Find(&menus).Error
	return menus, err
}

func (r *menuRepository) ListByUserID(ctx context.Context, userID uint64) ([]model.SysMenu, error) {
	var menus []model.SysMenu
	err := r.db.WithContext(ctx).Model(&model.SysMenu{}).
		Distinct("sys_menus.*").
		Joins("JOIN sys_role_menus ON sys_role_menus.menu_id = sys_menus.id").
		Joins("JOIN sys_roles ON sys_roles.id = sys_role_menus.role_id").
		Joins("JOIN sys_user_roles ON sys_user_roles.role_id = sys_roles.id").
		Where("sys_user_roles.user_id = ? AND sys_roles.status = 1 AND sys_roles.deleted_at IS NULL AND sys_menus.status = 1", userID).
		Order("sys_menus.sort ASC, sys_menus.id ASC").
		Find(&menus).Error
	return menus, err
}

func (r *menuRepository) GetUserRoles(ctx context.Context, userID uint64) ([]model.SysRole, error) {
	var roles []model.SysRole
	err := r.db.WithContext(ctx).Model(&model.SysRole{}).
		Joins("JOIN sys_user_roles ON sys_user_roles.role_id = sys_roles.id").
		Where("sys_user_roles.user_id = ? AND sys_roles.status = 1", userID).
		Find(&roles).Error
	return roles, err
}

func (r *menuRepository) GetByID(ctx context.Context, id uint64) (*model.SysMenu, error) {
	var m model.SysMenu
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *menuRepository) CountChildren(ctx context.Context, parentID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.SysMenu{}).Where("parent_id = ?", parentID).Count(&count).Error
	return count, err
}

func (r *menuRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.SysMenu, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var menus []model.SysMenu
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&menus).Error
	return menus, err
}

func (r *menuRepository) Create(ctx context.Context, menu *model.SysMenu) error {
	return r.db.WithContext(ctx).Create(menu).Error
}

func (r *menuRepository) Update(ctx context.Context, menu *model.SysMenu) error {
	return r.db.WithContext(ctx).Model(&model.SysMenu{}).Where("id = ?", menu.ID).Updates(map[string]any{
		"parent_id": menu.ParentID,
		"title":     menu.Title,
		"type":      menu.Type,
		"path":      menu.Path,
		"component": menu.Component,
		"perms":     menu.Perms,
		"icon":      menu.Icon,
		"sort":      menu.Sort,
		"visible":   menu.Visible,
		"status":    menu.Status,
	}).Error
}

func (r *menuRepository) SoftDelete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("menu_id = ?", id).Delete(&model.SysRoleMenu{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.SysMenu{}, id).Error
	})
}
