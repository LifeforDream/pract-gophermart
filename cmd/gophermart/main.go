package main

//go:generate go tool swag init -g main.go -d .,../../internal/handler -o ../../docs/swagger --parseInternal

// @title           Gophermart API
// @version         1.0
// @description     Loyalty points accrual/accumulation HTTP API.
// @BasePath        /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	_ "github.com/LifeforDream/pract-gophermart/docs/swagger"
	"github.com/LifeforDream/pract-gophermart/internal/accrualclient"
	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/handler"
	"github.com/LifeforDream/pract-gophermart/internal/logging"
	"github.com/LifeforDream/pract-gophermart/internal/repository/postgres"
	"github.com/LifeforDream/pract-gophermart/internal/router"
	"github.com/LifeforDream/pract-gophermart/internal/service"
	"go.uber.org/zap"
)

func main() {
	serverOptions, err := parseOptions()
	if err != nil {
		log.Fatal(err)
	}
	logger, err := logging.Initialize(serverOptions.LogLevel)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := postgres.Migrate(serverOptions.DatabaseDSN); err != nil {
		logger.Fatal("migrate", zap.Error(err))
	}
	pool, err := postgres.NewPool(ctx, serverOptions.DatabaseDSN)
	if err != nil {
		logger.Fatal("connect to db", zap.Error(err))
	}
	defer pool.Close()

	if serverOptions.JwtSecret == "" {
		logger.Fatal("empty jwt secret")
	}

	tm := auth.NewTokenManager(serverOptions.JwtSecret, serverOptions.JwtTtl)
	userRepo := postgres.NewUserRepository(pool)
	authSvc := service.NewAuthService(userRepo, tm)
	authHandler := handler.NewAuthHandler(authSvc)

	orderRepo := postgres.NewOrderRepository(pool)
	orderSvc := service.NewOrderService(orderRepo)
	orderHandler := handler.NewOrderHandler(orderSvc)

	balanceRepo := postgres.NewBalanceRepository(pool)
	withdrawalsRepo := postgres.NewWithdrawalRepository(pool)
	balanceSvc := service.NewBalanceService(balanceRepo, withdrawalsRepo)
	balanceHandler := handler.NewBalanceHandler(balanceSvc)

	r := router.NewRouter(router.Handlers{
		Auth:    authHandler,
		Order:   orderHandler,
		Balance: balanceHandler,
	}, tm)

	srv := &http.Server{
		Addr:    serverOptions.RunAddr,
		Handler: r,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("Running server", zap.String("address", serverOptions.RunAddr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	accrualHTTPClient := accrualclient.New(serverOptions.AccrualServiceAddr, logger)
	poller := service.NewAccrualPoller(orderRepo, accrualHTTPClient, logger, serverOptions.AccrualPollInterval, serverOptions.AccrualBatchSize, serverOptions.PollerWorkerCount)

	pollerCtx, stopPoller := context.WithCancel(context.Background())
	pollerDone := make(chan struct{})
	go func() {
		poller.Run(pollerCtx)
		close(pollerDone)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	case err := <-serverErr:
		logger.Error("server error", zap.Error(err))
	}

	// after SIGINT we give server 5 seconds to cleanup
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	stopPoller()
	<-pollerDone
	if err != nil {
		logger.Fatal("Failed to gracefully shutdown the server", zap.Error(err))
	}
}
