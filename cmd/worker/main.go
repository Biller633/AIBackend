package main

import (
	"aibackend/models"
	"fmt"

	_ "aibackend/cmd/task/work"
	"aibackend/common/cache"
	"aibackend/common/ds"
	"aibackend/common/logger"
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
	if err := cache.InitRedisLock(conf.GlobalCfg.CommonCfg.Redis.Server, 10); err != nil {
		logger.Errorf("连接redis出错:%v", err)
		return
	}
	defer logger.SyncLogs()

	logger.Infof("初始化")
	server, err := NewServer()
	if err != nil {
		logger.Infof("err:%v", err)
		return
	}
	err = server.Run()
	if err != nil {
		logger.Infof("err:%v", err)
		return
	}

}
