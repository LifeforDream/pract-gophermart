package service

import (
	"context"
	"errors"

	"github.com/LifeforDream/pract-gophermart/internal/auth"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type AuthService struct {
	users repository.UserRepository
	tm    *auth.TokenManager
}

func NewAuthService(users repository.UserRepository, tm *auth.TokenManager) *AuthService {
	return &AuthService{users: users, tm: tm}
}

func (s *AuthService) Register(ctx context.Context, login, password string) (string, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}
	user, err := s.users.Create(ctx, login, hash)
	if err != nil {
		if errors.Is(err, repository.ErrLoginTaken) {
			return "", model.ErrLoginTaken
		}
		return "", err
	}

	return s.tm.Generate(user.ID)
}

func (s *AuthService) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", model.ErrInvalidCredentials
		}
		return "", err
	}
	if err := auth.ComparePassword(user.PasswordHash, password); err != nil {
		return "", model.ErrInvalidCredentials
	}
	return s.tm.Generate(user.ID)
}
