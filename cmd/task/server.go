package main

import (
	"aibackend/cmd/task/work"
	"aibackend/common/logger"
	"context"
	"os"
	"os/signal"

	"golang.org/x/sync/errgroup"
)

type Server struct {
}

// NewServer ...
func NewServer() (*Server, error) {
	s := &Server{}
	return s, nil
}

func (s *Server) run() error {
	wg, _ := errgroup.WithContext(context.Background())
	_, cancel := context.WithCancel(context.Background())
	wg.Go(func() error {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, os.Kill)
		<-quit
		cancel()
		logger.Info("Shutdown Server ...")
		return nil
	})
	wg.Go(func() error {
		work.Dowork()
		return nil
	})

	return wg.Wait()
}
