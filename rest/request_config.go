package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
)

func defaultRequestConfig(rq *http.Request) requestConfig {
	return requestConfig{
		Request: rq,
		Ctx:     context.TODO(),
	}
}

type requestConfig struct {
	Request *http.Request
	Ctx     context.Context
	Checks  []Check
	Delay   time.Duration
}

// Check is a function which gets executed right before a request is made. If it returns false, the request is aborted with [discord.ErrCheckFailed].
type Check func() bool

// RequestOpt can be used to supply optional parameters to [Client.Do].
type RequestOpt func(config *requestConfig)

func (c *requestConfig) apply(opts []RequestOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Ctx == nil {
		c.Ctx = context.TODO()
	}
}

// WithCtx applies a custom [context.Context] to the request.
func WithCtx(ctx context.Context) RequestOpt {
	return func(config *requestConfig) {
		config.Ctx = ctx
	}
}

// WithCheck adds a new [Check] to the request.
func WithCheck(check Check) RequestOpt {
	return func(config *requestConfig) {
		config.Checks = append(config.Checks, check)
	}
}

// WithDelay delays the request by the given duration before waiting for the rate limiter.
func WithDelay(delay time.Duration) RequestOpt {
	return func(config *requestConfig) {
		config.Delay = delay
	}
}

// WithHeader adds a custom header to the request.
func WithHeader(key string, value string) RequestOpt {
	return func(config *requestConfig) {
		config.Request.Header.Set(key, value)
	}
}

// WithReason adds the X-Audit-Log-Reason header to the request. Not all discord endpoints support this.
// The reason is stored as the reason of the resulting audit log entry and supports 1-512 URL-encoded UTF-8 characters.
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-entry-object
func WithReason(reason string) RequestOpt {
	reason = strings.ReplaceAll(url.QueryEscape(reason), "+", " ")
	return WithHeader("X-Audit-Log-Reason", reason)
}

// WithDiscordLocale adds the X-Discord-Locale header with the passed [discord.Locale] to the request.
// It is used for example to determine the locale of localized application commands.
//
// See: https://discord.com/developers/docs/interactions/application-commands#retrieving-localized-commands
func WithDiscordLocale(locale discord.Locale) RequestOpt {
	return WithHeader("X-Discord-Locale", locale.Code())
}

// WithToken adds the Authorization header with the passed token and [discord.TokenType] to the request.
//
// See: https://discord.com/developers/docs/reference#authentication
func WithToken(tokenType discord.TokenType, token string) RequestOpt {
	return WithHeader("Authorization", tokenType.Apply(token))
}

// WithQueryParam applies a custom query parameter to the request.
func WithQueryParam(param string, value any) RequestOpt {
	return func(config *requestConfig) {
		values := config.Request.URL.Query()
		values.Add(param, fmt.Sprint(value))
		config.Request.URL.RawQuery = values.Encode()
	}
}
