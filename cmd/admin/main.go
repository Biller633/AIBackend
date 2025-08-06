package main

import (
	"aibackend/common/cache"
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/permission"
	"aibackend/common/queue"
	"aibackend/common/trans"
	"aibackend/common/utils"
	"aibackend/conf"
	"aibackend/models"
	"fmt"
	"github.com/BurntSushi/toml"
)

// main 是程序的入口函数
// @title AI Backend API
// @version 1.0
// @description AI机器人和用户角色管理的后端服务
// @termsOfService http://example.com/terms/

// @contact.name API Support
// @contact.url http://example.com/support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8081
// @BasePath /v1
func main() {
	_, err := toml.DecodeFile("config.toml", &conf.GlobalCfg.CommonCfg)
	if err != nil {
		fmt.Println(err)
		return
	}

	logger.InitLogger(conf.GlobalCfg.CommonCfg.Logging)
	ds.InitDS(conf.GlobalCfg.CommonCfg) //初始化数据库
	if err := cache.InitRedisLock(conf.GlobalCfg.CommonCfg.Redis.Server, 10); err != nil {
		logger.Errorf("连接redis出错:%v", err)
		return
	}
	queue.NsqProducer, err = queue.NewNsqProducer(conf.GlobalCfg.CommonCfg.Nsq.NsqdTcpAddr)

	models.Migration()
	if err := permission.InitCasbin(ds.DB); err != nil {
		logger.Info("启动错误-权限1初始化错误:", err)
		return
	}
	models.AdminSeed()

	defer logger.SyncLogs()
	trans.ErrTrans, err = trans.NewTrans()
	if err != nil {
		logger.Info("初始化错误翻译出错:", err)
		return
	}

	utils.InitHttpClient()

	Start()
}
