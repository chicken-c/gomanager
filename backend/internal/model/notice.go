package model

import "time"

const (
	NoticeStatusDraft     int8 = 0 // 草稿
	NoticeStatusPublished int8 = 1 // 已发布
	NoticeStatusRevoked   int8 = 2 // 已撤回
)

// SysNotice 通知公告模型
type SysNotice struct {
	SoftDeleteModel
	Title         string     `gorm:"size:128;not null" json:"title"`
	Content       string     `gorm:"type:text;not null" json:"content"`
	NoticeType    int8       `gorm:"not null;default:1" json:"notice_type"`
	Status        int8       `gorm:"not null;default:0;index:idx_status_pub,priority:1" json:"status"`
	PublisherID   uint64     `gorm:"not null;default:0" json:"publisher_id"`
	PublisherName string     `gorm:"size:64;not null;default:''" json:"publisher_name"`
	PublishedAt   *time.Time `gorm:"index:idx_status_pub,priority:2" json:"published_at"`
}

func (SysNotice) TableName() string { return "sys_notices" }

// SysNoticeRead 公告已读记录模型
type SysNoticeRead struct {
	NoticeID uint64    `gorm:"primaryKey"`
	UserID   uint64    `gorm:"primaryKey;index:idx_user_id"`
	ReadAt   time.Time `gorm:"autoCreateTime"`
}

func (SysNoticeRead) TableName() string { return "sys_notice_reads" }
