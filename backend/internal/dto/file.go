package dto

import "time"

type FileQuery struct {
	PageQuery
	Keyword     string `form:"keyword"`
	StorageType string `form:"storage_type"`
}

type FileResp struct {
	ID           uint64    `json:"id"`
	OrigName     string    `json:"orig_name"`
	StorageKey   string    `json:"storage_key"`
	StorageType  string    `json:"storage_type"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	URL          string    `json:"url"`
	UploaderID   uint64    `json:"uploader_id"`
	UploaderName string    `json:"uploader_name"`
	CreatedAt    time.Time `json:"created_at"`
}
