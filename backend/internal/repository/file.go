package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// FileRepository 文件元数据访问接口
type FileRepository interface {
	Create(ctx context.Context, f *model.SysFile) error
	List(ctx context.Context, q dto.FileQuery) ([]model.SysFile, int64, error)
	GetByID(ctx context.Context, id uint64) (*model.SysFile, error)
	Delete(ctx context.Context, id uint64) error
}

type fileRepository struct {
	db *gorm.DB
}

func NewFileRepository(db *gorm.DB) FileRepository {
	return &fileRepository{db: db}
}

func (r *fileRepository) Create(ctx context.Context, f *model.SysFile) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *fileRepository) List(ctx context.Context, q dto.FileQuery) ([]model.SysFile, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysFile{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		tx = tx.Where("orig_name LIKE ? OR uploader_name LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	if st := strings.TrimSpace(q.StorageType); st != "" {
		tx = tx.Where("storage_type = ?", st)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var files []model.SysFile
	err := tx.Order("id DESC").Scopes(Paginate(q.PageQuery)).Find(&files).Error
	return files, total, err
}

func (r *fileRepository) GetByID(ctx context.Context, id uint64) (*model.SysFile, error) {
	var f model.SysFile
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *fileRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.SysFile{}, id).Error
}
