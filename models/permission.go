package models

import (
	"gorm.io/gorm"
	"time"
)

// Permission 系统权限模型
type Permission struct {
	gorm.Model
	Name        string `gorm:"type:varchar(100);not null" json:"name"`
	Code        string `gorm:"type:varchar(50);index;not null" json:"code"`
	URI         string `gorm:"type:varchar(255);uniqueIndex;not null" json:"uri"`
	Description string `gorm:"type:text" json:"description"`
	Category    string `gorm:"type:varchar(50)" json:"category"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
}

// TableName 设置权限表的表名
func (Permission) TableName() string {
	return "sys_permissions"
}

// BeforeCreate 在创建记录前设置默认值
func (p *Permission) BeforeCreate(tx *gorm.DB) (err error) {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	return
}
