package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// AuditLogRepository 审计日志数据访问接口
type AuditLogRepository interface {
	Create(ctx context.Context, log *model.SysAuditLog) error
	List(ctx context.Context, q dto.AuditLogQuery) ([]model.SysAuditLog, int64, error)
	GetByID(ctx context.Context, id uint64) (*model.SysAuditLog, error)
	DeleteBefore(ctx context.Context, before time.Time) (int64, error)
}

type auditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, log *model.SysAuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *auditLogRepository) List(ctx context.Context, q dto.AuditLogQuery) ([]model.SysAuditLog, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysAuditLog{})
	if u := strings.TrimSpace(q.Username); u != "" {
		tx = tx.Where("username LIKE ?", "%"+u+"%")
	}
	if m := strings.TrimSpace(q.Module); m != "" {
		tx = tx.Where("module = ?", m)
	}
	if tid := strings.TrimSpace(q.TraceID); tid != "" {
		tx = tx.Where("trace_id = ?", tid)
	}
	if q.Status != nil {
		if *q.Status == 1 {
			tx = tx.Where("biz_code = 0")
		} else {
			tx = tx.Where("biz_code <> 0")
		}
	}
	start, end := ParseTimeRange(q.StartTime, q.EndTime)
	if start != nil {
		tx = tx.Where("created_at >= ?", *start)
	}
	if end != nil {
		tx = tx.Where("created_at <= ?", *end)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var logs []model.SysAuditLog
	err := tx.Order("id DESC").Scopes(Paginate(q.PageQuery)).Find(&logs).Error
	return logs, total, err
}

func (r *auditLogRepository) GetByID(ctx context.Context, id uint64) (*model.SysAuditLog, error) {
	var log model.SysAuditLog
	if err := r.db.WithContext(ctx).First(&log, id).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *auditLogRepository) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Where("created_at < ?", before).Delete(&model.SysAuditLog{})
	return res.RowsAffected, res.Error
}
