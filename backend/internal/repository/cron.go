package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// CronJobRepository 定时任务与执行日志数据访问接口
type CronJobRepository interface {
	List(ctx context.Context, q dto.CronJobQuery) ([]model.SysCronJob, int64, error)
	ListEnabled(ctx context.Context) ([]model.SysCronJob, error)
	GetByID(ctx context.Context, id uint64) (*model.SysCronJob, error)
	ExistsByName(ctx context.Context, name string, excludeID uint64) (bool, error)
	Create(ctx context.Context, job *model.SysCronJob) error
	Update(ctx context.Context, job *model.SysCronJob) error
	UpdateStatus(ctx context.Context, id uint64, status int8) error
	UpdateLastRunAt(ctx context.Context, id uint64, t time.Time) error
	Delete(ctx context.Context, id uint64) error

	CreateLog(ctx context.Context, log *model.SysCronJobLog) error
	ListLogs(ctx context.Context, jobID uint64, q dto.PageQuery) ([]model.SysCronJobLog, int64, error)
}

type cronJobRepository struct {
	db *gorm.DB
}

func NewCronJobRepository(db *gorm.DB) CronJobRepository {
	return &cronJobRepository{db: db}
}

func (r *cronJobRepository) List(ctx context.Context, q dto.CronJobQuery) ([]model.SysCronJob, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysCronJob{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		tx = tx.Where("name LIKE ? OR job_key LIKE ? OR remark LIKE ?", like, like, like)
	}
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.SysCronJob
	err := tx.Order("id DESC").Scopes(Paginate(q.PageQuery)).Find(&list).Error
	return list, total, err
}

func (r *cronJobRepository) ListEnabled(ctx context.Context) ([]model.SysCronJob, error) {
	var list []model.SysCronJob
	err := r.db.WithContext(ctx).Where("status = 1").Order("id ASC").Find(&list).Error
	return list, err
}

func (r *cronJobRepository) GetByID(ctx context.Context, id uint64) (*model.SysCronJob, error) {
	var job model.SysCronJob
	if err := r.db.WithContext(ctx).First(&job, id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *cronJobRepository) ExistsByName(ctx context.Context, name string, excludeID uint64) (bool, error) {
	var count int64
	tx := r.db.WithContext(ctx).Model(&model.SysCronJob{}).Where("name = ?", name)
	if excludeID > 0 {
		tx = tx.Where("id <> ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *cronJobRepository) Create(ctx context.Context, job *model.SysCronJob) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *cronJobRepository) Update(ctx context.Context, job *model.SysCronJob) error {
	return r.db.WithContext(ctx).Model(&model.SysCronJob{}).Where("id = ?", job.ID).Updates(map[string]any{
		"name":      job.Name,
		"job_key":   job.JobKey,
		"cron_expr": job.CronExpr,
		"payload":   job.Payload,
		"status":    job.Status,
		"remark":    job.Remark,
	}).Error
}

func (r *cronJobRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	return r.db.WithContext(ctx).Model(&model.SysCronJob{}).Where("id = ?", id).Update("status", status).Error
}

func (r *cronJobRepository) UpdateLastRunAt(ctx context.Context, id uint64, t time.Time) error {
	return r.db.WithContext(ctx).Model(&model.SysCronJob{}).Where("id = ?", id).Update("last_run_at", t).Error
}

func (r *cronJobRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("job_id = ?", id).Delete(&model.SysCronJobLog{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.SysCronJob{}, id).Error
	})
}

func (r *cronJobRepository) CreateLog(ctx context.Context, log *model.SysCronJobLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *cronJobRepository) ListLogs(ctx context.Context, jobID uint64, q dto.PageQuery) ([]model.SysCronJobLog, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysCronJobLog{}).Where("job_id = ?", jobID)
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.SysCronJobLog
	err := tx.Order("id DESC").Scopes(Paginate(q)).Find(&logs).Error
	return logs, total, err
}
