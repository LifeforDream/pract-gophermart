package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_WaitReturnsImmediatelyWhenNotPaused(t *testing.T) {
	rl := &rateLimiter{}
	start := time.Now()
	require.NoError(t, rl.wait(context.Background()))
	assert.Less(t, time.Since(start), 20*time.Millisecond)
}

func TestRateLimiter_PauseBlocksConcurrentWaiters(t *testing.T) {
	rl := &rateLimiter{}
	rl.pause(100 * time.Millisecond)

	start := time.Now()
	var wg sync.WaitGroup
	results := make([]time.Duration, 5)
	for i := range 5 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			require.NoError(t, rl.wait(context.Background()))
			results[i] = time.Since(start)
		}(i)
	}
	wg.Wait()

	for _, elapsed := range results {
		assert.GreaterOrEqual(t, elapsed, 90*time.Millisecond,
			"every concurrent waiter must be held by the single shared pause")
	}
}

func TestRateLimiter_PauseExtendsNotShrinks(t *testing.T) {
	rl := &rateLimiter{}
	rl.pause(80 * time.Millisecond)
	rl.pause(20 * time.Millisecond) // shorter pause must not shrink the existing one

	start := time.Now()
	require.NoError(t, rl.wait(context.Background()))
	assert.GreaterOrEqual(t, time.Since(start), 70*time.Millisecond)
}

func TestRateLimiter_WaitRespectsContextCancellation(t *testing.T) {
	rl := &rateLimiter{}
	rl.pause(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := rl.wait(ctx)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
