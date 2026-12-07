package dto

import "time"

type MenuQuery struct {
	Title  string `form:"title"`
	Status *int8  `form:"status"`
}

type CreateMenuReq struct {
	ParentID  uint64 `json:"parent_id"`
	Title     string `json:"title" binding:"required,min=1,max=64"`
	Type      int8   `json:"type" binding:"required,oneof=1 2 3"`
	Path      string `json:"path" binding:"max=128"`
	Component string `json:"component" binding:"max=128"`
	Perms     string `json:"perms" binding:"max=128"`
	Icon      string `json:"icon" binding:"max=64"`
	Sort      int    `json:"sort"`
	Visible   *int8  `json:"visible" binding:"omitempty,oneof=0 1"`
	Status    *int8  `json:"status" binding:"omitempty,oneof=0 1"`
}

type UpdateMenuReq struct {
	ParentID  uint64 `json:"parent_id"`
	Title     string `json:"title" binding:"required,min=1,max=64"`
	Type      int8   `json:"type" binding:"required,oneof=1 2 3"`
	Path      string `json:"path" binding:"max=128"`
	Component string `json:"component" binding:"max=128"`
	Perms     string `json:"perms" binding:"max=128"`
	Icon      string `json:"icon" binding:"max=64"`
	Sort      int    `json:"sort"`
	Visible   *int8  `json:"visible" binding:"omitempty,oneof=0 1"`
	Status    *int8  `json:"status" binding:"omitempty,oneof=0 1"`
}

type MenuNode struct {
	ID        uint64     `json:"id"`
	ParentID  uint64     `json:"parent_id"`
	Title     string     `json:"title"`
	Type      int8       `json:"type"`
	Path      string     `json:"path"`
	Component string     `json:"component"`
	Perms     string     `json:"perms"`
	Icon      string     `json:"icon"`
	Sort      int        `json:"sort"`
	Visible   int8       `json:"visible"`
	Status    int8       `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	Children  []MenuNode `json:"children,omitempty"`
}

type MyMenusResp struct {
	Menus       []MenuNode `json:"menus"`
	Permissions []string   `json:"permissions"`
}
