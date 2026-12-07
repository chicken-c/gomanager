package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/gomanager/gomanager/internal/dto"
	"github.com/gomanager/gomanager/internal/model"
)

// NoticeRepository 通知公告数据访问接口
type NoticeRepository interface {
	List(ctx context.Context, q dto.NoticeQuery) ([]model.SysNotice, int64, error)
	ListPublished(ctx context.Context, q dto.PageQuery) ([]model.SysNotice, int64, error)
	GetByID(ctx context.Context, id uint64) (*model.SysNotice, error)
	Create(ctx context.Context, n *model.SysNotice) error
	Update(ctx context.Context, n *model.SysNotice) error
	UpdateStatus(ctx context.Context, id uint64, status int8, publisherID uint64, publisherName string, publishedAt *time.Time) error
	SoftDelete(ctx context.Context, id uint64) error
	MarkRead(ctx context.Context, noticeID, userID uint64) error
	CountReadsByNoticeIDs(ctx context.Context, noticeIDs []uint64) (map[uint64]int64, error)
	GetReadNoticeIDSet(ctx context.Context, userID uint64, noticeIDs []uint64) (map[uint64]bool, error)
	CountUnreadForUser(ctx context.Context, userID uint64) (int64, error)
}

type noticeRepository struct {
	db *gorm.DB
}

func NewNoticeRepository(db *gorm.DB) NoticeRepository {
	return &noticeRepository{db: db}
}

func (r *noticeRepository) List(ctx context.Context, q dto.NoticeQuery) ([]model.SysNotice, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysNotice{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		tx = tx.Where("title LIKE ? OR content LIKE ?", like, like)
	}
	if q.NoticeType != nil {
		tx = tx.Where("notice_type = ?", *q.NoticeType)
	}
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.SysNotice
	err := tx.Order("id DESC").Scopes(Paginate(q.PageQuery)).Find(&list).Error
	return list, total, err
}

func (r *noticeRepository) ListPublished(ctx context.Context, q dto.PageQuery) ([]model.SysNotice, int64, error) {
	q.Normalize()
	tx := r.db.WithContext(ctx).Model(&model.SysNotice{}).Where("status = ?", model.NoticeStatusPublished)
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.SysNotice
	err := tx.Order("published_at DESC, id DESC").Scopes(Paginate(q)).Find(&list).Error
	return list, total, err
}

func (r *noticeRepository) GetByID(ctx context.Context, id uint64) (*model.SysNotice, error) {
	var n model.SysNotice
	if err := r.db.WithContext(ctx).First(&n, id).Error; err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *noticeRepository) Create(ctx context.Context, n *model.SysNotice) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *noticeRepository) Update(ctx context.Context, n *model.SysNotice) error {
	return r.db.WithContext(ctx).Model(&model.SysNotice{}).Where("id = ?", n.ID).Updates(map[string]any{
		"title":       n.Title,
		"content":     n.Content,
		"notice_type": n.NoticeType,
	}).Error
}

func (r *noticeRepository) UpdateStatus(ctx context.Context, id uint64, status int8, publisherID uint64, publisherName string, publishedAt *time.Time) error {
	updates := map[string]any{"status": status}
	if status == model.NoticeStatusPublished {
		updates["publisher_id"] = publisherID
		updates["publisher_name"] = publisherName
		updates["published_at"] = publishedAt
	}
	return r.db.WithContext(ctx).Model(&model.SysNotice{}).Where("id = ?", id).Updates(updates).Error
}

func (r *noticeRepository) SoftDelete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.SysNotice{}, id).Error
}

// MarkRead 使用 ON CONFLICT DO NOTHING 保证重复标记已读的幂等性（兼容 MySQL & SQLite）
func (r *noticeRepository) MarkRead(ctx context.Context, noticeID, userID uint64) error {
	rec := model.SysNoticeRead{
		NoticeID: noticeID,
		UserID:   userID,
		ReadAt:   time.Now(),
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error
}

func (r *noticeRepository) CountReadsByNoticeIDs(ctx context.Context, noticeIDs []uint64) (map[uint64]int64, error) {
	res := make(map[uint64]int64, len(noticeIDs))
	if len(noticeIDs) == 0 {
		return res, nil
	}
	type row struct {
		NoticeID uint64
		Cnt      int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&model.SysNoticeRead{}).
		Select("notice_id, COUNT(*) AS cnt").
		Where("notice_id IN ?", noticeIDs).
		Group("notice_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, item := range rows {
		res[item.NoticeID] = item.Cnt
	}
	return res, nil
}

func (r *noticeRepository) GetReadNoticeIDSet(ctx context.Context, userID uint64, noticeIDs []uint64) (map[uint64]bool, error) {
	res := make(map[uint64]bool, len(noticeIDs))
	if len(noticeIDs) == 0 {
		return res, nil
	}
	var readIDs []uint64
	err := r.db.WithContext(ctx).Model(&model.SysNoticeRead{}).
		Where("user_id = ? AND notice_id IN ?", userID, noticeIDs).
		Pluck("notice_id", &readIDs).Error
	if err != nil {
		return nil, err
	}
	for _, id := range readIDs {
		res[id] = true
	}
	return res, nil
}

func (r *noticeRepository) CountUnreadForUser(ctx context.Context, userID uint64) (int64, error) {
	var totalPublished int64
	if err := r.db.WithContext(ctx).Model(&model.SysNotice{}).
		Where("status = ?", model.NoticeStatusPublished).
		Count(&totalPublished).Error; err != nil {
		return 0, err
	}
	var readCount int64
	if err := r.db.WithContext(ctx).Model(&model.SysNoticeRead{}).
		Joins("JOIN sys_notices ON sys_notices.id = sys_notice_reads.notice_id").
		Where("sys_notice_reads.user_id = ? AND sys_notices.status = ? AND sys_notices.deleted_at IS NULL",
			userID, model.NoticeStatusPublished).
		Count(&readCount).Error; err != nil {
		return 0, err
	}
	if totalPublished > readCount {
		return totalPublished - readCount, nil
	}
	return 0, nil
}
