package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseOptions_Defaults(t *testing.T) {
	opts, err := parseOptions([]string{}...)
	require.NoError(t, err)

	assert.Equal(t, "localhost:8080", opts.RunAddr)
	assert.Equal(t, "", opts.DatabaseDsn)
	assert.Equal(t, "", opts.AccrualServiceAddr)
	assert.Equal(t, 20, opts.AccrualBatchSize)
	assert.Equal(t, 2*time.Second, opts.AccrualPollInterval)
	assert.Equal(t, 5, opts.PollerWorkerCount)
	assert.Equal(t, "secret", opts.JwtSecret)
	assert.Equal(t, 3*time.Hour, opts.JwtTtl)
}

func TestParseOptions_CLIFlagsOverrideDefaults(t *testing.T) {
	opts, err := parseOptions(
		"-a", "0.0.0.0:9090",
		"-d", "postgres://cli",
		"-r", "http://accrual.cli",
		"-b", "50",
		"-i", "10s",
		"-w", "7",
		"-s", "clisecret",
		"-t", "1h",
	)
	require.NoError(t, err)

	assert.Equal(t, "0.0.0.0:9090", opts.RunAddr)
	assert.Equal(t, "postgres://cli", opts.DatabaseDsn)
	assert.Equal(t, "http://accrual.cli", opts.AccrualServiceAddr)
	assert.Equal(t, 50, opts.AccrualBatchSize)
	assert.Equal(t, 10*time.Second, opts.AccrualPollInterval)
	assert.Equal(t, 7, opts.PollerWorkerCount)
	assert.Equal(t, "clisecret", opts.JwtSecret)
	assert.Equal(t, time.Hour, opts.JwtTtl)
}

func TestParseOptions_EnvVarsOverrideCLIFlags(t *testing.T) {
	t.Setenv("RUN_ADDRESS", "0.0.0.0:7000")
	t.Setenv("DATABASE_URI", "postgres://env")
	t.Setenv("ACCRUAL_SYSTEM_ADDRESS", "http://accrual.env")

	opts, err := parseOptions(
		"-a", "0.0.0.0:9090",
		"-d", "postgres://cli",
		"-r", "http://accrual.cli",
	)
	require.NoError(t, err)

	assert.Equal(t, "0.0.0.0:7000", opts.RunAddr, "env var must win over CLI flag")
	assert.Equal(t, "postgres://env", opts.DatabaseDsn, "env var must win over CLI flag")
	assert.Equal(t, "http://accrual.env", opts.AccrualServiceAddr, "env var must win over CLI flag")
}
