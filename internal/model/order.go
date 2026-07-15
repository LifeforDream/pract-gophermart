package model

import "time"

type OrderStatus string

const (
	OrderStatusNew        OrderStatus = "NEW"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusProcessed  OrderStatus = "PROCESSED"
	OrderStatusInvalid    OrderStatus = "INVALID"
)

type Order struct {
	ID         int64       `json:"id,omitempty"`
	Number     string      `json:"number,omitempty"`
	Status     OrderStatus `json:"status,omitempty"`
	UserID     string      `json:"user_id,omitempty"`
	Accrual    *float64    `json:"accrual,omitempty"`
	UploadedAt time.Time   `json:"uploaded_at,omitempty"`
}
