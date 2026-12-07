package dto

import "time"

type NoticeQuery struct {
	PageQuery
	Keyword    string `form:"keyword"`
	NoticeType *int8  `form:"notice_type"`
	Status     *int8  `form:"status"`
}

type CreateNoticeReq struct {
	Title      string `json:"title" binding:"required,min=2,max=128"`
	Content    string `json:"content" binding:"required,min=1"`
	NoticeType int8   `json:"notice_type" binding:"required,oneof=1 2"`
}

type UpdateNoticeReq struct {
	Title      string `json:"title" binding:"required,min=2,max=128"`
	Content    string `json:"content" binding:"required,min=1"`
	NoticeType int8   `json:"notice_type" binding:"required,oneof=1 2"`
}

type NoticeResp struct {
	ID            uint64     `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	NoticeType    int8       `json:"notice_type"`
	Status        int8       `json:"status"`
	PublisherID   uint64     `json:"publisher_id"`
	PublisherName string     `json:"publisher_name"`
	PublishedAt   *time.Time `json:"published_at"`
	ReadCount     int64      `json:"read_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type MyNoticeResp struct {
	ID            uint64     `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	NoticeType    int8       `json:"notice_type"`
	PublisherName string     `json:"publisher_name"`
	PublishedAt   *time.Time `json:"published_at"`
	IsRead        bool       `json:"is_read"`
}

type MyNoticesListResp struct {
	List        []MyNoticeResp `json:"list"`
	Total       int64          `json:"total"`
	UnreadCount int64          `json:"unread_count"`
	Page        int            `json:"page"`
	PageSize    int            `json:"page_size"`
}
