package fakerepository

import (
	"context"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type FakeUserRepo struct {
	byLogin map[string]*model.User
	nextID  int64
}

func NewFakeUserRepo() *FakeUserRepo {
	return &FakeUserRepo{byLogin: map[string]*model.User{}}
}

func (f *FakeUserRepo) Create(ctx context.Context, login, passwordHash string) (*model.User, error) {
	if _, ok := f.byLogin[login]; ok {
		return nil, repository.ErrLoginTaken
	}
	f.nextID++
	u := &model.User{ID: f.nextID, Login: login, PasswordHash: passwordHash}
	f.byLogin[login] = u
	return u, nil
}

func (f *FakeUserRepo) GetByLogin(ctx context.Context, login string) (*model.User, error) {
	u, ok := f.byLogin[login]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}
