package push

import (
	"aibackend/common/logger"
	"aibackend/common/queue"
)

func PushNsq(msg *queue.TxMsg, topic string) error {
	logger.Infof("推送NSQ:%+v", msg)
	if err := queue.Publish(queue.NsqProducer, topic, msg); err != nil {
		logger.Info("推送任务失败:", err)
		return err
	}
	return nil

}
