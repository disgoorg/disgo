package httpserver

import (
	"log/slog"
	"net/http"
	"time"
)

func defaultConfig() config {
	return config{}
}

// Middleware is a function that wraps an [http.Handler] to intercept or augment HTTP requests.
type Middleware func(next http.Handler) http.Handler

type config struct {
	Logger      *slog.Logger
	HTTPServer  *http.Server
	ServeMux    *http.ServeMux
	Middlewares []Middleware
	URL         string
	Address     string
	CertFile    string
	KeyFile     string
	Verifier    Verifier
}

// ConfigOpt is a function that takes a config and is used to configure your [Server].
type ConfigOpt func(config *config)

func (c *config) apply(opts []ConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "httpserver"))
	if c.HTTPServer == nil {
		c.HTTPServer = &http.Server{
			ReadHeaderTimeout: 5 * time.Second,
		}
	}
	if c.ServeMux == nil {
		c.ServeMux = http.NewServeMux()
	}
	if c.Verifier == nil {
		c.Verifier = DefaultVerifier{}
	}
	if c.URL == "" {
		c.URL = "/interactions/callback"
	}
	if c.Address == "" {
		c.Address = ":80"
	}
}

// WithLogger sets the [slog.Logger] of the config.
func WithLogger(logger *slog.Logger) ConfigOpt {
	return func(config *config) {
		config.Logger = logger
	}
}

// WithHTTPServer sets the [http.Server] of the config.
func WithHTTPServer(httpServer *http.Server) ConfigOpt {
	return func(config *config) {
		config.HTTPServer = httpServer
	}
}

// WithServeMux sets the [http.ServeMux] of the config.
func WithServeMux(serveMux *http.ServeMux) ConfigOpt {
	return func(config *config) {
		config.ServeMux = serveMux
	}
}

// WithMiddlewares appends the given [Middleware] functions to wrap the [http.ServeMux].
// Middlewares execute in the order they are added (the first middleware is outermost).
// They are ignored if a custom [http.Server.Handler] is already set via [WithHTTPServer].
func WithMiddlewares(middlewares ...Middleware) ConfigOpt {
	return func(config *config) {
		config.Middlewares = append(config.Middlewares, middlewares...)
	}
}

// WithURL sets the path the interaction handler is registered on. It defaults to "/interactions/callback".
func WithURL(url string) ConfigOpt {
	return func(config *config) {
		config.URL = url
	}
}

// WithAddress sets the address the HTTP server listens on. It defaults to ":80".
func WithAddress(address string) ConfigOpt {
	return func(config *config) {
		config.Address = address
	}
}

// WithTLS sets the certificate and key files used to serve HTTPS.
func WithTLS(certFile string, keyFile string) ConfigOpt {
	return func(config *config) {
		config.CertFile = certFile
		config.KeyFile = keyFile
	}
}

// WithVerifier sets the [Verifier] of the config.
func WithVerifier(verifier Verifier) ConfigOpt {
	return func(config *config) {
		config.Verifier = verifier
	}
}
