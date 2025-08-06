package models

import (
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/permission"
	"errors"
	"fmt"

	"github.com/jinzhu/gorm"
)

const RoleTbl = "roles"

// 角色
type Role struct {
	ModelHead
	RoleName string `gorm:"not null;comment:'角色别名,中文表示'" binding:"required" zh:"角色名称" json:"roleName"`                        //角色名称
	Role     string `gorm:"not null;unique_index:role_rp_uindex;comment:'角色名称,用英文表示'" binding:"required" zh:"角色" json:"role"` //角色
	Path     string `gorm:"not null;unique_index:role_rp_uindex;comment:'路径'" binding:"required" zh:"权限路径" json:"path"`       //路径
	Method   string `gorm:"not null;comment:'方法'" json:"-"`
	Desc     string `gorm:"comment:'角色描述'" json:"-"`
}

func RoleFind(role string) (*Role, error) {
	db := ds.ReadDB
	var data Role
	if err := db.Table(RoleTbl).Where("role=?", role).Find(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

// 角色和用户对应表
type RoleUid struct {
	ModelHead
	Uid      uint64 `gorm:"not null;unique_index:roleuid_ur_uindex;comment:'用户'" json:"-"`
	Role     string `gorm:"not null;unique_index:roleuid_ur_uindex;comment:'角色名称'" binding:"required" json:"role"` //角色
	RoleName string `gorm:"not null;comment:'角色别名'" binding:"required" json:"roleName"`                            //角色名
}

type RoleListQuery struct {
	PageQuery
}

func RoleList(query *RoleListQuery) ([]Role, int, error) {
	offset, limit, err := query.GetOffset()
	if err != nil {
		return nil, 0, err
	}
	count := 0
	var roleList []Role
	if err := ds.ReadDB.Table(RoleTbl).Count(&count).Offset(offset).Limit(limit).Find(&roleList).Error; err != nil {
		return nil, 0, err
	}
	return roleList, count, nil

}

func RoleGet(name string) (*Role, error) {
	var role Role
	if err := ds.ReadDB.Table(RoleTbl).Where("role=?", name).Find(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

/*
*
casbin 描述
p 代表的是策略 v0: 策略角色,v1:控制路径,v2:控制请求方法
g 代表的是角色 v0: 用户, v1:角色
*/
func RoleCreate(req *Role, methodType int) error {
	if methodType != 0 && methodType != 1 {
		return errors.New("方法不支持")
	}
	tx := ds.DB.Begin()
	var role Role
	//检查是否已存在
	var temp Role
	var err error
	if err = tx.Table("roles").Where("role=?", req.Role).Where("path=?", req.Path).Find(&temp).Error; err == nil {
		tx.Rollback()
		return errors.New("已存在相同的角色和权限")
	}
	if err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}
	//如果是软删除
	/*
		var tmp Role
		if err := tx.Table("roles").Unscoped().Where("role=?", req.Role).Where("deleted_at>?", 0).Find(&tmp).Error; err == nil {
			if err := tx.Table("roles").Unscoped().Where("role=?", req.Role).Update("deleted_at", nil).Error; err != nil {
				tx.Rollback()
				return err
			}
			tx.Commit()
			return nil
		}
	*/
	role.Role = req.Role
	role.RoleName = req.RoleName
	role.Desc = req.Desc
	role.Path = req.Path
	role.Method = req.Method
	if err := tx.Table("roles").Create(&role).Error; err != nil {
		tx.Rollback()
		return err
	}
	if methodType == 0 {
		logger.Infof("申请get:%v", req)
		res := permission.Enforcer.AddPolicy(req.Role, req.Path, "GET")
		if !res {
			tx.Rollback()
			return errors.New("角色已拥有,无法重复添加")
		}
		logger.Infof("申请post:%v", req)
		res = permission.Enforcer.AddPolicy(req.Role, req.Path, "POST")
		if !res {
			tx.Rollback()
			return errors.New("角色已拥有,无法重复添加")
		}
	}
	if methodType == 1 {
		res := permission.Enforcer.AddPolicy(req.Role, req.Path, "GET")
		if !res {
			tx.Rollback()
			return errors.New("角色已拥有,无法重复添加")
		}
	}
	tx.Commit()
	return nil
}

// 创建角色和用户对应关系
func RoleUidCreate(tx *gorm.DB, uid uint64, userName string, role string) error {
	//查询是否存在角色
	var roleData Role
	if err := tx.Table("roles").Where("role=?", role).Find(&roleData).Error; err != nil {
		tx.Rollback()
		return err
	}
	tableName := "role_uids"
	var ru RoleUid
	ru.Role = role
	ru.Uid = uid
	ru.RoleName = roleData.RoleName
	if err := tx.Table(tableName).Create(&ru).Error; err != nil {
		if err := ds.DB.Table(tableName).Save(&ru).Error; err != nil {
			tx.Rollback()
		}
		return err
	}

	if !permission.Enforcer.AddRoleForUser(userName, role) {
		tx.Rollback()
		return errors.New("用户已拥有该角色,无需重复添加")
	}

	tx.Commit()
	return nil
}

// 获取用户有哪些角色
func RoleUidByUid(uid uint64) ([]RoleUid, error) {
	db := ds.DB
	tableName := "role_uids"
	var data []RoleUid

	if err := db.Table(tableName).Where("uid=?", uid).Find(&data).Error; err != nil {
		logger.Info("err:", err)
		return nil, err
	}
	return data, nil
}

func RoleByUid(uid uint64) ([]string, error) {
	items, err := RoleUidByUid(uid)
	if err != nil {
		return nil, err
	}
	data := make([]string, 0)
	for _, v := range items {
		data = append(data, v.Role)
	}
	return data, nil

}

func RoleUidByRole(role string) ([]uint64, error) {
	db := ds.ReadDB
	tableName := "role_uids"
	var data []RoleUid
	if err := db.Select("uid").Table(tableName).Where("role=?", role).Find(&data).Error; err != nil {
		return nil, err
	}
	var items []uint64
	for _, v := range data {
		items = append(items, v.Uid)
	}
	return items, nil
}

// 删除角色
type RoleDelReq struct {
	ID uint64 `binding:"required"`
}

func RoleDel(id int64) error {
	var data Role
	tableName := "roles"
	if err := ds.DB.Table(tableName).Where("id = ?", id).Find(&data).Error; err != nil {
		return err
	}
	ds.DB.Delete(&data)
	ok := permission.Enforcer.RemovePolicy(data.Role, data.Path, data.Method)
	if ok {
		logger.Info(data.RoleName + "删除成功")
	}
	return nil
}

type RoleUidDelReq struct {
	Uid  int64  `binding:"required"`
	Role string `binding:"required"`
}

func RoleUidDel(uid int64, role string) error {
	var data RoleUid
	var user SysUser
	tableName := "role_uids"
	if err := ds.DB.Table(tableName).Where("role = ?", role).Where("uid = ?", uid).Find(&data).Error; err != nil {
		return err
	}

	if err := ds.DB.Table(SysAcctTbl).Where("id = ?", uid).Find(&user).Error; err != nil {
		return err
	}

	ds.DB.Delete(&data)
	success := permission.Enforcer.RemoveGroupingPolicy(user.Username, role)
	if success {
		fmt.Println("绑定删除成功")
	}

	return nil
}

type UpdateRoleReq struct {
	ID       uint64 `json:"id"`
	RoleName string `json:"roleName"`
	Role     string `json:"role"`
	Path     string `json:"path"`
	Method   string `json:"method"`
	Desc     string `json:"desc"`
}

func RoleUpdate(req *Role) error {
	var data Role
	if err := ds.DB.Table(RoleTbl).Where("id = ?", req.ID).Find(&data).Error; err != nil {
		return err
	}
	roleData := make(map[string]interface{})
	roleData["role_name"] = req.RoleName
	roleData["path"] = req.Path
	roleData["role"] = req.Role
	roleData["method"] = req.Method
	roleData["desc"] = req.Desc
	if err := ds.DB.Table(RoleTbl).Where("id = ?", req.ID).Updates(req).Error; err != nil {
		return err
	}
	permission.Enforcer.DeleteRole(data.Role)
	permission.Enforcer.AddPolicy(req.Role, req.Path)
	return nil
}
