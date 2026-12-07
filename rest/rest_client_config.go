package rest

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func defaultClientConfig() clientConfig {
	return clientConfig{}
}

type clientConfig struct {
	Logger                *slog.Logger
	HTTPClient            *http.Client
	RateLimiter           RateLimiter
	RateLimiterConfigOpts []RateLimiterConfigOpt
	URL                   string
	UserAgent             string
}

// ClientConfigOpt can be used to supply optional parameters to [NewClient].
type ClientConfigOpt func(config *clientConfig)

func (c *clientConfig) apply(opts []ClientConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "rest_client"))
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: 20 * time.Second}
	}
	if c.RateLimiter == nil {
		c.RateLimiter = NewRateLimiter(c.RateLimiterConfigOpts...)
	}
	if c.URL == "" {
		c.URL = fmt.Sprintf("%sv%d", API, Version)
	}
}

// WithLogger applies a custom [slog.Logger] to the rest client.
func WithLogger(logger *slog.Logger) ClientConfigOpt {
	return func(config *clientConfig) {
		config.Logger = logger
	}
}

// WithHTTPClient applies a custom [http.Client] to the rest client.
func WithHTTPClient(httpClient *http.Client) ClientConfigOpt {
	return func(config *clientConfig) {
		config.HTTPClient = httpClient
	}
}

// WithRateLimiter applies a custom [RateLimiter] to the rest client.
func WithRateLimiter(rateLimiter RateLimiter) ClientConfigOpt {
	return func(config *clientConfig) {
		config.RateLimiter = rateLimiter
	}
}

// WithRateLimiterConfigOpts applies [RateLimiterConfigOpt] values to the default [RateLimiter].
// They are ignored when a custom [RateLimiter] is set via [WithRateLimiter].
func WithRateLimiterConfigOpts(opts ...RateLimiterConfigOpt) ClientConfigOpt {
	return func(config *clientConfig) {
		config.RateLimiterConfigOpts = append(config.RateLimiterConfigOpts, opts...)
	}
}

// WithDefaultRateLimiterConfigOpts applies [RateLimiterConfigOpt] values to the default [RateLimiter] and prepends them to the existing ones.
// They are ignored when a custom [RateLimiter] is set via [WithRateLimiter].
func WithDefaultRateLimiterConfigOpts(opts ...RateLimiterConfigOpt) ClientConfigOpt {
	return func(config *clientConfig) {
		config.RateLimiterConfigOpts = append(opts, config.RateLimiterConfigOpts...)
	}
}

// WithURL sets the api url for all requests. Defaults to [API] + "v" + [Version].
func WithURL(url string) ClientConfigOpt {
	return func(config *clientConfig) {
		config.URL = url
	}
}

// WithUserAgent sets the user agent for all requests.
//
// See: https://discord.com/developers/docs/reference#user-agent
func WithUserAgent(userAgent string) ClientConfigOpt {
	return func(config *clientConfig) {
		config.UserAgent = userAgent
	}
}
