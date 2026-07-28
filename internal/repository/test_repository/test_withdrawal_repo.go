package test_repository

import (
	"context"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type FakeWithdrawalRepo struct {
	Balance     *FakeBalanceRepo
	Withdrawals []model.Withdrawal
}

func (f *FakeWithdrawalRepo) Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	if f.Balance.Balance.Current < sum {
		return repository.ErrInsufficientFunds
	}
	f.Balance.Balance.Current -= sum
	f.Balance.Balance.Withdrawn += sum
	f.Withdrawals = append([]model.Withdrawal{{UserID: userID, OrderNumber: orderNumber, Sum: sum, ProcessedAt: time.Now()}}, f.Withdrawals...)
	return nil
}

func (f *FakeWithdrawalRepo) ListByUser(ctx context.Context, userID int64) ([]model.Withdrawal, error) {
	return f.Withdrawals, nil
}
