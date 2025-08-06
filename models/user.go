package models

import (
	"aibackend/utils"
	"errors"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Username    string         `gorm:"unique;not null" json:"username"`
	Password    string         `gorm:"not null" json:"-"`
	Role        string         `gorm:"type:varchar(16);not null;default:'user'" json:"role"`
	AccessToken string         `gorm:"type:varchar(512)" json:"access_token"`
	TokenExpire time.Time      `json:"token_expire"`
	Nickname    string         `json:"nickname"`
	Status      int            `json:"status"` // 1: active, 0: disabled
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}

func RegisterUser(db *gorm.DB, username, password string) error {
	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err == nil {
		return errors.New("用户已存在")
	}
	newUser := User{
		Username: username,
		Password: password,
		Role:     "user",
	}
	return db.Create(&newUser).Error
}

func LoginUser(db *gorm.DB, username, password string) (string, time.Time, error) {
	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return "", time.Time{}, errors.New("用户不存在")
	}
	if user.AccessToken != "" && user.TokenExpire.After(time.Now()) {
		return user.AccessToken, user.TokenExpire, nil
	}
	if user.Password != password {
		return "", time.Time{}, errors.New("密码错误")
	}
	token := utils.GenerateToken(user.Username, user.Role)
	user.AccessToken = token
	user.TokenExpire = time.Now().Add(7 * 24 * time.Hour)
	db.Model(&user).Updates(map[string]interface{}{"access_token": user.AccessToken, "token_expire": user.TokenExpire})
	return user.AccessToken, user.TokenExpire, nil
}

func GetUserProfile(db *gorm.DB, username string) (*User, error) {
	var user User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

// ListUsers 支持分页、模糊搜索、排序
func ListUsers(db *gorm.DB, page, pageSize int, username, order string) ([]User, int64, error) {
	var users []User
	var total int64
	query := db.Model(&User{})
	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	query.Count(&total)
	offset := (page - 1) * pageSize
	if order != "asc" {
		order = "desc"
	}
	if err := query.Order("id " + order).Limit(pageSize).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
