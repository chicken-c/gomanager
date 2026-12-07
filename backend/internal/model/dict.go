package model

// SysDictType 数据字典类型模型
type SysDictType struct {
	BaseModel
	Code   string `gorm:"size:64;uniqueIndex:uk_dict_types_code;not null" json:"code"`
	Name   string `gorm:"size:64;not null" json:"name"`
	Status int8   `gorm:"not null;default:1" json:"status"`
	Remark string `gorm:"size:255;not null;default:''" json:"remark"`
}

func (SysDictType) TableName() string { return "sys_dict_types" }

// SysDictItem 数据字典项模型
type SysDictItem struct {
	BaseModel
	TypeID   uint64 `gorm:"not null;index:idx_type_sort,priority:1" json:"type_id"`
	TypeCode string `gorm:"size:64;not null;uniqueIndex:uk_type_value,priority:1" json:"type_code"`
	Label    string `gorm:"size:64;not null" json:"label"`
	Value    string `gorm:"size:64;not null;uniqueIndex:uk_type_value,priority:2" json:"value"`
	TagType  string `gorm:"size:32;not null;default:''" json:"tag_type"`
	Sort     int    `gorm:"not null;default:0;index:idx_type_sort,priority:2" json:"sort"`
	Status   int8   `gorm:"not null;default:1" json:"status"`
	Remark   string `gorm:"size:255;not null;default:''" json:"remark"`
}

func (SysDictItem) TableName() string { return "sys_dict_items" }
