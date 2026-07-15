package main

import (
	"flag"
	"os"

	"github.com/caarlos0/env/v11"
)

type ServerOptions struct {
	RunAddr            string `env:"RUN_ADDRESS"`
	DatabaseDsn        string `env:"DATABASE_URI"`
	AccrualServiceAddr string `env:"ACCRUAL_SYSTEM_ADDRESS"`
}

func parseOptions(args ...string) (*ServerOptions, error) {
	var serverOptions ServerOptions
	fs := flag.NewFlagSet("server", flag.ContinueOnError)

	fs.StringVar(&serverOptions.RunAddr, "a", "localhost:8080", "address and port to run server")
	fs.StringVar(&serverOptions.DatabaseDsn, "d", "", "connection string to connect to database")
	fs.StringVar(&serverOptions.AccrualServiceAddr, "r", "", "address of accrual system")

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
