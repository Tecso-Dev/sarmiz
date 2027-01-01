package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"
	kitconfig "github.com/Tecso-Dev/sarmiz/libs/go/kit/config"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/db"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/events"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/grpcserver"
	"github.com/Tecso-Dev/sarmiz/libs/go/kit/log"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/config"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/handler"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/repository"
	"github.com/Tecso-Dev/sarmiz/services/order/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg := kitconfig.MustLoad[config.Config]()
	logger := log.New(cfg.Service, cfg.Env)

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	publisher := events.NewNatsPublisher(cfg.NATSURL, logger)
	publisher.Start(ctx)
	defer publisher.Close()

	relayCtx, cancelRelay := context.WithCancel(ctx)
	relay := events.NewRelay(pool, publisher, logger)
	relayDone := make(chan struct{})
	go func() {
		defer close(relayDone)
		relay.Run(relayCtx)
	}()
	defer func() {
		cancelRelay()
		<-relayDone
	}()

	srv := grpcserver.New(logger)
	srv.Health().Register("postgres", func(ctx context.Context) error {
		return pool.Ping(ctx)
	})

	orderRepo := repository.NewPostgresOrderRepository(pool)
	orderService := service.NewOrderService(orderRepo)
	orderv1.RegisterOrderServiceServer(srv, handler.NewOrder(orderService))

	if err := srv.Run(ctx, cfg.GRPCAddr, cfg.HTTPAddr); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
