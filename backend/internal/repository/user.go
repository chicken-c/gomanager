package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// UserRepository 用户数据访问接口
type UserRepository interface {
	List(ctx context.Context, q dto.UserQuery) ([]model.SysUser, int64, error)
	ListAllForExport(ctx context.Context, q dto.UserQuery) ([]model.SysUser, error)
	GetByID(ctx context.Context, id uint64) (*model.SysUser, error)
	GetByUsername(ctx context.Context, username string) (*model.SysUser, error)
	ExistsByUsername(ctx context.Context, username string, excludeID uint64) (bool, error)
	CreateWithRoles(ctx context.Context, user *model.SysUser, roleIDs []uint64) error
	UpdateWithRoles(ctx context.Context, user *model.SysUser, roleIDs []uint64, replaceRoles bool) error
	UpdateStatus(ctx context.Context, id uint64, status int8) error
	UpdatePassword(ctx context.Context, id uint64, passwordHash string) error
	UpdateLoginInfo(ctx context.Context, id uint64, ip string, loginAt time.Time) error
	ReplaceRoles(ctx context.Context, userID uint64, roleIDs []uint64) error
	SoftDelete(ctx context.Context, id uint64, archivedUsername string) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) buildFilter(ctx context.Context, q dto.UserQuery) *gorm.DB {
	tx := r.db.WithContext(ctx).Model(&model.SysUser{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		tx = tx.Where("sys_users.username LIKE ? OR sys_users.nickname LIKE ? OR sys_users.phone LIKE ? OR sys_users.email LIKE ?",
			like, like, like, like)
	}
	if q.Status != nil {
		tx = tx.Where("sys_users.status = ?", *q.Status)
	}
	if q.RoleID > 0 {
		tx = tx.Joins("JOIN sys_user_roles ON sys_user_roles.user_id = sys_users.id").
			Where("sys_user_roles.role_id = ?", q.RoleID)
	}
	start, end := ParseTimeRange(q.StartTime, q.EndTime)
	if start != nil {
		tx = tx.Where("sys_users.created_at >= ?", *start)
	}
	if end != nil {
		tx = tx.Where("sys_users.created_at <= ?", *end)
	}
	return tx
}

func (r *userRepository) List(ctx context.Context, q dto.UserQuery) ([]model.SysUser, int64, error) {
	q.Normalize()
	var total int64
	tx := r.buildFilter(ctx, q)
	if err := tx.Distinct("sys_users.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []model.SysUser
	err := r.buildFilter(ctx, q).
		Preload("Roles").
		Order("sys_users.id DESC").
		Scopes(Paginate(q.PageQuery)).
		Find(&users).Error
	return users, total, err
}

func (r *userRepository) ListAllForExport(ctx context.Context, q dto.UserQuery) ([]model.SysUser, error) {
	var users []model.SysUser
	err := r.buildFilter(ctx, q).
		Preload("Roles").
		Order("sys_users.id ASC").
		Find(&users).Error
	return users, err
}

func (r *userRepository) GetByID(ctx context.Context, id uint64) (*model.SysUser, error) {
	var u model.SysUser
	err := r.db.WithContext(ctx).Preload("Roles").First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.SysUser, error) {
	var u model.SysUser
	err := r.db.WithContext(ctx).Preload("Roles").Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) ExistsByUsername(ctx context.Context, username string, excludeID uint64) (bool, error) {
	var count int64
	tx := r.db.WithContext(ctx).Model(&model.SysUser{}).Where("username = ?", username)
	if excludeID > 0 {
		tx = tx.Where("id <> ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *userRepository) CreateWithRoles(ctx context.Context, user *model.SysUser, roleIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if len(roleIDs) > 0 {
			rels := make([]model.SysUserRole, 0, len(roleIDs))
			for _, rid := range roleIDs {
				rels = append(rels, model.SysUserRole{UserID: user.ID, RoleID: rid})
			}
			if err := tx.Create(&rels).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *userRepository) UpdateWithRoles(ctx context.Context, user *model.SysUser, roleIDs []uint64, replaceRoles bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.SysUser{}).Where("id = ?", user.ID).Updates(map[string]any{
			"nickname": user.Nickname,
			"email":    user.Email,
			"phone":    user.Phone,
			"avatar":   user.Avatar,
			"status":   user.Status,
		}).Error; err != nil {
			return err
		}
		if replaceRoles {
			if err := tx.Where("user_id = ?", user.ID).Delete(&model.SysUserRole{}).Error; err != nil {
				return err
			}
			if len(roleIDs) > 0 {
				rels := make([]model.SysUserRole, 0, len(roleIDs))
				for _, rid := range roleIDs {
					rels = append(rels, model.SysUserRole{UserID: user.ID, RoleID: rid})
				}
				if err := tx.Create(&rels).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *userRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	return r.db.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", id).Update("status", status).Error
}

func (r *userRepository) UpdatePassword(ctx context.Context, id uint64, passwordHash string) error {
	return r.db.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", id).Update("password_hash", passwordHash).Error
}

func (r *userRepository) UpdateLoginInfo(ctx context.Context, id uint64, ip string, loginAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", id).Updates(map[string]any{
		"last_login_at": loginAt,
		"last_login_ip": ip,
	}).Error
}

func (r *userRepository) ReplaceRoles(ctx context.Context, userID uint64, roleIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.SysUserRole{}).Error; err != nil {
			return err
		}
		if len(roleIDs) > 0 {
			rels := make([]model.SysUserRole, 0, len(roleIDs))
			for _, rid := range roleIDs {
				rels = append(rels, model.SysUserRole{UserID: userID, RoleID: rid})
			}
			if err := tx.Create(&rels).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// SoftDelete 在事务内先归档重命名 username 再执行软删除，彻底规避“软删除 + 唯一索引”导致的同名重建冲突
func (r *userRepository) SoftDelete(ctx context.Context, id uint64, archivedUsername string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if archivedUsername != "" {
			if err := tx.Model(&model.SysUser{}).Where("id = ?", id).Update("username", archivedUsername).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("user_id = ?", id).Delete(&model.SysUserRole{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.SysUser{}, id).Error
	})
}
