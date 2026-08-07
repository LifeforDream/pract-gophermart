package model

import "time"

// OrderStatus represents status of the order in GopherMart system
type OrderStatus string

const (
	OrderStatusNew        OrderStatus = "NEW"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusProcessed  OrderStatus = "PROCESSED"
	OrderStatusInvalid    OrderStatus = "INVALID"
)

// Order represents User's Order: When, Who, How Much
type Order struct {
	// Number is unique number of the order
	Number string `db:"number"`
	// Status is the status in the GopherMart system
	Status OrderStatus `db:"status"`
	// UserID is the reference of the user that created the order
	UserID int64 `db:"user_id"`
	// Accrual is the amount of point accrued for that order
	Accrual *float64 `db:"accrual"`
	// UploadedAt is the time when order got into the system
	// Note it is not the actual time of the order
	UploadedAt time.Time `db:"uploaded_at"`
}
