package main

import (
	"aibackend/cmd/worker/consumer"
	"aibackend/common/logger"
	"aibackend/common/queue"
	"context"
	"os"
	"os/signal"

	"golang.org/x/sync/errgroup"
)

type Server struct {
	consumers []queue.Consumer
}

// NewServer ...
func NewServer() (*Server, error) {
	s := new(Server)
	s.consumers = []queue.Consumer{
		&consumer.RobotConsumer{},
	}
	return s, nil
}
func (s *Server) Run() error {
	wg, _ := errgroup.WithContext(context.Background())
	for i := range s.consumers {
		c := s.consumers[i]
		if err := c.Build(); err != nil {
			logger.Errorf("err: %+v", err)
			return err
		}
		wg.Go(func() error {
			if err := c.Start(); err != nil {
				logger.Infof("err:%v", err)
				return err
			}
			logger.Info("connect nsql sucess")
			return nil
		})
	}
	wg.Go(func() error {
		// close nsq consumers
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, os.Kill)
		<-quit
		logger.Infof("stopping all consumers...")
		for i := range s.consumers {
			consumer := s.consumers[i]
			go consumer.Stop()
		}
		logger.Infof("all consumers stopped")
		return nil
	})

	return wg.Wait()
}
