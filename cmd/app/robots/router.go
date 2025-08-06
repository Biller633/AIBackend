package robots

import "github.com/gin-gonic/gin"

func InitRoute(router *gin.RouterGroup) {
	sysRouter := router.Group("/app/v1/robot")
	sysRouter.POST("aiRobotRun", AiRobotRun)
}
