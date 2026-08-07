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
	"errors"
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
	"golang.org/x/sync/errgroup"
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
		logger.Error("migrate", "error", err)
		os.Exit(1)
	}
	pool, err := postgres.NewPool(ctx, serverOptions.DatabaseDSN)
	if err != nil {
		logger.Error("connect to db", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if serverOptions.JwtSecret == "" {
		logger.Error("empty jwt secret")
		os.Exit(1)
	}

	tm := auth.NewTokenManager(serverOptions.JwtSecret, serverOptions.JwtTtl)
	userRepo := postgres.NewUserRepository(pool)
	authSvc := service.NewAuthService(userRepo, tm)
	authHandler := handler.NewAuthHandler(authSvc)

	orderRepo := postgres.NewOrderRepository(pool)
	orderSvc := service.NewOrderService(orderRepo)
	orderHandler := handler.NewOrderHandler(orderSvc, logger)

	balanceRepo := postgres.NewBalanceRepository(pool)
	withdrawalsRepo := postgres.NewWithdrawalRepository(pool)
	balanceSvc := service.NewBalanceService(balanceRepo, withdrawalsRepo)
	balanceHandler := handler.NewBalanceHandler(balanceSvc, logger)

	r := router.NewRouter(router.Handlers{
		Auth:    authHandler,
		Order:   orderHandler,
		Balance: balanceHandler,
	}, tm)

	srv := &http.Server{
		Addr:    serverOptions.RunAddr,
		Handler: r,
	}

	accrualHTTPClient := accrualclient.New(serverOptions.AccrualServiceAddr, logger)
	poller, err := service.NewAccrualPoller(orderRepo, accrualHTTPClient,
		service.WithLogger(logger),
		service.WithInterval(serverOptions.AccrualPollInterval),
		service.WithBatchSize(serverOptions.AccrualBatchSize),
		service.WithWorkerCount(serverOptions.PollerWorkerCount),
	)
	if err != nil {
		logger.Error("error in poller init", "error", err)
		os.Exit(1)
	}

	g, gctx := errgroup.WithContext(ctx)

	// run server
	g.Go(func() error {
		logger.Info("Running server", "address", serverOptions.RunAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	// run poller
	g.Go(func() error {
		poller.Run(gctx)
		return nil
	})

	// catch either poller or server stopping
	g.Go(func() error {
		<-gctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	})

	if err := g.Wait(); err != nil {
		logger.Error("shutdown", "error", err)
		os.Exit(1)
	}
}
