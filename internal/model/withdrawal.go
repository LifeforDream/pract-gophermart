package model

import "time"

// Withdrawal represents an instance of points withdrawal
type Withdrawal struct {
	// ID is the unique ID of the withdrawal
	ID int64 `db:"id"`
	// UserID tells what user did the withdraw
	UserID int64 `db:"user_id"`
	// OrderNumber references the order withdrawal was used with
	OrderNumber string `db:"order_number"`
	// Sum is the number of points withdrawed
	Sum float64 `db:"sum"`
	// ProcessdAt is the time of the withdrawal
	ProcessedAt time.Time `db:"processed_at"`
}
