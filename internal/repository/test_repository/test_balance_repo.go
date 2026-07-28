package test_repository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
)

type FakeBalanceRepo struct {
	Balance model.Balance
}

func (f *FakeBalanceRepo) GetBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return f.Balance, nil
}
