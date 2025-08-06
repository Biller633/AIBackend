package queue

import (
	"encoding"
	"time"

	"github.com/nsqio/go-nsq"
)

type NsqMessage interface {
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

// Publish 发布消息
func Publish(producer *nsq.Producer, topic string, msg NsqMessage) error {
	data, err := msg.MarshalBinary()
	if err != nil {
		return err
	}
	return producer.Publish(topic, data)
}

// DeferredPublish 延迟发布消息
func DeferredPublish(producer *nsq.Producer, topic string, delay time.Duration, msg NsqMessage) error {
	data, err := msg.MarshalBinary()
	if err != nil {
		return err
	}
	return producer.DeferredPublish(topic, delay, data)
}

// NewNsqProducer 创建消息生产者
func NewNsqProducer(nsqdTcpAddr string) (p *nsq.Producer, e error) {
	nsqCfg := nsq.NewConfig()
	nsqCfg.MaxRequeueDelay = 1 * time.Hour

	p, err := nsq.NewProducer(nsqdTcpAddr, nsqCfg)
	if err != nil {
		e = err
		return
	}
	err = p.Ping()
	if err != nil {
		e = err

	}
	return
}
