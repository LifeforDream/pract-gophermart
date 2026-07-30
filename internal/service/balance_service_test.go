package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/test_repository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func TestBalanceService_GetBalance(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 500.5, Withdrawn: 42}}
	svc := service.NewBalanceService(balances, &test_repository.FakeWithdrawalRepo{Balance: balances})

	b, err := svc.GetBalance(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, model.Balance{Current: 500.5, Withdrawn: 42}, b)
}

func TestBalanceService_Withdraw_InvalidOrderNumber(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	svc := service.NewBalanceService(balances, &test_repository.FakeWithdrawalRepo{Balance: balances})

	err := svc.Withdraw(context.Background(), 1, "12345678901", 100)
	assert.True(t, errors.Is(err, model.ErrOrderNumberInvalid))
}

func TestBalanceService_Withdraw_NonPositiveSum(t *testing.T) {
	tests := []struct {
		name string
		sum  float64
	}{
		{"zero", 0},
		{"negative", -100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
			svc := service.NewBalanceService(balances, &test_repository.FakeWithdrawalRepo{Balance: balances})

			err := svc.Withdraw(context.Background(), 1, "2377225624", tt.sum)
			require.True(t, errors.Is(err, model.ErrInvalidWithdrawSum))
			assert.Equal(t, 1000.0, balances.Balance.Current, "balance must be unchanged")
		})
	}
}

func TestBalanceService_Withdraw_InsufficientFunds(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 50}}
	svc := service.NewBalanceService(balances, &test_repository.FakeWithdrawalRepo{Balance: balances})

	err := svc.Withdraw(context.Background(), 1, "2377225624", 100)
	assert.True(t, errors.Is(err, model.ErrInsufficientFunds))
}

func TestBalanceService_Withdraw_Success(t *testing.T) {
	balances := &test_repository.FakeBalanceRepo{Balance: model.Balance{Current: 1000}}
	svc := service.NewBalanceService(balances, &test_repository.FakeWithdrawalRepo{Balance: balances})

	err := svc.Withdraw(context.Background(), 1, "2377225624", 300)
	require.NoError(t, err)

	list, err := svc.ListWithdrawals(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, 300.0, list[0].Sum)
}
