package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// DashboardRepository 数据统计看板聚合查询接口
type DashboardRepository interface {
	GetSummary(ctx context.Context, todayStart time.Time) (dto.DashboardSummary, error)
	ListAuditTimesSince(ctx context.Context, since time.Time) ([]time.Time, error)
	CountAuditByModuleSince(ctx context.Context, since time.Time) ([]dto.ModuleCountItem, error)
	LatestPublishedNotices(ctx context.Context, limit int) ([]model.SysNotice, error)
	RecentAuditLogs(ctx context.Context, limit int) ([]model.SysAuditLog, error)
}

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) DashboardRepository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) GetSummary(ctx context.Context, todayStart time.Time) (dto.DashboardSummary, error) {
	var s dto.DashboardSummary
	db := r.db.WithContext(ctx)

	if err := db.Model(&model.SysUser{}).Count(&s.TotalUsers).Error; err != nil {
		return s, err
	}
	if err := db.Model(&model.SysUser{}).Where("status = 1").Count(&s.ActiveUsers).Error; err != nil {
		return s, err
	}
	if err := db.Model(&model.SysRole{}).Count(&s.TotalRoles).Error; err != nil {
		return s, err
	}
	if err := db.Model(&model.SysFile{}).Count(&s.TotalFiles).Error; err != nil {
		return s, err
	}
	if err := db.Model(&model.SysAuditLog{}).Where("created_at >= ?", todayStart).Count(&s.TodayAuditCount).Error; err != nil {
		return s, err
	}
	if err := db.Model(&model.SysCronJob{}).Where("status = 1").Count(&s.RunningCronJobs).Error; err != nil {
		return s, err
	}
	return s, nil
}

func (r *dashboardRepository) ListAuditTimesSince(ctx context.Context, since time.Time) ([]time.Time, error) {
	var times []time.Time
	err := r.db.WithContext(ctx).Model(&model.SysAuditLog{}).
		Where("created_at >= ?", since).
		Pluck("created_at", &times).Error
	return times, err
}

func (r *dashboardRepository) CountAuditByModuleSince(ctx context.Context, since time.Time) ([]dto.ModuleCountItem, error) {
	var items []dto.ModuleCountItem
	err := r.db.WithContext(ctx).Model(&model.SysAuditLog{}).
		Select("module, COUNT(*) AS count").
		Where("created_at >= ? AND module <> ''", since).
		Group("module").
		Order("count DESC").
		Scan(&items).Error
	return items, err
}

func (r *dashboardRepository) LatestPublishedNotices(ctx context.Context, limit int) ([]model.SysNotice, error) {
	var list []model.SysNotice
	err := r.db.WithContext(ctx).
		Where("status = ?", model.NoticeStatusPublished).
		Order("published_at DESC, id DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *dashboardRepository) RecentAuditLogs(ctx context.Context, limit int) ([]model.SysAuditLog, error) {
	var list []model.SysAuditLog
	err := r.db.WithContext(ctx).
		Order("id DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}
