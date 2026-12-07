package model

import "time"

// SysFile 文件元数据模型
type SysFile struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OrigName     string    `gorm:"size:255;not null" json:"orig_name"`
	StorageKey   string    `gorm:"size:255;uniqueIndex:uk_storage_key;not null" json:"storage_key"`
	StorageType  string    `gorm:"size:16;not null;default:'local'" json:"storage_type"`
	MimeType     string    `gorm:"size:128;not null;default:''" json:"mime_type"`
	Size         int64     `gorm:"not null;default:0" json:"size"`
	URL          string    `gorm:"size:512;not null;default:''" json:"url"`
	UploaderID   uint64    `gorm:"not null;default:0;index:idx_uploader" json:"uploader_id"`
	UploaderName string    `gorm:"size:64;not null;default:''" json:"uploader_name"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (SysFile) TableName() string { return "sys_files" }
