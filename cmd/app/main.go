// @title App API
// @version 1.0
// @description 用户端服务 API 文档
// @host localhost:8080
// @BasePath /

package main

import (
	"aibackend/common/cache"
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/queue"
	"aibackend/common/utils"
	"aibackend/conf"
	"aibackend/models"
	"fmt"
	"github.com/BurntSushi/toml"
)

func main() {
	_, err := toml.DecodeFile("config.toml", &conf.GlobalCfg.CommonCfg)
	if err != nil {
		fmt.Println(err)
		return
	}

	logger.InitLogger(conf.GlobalCfg.CommonCfg.Logging)
	ds.InitDS(conf.GlobalCfg.CommonCfg) //初始化数据库
	models.Migration()
	defer logger.SyncLogs()
	utils.InitHttpClient()
	queue.NsqProducer, err = queue.NewNsqProducer(conf.GlobalCfg.CommonCfg.Nsq.NsqdTcpAddr)
	if err := cache.InitRedisLock(conf.GlobalCfg.CommonCfg.Redis.Server, 10); err != nil {
		logger.Errorf("连接redis出错:%v", err)
		return
	}
	Start()
}
