//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
	"github.com/LifeforDream/pract-gophermart/internal/repository/postgres"
)

func TestOrderRepository_CreateGetList(t *testing.T) {
	pool := newTestPool(t)
	users := postgres.NewUserRepository(pool)
	orders := postgres.NewOrderRepository(pool)
	ctx := context.Background()

	user, err := users.Create(ctx, "orderowner", "hash")
	require.NoError(t, err)

	created, err := orders.Create(ctx, user.ID, "12345678903")
	require.NoError(t, err)
	require.Equal(t, model.OrderStatusNew, created.Status)

	fetched, err := orders.GetByNumber(ctx, "12345678903")
	require.NoError(t, err)
	require.Equal(t, created.UserID, fetched.UserID)

	_, err = orders.Create(ctx, user.ID, "9278923470")
	require.NoError(t, err)

	list, err := orders.ListByUser(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.Equal(t, "9278923470", list[0].Number) // most recently uploaded first
}

func TestOrderRepository_GetByNumberNotFound(t *testing.T) {
	pool := newTestPool(t)
	orders := postgres.NewOrderRepository(pool)

	_, err := orders.GetByNumber(context.Background(), "00000000000")
	require.ErrorIs(t, err, repository.ErrNotFound)
}

func TestOrderRepository_UpdateStatusAndListForAccrualUpdate(t *testing.T) {
	pool := newTestPool(t)
	users := postgres.NewUserRepository(pool)
	orders := postgres.NewOrderRepository(pool)
	ctx := context.Background()

	user, err := users.Create(ctx, "accrualowner", "hash")
	require.NoError(t, err)
	_, err = orders.Create(ctx, user.ID, "12345678903")
	require.NoError(t, err)

	pending, err := orders.ListForAccrualUpdate(ctx, 10)
	require.NoError(t, err)
	require.Len(t, pending, 1)

	accrual := 500.5
	require.NoError(t, orders.UpdateStatus(ctx, "12345678903", model.OrderStatusProcessed, &accrual))

	updated, err := orders.GetByNumber(ctx, "12345678903")
	require.NoError(t, err)
	require.Equal(t, model.OrderStatusProcessed, updated.Status)
	require.NotNil(t, updated.Accrual)
	require.Equal(t, 500.5, *updated.Accrual)

	pending, err = orders.ListForAccrualUpdate(ctx, 10)
	require.NoError(t, err)
	require.Len(t, pending, 0) // PROCESSED is a terminal status, no longer pending
}
