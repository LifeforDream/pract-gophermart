package postgres

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BalanceRepository struct {
	pool *pgxpool.Pool
}

func NewBalanceRepository(pool *pgxpool.Pool) *BalanceRepository {
	return &BalanceRepository{pool: pool}
}

func (r *BalanceRepository) GetBalance(ctx context.Context, userID int64) (model.Balance, error) {
	var b model.Balance
	err := r.pool.QueryRow(ctx,
		`SELECT current, withdrawn FROM user_balance($1)`,
		userID).Scan(&b.Current, &b.Withdrawn)
	if err != nil {
		return model.Balance{}, err
	}
	return b, nil
}
