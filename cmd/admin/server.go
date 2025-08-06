package main

import (
	"aibackend/cmd/admin/robots"
	"aibackend/common/permission"
	"aibackend/conf"
	"aibackend/middleware"
	"aibackend/models"
	swaggerFiles "github.com/swaggo/files"
	"net/http"
	"time"

	"aibackend/cmd/admin/users"

	jwt "github.com/appleboy/gin-jwt"
	"github.com/gin-gonic/gin"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Start() {
	router := gin.Default()
	authMiddleware := &jwt.GinJWTMiddleware{
		Realm:      "Shiro Realm",
		Key:        []byte(conf.GlobalCfg.CommonCfg.Jwt.AuthKey),
		Timeout:    conf.GlobalCfg.CommonCfg.Jwt.Timeout * time.Hour,
		MaxRefresh: conf.GlobalCfg.CommonCfg.Jwt.MaxRefresh * time.Minute,
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*models.SysUser); ok {
				roles, _ := models.RoleByUid(uint64(v.ID))
				return jwt.MapClaims{
					models.ClaimUserName:  v.Username,
					models.ClaimUserID:    v.ID,
					models.ClaimUserRoles: roles,
				}
			}
			return jwt.MapClaims{}
		},
		LoginResponse: func(c *gin.Context, code int, token string, expired time.Time) {
			var response models.RespData
			response.Code = 200
			response.Data = &LoginData{Token: token, TokenType: "Bearer"}
			c.JSON(http.StatusOK, &response)
		},

		Authenticator: func(c *gin.Context) (interface{}, error) {
			user, err := users.UserLogin(c)
			if err != nil {
				return nil, err
			}
			//var loginRecord models.SysLoginLog
			//loginRecord.Ip = c.ClientIP()
			//loginRecord.Account = user.Username
			//go models.SysLoginLogCreate(&loginRecord)
			return user, nil
		},

		TokenLookup:   "header: Authorization, query: token, cookie: jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	}
	router.Use(middleware.CrosHandler())
	router.Use(gin.Recovery())
	//开启文档
	if conf.GlobalCfg.AppCfg.Debug == 1 {
		rs := router.Group("/swagger")
		rs.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
	router.Use(middleware.IPAuth())
	r := router.Group("/api")
	//登录请求不需要token
	r.POST("/login", authMiddleware.LoginHandler)
	r.POST("/logout", users.LogOut)

	r.Use(authMiddleware.MiddlewareFunc())
	r.Use(middleware.SysBanAuth())
	r.Use(authMiddleware.MiddlewareFunc(), middleware.NewAuthorizer(permission.Enforcer))
	//系统账号管理
	r.Use(middleware.Csp())
	users.InitRoute(r)
	robots.InitRoute(r)
	err := router.Run(conf.GlobalCfg.CommonCfg.Server.Bind)
	if err != nil {
		return
	}
}

type LoginData struct {
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
}
