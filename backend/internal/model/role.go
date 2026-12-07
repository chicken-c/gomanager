package model

import "time"

const RoleCodeSuperAdmin = "super_admin"

// SysRole 系统角色模型
type SysRole struct {
	SoftDeleteModel
	Code   string `gorm:"size:64;uniqueIndex:uk_roles_code;not null" json:"code"`
	Name   string `gorm:"size:64;not null" json:"name"`
	Status int8   `gorm:"not null;default:1;index:idx_roles_status" json:"status"`
	Sort   int    `gorm:"not null;default:0" json:"sort"`
	Remark string `gorm:"size:255;not null;default:''" json:"remark"`

	Menus []SysMenu `gorm:"many2many:sys_role_menus;joinForeignKey:RoleID;joinReferences:MenuID" json:"menus,omitempty"`
}

func (SysRole) TableName() string { return "sys_roles" }

// SysRoleMenu 角色-菜单关联模型
type SysRoleMenu struct {
	RoleID    uint64    `gorm:"primaryKey"`
	MenuID    uint64    `gorm:"primaryKey;index:idx_menu_id"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (SysRoleMenu) TableName() string { return "sys_role_menus" }
