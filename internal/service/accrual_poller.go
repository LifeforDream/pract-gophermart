package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/LifeforDream/pract-gophermart/internal/accrualclient"
	"github.com/LifeforDream/pract-gophermart/internal/model"
	"github.com/LifeforDream/pract-gophermart/internal/option"
	"github.com/LifeforDream/pract-gophermart/internal/repository"
)

type PollerOption = option.Func[AccrualPoller]

func WithLogger(logger *slog.Logger) PollerOption {
	return func(p *AccrualPoller) { p.logger = logger }
}

func WithInterval(interval time.Duration) PollerOption {
	return func(p *AccrualPoller) { p.interval = interval }
}

func WithBatchSize(batchSize int) PollerOption {
	return func(p *AccrualPoller) { p.batchSize = batchSize }
}

func WithWorkerCount(workerCount int) PollerOption {
	return func(p *AccrualPoller) { p.workerCount = workerCount }
}

type AccrualClient interface {
	GetOrder(ctx context.Context, number string) (*accrualclient.OrderInfo, error)
}

type rateLimiter struct {
	mu          sync.Mutex
	pausedUntil time.Time
}

func (r *rateLimiter) pause(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if until := time.Now().Add(d); until.After(r.pausedUntil) {
		r.pausedUntil = until
	}
}

func (r *rateLimiter) wait(ctx context.Context) error {
	r.mu.Lock()
	remaining := time.Until(r.pausedUntil)
	r.mu.Unlock()
	if remaining <= 0 {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(remaining):
		return nil
	}
}

type AccrualPoller struct {
	orders      repository.OrderRepository
	client      AccrualClient
	logger      *slog.Logger
	interval    time.Duration
	batchSize   int
	workerCount int
	limiter     *rateLimiter

	dispatchedMu sync.Mutex
	dispatched   map[string]struct{}
}

func NewAccrualPoller(orders repository.OrderRepository, client AccrualClient, opts ...PollerOption) (*AccrualPoller, error) {
	p := &AccrualPoller{
		orders:      orders,
		client:      client,
		logger:      slog.New(slog.DiscardHandler),
		interval:    2 * time.Second,
		batchSize:   20,
		workerCount: 5,
		limiter:     &rateLimiter{},
		dispatched:  map[string]struct{}{},
	}
	option.Apply(p, opts...)
	if p.batchSize <= 0 {
		return nil, errors.New("invalid batch size for accrual poller, should be positive")
	}
	if p.interval <= 0 {
		return nil, errors.New("invalid interval for accrual poller, should be positive")
	}
	if p.workerCount <= 0 {
		return nil, errors.New("invalid worker count for accrual poller, should be positive")
	}
	return p, nil
}

func (p *AccrualPoller) Run(ctx context.Context) {
	jobs := make(chan model.Order, p.batchSize)
	var wg sync.WaitGroup
	wg.Add(p.workerCount)
	for range p.workerCount {
		go func() {
			defer wg.Done()
			p.worker(ctx, jobs)
		}()
	}
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return
		case <-ticker.C:
			p.dispatch(ctx, jobs)
		}
	}
}

func (p *AccrualPoller) dispatch(ctx context.Context, jobs chan<- model.Order) {
	pending, err := p.orders.ListForAccrualUpdate(ctx, p.batchSize)
	if err != nil {
		p.logger.Error("list pending orders", "error", err)
		return
	}
	p.dispatchedMu.Lock()
	var toSend []model.Order
	for _, order := range pending {
		if _, inFlight := p.dispatched[order.Number]; inFlight {
			continue //order already processing
		}
		p.dispatched[order.Number] = struct{}{}
		toSend = append(toSend, order)
	}
	p.dispatchedMu.Unlock()
	for _, order := range toSend {
		if order.Status == model.OrderStatusNew {
			if err := p.orders.UpdateStatus(ctx, order.Number, model.OrderStatusProcessing, nil); err != nil {
				p.logger.Error("claim order", "order", order.Number, "error", err)
				p.release(order.Number)
				continue
			}
		}
		select {
		case jobs <- order:
		case <-ctx.Done():
			return
		}
	}
}

func (p *AccrualPoller) worker(ctx context.Context, jobs <-chan model.Order) {
	for {
		select {
		case <-ctx.Done():
			return
		case order, ok := <-jobs:
			if !ok {
				return
			}
			p.processOrder(ctx, order)
		}
	}
}

func (p *AccrualPoller) release(number string) {
	p.dispatchedMu.Lock()
	delete(p.dispatched, number)
	p.dispatchedMu.Unlock()
}

func (p *AccrualPoller) processOrder(ctx context.Context, order model.Order) {
	defer p.release(order.Number)

	if err := p.limiter.wait(ctx); err != nil {
		return
	}

	info, err := p.client.GetOrder(ctx, order.Number)
	if err != nil {
		var rateLimitErr accrualclient.RateLimitError
		if errors.As(err, &rateLimitErr) {
			p.logger.Warn("accrual rate limited", "order", order.Number, "retry_after", rateLimitErr.RetryAfter)
			p.limiter.pause(rateLimitErr.RetryAfter)
			return
		}
		if errors.Is(err, accrualclient.ErrOrderNotRegistered) {
			// order not YET in accrual service, try later
			return
		}
		p.logger.Error("get order from accrual service", "order", order.Number, "error", err)
		return
	}
	if info.Status.IsTerminal() {
		status := mapAccrualStatus(info.Status)
		if status == "" {
			// should not happen normally
			// not resolved yet, keep status in "PROCESSING"
			return
		}
		if err := p.orders.UpdateStatus(ctx, order.Number, status, info.Accrual); err != nil {
			p.logger.Error("update order status", "order", order.Number, "error", err)
		}
	}

}

// mapAccrualStatus only maps terminal statuses
func mapAccrualStatus(accrualStatus accrualclient.AccrOrderStatus) model.OrderStatus {
	switch accrualStatus {
	case accrualclient.AccrOrderStatusInvalid:
		return model.OrderStatusInvalid
	case accrualclient.AccrOrderStatusProcessed:
		return model.OrderStatusProcessed
	default:
		return ""
	}
}
