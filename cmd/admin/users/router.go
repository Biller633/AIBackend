package users

import (
	"github.com/gin-gonic/gin"
)

func InitRoute(router *gin.RouterGroup) {
	sysRouter := router.Group("/v1/user")
	sysRouter.POST("update", UpdateSysUser)
	sysRouter.POST("add", AddUser)
	sysRouter.GET("list", ListSysUser)
	sysRouter.GET("info", GetUserInfo)
	sysRouter.GET("roleList", RoleList)
	sysRouter.POST("roleAdd", RoleAdd)
	sysRouter.POST("roleBindUser", BindUserRole)
	sysRouter.GET("getUserRole", GetUserRole)
	sysRouter.POST("roleDelete", RoleDelete)
	sysRouter.POST("roleUpdate", RoleUpdate)
	sysRouter.GET("roleUidDel", RoleUidDel)
}
