package model

import "errors"

var (
	ErrLoginTaken                        = errors.New("login is already taken")
	ErrInvalidCredentials                = errors.New("invalid credentials")
	ErrOrderNumberInvalid                = errors.New("order number is invalid")
	ErrOrderAlreadyUploadedBySelf        = errors.New("order already uploaded by this user")
	ErrOrderAlreadyUploadedByAnotherUser = errors.New("order already uploaded by another user")
	ErrOrderNotFound                     = errors.New("order not found")
	ErrInsufficientFunds                 = errors.New("insufficient funds")
	ErrInvalidWithdrawSum                = errors.New("withdraw sum must be positive")
)
