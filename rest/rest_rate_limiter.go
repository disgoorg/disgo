package rest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/sasha-s/go-csync"
)

// ErrRateLimiterClosed is returned by [RateLimiter.Wait] after [RateLimiter.Close] has been called.
var ErrRateLimiterClosed = errors.New("rate limiter closed")

const (
	// MaxRetries is the default maximum number of retries the client should do when receiving a 429 response.
	MaxRetries = 10
	// CleanupInterval is the default interval at which the rate limiter cleans up old buckets.
	CleanupInterval = time.Second * 10
)

// RateLimiter can be used to supply your own rate limit implementation.
//
// See: https://discord.com/developers/docs/topics/rate-limits
type RateLimiter interface {
	// MaxRetries returns the maximum number of retries the client should do when receiving a 429 response.
	MaxRetries() int

	// Close marks the [RateLimiter] closed and waits for requests already admitted by [RateLimiter.Wait] to finish.
	// Wait calls that have not been admitted fail with [ErrRateLimiterClosed].
	// If the context deadline is exceeded, Close returns immediately; new Wait calls are still rejected.
	Close(ctx context.Context)

	// Wait waits for the given bucket to be available for new requests & locks it.
	// After [RateLimiter.Close], Wait returns [ErrRateLimiterClosed].
	Wait(ctx context.Context, endpoint *CompiledEndpoint) error

	// Unlock unlocks the given bucket and calculates the rate limit for the next request from the X-RateLimit-* headers of the response.
	// rs may be nil if the request was not made or failed.
	Unlock(endpoint *CompiledEndpoint, rs *http.Response) error
}

// NewRateLimiter returns a new default [RateLimiter] with the given [RateLimiterConfigOpt] values.
// It keeps track of the per-route rate limit buckets and the global rate limit as described by Discord.
//
// See: https://discord.com/developers/docs/topics/rate-limits
func NewRateLimiter(opts ...RateLimiterConfigOpt) RateLimiter {
	cfg := defaultRateLimiterConfig()
	cfg.apply(opts)

	rateLimiter := &rateLimiterImpl{
		config:  cfg,
		buckets: map[string]*bucket{},
	}

	go rateLimiter.cleanup()

	return rateLimiter
}

type rateLimiterImpl struct {
	config rateLimiterConfig

	// global is when the global rate limit resets. It is shared by every bucket and guarded by bucketsMu.
	global time.Time

	// Hash + Major Parameter -> bucket
	buckets   map[string]*bucket
	bucketsMu sync.Mutex

	// closed rejects Wait calls once Close has started.
	// pending counts Wait calls admitted before closed was set.
	closed  bool
	pending sync.WaitGroup
}

func (l *rateLimiterImpl) MaxRetries() int {
	return l.config.MaxRetries
}

func (l *rateLimiterImpl) cleanup() {
	ticker := time.NewTicker(l.config.CleanupInterval)
	for range ticker.C {
		l.doCleanup()
	}
}

func (l *rateLimiterImpl) doCleanup() {
	l.bucketsMu.Lock()
	defer l.bucketsMu.Unlock()
	before := len(l.buckets)
	now := time.Now()
	for hash, b := range l.buckets {
		if !b.mu.TryLock() {
			continue
		}
		// a bucket starts with the zero reset, so Reset.Before(now) holds for every bucket
		// no response has described yet. Only a bucket whose reset has passed is old.
		if !b.Reset.IsZero() && b.Reset.Before(now) {
			l.config.Logger.Debug("cleaning up bucket", slog.String("hash", hash), slog.String("id", b.ID), slog.Time("reset", b.Reset))
			delete(l.buckets, hash)
		}
		b.mu.Unlock()
	}
	if before != len(l.buckets) {
		l.config.Logger.Debug("cleaned up rate limit buckets", slog.Int("before", before), slog.Int("after", len(l.buckets)), slog.Int("removed", before-len(l.buckets)))
	}
}

func (l *rateLimiterImpl) Close(ctx context.Context) {
	l.bucketsMu.Lock()
	l.closed = true
	l.bucketsMu.Unlock()

	// Admitted requests still need bucketsMu inside Unlock, so wait without holding it.
	done := make(chan struct{})
	go func() {
		l.pending.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// admit reserves a slot on l.pending. The caller must Done it, either from Unlock or from a Wait path that returns before Unlock.
func (l *rateLimiterImpl) admit() error {
	l.bucketsMu.Lock()
	defer l.bucketsMu.Unlock()
	if l.closed {
		return ErrRateLimiterClosed
	}
	l.pending.Add(1)
	return nil
}

func (l *rateLimiterImpl) globalReset() time.Time {
	l.bucketsMu.Lock()
	defer l.bucketsMu.Unlock()
	return l.global
}

// extendGlobalReset moves the global reset to t unless it is already later, so a shorter Retry-After never shortens it.
func (l *rateLimiterImpl) extendGlobalReset(t time.Time) {
	l.bucketsMu.Lock()
	defer l.bucketsMu.Unlock()
	if t.After(l.global) {
		l.global = t
	}
}

func (l *rateLimiterImpl) getRouteHash(endpoint *CompiledEndpoint) string {
	hash := endpoint.Endpoint.Method + "+" + endpoint.Endpoint.Route

	if endpoint.MajorParams != "" {
		hash += "+" + endpoint.MajorParams
	}
	return hash
}

func (l *rateLimiterImpl) getBucket(endpoint *CompiledEndpoint, create bool) *bucket {
	hash := l.getRouteHash(endpoint)

	l.config.Logger.Debug("locking buckets")
	l.bucketsMu.Lock()
	defer func() {
		l.config.Logger.Debug("unlocking buckets")
		l.bucketsMu.Unlock()
	}()
	b, ok := l.buckets[hash]
	if !ok {
		if !create {
			return nil
		}

		b = &bucket{
			Remaining: 1,
			// we don't know the limit yet
			Limit: -1,
		}
		l.buckets[hash] = b
	}
	return b
}

func (l *rateLimiterImpl) Wait(ctx context.Context, endpoint *CompiledEndpoint) (err error) {
	if err = l.admit(); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			l.pending.Done()
		}
	}()

	b := l.getBucket(endpoint, true)
	l.config.Logger.Debug("locking rest bucket", slog.String("id", b.ID), slog.Int("limit", b.Limit), slog.Int("remaining", b.Remaining), slog.Time("reset", b.Reset))
	if err = b.mu.CLock(ctx); err != nil {
		return err
	}

	// Wait for both the bucket and the global reset, checking again after each sleep
	// because a global 429 on another route can extend the global reset meanwhile.
	for {
		now := time.Now()
		until := l.globalReset()
		if b.Remaining == 0 && b.Reset.After(until) {
			until = b.Reset
		}
		if !until.After(now) {
			return nil
		}

		if deadline, ok := ctx.Deadline(); ok && until.After(deadline) {
			b.mu.Unlock()
			return context.DeadlineExceeded
		}

		timer := time.NewTimer(until.Sub(now))
		select {
		case <-ctx.Done():
			timer.Stop()
			b.mu.Unlock()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (l *rateLimiterImpl) Unlock(endpoint *CompiledEndpoint, rs *http.Response) error {
	b := l.getBucket(endpoint, false)
	if b == nil {
		// the bucket is gone (cleanup removed it while this request was in flight); the
		// admission has to be released here or Close waits for it forever
		l.pending.Done()
		return nil
	}
	defer l.pending.Done()
	defer func() {
		l.config.Logger.Debug("unlocking rest bucket", slog.String("id", b.ID), slog.Int("limit", b.Limit), slog.Int("remaining", b.Remaining), slog.Time("reset", b.Reset))
		b.mu.Unlock()
	}()

	// no response provided means we can't update anything and just unlock it
	if rs == nil || rs.Header == nil {
		return nil
	}

	bucketHeader := rs.Header.Get("X-RateLimit-Bucket")
	if bucketHeader != "" {
		b.ID = bucketHeader
	}

	global := rs.Header.Get("X-RateLimit-Global") != ""
	cloudflare := rs.Header.Get("via") == ""
	remainingHeader := rs.Header.Get("X-RateLimit-Remaining")
	limitHeader := rs.Header.Get("X-RateLimit-Limit")
	resetHeader := rs.Header.Get("X-RateLimit-Reset")
	resetAfterHeader := rs.Header.Get("X-RateLimit-Reset-After")
	retryAfterHeader := rs.Header.Get("Retry-After")

	l.config.Logger.Debug("ratelimit response headers", slog.Int("code", rs.StatusCode), slog.Bool("global", global), slog.Bool("cloudflare", cloudflare), slog.String("remaining", remainingHeader), slog.String("limit", limitHeader), slog.String("reset", resetHeader), slog.String("reset_after", resetAfterHeader), slog.String("retry_after", retryAfterHeader))

	// we hit a rate limit. let's see if it was global cloudflare or a route specific one
	if rs.StatusCode == http.StatusTooManyRequests {
		retryAfter, err := strconv.Atoi(retryAfterHeader)
		if err != nil {
			return fmt.Errorf("invalid retryAfter %s: %w", retryAfterHeader, err)
		}
		reset := time.Now().Add(time.Second * time.Duration(retryAfter))
		if global {
			l.extendGlobalReset(reset)
			l.config.Logger.Warn("global rate limit exceeded", slog.Int("retry_after", retryAfter))
		} else if cloudflare {
			l.extendGlobalReset(reset)
			l.config.Logger.Warn("cloudflare rate limit exceeded", slog.Int("retry_after", retryAfter))
		} else {
			b.Remaining = 0
			b.Reset = reset
			l.config.Logger.Warn("rate limit exceeded", slog.String("endpoint", endpoint.URL), slog.Int("retry_after", retryAfter))
		}
		return nil
	}

	// Bucket headers are optional on 429 responses, but required to update a normal response's bucket.
	if bucketHeader == "" {
		return nil
	}

	if limitHeader != "" {
		limit, err := strconv.Atoi(limitHeader)
		if err != nil {
			return fmt.Errorf("invalid limit %s: %w", limitHeader, err)
		}
		b.Limit = limit
	}

	if remainingHeader != "" {
		remaining, err := strconv.Atoi(remainingHeader)
		if err != nil {
			return fmt.Errorf("invalid remaining %s: %w", remainingHeader, err)
		}
		b.Remaining = remaining
	}

	// we prioritize the reset after header over the reset header as it's more accurate due to clock differences
	if resetAfterHeader != "" {
		resetAfter, err := strconv.ParseFloat(resetAfterHeader, 64)
		if err != nil {
			return fmt.Errorf("invalid reset after %s: %w", resetAfterHeader, err)
		}

		b.Reset = time.Now().Add(time.Duration(resetAfter * float64(time.Second)))
	} else if resetHeader != "" {
		reset, err := strconv.ParseFloat(resetHeader, 64)
		if err != nil {
			return fmt.Errorf("invalid reset %s: %w", resetHeader, err)
		}

		sec := int64(reset)
		b.Reset = time.Unix(sec, int64((reset-float64(sec))*float64(time.Second)))
	} else {
		return fmt.Errorf("no reset or reset after header found in response")
	}
	return nil
}

type bucket struct {
	mu        csync.Mutex
	ID        string
	Reset     time.Time
	Remaining int
	Limit     int
}
