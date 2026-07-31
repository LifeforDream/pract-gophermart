package main

import (
	"flag"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
)

type ServerOptions struct {
	RunAddr             string        `env:"RUN_ADDRESS"`
	DatabaseDSN         string        `env:"DATABASE_URI"`
	AccrualServiceAddr  string        `env:"ACCRUAL_SYSTEM_ADDRESS"`
	AccrualBatchSize    int           `env:"ACCRUAL_BATCH_SIZE"`
	AccrualPollInterval time.Duration `env:"ACCRUAL_POLL_INTERVAL"`
	PollerWorkerCount   int           `env:"WORKER_COUNT"`
	JwtSecret           string        `env:"JWT_SECRET"`
	JwtTtl              time.Duration `env:"JWT_TTL"`
	LogLevel            string        `env:"LOG_LEVEL"`
}

func parseOptions(args ...string) (*ServerOptions, error) {
	var serverOptions ServerOptions
	fs := flag.NewFlagSet("server", flag.ContinueOnError)

	fs.StringVar(&serverOptions.RunAddr, "a", "localhost:8080", "address and port to run server")
	fs.StringVar(&serverOptions.DatabaseDSN, "d", "", "connection string to connect to database")
	fs.StringVar(&serverOptions.AccrualServiceAddr, "r", "", "address of accrual system")
	fs.IntVar(&serverOptions.AccrualBatchSize, "b", 20, "batch size of background order poller")
	fs.DurationVar(&serverOptions.AccrualPollInterval, "i", 2*time.Second, "interval of polling accrual service")
	fs.IntVar(&serverOptions.PollerWorkerCount, "w", 5, "worker pool size")
	fs.StringVar(&serverOptions.JwtSecret, "s", "", "jwt secret for auth")
	fs.DurationVar(&serverOptions.JwtTtl, "t", 3*time.Hour, "ttl for jwt token")
	fs.StringVar(&serverOptions.LogLevel, "l", "info", "log level (debug, info, warn, error)")

	if args == nil {
		args = os.Args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	err := env.Parse(&serverOptions)
	if err != nil {
		return nil, err
	}
	return &serverOptions, nil
}
