package model

import "time"

// Withdrawal represents an instance of points withdrawal
type Withdrawal struct {
	// ID is the unique ID of the withdrawal
	ID int64
	// UserID tells what user did the withdraw
	UserID int64
	// OrderNumber references the order withdrawal was used with
	OrderNumber string
	// Sum is the number of points withdrawed
	Sum float64
	// ProcessdAt is the time of the withdrawal
	ProcessedAt time.Time
}
