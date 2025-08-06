package main

import (
	"aibackend/models"
	"fmt"

	_ "aibackend/cmd/task/work"
	"aibackend/common/cache"
	"aibackend/common/ds"
	"aibackend/common/logger"
	"aibackend/common/queue"
	"aibackend/common/utils"
	"aibackend/conf"
	_ "aibackend/models"

	"github.com/BurntSushi/toml"
)

func main() {
	_, err := toml.DecodeFile("config.toml", &conf.GlobalCfg.CommonCfg)
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = toml.DecodeFile("config.toml", &conf.GlobalCfg.AppCfg)
	if err != nil {
		fmt.Println(err)
		return
	}
	logger.InitLogger(conf.GlobalCfg.CommonCfg.Logging)
	ds.InitDS(conf.GlobalCfg.CommonCfg) //初始化数据库
	models.Migration()
	utils.InitHttpClient()
	if err := cache.InitRedisLock(conf.GlobalCfg.CommonCfg.Redis.Server, 10); err != nil {
		logger.Errorf("连接redis出错:%v", err)
		return
	}
	queue.NsqProducer, err = queue.NewNsqProducer(conf.GlobalCfg.CommonCfg.Nsq.NsqdTcpAddr)
	if err != nil {
		logger.Info("new nsq err:", err)
		return
	}

	server := new(Server)
	server.run()
}
