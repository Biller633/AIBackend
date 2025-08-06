package models

import (
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/utils"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"time"
)

const SysAcctTbl = "sys_users"

type SysUser struct {
	ModelHead
	Username    string         `gorm:"unique;not null" json:"username"`
	Password    string         `gorm:"not null" json:"-"`
	Role        int            `gorm:"not null;default:0" json:"role"` // 0: 超级管理员，1: 普通管理员
	AccessToken string         `gorm:"type:varchar(512)" json:"access_token"`
	TokenExpire *time.Time     `gorm:"default:null" json:"token_expire,omitempty"` // Changed to pointer, omitempty for JSON
	Nickname    string         `json:"nickname"`
	Roles       []RoleUid      `gorm:"-" binding:"required" zh:"角色" json:"roles"` //角色
	Status      int            `json:"status"`                                    // 1: active, 0: disabled
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// AdminLogin 处理管理员登录逻辑
// @param username 用户名
// @param password 密码
// @return *SysUser 登录成功的用户信息
// @return error 登录失败时返回的错误信息
func AdminLogin(username, password string) (*SysUser, error) {
	var user SysUser
	db := ds.DB

	// 根据用户名查询用户
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("密码错误")
	}

	// 生成访问令牌并设置过期时间
	token := utils.GenerateToken(user.Username, fmt.Sprintf("%d", user.Role))
	user.AccessToken = token
	newExpireTime := time.Now().Add(7 * 24 * time.Hour)
	user.TokenExpire = &newExpireTime

	// 更新用户的访问令牌和过期时间
	db.Model(&user).Updates(map[string]interface{}{"access_token": user.AccessToken, "token_expire": user.TokenExpire})

	return &user, nil
}

// AdminRegister 注册管理员账户
// @param username 用户名
// @param password 密码
// @return error 如果注册失败，返回错误信息
func AdminRegister(username, password string) error {
	var user SysUser
	db := ds.DB
	// 检查用户名是否已存在
	if err := db.Where("username = ?", username).First(&user).Error; err == nil {
		return errors.New("用户已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	// 创建新用户
	newUser := SysUser{
		Username: username,
		Password: string(hashedPassword),
		Role:     0, // 默认角色为普通管理员
	}
	return db.Create(&newUser).Error
}

type ListAdminQuery struct {
	PageQuery
	Username string `json:"username"`
	Role     int    `json:"role"`
	CreateAt string `json:"create_at"`
	UpdateAt string `json:"update_at"`
	OrderBy  string `json:"order_by"`
}

// ListAdmins 管理员列表
func ListAdmins(requests ListAdminQuery) ([]SysUser, int64, error) {
	var users []SysUser
	var total int64
	offset, limit, err := requests.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	db := ds.DB
	query := db.Model(&SysUser{})
	if requests.Username != "" {
		query = query.Where("username LIKE ?", "%"+requests.Username+"%")
	}
	if requests.Role != 0 {
		query = query.Where("role = ?", requests.Role)
	}
	query.Count(&total)

	if err := query.Order("id " + requests.OrderBy).Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// UpdateUserRequest 更新用户请求结构
type UpdateUserRequest struct {
	UserID   uint   `json:"user_id" binding:"required"`
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Status   *int   `json:"status"`
	IsDelete bool   `json:"is_delete"`
}

// UpdateAdmin 更新管理员信息
// isDelete: 是否是删除操作
// currentRole: 当前操作者的角色，只有超级管理员(role=0)才能删除用户
func UpdateAdmin(userID uint, updates map[string]interface{}, isDelete bool, currentRole int) error {
	// 查询用户是否存在
	var user SysUser
	db := ds.DB
	if err := db.First(&user, userID).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 如果是删除操作，检查当前用户是否有权限删除
	if isDelete {
		// 只有超级管理员(role=0)可以删除用户
		if currentRole != 0 {
			return errors.New("无权限删除用户，需要超级管理员权限")
		}

		// 新增检查：不允许删除超级管理员
		if user.Role == 0 {
			return errors.New("无法删除超级管理员账号")
		}

		// 在删除前设置该用户的token过期
		// 设置token过期时间为当前时间，以使用户无法继续使用该token
		user.AccessToken = "" // 清空token
		now := time.Now()
		user.TokenExpire = &now // 立即过期
		if err := db.Model(&user).Updates(map[string]interface{}{
			"access_token": user.AccessToken,
			"token_expire": user.TokenExpire, // user.TokenExpire is now a pointer
		}).Error; err != nil {
			return errors.New("失效用户token失败: " + err.Error())
		}

		// 执行软删除
		return db.Delete(&user).Error
	}

	// 处理密码更新
	if password, ok := updates["password"].(string); ok && password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("密码加密失败")
		}
		updates["password"] = string(hashedPassword)
	}

	// 执行更新操作
	return db.Model(&user).Updates(updates).Error
}

func UpdateSecret(userName string, secret string) error {
	if err := ds.DB.Table(SysAcctTbl).Where("account = ?", userName).Update("otp_security", secret).Error; err != nil {
		return err
	}
	return nil
}

func EnsureBindSecret(userName string) error {
	if err := ds.DB.Table(SysAcctTbl).Where("account = ?", userName).Update("security_bind", 1).Error; err != nil {
		return err
	}
	return nil
}

type CreateSysAcctReq struct {
	Username  string         `json:"username" binding:"required"`
	Password  string         `json:"password" binding:"required"`
	Role      int            `json:"role"` // 0: 超级管理员，1: 普通管理员
	Nickname  string         `json:"nickname"`
	Roles     []RoleUid      `gorm:"-" binding:"required" zh:"角色" json:"roles"` //角色
	Status    int            `json:"status"`                                    // 1: active, 0: disabled
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func SysAcctCreate(acct *SysUser) error {
	tx := ds.DB.Begin()
	if err := tx.Table(SysAcctTbl).Create(acct).Error; err != nil {
		tx.Rollback()
		return err
	}
	//创建角色
	for _, v := range acct.Roles {
		logger.Infof("v:%v", v)
		if err := RoleUidCreate(tx, acct.ID, acct.Username, v.Role); err != nil {
			if err != nil {
				logger.Errorf("err:%v", err)
				continue
			}
		}
	}
	tx.Commit()
	return nil
}

type BindUserRoleReq struct {
	Role     string `json:"role" binding:"required"`     //角色
	Uid      uint64 `json:"uid" binding:"required"`      //用户ID
	Username string `json:"username" binding:"required"` //用户名
}

// BindRoleUser 绑定角色
func BindRoleUser(query BindUserRoleReq) error {
	tx := ds.DB.Begin()
	//
	err := RoleUidCreate(tx, query.Uid, query.Username, query.Role)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

// AcctInfoByID 获取系统账户
func AcctInfoByID(id uint64) (*SysUser, error) {
	var acct SysUser
	if err := ds.ReadDB.Table(SysAcctTbl).Where("id=?", id).Find(&acct).Error; err != nil {
		return nil, err
	}
	return &acct, nil
}

// AcctInfoGet 获取系统账户
func AcctInfoGet(name string) (*SysUser, error) {
	var acct SysUser
	if err := ds.ReadDB.Table(SysAcctTbl).Where("username=?", name).Find(&acct).Error; err != nil {
		return nil, err
	}
	return &acct, nil
}

// SysAcctList 系统账号列表
func SysAcctList(query *ListAdminQuery) ([]SysUser, int, error) {
	offset, limit, err := query.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	db := ds.ReadDB
	if query.Username != "" {
		db = db.Where("username=?", query.Username)
	}
	/*
		if query.Role != "" {
			uids, err := RoleUidByRole(query.Role)
			if err == nil {
				db = db.Where("id in (?)", uids)
			}
		}
	*/
	count := 0
	var accountList []SysUser
	if err := db.Table(SysAcctTbl).Count(&count).Offset(offset).Limit(limit).Order("id desc").Find(&accountList).Error; err != nil {
		return nil, 0, err
	}
	return accountList, count, nil
}

// AcctSetPwd 重置密码
func AcctSetPwd(id uint64, password string) error {
	db := ds.DB
	data := make(map[string]interface{})
	data["password"] = password
	if err := db.Table(SysAcctTbl).Where("id=?", id).Update(data).Error; err != nil {
		return err
	}
	return nil
}

// AcctSetLogin 修改登陆
func AcctSetLogin(id uint64, count int64) error {
	db := ds.DB
	data := make(map[string]interface{})
	data["login_count"] = count + 1
	data["login_time"] = time.Now()
	if err := db.Table(SysAcctTbl).Where("id=?", id).Update(data).Error; err != nil {
		return err
	}
	return nil
}

// AcctSetStatus 修改账号状态
func AcctSetStatus(id uint64, status uint8) error {
	db := ds.DB
	data := make(map[string]interface{})
	data["status"] = status
	if err := db.Table(SysAcctTbl).Where("id=?", id).Update(data).Error; err != nil {
		return err
	}
	return nil
}

// AcctEdtReq 编辑系统账号
type AcctEdtReq struct {
	ID       uint64 `binding:"required"` //id
	Nickname string `json:"nickname"`
}

func AcctEdt(req *AcctEdtReq) error {
	data := make(map[string]interface{})
	if req.Nickname != "" {
		data["nickname"] = req.Nickname
	}
	if err := ds.DB.Table(SysAcctTbl).Where(" id = ?", req.ID).Update(data).Error; err != nil {
		return err
	}
	return nil
}

// AcctCreate 创建系统账号
func AcctCreate(acct *SysUser) error {
	tx := ds.DB.Begin()
	if err := tx.Table(SysAcctTbl).Create(acct).Error; err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

// ResetGoogle 重置密码
func ResetGoogle(id uint64) error {
	var acct SysUser
	if err := ds.DB.Table(SysAcctTbl).Where("id = ?", id).Find(&acct).Error; err != nil {
		return err
	}
	data := make(map[string]interface{})
	data["security_bind"] = 0
	data["otp_security"] = ""
	if err := ds.DB.Table(SysAcctTbl).Where("id = ?", id).Update(data).Error; err != nil {
		return err
	}
	return nil
}

// AcctDel 删除系统账号
func AcctDel(id uint64) error {
	var data SysUser
	if err := ds.DB.Table(SysAcctTbl).Where("id = ?", id).Find(&data).Error; err != nil {
		return err
	}
	ds.DB.Delete(&data)
	return nil
}

// AccountFind 根据ID查找系统账号
func AccountFind(id int64) (*SysUser, error) {
	var data SysUser
	if err := ds.DB.Table(SysAcctTbl).Where("id=?", id).Find(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

// AccountFindAcct 根据用户名查找系统账号
func AccountFindAcct(acct string) (*SysUser, error) {
	var data SysUser
	if err := ds.DB.Table(SysAcctTbl).Where("username=?", acct).Find(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil

}
