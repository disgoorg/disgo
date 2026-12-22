package rest

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"
)

func testRateLimiterConfig() rateLimiterConfig {
	cfg := defaultRateLimiterConfig()
	cfg.apply(nil)
	return cfg
}

func TestRateLimiterUnlockRetryAfter(t *testing.T) {
	for _, test := range []struct {
		name       string
		bucket     bool
		global     bool
		cloudflare bool
	}{
		{name: "route integer", bucket: true},
		{name: "global integer", bucket: true, global: true},
		{name: "cloudflare integer", bucket: true, cloudflare: true},
		{name: "global without bucket", global: true},
		{name: "cloudflare without bucket", cloudflare: true},
		{name: "route without bucket"},
	} {
		t.Run(test.name, func(t *testing.T) {
			limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
			endpoint := GetChannel.Compile(nil, 123)
			if err := limiter.Wait(context.Background(), endpoint); err != nil {
				t.Fatal(err)
			}
			header := http.Header{}
			header.Set("Retry-After", "2")
			if test.bucket {
				header.Set("X-RateLimit-Bucket", "test-bucket")
			}
			if test.global {
				header.Set("X-RateLimit-Global", "true")
			}
			if !test.cloudflare {
				header.Set("Via", "1.1 google")
			}
			before := time.Now()
			if err := limiter.Unlock(endpoint, &http.Response{StatusCode: http.StatusTooManyRequests, Header: header}); err != nil {
				t.Fatal(err)
			}
			after := time.Now()
			delay := 2 * time.Second
			reset := limiter.getBucket(endpoint, false).Reset
			waitEndpoint := endpoint
			if test.global || test.cloudflare {
				reset = limiter.globalReset()
				waitEndpoint = GetChannel.Compile(nil, 456)
			}
			if reset.Before(before.Add(delay)) || reset.After(after.Add(delay)) {
				t.Fatalf("reset = %v, want between %v and %v", reset, before.Add(delay), after.Add(delay))
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			if err := limiter.Wait(ctx, waitEndpoint); !errors.Is(err, context.DeadlineExceeded) {
				if err == nil {
					_ = limiter.Unlock(waitEndpoint, nil)
				}
				t.Fatalf("Wait = %v, want context.DeadlineExceeded", err)
			}
		})
	}
}

func TestRateLimiterUnlockResetAfter(t *testing.T) {
	for _, test := range []struct {
		value string
		delay time.Duration
	}{
		{value: "0.25", delay: 250 * time.Millisecond},
		{value: "1.25", delay: 1250 * time.Millisecond},
		{value: "2", delay: 2 * time.Second},
	} {
		t.Run(test.value, func(t *testing.T) {
			limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
			endpoint := GetChannel.Compile(nil, 123)
			if err := limiter.Wait(context.Background(), endpoint); err != nil {
				t.Fatal(err)
			}
			header := http.Header{}
			header.Set("X-RateLimit-Bucket", "test-bucket")
			header.Set("X-RateLimit-Limit", "5")
			header.Set("X-RateLimit-Remaining", "0")
			header.Set("X-RateLimit-Reset-After", test.value)
			before := time.Now()
			if err := limiter.Unlock(endpoint, &http.Response{StatusCode: http.StatusOK, Header: header}); err != nil {
				t.Fatal(err)
			}
			after := time.Now()
			reset := limiter.getBucket(endpoint, false).Reset
			if reset.Before(before.Add(test.delay)) || reset.After(after.Add(test.delay)) {
				t.Fatalf("reset = %v, want between %v and %v", reset, before.Add(test.delay), after.Add(test.delay))
			}
		})
	}
}

// TestRateLimiterGlobalRace sends global 429s on one route while another route is admitted; run it with -race.
func TestRateLimiterGlobalRace(t *testing.T) {
	limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}

	request := func(endpoint *CompiledEndpoint, rs *http.Response) {
		for range 200 {
			if err := limiter.Wait(context.Background(), endpoint); err != nil {
				t.Error(err)
				return
			}
			if err := limiter.Unlock(endpoint, rs); err != nil {
				t.Error(err)
				return
			}
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		request(GetUser.Compile(nil, 1), &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{
			"X-Ratelimit-Global": {"true"},
			"Retry-After":        {"0"},
			"Via":                {"1.1 google"},
		}})
	}()
	go func() {
		defer wg.Done()
		request(GetChannel.Compile(nil, 2), &http.Response{StatusCode: http.StatusOK, Header: http.Header{
			"Via": {"1.1 google"},
		}})
	}()
	wg.Wait()
}

func TestRateLimiterBucketRace(t *testing.T) {
	limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
	endpoint := GetChannel.Compile(nil, 1)
	rs := &http.Response{StatusCode: http.StatusOK, Header: http.Header{
		"X-Ratelimit-Bucket":      {"test-bucket"},
		"X-Ratelimit-Limit":       {"5"},
		"X-Ratelimit-Remaining":   {"4"},
		"X-Ratelimit-Reset-After": {"0"},
		"Via":                     {"1.1 google"},
	}}

	var wg sync.WaitGroup
	wg.Add(2)
	for range 2 {
		go func() {
			defer wg.Done()
			for range 200 {
				if err := limiter.Wait(context.Background(), endpoint); err != nil {
					t.Error(err)
					return
				}
				if err := limiter.Unlock(endpoint, rs); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRateLimiterWaitHonoursGlobalWhenBucketExhausted(t *testing.T) {
	limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
	endpoint := GetChannel.Compile(nil, 123)
	now := time.Now()
	limiter.buckets[limiter.getRouteHash(endpoint)] = &bucket{Remaining: 0, Reset: now.Add(10 * time.Millisecond)}
	limiter.global = now.Add(50 * time.Millisecond)

	if err := limiter.Wait(context.Background(), endpoint); err != nil {
		t.Fatal(err)
	}
	if returned := time.Now(); returned.Before(limiter.global) {
		t.Fatalf("Wait returned at %v, before the global reset %v", returned, limiter.global)
	}
}

// TestRateLimiterCleanupKeepsUndescribedBucket checks that cleanup only expires buckets
// whose reset has passed. A bucket that never got a response keeps the zero reset, which
// is before now, and it must not be deleted for that.
func TestRateLimiterCleanupKeepsUndescribedBucket(t *testing.T) {
	limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
	endpoint := GetChannel.Compile(nil, 123)

	if err := limiter.Wait(context.Background(), endpoint); err != nil {
		t.Fatal(err)
	}
	// the request failed, so the bucket is unlocked again and still has no reset
	if err := limiter.Unlock(endpoint, nil); err != nil {
		t.Fatal(err)
	}

	limiter.doCleanup()
	if limiter.getBucket(endpoint, false) == nil {
		t.Fatal("bucket was cleaned up before any response described it")
	}

	// a bucket that did get a reset in the past is still cleaned up
	limiter.buckets[limiter.getRouteHash(endpoint)] = &bucket{Reset: time.Now().Add(-time.Second)}
	limiter.doCleanup()
	if limiter.getBucket(endpoint, false) != nil {
		t.Fatal("bucket with a reset in the past was not cleaned up")
	}
}

// TestRateLimiterCloseAfterBucketRemoved checks that a request whose bucket disappeared
// still releases its admission, so Close does not wait for a request that already returned.
func TestRateLimiterCloseAfterBucketRemoved(t *testing.T) {
	limiter := &rateLimiterImpl{config: testRateLimiterConfig(), buckets: map[string]*bucket{}}
	endpoint := GetChannel.Compile(nil, 123)

	if err := limiter.Wait(context.Background(), endpoint); err != nil {
		t.Fatal(err)
	}
	// cleanup drops the bucket between Wait and Unlock
	delete(limiter.buckets, limiter.getRouteHash(endpoint))
	if err := limiter.Unlock(endpoint, nil); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	limiter.Close(ctx)
	if waited := time.Since(start); waited > 500*time.Millisecond {
		t.Fatalf("Close waited %v for a request that already returned", waited)
	}
}
