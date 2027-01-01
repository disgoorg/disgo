package bot

import (
	"log/slog"

	"github.com/disgoorg/disgo/gateway"
)

func defaultEventManagerConfig() eventManagerConfig {
	return eventManagerConfig{
		BulkMessageDeleteSplittingEnabled: true,
	}
}

type eventManagerConfig struct {
	Logger             *slog.Logger
	EventListeners     []EventListener
	AsyncEventsEnabled bool

	BulkMessageDeleteSplittingEnabled bool

	GatewayHandlers   map[gateway.EventType]GatewayEventHandler
	HTTPServerHandler HTTPServerEventHandler
}

// EventManagerConfigOpt is a functional option for configuring an [EventManager].
type EventManagerConfigOpt func(config *eventManagerConfig)

func (c *eventManagerConfig) apply(opts []EventManagerConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "bot_event_manager"))
}

// WithEventManagerLogger overrides the default [slog.Logger] in the eventManagerConfig.
func WithEventManagerLogger(logger *slog.Logger) EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.Logger = logger
	}
}

// WithListeners adds the given [EventListener] values to the eventManagerConfig.
func WithListeners(listeners ...EventListener) EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.EventListeners = append(config.EventListeners, listeners...)
	}
}

// WithListenerFunc adds the given func(e E) as an [EventListener] to the eventManagerConfig.
func WithListenerFunc[E Event](f func(e E)) EventManagerConfigOpt {
	return WithListeners(NewListenerFunc(f))
}

// WithListenerChan adds the given chan<- E as an [EventListener] to the eventManagerConfig.
func WithListenerChan[E Event](c chan<- E) EventManagerConfigOpt {
	return WithListeners(NewListenerChan(c))
}

// WithAsyncEventsEnabled enables dispatching events to each [EventListener] in a separate goroutine.
func WithAsyncEventsEnabled() EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.AsyncEventsEnabled = true
	}
}

// WithBulkMessageDeleteSplittingDisabled disables additionally splitting bulk message deletes into one delete event per message.
// events.MessageDeleteBulk and events.GuildMessageDeleteBulk are always dispatched, regardless of this option.
// Splitting is enabled by default.
func WithBulkMessageDeleteSplittingDisabled() EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.BulkMessageDeleteSplittingEnabled = false
	}
}

// WithGatewayHandlers overrides the default [GatewayEventHandler] values in the eventManagerConfig.
func WithGatewayHandlers(handlers map[gateway.EventType]GatewayEventHandler) EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.GatewayHandlers = handlers
	}
}

// WithHTTPServerHandler overrides the given [HTTPServerEventHandler] in the eventManagerConfig.
func WithHTTPServerHandler(handler HTTPServerEventHandler) EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		config.HTTPServerHandler = handler
	}
}

// withDefaultHandlers sets the given handlers on the eventManagerConfig where none are set.
func withDefaultHandlers(gatewayHandlers map[gateway.EventType]GatewayEventHandler, httpHandler HTTPServerEventHandler) EventManagerConfigOpt {
	return func(config *eventManagerConfig) {
		if config.GatewayHandlers == nil {
			config.GatewayHandlers = gatewayHandlers
		}
		if config.HTTPServerHandler == nil {
			config.HTTPServerHandler = httpHandler
		}
	}
}
