package robots

import "github.com/gin-gonic/gin"

func InitRoute(router *gin.RouterGroup) {
	sysRouter := router.Group("/v1/robot")
	sysRouter.POST("robotStop", AiRobotStop)
	sysRouter.POST("robotStart", AiRobotStart)
	sysRouter.POST("robotDisable", AiRobotDisable)
	sysRouter.POST("robotEnable", AiRobotEnable)
	sysRouter.GET("robotList", AiRobotList)
	sysRouter.POST("robotCreate", AiRobotCreate)
	sysRouter.POST("robotUpdate", AiRobotUpdate)
	sysRouter.POST("robotDelete", AiRobotDelete)
	sysRouter.GET("getRobotByName", AiRobotGetByName)
	sysRouter.GET("getRobot", AiRobotGet)
	sysRouter.GET("aiRobotDashboard", AiRobotDashboard)
	sysRouter.GET("getBalance", AiRobotBalance)
	sysRouter.POST("robotOnline", AiRobotOnline)
	sysRouter.GET("getNewAccount", CreateNewAccount)
}
