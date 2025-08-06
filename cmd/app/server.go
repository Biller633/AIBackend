package main

import (
	"aibackend/cmd/app/robots"
	"aibackend/conf"
	"aibackend/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Start() {
	router := gin.Default()
	router.Use(middleware.ApiKeyAuthMiddleware())
	router.Use(gin.Recovery())
	//开启文档
	if conf.GlobalCfg.AppCfg.Debug == 1 {
		rs := router.Group("/swagger")
		rs.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	r := router.Group("/api")
	robots.InitRoute(r)
	err := router.Run(conf.GlobalCfg.CommonCfg.Server.Bind)
	if err != nil {
		return
	}
}
