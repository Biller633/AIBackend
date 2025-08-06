package queue

import (
	"aibackend/common/logger"
	"context"
	"os"
	"os/signal"

	"github.com/nsqio/go-nsq"
	"golang.org/x/sync/errgroup"
)

type ConsumerBase struct {
	nsqdTcpAddrs []string
}

// Consumer 消费接口
type Consumer interface {
	Build() error
	HandleMessage(message *nsq.Message) error
	Start() error
	Stop() error
}

// ConsumeServe 消费者服务
type ConsumeServer struct {
	consumers []Consumer
}

// Run ...
func (c *ConsumeServer) Run() error {
	wg, _ := errgroup.WithContext(context.Background())
	for i := range c.consumers {
		consumer := c.consumers[i]
		wg.Go(func() error {
			return consumer.Start()
		})
	}

	wg.Go(func() error {
		// close nsq consumers
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, os.Kill)
		<-quit
		logger.Infof("stopping all consumers...")
		for i := range c.consumers {
			consumer := c.consumers[i]
			go consumer.Stop()
		}
		logger.Infof("all consumers stopped")
		return nil
	})
	return wg.Wait()
}

func newConsumerBase() ConsumerBase {
	return ConsumerBase{}
}
