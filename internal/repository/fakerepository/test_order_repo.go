package fakerepository

import (
	"context"
	"sync"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

// FakeOrderRepo is an in-memory repository.OrderRepository double shared by
// order/handler unit tests and the accrual-poller tests. It is safe for
// concurrent use since the poller drives it from multiple worker goroutines.
type FakeOrderRepo struct {
	mu       sync.Mutex
	byNumber map[string]*model.Order
	byUser   map[int64][]string // order numbers, newest first

	// GetErr, if set, is returned by GetByNumber instead of the normal lookup result.
	GetErr error
}

func NewFakeOrderRepo() *FakeOrderRepo {
	return &FakeOrderRepo{byNumber: map[string]*model.Order{}, byUser: map[int64][]string{}}
}

func (f *FakeOrderRepo) Create(ctx context.Context, userID int64, number string) (*model.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, taken := f.byNumber[number]; taken {
		return nil, repository.ErrOrderNumberTaken
	}
	o := &model.Order{Number: number, UserID: userID, Status: model.OrderStatusNew, UploadedAt: time.Now()}
	f.byNumber[number] = o
	f.byUser[userID] = append([]string{number}, f.byUser[userID]...)
	cp := *o
	return &cp, nil
}

func (f *FakeOrderRepo) GetByNumber(ctx context.Context, number string) (*model.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.GetErr != nil {
		return nil, f.GetErr
	}
	o, ok := f.byNumber[number]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *o
	return &cp, nil
}

func (f *FakeOrderRepo) ListByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	numbers := f.byUser[userID]
	result := make([]model.Order, 0, len(numbers))
	for _, number := range numbers {
		result = append(result, *f.byNumber[number])
	}
	return result, nil
}

func (f *FakeOrderRepo) ListForAccrualUpdate(ctx context.Context, limit int) ([]model.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result []model.Order
	for _, o := range f.byNumber {
		if o.Status != model.OrderStatusNew && o.Status != model.OrderStatusProcessing {
			continue
		}
		result = append(result, *o)
		if len(result) == limit {
			break
		}
	}
	return result, nil
}

func (f *FakeOrderRepo) UpdateStatus(ctx context.Context, number string, status model.OrderStatus, accrual *float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.byNumber[number]
	if !ok {
		return repository.ErrNotFound
	}
	o.Status = status
	o.Accrual = accrual
	return nil
}

// AddOrder seeds the fake with an order directly (bypassing Create), for tests
// that need to set up already-existing orders — e.g. the accrual poller —
// without going through the full submission flow.
func (f *FakeOrderRepo) AddOrder(o model.Order) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := o
	f.byNumber[o.Number] = &cp
	f.byUser[o.UserID] = append([]string{o.Number}, f.byUser[o.UserID]...)
}
