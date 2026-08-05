package service_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LifeforDream/pract-gophermart/internal/accrualclient"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/repository/fakerepository"
	"github.com/LifeforDream/pract-gophermart/internal/service"
)

type accrualClientFunc func(ctx context.Context, number string) (*accrualclient.OrderInfo, error)

func (f accrualClientFunc) GetOrder(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
	return f(ctx, number)
}

// runSynctest runs f in a synctest bubble. If the bubble fails to shut down
// cleanly (a hang, or a leaked goroutine), synctest.Test panics and takes
// down the whole test binary; recovering here turns that into an ordinary,
// isolated test failure instead.
func runSynctest(t *testing.T, f func(t *testing.T)) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("synctest bubble did not shut down cleanly: %v", r)
		}
	}()
	synctest.Test(t, f)
}

func TestAccrualPoller_UpdatesProcessedOrder(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		accrual := 500.0
		repo := fakerepository.NewFakeOrderRepo()
		repo.AddOrder(model.Order{Number: "12345678903", Status: model.OrderStatusNew})
		client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
			return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED", Accrual: &accrual}, nil
		})

		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(10*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(3),
		)
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		poller.Run(ctx)

		updated, err := repo.GetByNumber(context.Background(), "12345678903")
		require.NoError(t, err)
		assert.Equal(t, model.OrderStatusProcessed, updated.Status)
		require.NotNil(t, updated.Accrual)
		assert.Equal(t, 500.0, *updated.Accrual)
	})
}

func TestAccrualPoller_ClaimsNewOrderAsProcessingBeforeCallingAccrual(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		repo := fakerepository.NewFakeOrderRepo()
		repo.AddOrder(model.Order{Number: "12345678903", Status: model.OrderStatusNew})

		started := make(chan struct{})
		release := make(chan struct{})
		client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
			close(started)
			<-release
			return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
		})

		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(5*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(1),
		)
		require.NoError(t, err)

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

		claimed, err := repo.GetByNumber(context.Background(), "12345678903")
		require.NoError(t, err, "order should have been claimed (written PROCESSING) before the accrual call")
		assert.Equal(t, model.OrderStatusProcessing, claimed.Status)

		close(release)
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Run did not return after context cancellation")
		}
	})
}

func TestAccrualPoller_StopsOnContextCancel(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		repo := fakerepository.NewFakeOrderRepo()
		client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
			return nil, errors.New("not used — no orders are ever pending in this test")
		})
		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(10*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(3),
		)
		require.NoError(t, err)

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
	})
}

func TestAccrualPoller_WorkerPoolProcessesOrdersConcurrently(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		const workerCount = 3
		repo := fakerepository.NewFakeOrderRepo()
		repo.AddOrder(model.Order{Number: "1", Status: model.OrderStatusNew})
		repo.AddOrder(model.Order{Number: "2", Status: model.OrderStatusNew})
		repo.AddOrder(model.Order{Number: "3", Status: model.OrderStatusNew})

		started := make(chan string, workerCount)
		release := make(chan struct{})
		client := accrualClientFunc(func(ctx context.Context, number string) (*accrualclient.OrderInfo, error) {
			started <- number
			<-release
			return &accrualclient.OrderInfo{Order: number, Status: "PROCESSED"}, nil
		})

		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(5*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(workerCount),
		)
		require.NoError(t, err)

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
	})
}

func TestAccrualPoller_DoesNotDoubleDispatchInFlightOrder(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		const workerCount = 3
		repo := fakerepository.NewFakeOrderRepo()
		repo.AddOrder(model.Order{Number: "slow", Status: model.OrderStatusNew})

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

		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(5*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(workerCount),
		)
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() {
			poller.Run(ctx)
			close(done)
		}()

		time.Sleep(100 * time.Millisecond) // exactly 20 ticks since we use synctest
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
	})
}

func TestAccrualPoller_RateLimitPausesAllWorkers(t *testing.T) {
	runSynctest(t, func(t *testing.T) {
		const workerCount = 2
		const retryAfter = 150 * time.Millisecond
		repo := fakerepository.NewFakeOrderRepo()
		repo.AddOrder(model.Order{Number: "A", Status: model.OrderStatusNew})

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

		poller, err := service.NewAccrualPoller(repo, client,
			service.WithLogger(slog.New(slog.DiscardHandler)),
			service.WithInterval(5*time.Millisecond),
			service.WithBatchSize(10),
			service.WithWorkerCount(workerCount),
		)
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
		defer cancel()

		go func() {
			time.Sleep(40 * time.Millisecond) // let A get rate-limited first
			repo.AddOrder(model.Order{Number: "B", Status: model.OrderStatusNew})
		}()

		poller.Run(ctx)

		mu.Lock()
		defer mu.Unlock()
		require.False(t, aRateLimitedAt.IsZero(), "order A should have triggered a rate limit")
		require.False(t, bCalledAt.IsZero(), "order B should eventually have been requested")
		assert.Equal(t, retryAfter, bCalledAt.Sub(aRateLimitedAt), "worker B should wait for the shared rate-limit pause")
	})
}
