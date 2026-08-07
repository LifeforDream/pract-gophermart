//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var dbName = "gophermart"
var userName = "gophermart"
var password = "gophermart"

// newTestDSN launches a disposable Postgres container for the duration of
// the calling test and returns its connection string. The container is
// torn down automatically via t.Cleanup.
func newTestDSN(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase(dbName),
		tcpostgres.WithUsername(userName),
		tcpostgres.WithPassword(password),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, container.Terminate(context.Background()))
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	return dsn
}

// newTestPool launches a fresh container, migrates it, and returns a ready
// connection pool for tests that don't care about Migrate/NewPool themselves.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := newTestDSN(t)

	require.NoError(t, postgres.Migrate(dsn))
	pool, err := postgres.NewPool(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}
