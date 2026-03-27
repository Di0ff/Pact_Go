package main

import (
	"context"
	"os/signal"
	"pact_go/pkg/logger"
	"syscall"
)

type Shutdown struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func NewGS() *Shutdown {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	s := &Shutdown{
		ctx:    ctx,
		cancel: cancel,
	}

	go s.watcher()

	return s
}

func (s *Shutdown) watcher() {
	<-s.ctx.Done()
	logger.Zap.Info("shutdown signal received")
}

func (s *Shutdown) CTX() context.Context {
	return s.ctx
}
