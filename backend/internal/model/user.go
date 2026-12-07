package model

import "time"

// SysUser 系统用户模型
type SysUser struct {
	SoftDeleteModel
	Username     string     `gorm:"size:64;uniqueIndex:uk_username;not null" json:"username"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Nickname     string     `gorm:"size:64;not null;default:''" json:"nickname"`
	Email        string     `gorm:"size:128;not null;default:''" json:"email"`
	Phone        string     `gorm:"size:32;not null;default:''" json:"phone"`
	Avatar       string     `gorm:"size:255;not null;default:''" json:"avatar"`
	Status       int8       `gorm:"not null;default:1;index:idx_users_status" json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	LastLoginIP  string     `gorm:"size:64;not null;default:''" json:"last_login_ip"`

	Roles []SysRole `gorm:"many2many:sys_user_roles;joinForeignKey:UserID;joinReferences:RoleID" json:"roles,omitempty"`
}

func (SysUser) TableName() string { return "sys_users" }

// SysUserRole 用户-角色关联模型
type SysUserRole struct {
	UserID    uint64    `gorm:"primaryKey"`
	RoleID    uint64    `gorm:"primaryKey;index:idx_role_id"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (SysUserRole) TableName() string { return "sys_user_roles" }
