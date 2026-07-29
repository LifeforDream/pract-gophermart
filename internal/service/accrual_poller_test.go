package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/LifeforDream/pract-gophermart/internal/accrualclient"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type pollerFakeOrderRepo struct {
	mu      sync.Mutex
	pending map[string]model.Order
	updated map[string]model.Order
}

func newPollerFakeOrderRepo() *pollerFakeOrderRepo {
	return &pollerFakeOrderRepo{pending: map[string]model.Order{}, updated: map[string]model.Order{}}
}

func (f *pollerFakeOrderRepo) Create(ctx context.Context, userID int64, number string) (*model.Order, error) {
	return nil, errors.New("not used")
}
func (f *pollerFakeOrderRepo) GetByNumber(ctx context.Context, number string) (*model.Order, error) {
	return nil, errors.New("not used")
}
func (f *pollerFakeOrderRepo) ListByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	return nil, errors.New("not used")
}
func (f *pollerFakeOrderRepo) ListForAccrualUpdate(ctx context.Context, limit int) ([]model.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]model.Order, 0, len(f.pending))
	for _, o := range f.pending {
		out = append(out, o)
	}
	return out, nil
}
func (f *pollerFakeOrderRepo) UpdateStatus(ctx context.Context, number string, status model.OrderStatus, accrual *float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updated[number] = model.Order{Number: number, Status: status, Accrual: accrual}
	if status == model.OrderStatusProcessed || status == model.OrderStatusInvalid {
		delete(f.pending, number)
		return nil
	}
	o := f.pending[number]
	o.Number = number
	o.Status = status
	f.pending[number] = o
	return nil
}
func (f *pollerFakeOrderRepo) addPending(o model.Order) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pending[o.Number] = o
}

type accrualClientFunc func(ctx context.Context, number string) (*accrualclient.OrderInfo, error)

func (f accrualClientFunc) GetOrder(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
	return f(ctx, number)
}

func TestAccrualPoller_UpdatesProcessedOrder(t *testing.T) {
	accrual := 500.0
	repo := newPollerFakeOrderRepo()
	repo.addPending(model.Order{Number: "12345678903", Status: model.OrderStatusNew})
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED", Accrual: &accrual}, nil
	})

	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 10*time.Millisecond, 10, 3)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	poller.Run(ctx)

	repo.mu.Lock()
	defer repo.mu.Unlock()
	updated, ok := repo.updated["12345678903"]
	require.True(t, ok)
	assert.Equal(t, model.OrderStatusProcessed, updated.Status)
	require.NotNil(t, updated.Accrual)
	assert.Equal(t, 500.0, *updated.Accrual)
}

func TestAccrualPoller_ClaimsNewOrderAsProcessingBeforeCallingAccrual(t *testing.T) {
	repo := newPollerFakeOrderRepo()
	repo.addPending(model.Order{Number: "12345678903", Status: model.OrderStatusNew})

	started := make(chan struct{})
	release := make(chan struct{})
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		close(started)
		<-release
		return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
	})

	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 5*time.Millisecond, 10, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker never called the accrual client")
	}

	repo.mu.Lock()
	claimed, ok := repo.updated["12345678903"]
	repo.mu.Unlock()
	require.True(t, ok, "order should have been claimed (written PROCESSING) before the accrual call")
	assert.Equal(t, model.OrderStatusProcessing, claimed.Status)

	close(release)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}

func TestAccrualPoller_StopsOnContextCancel(t *testing.T) {
	repo := newPollerFakeOrderRepo()
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		return nil, errors.New("not used — no orders are ever pending in this test")
	})
	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 10*time.Millisecond, 10, 3)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}

func TestAccrualPoller_WorkerPoolProcessesOrdersConcurrently(t *testing.T) {
	const workerCount = 3
	repo := newPollerFakeOrderRepo()
	repo.addPending(model.Order{Number: "1", Status: model.OrderStatusNew})
	repo.addPending(model.Order{Number: "2", Status: model.OrderStatusNew})
	repo.addPending(model.Order{Number: "3", Status: model.OrderStatusNew})

	started := make(chan string, workerCount)
	release := make(chan struct{})
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		started <- number
		<-release
		return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
	})

	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 5*time.Millisecond, 10, workerCount)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()

	seen := map[string]bool{}
	for i := 0; i < workerCount; i++ {
		select {
		case number := <-started:
			seen[number] = true
		case <-time.After(300 * time.Millisecond):
			t.Fatalf("only %d/%d orders started concurrently — pool is not parallelizing requests", len(seen), workerCount)
		}
	}
	assert.Len(t, seen, workerCount, "each worker should have picked up a distinct order")

	close(release)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}

func TestAccrualPoller_DoesNotDoubleDispatchInFlightOrder(t *testing.T) {
	const workerCount = 3
	repo := newPollerFakeOrderRepo()
	repo.addPending(model.Order{Number: "slow", Status: model.OrderStatusNew})

	var mu sync.Mutex
	calls := 0
	release := make(chan struct{})
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		<-release
		return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
	})

	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 5*time.Millisecond, 10, workerCount)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		poller.Run(ctx)
		close(done)
	}()

	time.Sleep(100 * time.Millisecond) // ~20 dispatch ticks while the order sits unresolved
	close(release)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after context cancellation")
	}

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 1, calls, "the same in-flight order must not be dispatched to more than one worker")
}

func TestAccrualPoller_RateLimitPausesAllWorkers(t *testing.T) {
	const workerCount = 2
	const retryAfter = 150 * time.Millisecond
	repo := newPollerFakeOrderRepo()
	repo.addPending(model.Order{Number: "A", Status: model.OrderStatusNew})

	var mu sync.Mutex
	var aRateLimitedAt, bCalledAt time.Time
	client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
		mu.Lock()
		defer mu.Unlock()
		if number == "A" {
			if aRateLimitedAt.IsZero() {
				aRateLimitedAt = time.Now()
				return nil, accrualclient.RateLimitError{RetryAfter: retryAfter}
			}
			return &accrualclient.OrderInfo{Order: "A", Status: "PROCESSED"}, nil // resolved on retry
		}
		bCalledAt = time.Now()
		return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
	})

	poller := service.NewAccrualPoller(repo, client, zap.NewNop(), 5*time.Millisecond, 10, workerCount)

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	go func() {
		time.Sleep(40 * time.Millisecond) // let A get rate-limited first
		repo.addPending(model.Order{Number: "B", Status: model.OrderStatusNew})
	}()

	poller.Run(ctx)

	mu.Lock()
	defer mu.Unlock()
	require.False(t, aRateLimitedAt.IsZero(), "order A should have triggered a rate limit")
	require.False(t, bCalledAt.IsZero(), "order B should eventually have been requested")
	assert.GreaterOrEqual(t, bCalledAt.Sub(aRateLimitedAt), 130*time.Millisecond,
		"a different worker picking up order B must still wait out the shared rate-limit pause triggered by order A")
}
