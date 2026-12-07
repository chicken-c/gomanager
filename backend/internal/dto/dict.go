package dto

import "time"

type DictTypeQuery struct {
	PageQuery
	Keyword string `form:"keyword"`
	Status  *int8  `form:"status"`
}

type CreateDictTypeReq struct {
	Code   string `json:"code" binding:"required,min=2,max=64"`
	Name   string `json:"name" binding:"required,min=1,max=64"`
	Status *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark string `json:"remark" binding:"max=255"`
}

type UpdateDictTypeReq struct {
	Code   string `json:"code" binding:"required,min=2,max=64"`
	Name   string `json:"name" binding:"required,min=1,max=64"`
	Status *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark string `json:"remark" binding:"max=255"`
}

type DictTypeResp struct {
	ID        uint64    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Status    int8      `json:"status"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateDictItemReq struct {
	TypeID  uint64 `json:"type_id" binding:"required"`
	Label   string `json:"label" binding:"required,min=1,max=64"`
	Value   string `json:"value" binding:"required,min=1,max=64"`
	TagType string `json:"tag_type" binding:"max=32"`
	Sort    int    `json:"sort"`
	Status  *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark  string `json:"remark" binding:"max=255"`
}

type UpdateDictItemReq struct {
	Label   string `json:"label" binding:"required,min=1,max=64"`
	Value   string `json:"value" binding:"required,min=1,max=64"`
	TagType string `json:"tag_type" binding:"max=32"`
	Sort    int    `json:"sort"`
	Status  *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Remark  string `json:"remark" binding:"max=255"`
}

type DictItemResp struct {
	ID        uint64    `json:"id"`
	TypeID    uint64    `json:"type_id"`
	TypeCode  string    `json:"type_code"`
	Label     string    `json:"label"`
	Value     string    `json:"value"`
	TagType   string    `json:"tag_type"`
	Sort      int       `json:"sort"`
	Status    int8      `json:"status"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
