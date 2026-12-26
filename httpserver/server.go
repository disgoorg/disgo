package httpserver

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
)

// Server is used for receiving Discord interactions via an Interactions Endpoint URL.
//
// See: https://discord.com/developers/docs/interactions/overview#configuring-an-interactions-endpoint-url
type Server interface {
	// Start registers the interaction handler and starts the HTTP server in a new goroutine.
	Start()

	// Close gracefully shuts down the HTTP server.
	Close(ctx context.Context)
}

var _ Server = (*serverImpl)(nil)

// New creates a new [Server] with the given hex encoded publicKey, [EventHandlerFunc] and [ConfigOpt] options.
func New(publicKey string, eventHandlerFunc EventHandlerFunc, opts ...ConfigOpt) (Server, error) {
	cfg := defaultConfig()
	cfg.apply(opts)

	hexDecodedKey, err := hex.DecodeString(publicKey)
	if err != nil {
		return nil, fmt.Errorf("error decoding public key: %w", err)
	}

	return &serverImpl{
		config:           cfg,
		publicKey:        hexDecodedKey,
		eventHandlerFunc: eventHandlerFunc,
		verifier:         cfg.Verifier,
	}, nil
}

type serverImpl struct {
	config           config
	publicKey        PublicKey
	eventHandlerFunc EventHandlerFunc
	verifier         Verifier
}

func (s *serverImpl) Start() {
	s.config.ServeMux.Handle(s.config.URL, HandleInteraction(s.verifier, s.publicKey, s.config.Logger, s.eventHandlerFunc))
	s.config.HTTPServer.Addr = s.config.Address
	if s.config.HTTPServer.Handler == nil {
		var h http.Handler = s.config.ServeMux
		for _, mw := range slices.Backward(s.config.Middlewares) {
			h = mw(h)
		}
		s.config.HTTPServer.Handler = h
	}

	go func() {
		var err error
		if s.config.CertFile != "" && s.config.KeyFile != "" {
			err = s.config.HTTPServer.ListenAndServeTLS(s.config.CertFile, s.config.KeyFile)
		} else {
			err = s.config.HTTPServer.ListenAndServe()
		}
		if !errors.Is(err, http.ErrServerClosed) {
			s.config.Logger.Error("error while running http server", slog.Any("err", err))
		}
	}()
}

func (s *serverImpl) Close(ctx context.Context) {
	_ = s.config.HTTPServer.Shutdown(ctx)
}
