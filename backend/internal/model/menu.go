package model

const (
	MenuTypeDir    int8 = 1 // 目录
	MenuTypePage   int8 = 2 // 菜单页面
	MenuTypeButton int8 = 3 // 按钮/接口权限
)

// SysMenu 菜单与权限资源模型
type SysMenu struct {
	SoftDeleteModel
	ParentID  uint64 `gorm:"not null;default:0;index:idx_parent_sort,priority:1" json:"parent_id"`
	Title     string `gorm:"size:64;not null" json:"title"`
	Type      int8   `gorm:"not null;default:2" json:"type"`
	Path      string `gorm:"size:128;not null;default:''" json:"path"`
	Component string `gorm:"size:128;not null;default:''" json:"component"`
	Perms     string `gorm:"size:128;not null;default:'';index:idx_perms" json:"perms"`
	Icon      string `gorm:"size:64;not null;default:''" json:"icon"`
	Sort      int    `gorm:"not null;default:0;index:idx_parent_sort,priority:2" json:"sort"`
	Visible   int8   `gorm:"not null;default:1" json:"visible"`
	Status    int8   `gorm:"not null;default:1" json:"status"`
}

func (SysMenu) TableName() string { return "sys_menus" }
