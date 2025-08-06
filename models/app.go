package models

import "gorm.io/gorm"

// App 结构体，原 User 结构体
// 可根据业务扩展字段
// Role 字段保留用于权限控制

type App struct {
	gorm.Model
	Username string `json:"username" gorm:"uniqueIndex"`
	Password string `json:"password"`
	Role     string `json:"role"`
}
