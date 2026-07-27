//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/repository/postgres"
)

func TestMigrateAndConnect(t *testing.T) {
	dsn := newTestDSN(t)

	require.NoError(t, postgres.Migrate(dsn))

	pool, err := postgres.NewPool(context.Background(), dsn)
	require.NoError(t, err)
	defer pool.Close()

	var count int
	err = pool.QueryRow(context.Background(),
		"SELECT count(*) FROM information_schema.tables WHERE table_name IN ('users','orders','withdrawals')").
		Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 3, count)
}
