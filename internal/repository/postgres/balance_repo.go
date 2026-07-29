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
		`select
	coalesce((select SUM(accrual) FROM orders where user_id = $1 and status = 'PROCESSED'), 0) - coalesce((select SUM(sum) from withdrawals where user_id = $1), 0) as current,
	coalesce((select SUM(sum) FROM withdrawals where user_id = $1), 0) as withdrawn`,
		userID).Scan(&b.Current, &b.Withdrawn)
	if err != nil {
		return model.Balance{}, err
	}
	return b, nil
}
