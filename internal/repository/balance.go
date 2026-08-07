package repository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
)

type BalanceRepository interface {
	GetBalance(ctx context.Context, userID int64) (model.Balance, error)
}
