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

func TestWithdrawalRepository_InsufficientFunds(t *testing.T) {
	pool := newTestPool(t)
	users := postgres.NewUserRepository(pool)
	withdrawals := postgres.NewWithdrawalRepository(pool)
	ctx := context.Background()

	user, err := users.Create(ctx, "poorwithdrawer", "hash")
	require.NoError(t, err)

	err = withdrawals.Withdraw(ctx, user.ID, "2377225624", 100)
	require.ErrorIs(t, err, repository.ErrInsufficientFunds)
}

func TestWithdrawalRepository_SuccessfulWithdrawAndBalance(t *testing.T) {
	pool := newTestPool(t)
	users := postgres.NewUserRepository(pool)
	orders := postgres.NewOrderRepository(pool)
	withdrawals := postgres.NewWithdrawalRepository(pool)
	balances := postgres.NewBalanceRepository(pool)
	ctx := context.Background()

	user, err := users.Create(ctx, "richwithdrawer", "hash")
	require.NoError(t, err)

	_, err = orders.Create(ctx, user.ID, "12345678903")
	require.NoError(t, err)
	accrual := 500.0
	require.NoError(t, orders.UpdateStatus(ctx, "12345678903", model.OrderStatusProcessed, &accrual))

	balance, err := balances.GetBalance(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, 500.0, balance.Current)
	require.Equal(t, 0.0, balance.Withdrawn)

	require.NoError(t, withdrawals.Withdraw(ctx, user.ID, "2377225624", 300))

	balance, err = balances.GetBalance(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, 200.0, balance.Current)
	require.Equal(t, 300.0, balance.Withdrawn)

	list, err := withdrawals.ListByUser(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "2377225624", list[0].OrderNumber)
	require.Equal(t, 300.0, list[0].Sum)
}

func TestWithdrawalRepository_ConcurrentWithdrawalsDoNotOverdraw(t *testing.T) {
	pool := newTestPool(t)
	users := postgres.NewUserRepository(pool)
	orders := postgres.NewOrderRepository(pool)
	withdrawals := postgres.NewWithdrawalRepository(pool)
	balances := postgres.NewBalanceRepository(pool)
	ctx := context.Background()

	user, err := users.Create(ctx, "racingwithdrawer", "hash")
	require.NoError(t, err)

	_, err = orders.Create(ctx, user.ID, "12345678903")
	require.NoError(t, err)
	accrual := 500.0
	require.NoError(t, orders.UpdateStatus(ctx, "12345678903", model.OrderStatusProcessed, &accrual))

	// Two concurrent withdrawals of 400 against a balance of 500: without the
	// FOR UPDATE lock in Withdraw, both could read balance=500 and both succeed,
	// over-drawing to -300. Exactly one must succeed.
	const attempts = 2
	results := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			results <- withdrawals.Withdraw(ctx, user.ID, "2377225624", 400)
		}()
	}

	successes := 0
	for i := 0; i < attempts; i++ {
		err := <-results
		if err == nil {
			successes++
		} else {
			require.ErrorIs(t, err, repository.ErrInsufficientFunds)
		}
	}
	require.Equal(t, 1, successes)

	balance, err := balances.GetBalance(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, 100.0, balance.Current)
}
