package voice

import (
	"log/slog"

	"github.com/disgoorg/godave"
)

func defaultConnConfig() connConfig {
	return connConfig{}
}

type connConfig struct {
	Logger *slog.Logger

	GatewayCreateFunc GatewayCreateFunc
	GatewayConfigOpts []GatewayConfigOpt

	UDPConnCreateFunc UDPConnCreateFunc
	UDPConnConfigOpts []UDPConnConfigOpt

	DaveSessionCreate godave.SessionCreateFunc
	DaveSessionLogger *slog.Logger

	AudioSenderCreateFunc   AudioSenderCreateFunc
	AudioReceiverCreateFunc AudioReceiverCreateFunc

	EventHandlerFunc EventHandlerFunc
}

// ConnConfigOpt is used to functionally configure a connConfig.
type ConnConfigOpt func(config *connConfig)

func (c *connConfig) apply(opts []ConnConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "voice_conn"))
	if c.GatewayCreateFunc == nil {
		c.GatewayCreateFunc = NewGateway
	}
	if c.UDPConnCreateFunc == nil {
		c.UDPConnCreateFunc = NewUDPConn
	}
	if c.DaveSessionCreate == nil {
		c.DaveSessionCreate = godave.NewNoopSession
	}
	if c.DaveSessionLogger == nil {
		c.DaveSessionLogger = c.Logger.With(slog.String("name", "dave_session"))
	}
	if c.AudioSenderCreateFunc == nil {
		c.AudioSenderCreateFunc = NewAudioSender
	}
	if c.AudioReceiverCreateFunc == nil {
		c.AudioReceiverCreateFunc = NewAudioReceiver
	}
}

// WithConnLogger sets the [slog.Logger] used by the [Conn].
func WithConnLogger(logger *slog.Logger) ConnConfigOpt {
	return func(config *connConfig) {
		config.Logger = logger
	}
}

// WithConnGatewayCreateFunc sets the [GatewayCreateFunc] used by the [Conn].
func WithConnGatewayCreateFunc(gatewayCreateFunc GatewayCreateFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.GatewayCreateFunc = gatewayCreateFunc
	}
}

// WithConnGatewayConfigOpts sets the [GatewayConfigOpt] options used by the [Conn].
func WithConnGatewayConfigOpts(opts ...GatewayConfigOpt) ConnConfigOpt {
	return func(config *connConfig) {
		config.GatewayConfigOpts = append(config.GatewayConfigOpts, opts...)
	}
}

// WithUDPConnCreateFunc sets the [UDPConnCreateFunc] used by the [Conn].
func WithUDPConnCreateFunc(udpConnCreateFunc UDPConnCreateFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.UDPConnCreateFunc = udpConnCreateFunc
	}
}

// WithUDPConnConfigOpts sets the [UDPConnConfigOpt] options used by the [Conn].
func WithUDPConnConfigOpts(opts ...UDPConnConfigOpt) ConnConfigOpt {
	return func(config *connConfig) {
		config.UDPConnConfigOpts = append(config.UDPConnConfigOpts, opts...)
	}
}

// WithConnAudioSenderCreateFunc sets the [AudioSenderCreateFunc] used by the [Conn].
func WithConnAudioSenderCreateFunc(audioSenderCreateFunc AudioSenderCreateFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.AudioSenderCreateFunc = audioSenderCreateFunc
	}
}

// WithConnAudioReceiverCreateFunc sets the [AudioReceiverCreateFunc] used by the [Conn].
func WithConnAudioReceiverCreateFunc(audioReceiverCreateFunc AudioReceiverCreateFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.AudioReceiverCreateFunc = audioReceiverCreateFunc
	}
}

// WithConnEventHandlerFunc sets the [EventHandlerFunc] used by the [Conn].
func WithConnEventHandlerFunc(eventHandlerFunc EventHandlerFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.EventHandlerFunc = eventHandlerFunc
	}
}

// WithConnDaveSessionCreateFunc sets the [godave.SessionCreateFunc] used by the [Conn].
func WithConnDaveSessionCreateFunc(sessionCreateFunc godave.SessionCreateFunc) ConnConfigOpt {
	return func(config *connConfig) {
		config.DaveSessionCreate = sessionCreateFunc
	}
}

// WithConnDaveSessionLogger sets the [slog.Logger] of the [godave.Session] used by the [Conn].
func WithConnDaveSessionLogger(logger *slog.Logger) ConnConfigOpt {
	return func(config *connConfig) {
		config.DaveSessionLogger = logger
	}
}
