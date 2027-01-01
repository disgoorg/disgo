package gateway

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestRateLimiterWaitConcurrentReset(t *testing.T) {
	rl := NewRateLimiter().(*rateLimiterImpl)
	rl.reset = time.Now().Add(20 * time.Millisecond)
	rl.remaining = 0

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := rl.Wait(ctx, NormalCommandType); err != nil {
				errCh <- err
				return
			}
			rl.Unlock()
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("Wait failed: %v", err)
	}
}

func TestRateLimiterWaitCanceledWhileLimited(t *testing.T) {
	rl := NewRateLimiter().(*rateLimiterImpl)
	rl.reset = time.Now().Add(time.Minute)
	rl.remaining = 0

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if err := rl.Wait(ctx, NormalCommandType); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}

	closeCtx, closeCancel := context.WithTimeout(context.Background(), time.Second)
	defer closeCancel()
	rl.Close(closeCtx)
}
