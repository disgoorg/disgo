package voice

import (
	"log/slog"

	"github.com/gorilla/websocket"
)

func defaultGatewayConfig() gatewayConfig {
	return gatewayConfig{
		Logger: slog.Default(),
		Dialer: websocket.DefaultDialer,
	}
}

type gatewayConfig struct {
	Logger   *slog.Logger
	Dialer   *websocket.Dialer
	Observer CloseObserver
}

// GatewayConfigOpt is used to functionally configure a gatewayConfig.
type GatewayConfigOpt func(config *gatewayConfig)

func (c *gatewayConfig) apply(opts []GatewayConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	c.Logger = c.Logger.With(slog.String("name", "voice_conn_gateway"))
}

// WithGatewayLogger sets the [slog.Logger] used by the [Gateway].
func WithGatewayLogger(logger *slog.Logger) GatewayConfigOpt {
	return func(config *gatewayConfig) {
		config.Logger = logger
	}
}

// WithGatewayDialer sets the [websocket.Dialer] used by the [Gateway].
func WithGatewayDialer(dialer *websocket.Dialer) GatewayConfigOpt {
	return func(config *gatewayConfig) {
		config.Dialer = dialer
	}
}

// WithGatewayCloseObserver sets the [CloseObserver] used by the [Gateway].
func WithGatewayCloseObserver(observer CloseObserver) GatewayConfigOpt {
	return func(config *gatewayConfig) {
		config.Observer = observer
	}
}
