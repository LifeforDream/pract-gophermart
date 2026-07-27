package main

import (
	"flag"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
)

type ServerOptions struct {
	RunAddr            string        `env:"RUN_ADDRESS"`
	DatabaseDsn        string        `env:"DATABASE_URI"`
	AccrualServiceAddr string        `env:"ACCRUAL_SYSTEM_ADDRESS"`
	JwtSecret          string        `env:"JWT_SECRET"`
	JwtTtl             time.Duration `env:"JWT_TTL"`
}

func parseOptions(args ...string) (*ServerOptions, error) {
	var serverOptions ServerOptions
	fs := flag.NewFlagSet("server", flag.ContinueOnError)

	fs.StringVar(&serverOptions.RunAddr, "a", "localhost:8080", "address and port to run server")
	fs.StringVar(&serverOptions.DatabaseDsn, "d", "", "connection string to connect to database")
	fs.StringVar(&serverOptions.AccrualServiceAddr, "r", "", "address of accrual system")
	fs.StringVar(&serverOptions.JwtSecret, "s", "secret", "jwt secret for auth")
	fs.DurationVar(&serverOptions.JwtTtl, "t", 3*time.Hour, "ttl for jwt token")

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
