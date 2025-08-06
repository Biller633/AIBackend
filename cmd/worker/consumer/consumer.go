package consumer

import (
	"aibackend/common/logger"
	"aibackend/common/queue"
	"aibackend/conf"
	"aibackend/models"
	"encoding/json"

	"github.com/nsqio/go-nsq"
)

type RobotConsumer struct {
	c *nsq.Consumer
}

// Start ...
func (w *RobotConsumer) Start() error {
	nsqdAddr := conf.GlobalCfg.CommonCfg.Nsq.NsqdTcpAddr //输入正确的nsq链接地址
	if err := w.c.ConnectToNSQD(nsqdAddr); err != nil {
		return err
	}
	<-w.c.StopChan
	return nil
}

// Stop ...
func (w *RobotConsumer) Stop() error {
	w.c.Stop()
	return nil
}

// Build ...
func (w *RobotConsumer) Build() error {
	nsqConfig := nsq.NewConfig()
	nsqConfig.MaxInFlight = 1
	nsqConfig.MsgTimeout = 120
	c, err := nsq.NewConsumer(models.RobotTopic, models.RobotChan, nsqConfig)
	if err != nil {
		return err
	}
	c.AddConcurrentHandlers(nsq.HandlerFunc(w.HandleMessage), 64)
	w.c = c
	return nil
}

func (w *RobotConsumer) HandleMessage(message *nsq.Message) error {
	resp := new(queue.TxMsg)
	if err := json.Unmarshal(message.Body, resp); err != nil {
		logger.Error(err)
		return nil
	}
	logger.Infof("msg:%+v", resp)
	robot, err := models.RobotFindById(int64(resp.Uid))

	if err != nil {
		logger.Infof("err:%v", err)
		return err
	}

	switch resp.TxType {
	case 1: //启动
		if robot.Status == models.StatusRunning {
			logger.Infof("robot is already running")
			return nil
		}
		if robot.Status == models.StatusDisabled {
			logger.Infof("robot is already disabled")
			return nil
		}
		models.InitTaskWorker(robot)
		break
	case 2: //停止
		if robot.Status != models.StatusRunning {
			logger.Infof("robot is not running")
			return nil
		}

		err := models.StopTaskWorker(robot)

		if err != nil {
			return err
		}
		logger.Infof("协程终止成功")
		break
	default:
		break
	}
	return nil
}
