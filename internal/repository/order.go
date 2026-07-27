package repository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
)

type OrderRepository interface {
	// Create returns ErrNotFound never; callers must check GetByNumber first for conflicts.
	Create(ctx context.Context, userID int64, number string) (*model.Order, error)
	// GetByNumber returns ErrNotFound if no order with this number exists.
	GetByNumber(ctx context.Context, number string) (*model.Order, error)
	// ListByUser returns orders sorted by uploaded_at descending.
	ListByUser(ctx context.Context, userID int64) ([]model.Order, error)
	// ListForAccrualUpdate returns up to limit orders with status NEW or PROCESSING,
	// oldest first.
	ListForAccrualUpdate(ctx context.Context, limit int) ([]model.Order, error)
	// UpdateStatus sets status and accrual (nil to leave accrual unset) for the order
	// with the given number.
	UpdateStatus(ctx context.Context, number string, status model.OrderStatus, accrual *float64) error
}
