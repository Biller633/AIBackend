package models

import (
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/permission"
	"golang.org/x/crypto/bcrypt"
)

func Migration() {
	var tables []interface{}

	tables = append(tables, WhiteIp{})
	tables = append(tables, SysUser{})
	tables = append(tables, Role{})
	tables = append(tables, RoleUid{})
	tables = append(tables, AiRobot{})
	for _, v := range tables {
		ds.DB.AutoMigrate(v)
	}
}
func AdminSeed() {
	RoleSeed()
	RoleSeedAdmin()
	AcctSeed()
}

func RoleSeed() {
	var role Role
	role.Desc = "admin"
	role.RoleName = "管理员"
	role.Role = "admin"
	role.Path = "/api/v1/*"
	if err := RoleCreate(&role, 0); err != nil {
		logger.Infof("err:%v", err)
	}
}

func RoleSeedAdmin() {
	var role Role
	role.Desc = "admin"
	role.RoleName = "管理员"
	role.Role = "agent"
	role.Path = "/api/v1/*"
	if err := RoleCreate(&role, 1); err != nil {
		logger.Infof("err:", err)
	}
}

func AcctSeed() {
	var user SysUser
	user.Username = "admin"
	user.Nickname = "管理员"
	user.Status = 1
	encryt, err := bcrypt.GenerateFromPassword([]byte("567!@#aba"), 10)
	if err != nil {
		logger.Errorf("%v", err)
		return
	}
	user.Password = string(encryt)
	user.Roles = append(user.Roles, RoleUid{Role: "admin", RoleName: "管理员"})
	SysAcctCreate(&user)
	permission.Enforcer.AddPolicy("admin", "/api/v1/*", "POST")
}
