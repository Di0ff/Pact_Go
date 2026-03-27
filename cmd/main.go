package main

import (
	"net"
	"pact_go/api"
	tg "pact_go/gen"
	"pact_go/internal/client"
	"pact_go/internal/config"
	"pact_go/internal/store"
	"pact_go/pkg/logger"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	cfg := config.Load()
	logger.Run()
	defer func() { _ = logger.Zap.Sync() }()
	st := store.New()
	cl := client.New(cfg.ID, cfg.Hash)
	gs := NewGS()
	logger.Zap.Info("starting gRPC server", zap.String("addr", cfg.Addr))
	ls, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		logger.Zap.Fatal("failed to listen", zap.Error(err))
	}

	g := grpc.NewServer()
	tg.RegisterTelegramServiceServer(g, api.New(st, cl))
	reflection.Register(g)

	errCh := make(chan error, 1)
	go func() {
		errCh <- g.Serve(ls)
	}()

	<-gs.CTX().Done()
	g.GracefulStop()

	if err = <-errCh; err != nil {
		logger.Zap.Fatal("failed to serve", zap.Error(err))
	}
}
