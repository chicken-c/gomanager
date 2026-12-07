package dto

import "time"

type RoleQuery struct {
	PageQuery
	Keyword string `form:"keyword"`
	Status  *int8  `form:"status"`
}

type CreateRoleReq struct {
	Code   string `json:"code" binding:"required,min=2,max=64"`
	Name   string `json:"name" binding:"required,min=2,max=64"`
	Status *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Sort   int    `json:"sort"`
	Remark string `json:"remark" binding:"max=255"`
}

type UpdateRoleReq struct {
	Code   string `json:"code" binding:"required,min=2,max=64"`
	Name   string `json:"name" binding:"required,min=2,max=64"`
	Status *int8  `json:"status" binding:"omitempty,oneof=0 1"`
	Sort   int    `json:"sort"`
	Remark string `json:"remark" binding:"max=255"`
}

type AssignRoleMenusReq struct {
	MenuIDs []uint64 `json:"menu_ids"`
}

type RoleResp struct {
	ID        uint64    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Status    int8      `json:"status"`
	Sort      int       `json:"sort"`
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
