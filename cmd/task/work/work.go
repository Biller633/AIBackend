package work

import (
	"aibackend/cmd/admin/push"
	"aibackend/common/cache"
	"aibackend/common/logger"
	"aibackend/common/queue"
	"aibackend/models"
	"fmt"
	"github.com/go-co-op/gocron"
	"strconv"
	"time"
)

// Dowork 定时任务c
func Dowork() {
	scheduler := gocron.NewScheduler(time.Local)
	_, err := scheduler.Every(1).Minute().Do(func() {
		logger.Infof("这里是定时任务c")
		StartRobotWork()
		return
	})
	if err != nil {
		fmt.Println("定时任务创建失败：", err)
		return
	}

	scheduler.StartBlocking()
}

// ClearRobot 定期清理无用的机器人
func ClearRobot() {
	scheduler := gocron.NewScheduler(time.Local)
	_, err := scheduler.Every(1).Day().At("00:00").Do(func() {
		logger.Infof("清理无用的机器人")
		return
	})
	if err != nil {
		fmt.Println("定时任务创建失败：", err)
		return
	}
	scheduler.StartBlocking()
}

func StartRobotWork() {
	logger.Infof("开始定时任务")
	robots := models.GetAllRobot()
	for _, robot := range robots {
		key := fmt.Sprintf("robot:%d", robot.ID)
		val, err := cache.RedisLock.Get(key)
		if err == nil {
			continue
		}
		if val == strconv.FormatUint(robot.ID, 10) {
			logger.Infof("机器人 %d 已经在运行", robot.ID)
			continue
		}
		txMsg := &queue.TxMsg{}
		txMsg.Uid = robot.ID
		txMsg.TxType = 1
		err = push.PushNsq(txMsg, models.RobotTopic)
		if err != nil {
			logger.Info(err.Error())
			cache.RedisLock.Del(models.RobotRunKey + strconv.FormatInt(int64(robot.ID), 10))
			continue
		}
	}
}
