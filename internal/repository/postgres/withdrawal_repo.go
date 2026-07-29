package postgres

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WithdrawalRepository struct {
	pool *pgxpool.Pool
}

func NewWithdrawalRepository(pool *pgxpool.Pool) *WithdrawalRepository {
	return &WithdrawalRepository{pool: pool}
}

func (r *WithdrawalRepository) Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// lock for possible race conditions
	if _, err := tx.Exec(ctx,
		`SELECT id FROM users WHERE id = $1 FOR UPDATE`,
		userID); err != nil {
		return err
	}
	var current float64
	err = tx.QueryRow(ctx,
		`select coalesce((select SUM(accrual) FROM orders where user_id = $1 and status = 'PROCESSED'), 0) - coalesce((select SUM(sum) from withdrawals where user_id = $1), 0)`,
		userID).Scan(&current)
	if err != nil {
		return err
	}
	if current < sum {
		return repository.ErrInsufficientFunds
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO withdrawals (user_id, order_number, sum) VALUES ($1, $2, $3)`,
		userID, orderNumber, sum)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (r *WithdrawalRepository) ListByUser(ctx context.Context, userID int64) ([]model.Withdrawal, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT user_id, order_number, sum, processed_at FROM withdrawals
	WHERE user_id = $1 ORDER BY processed_at DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Withdrawal
	for rows.Next() {
		var w model.Withdrawal
		if err := rows.Scan(&w.UserID, &w.OrderNumber, &w.Sum, &w.ProcessedAt); err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}
