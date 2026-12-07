package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// DictRepository 数据字典数据访问接口
type DictRepository interface {
	ListTypes(ctx context.Context, q dto.DictTypeQuery) ([]model.SysDictType, int64, error)
	GetTypeByID(ctx context.Context, id uint64) (*model.SysDictType, error)
	ExistsTypeCode(ctx context.Context, code string, excludeID uint64) (bool, error)
	CreateType(ctx context.Context, t *model.SysDictType) error
	UpdateType(ctx context.Context, t *model.SysDictType, oldCode string) error
	DeleteType(ctx context.Context, id uint64) error
	CountItemsByTypeID(ctx context.Context, typeID uint64) (int64, error)

	ListItemsByTypeID(ctx context.Context, typeID uint64) ([]model.SysDictItem, error)
	ListEnabledItemsByTypeCode(ctx context.Context, typeCode string) ([]model.SysDictItem, error)
	GetItemByID(ctx context.Context, id uint64) (*model.SysDictItem, error)
	ExistsItemValue(ctx context.Context, typeCode, value string, excludeID uint64) (bool, error)
	CreateItem(ctx context.Context, item *model.SysDictItem) error
	UpdateItem(ctx context.Context, item *model.SysDictItem) error
	DeleteItem(ctx context.Context, id uint64) error
}

type dictRepository struct {
	db *gorm.DB
}

func NewDictRepository(db *gorm.DB) DictRepository {
	return &dictRepository{db: db}
}

func (r *dictRepository) ListTypes(ctx context.Context, q dto.DictTypeQuery) ([]model.SysDictType, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysDictType{})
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
	var list []model.SysDictType
	err := tx.Order("id DESC").Scopes(Paginate(q.PageQuery)).Find(&list).Error
	return list, total, err
}

func (r *dictRepository) GetTypeByID(ctx context.Context, id uint64) (*model.SysDictType, error) {
	var t model.SysDictType
	if err := r.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *dictRepository) ExistsTypeCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	var count int64
	tx := r.db.WithContext(ctx).Model(&model.SysDictType{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id <> ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *dictRepository) CreateType(ctx context.Context, t *model.SysDictType) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *dictRepository) UpdateType(ctx context.Context, t *model.SysDictType, oldCode string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.SysDictType{}).Where("id = ?", t.ID).Updates(map[string]any{
			"code":   t.Code,
			"name":   t.Name,
			"status": t.Status,
			"remark": t.Remark,
		}).Error; err != nil {
			return err
		}
		if oldCode != "" && oldCode != t.Code {
			if err := tx.Model(&model.SysDictItem{}).Where("type_id = ?", t.ID).Update("type_code", t.Code).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *dictRepository) DeleteType(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.SysDictType{}, id).Error
}

func (r *dictRepository) CountItemsByTypeID(ctx context.Context, typeID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("type_id = ?", typeID).Count(&count).Error
	return count, err
}

func (r *dictRepository) ListItemsByTypeID(ctx context.Context, typeID uint64) ([]model.SysDictItem, error) {
	var items []model.SysDictItem
	err := r.db.WithContext(ctx).Where("type_id = ?", typeID).Order("sort ASC, id ASC").Find(&items).Error
	return items, err
}

func (r *dictRepository) ListEnabledItemsByTypeCode(ctx context.Context, typeCode string) ([]model.SysDictItem, error) {
	var items []model.SysDictItem
	err := r.db.WithContext(ctx).Model(&model.SysDictItem{}).
		Joins("JOIN sys_dict_types ON sys_dict_types.id = sys_dict_items.type_id").
		Where("sys_dict_types.code = ? AND sys_dict_types.status = 1 AND sys_dict_items.status = 1", typeCode).
		Order("sys_dict_items.sort ASC, sys_dict_items.id ASC").
		Find(&items).Error
	return items, err
}

func (r *dictRepository) GetItemByID(ctx context.Context, id uint64) (*model.SysDictItem, error) {
	var item model.SysDictItem
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *dictRepository) ExistsItemValue(ctx context.Context, typeCode, value string, excludeID uint64) (bool, error) {
	var count int64
	tx := r.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("type_code = ? AND value = ?", typeCode, value)
	if excludeID > 0 {
		tx = tx.Where("id <> ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *dictRepository) CreateItem(ctx context.Context, item *model.SysDictItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *dictRepository) UpdateItem(ctx context.Context, item *model.SysDictItem) error {
	return r.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("id = ?", item.ID).Updates(map[string]any{
		"label":    item.Label,
		"value":    item.Value,
		"tag_type": item.TagType,
		"sort":     item.Sort,
		"status":   item.Status,
		"remark":   item.Remark,
	}).Error
}

func (r *dictRepository) DeleteItem(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.SysDictItem{}, id).Error
}
