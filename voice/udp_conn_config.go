package voice

import (
	"log/slog"
	"net"
)

func defaultUDPConnConfig() udpConnConfig {
	return udpConnConfig{}
}

type udpConnConfig struct {
	Logger *slog.Logger
	Dialer *net.Dialer

	// canSendFunc reports whether frames can be written, see canSendAudio. Frames written while it's false are dropped.
	canSendFunc func() bool
}

// UDPConnConfigOpt is a function that modifies the udpConnConfig.
type UDPConnConfigOpt func(config *udpConnConfig)

func (c *udpConnConfig) apply(opts []UDPConnConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "voice_conn_udp_conn"))
	if c.Dialer == nil {
		c.Dialer = &net.Dialer{
			Timeout: UDPTimeout,
		}
	}
}

// withUDPConnCanSendFunc sets the func reporting whether frames can be written, frames written while it's false are dropped.
func withUDPConnCanSendFunc(canSendFunc func() bool) UDPConnConfigOpt {
	return func(config *udpConnConfig) {
		config.canSendFunc = canSendFunc
	}
}

// WithUDPConnLogger sets the [slog.Logger] used by the [UDPConn].
func WithUDPConnLogger(logger *slog.Logger) UDPConnConfigOpt {
	return func(config *udpConnConfig) {
		config.Logger = logger
	}
}

// WithUDPConnDialer sets the [net.Dialer] used by the [UDPConn].
func WithUDPConnDialer(dialer *net.Dialer) UDPConnConfigOpt {
	return func(config *udpConnConfig) {
		config.Dialer = dialer
	}
}
