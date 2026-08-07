package repository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
)

type UserRepository interface {
	// Create returns ErrLoginTaken if the login is already registered.
	Create(ctx context.Context, login, passwordHash string) (*model.User, error)
	// GetByLogin returns ErrNotFound if no such user exists.
	GetByLogin(ctx context.Context, login string) (*model.User, error)
}
