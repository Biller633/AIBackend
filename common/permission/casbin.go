package permission

import (
	"errors"

	"github.com/casbin/casbin"
	"github.com/casbin/gorm-adapter"
	"github.com/jinzhu/gorm"
)

var PO *gormadapter.Adapter
var Enforcer *casbin.Enforcer

func InitCasbin(db *gorm.DB) error {
	if db == nil {
		return errors.New("数据库未初始化")
	}
	PO = gormadapter.NewAdapterByDB(db) // 这里也可以使用原生字符串方式    //
	if PO == nil {
		return errors.New("casbin 适配器出错")
	}
	Enforcer = casbin.NewEnforcer("./auth_model.conf", PO) // 开启权限认证日志
	Enforcer.EnableLog(true)                               // 加载数据库中的策略
	err := Enforcer.LoadPolicy()
	if err != nil {
		return err
	}
	return nil

}
