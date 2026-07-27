package repository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
)

type WithdrawalRepository interface {
	// Withdraw atomically checks the user's current balance and, if sufficient,
	// records the withdrawal. Returns ErrInsufficientFunds if the balance is too low.
	Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error
	// ListByUser returns withdrawals sorted by processed_at descending.
	ListByUser(ctx context.Context, userID int64) ([]model.Withdrawal, error)
}
