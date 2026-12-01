package rest

import (
	"context"
	"net/http"
)

var _ RateLimiter = (*noopRateLimiter)(nil)

// NewNoopRateLimiter returns a new [RateLimiter] which does not do any rate limiting and never retries requests.
func NewNoopRateLimiter() RateLimiter {
	return &noopRateLimiter{}
}

type noopRateLimiter struct{}

func (l *noopRateLimiter) MaxRetries() int { return 0 }

func (l *noopRateLimiter) Close(_ context.Context) {}

func (l *noopRateLimiter) Wait(_ context.Context, _ *CompiledEndpoint) error { return nil }

func (l *noopRateLimiter) Unlock(_ *CompiledEndpoint, _ *http.Response) error { return nil }
