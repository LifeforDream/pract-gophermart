package test_repository

import (
	"context"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type FakeOrderRepo struct {
	byNumber map[string]*model.Order
	byUser   map[int64][]model.Order
	// getErr, if set, is returned by GetByNumber instead of the normal lookup result.
	GetErr error
}

func NewFakeOrderRepo() *FakeOrderRepo {
	return &FakeOrderRepo{byNumber: map[string]*model.Order{}, byUser: map[int64][]model.Order{}}
}

func (f *FakeOrderRepo) Create(ctx context.Context, userID int64, number string) (*model.Order, error) {
	if _, taken := f.byNumber[number]; taken {
		return nil, repository.ErrOrderNumberTaken
	}
	o := &model.Order{Number: number, UserID: userID, Status: model.OrderStatusNew, UploadedAt: time.Now()}
	f.byNumber[number] = o
	f.byUser[userID] = append([]model.Order{*o}, f.byUser[userID]...)
	return o, nil
}

func (f *FakeOrderRepo) GetByNumber(ctx context.Context, number string) (*model.Order, error) {
	if f.GetErr != nil {
		return nil, f.GetErr
	}
	o, ok := f.byNumber[number]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return o, nil
}

func (f *FakeOrderRepo) ListByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	return f.byUser[userID], nil
}

func (f *FakeOrderRepo) ListForAccrualUpdate(ctx context.Context, limit int) ([]model.Order, error) {
	return nil, nil
}

func (f *FakeOrderRepo) UpdateStatus(ctx context.Context, number string, status model.OrderStatus, accrual *float64) error {
	return nil
}
