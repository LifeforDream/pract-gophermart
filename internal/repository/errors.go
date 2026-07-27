package repository

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrLoginTaken        = errors.New("login already taken")
	ErrInsufficientFunds = errors.New("insufficient funds")
)
