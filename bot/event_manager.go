package bot

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/httpserver"
	"github.com/disgoorg/disgo/internal/xdebug"
)

var _ EventManager = (*eventManagerImpl)(nil)

// NewEventManager returns a new [EventManager] with the [EventManagerConfigOpt] values applied.
func NewEventManager(client *Client, opts ...EventManagerConfigOpt) EventManager {
	cfg := defaultEventManagerConfig()
	cfg.apply(opts)

	e := &eventManagerImpl{
		client:                            client,
		logger:                            cfg.Logger,
		asyncEventsEnabled:                cfg.AsyncEventsEnabled,
		gatewayHandlers:                   cfg.GatewayHandlers,
		httpServerHandler:                 cfg.HTTPServerHandler,
		bulkMessageDeleteSplittingEnabled: cfg.BulkMessageDeleteSplittingEnabled,
	}
	listeners := slices.Clone(cfg.EventListeners)
	e.eventListeners.Store(&listeners)
	return e
}

// EventManager lets you listen for specific events triggered by raw Gateway events.
type EventManager interface {
	// AddEventListeners adds one or more [EventListener] values to the [EventManager].
	AddEventListeners(eventListeners ...EventListener)

	// RemoveEventListeners removes one or more [EventListener] values from the [EventManager].
	RemoveEventListeners(eventListeners ...EventListener)

	// HandleGatewayEvent calls the correct [GatewayEventHandler] for the payload.
	HandleGatewayEvent(gateway gateway.Gateway, eventType gateway.EventType, sequenceNumber int, event gateway.EventData)

	// HandleHTTPEvent calls the [HTTPServerEventHandler] for the payload.
	HandleHTTPEvent(ctx context.Context, respondFunc httpserver.RespondFunc, event httpserver.EventInteractionCreate)

	// DispatchEvent dispatches a new [Event] to the [Client]'s [EventListener] values.
	DispatchEvent(event Event)

	// BulkMessageDeleteSplittingEnabled returns whether bulk message deletes are additionally split into one delete event per message.
	BulkMessageDeleteSplittingEnabled() bool
}

// EventListener is used to create new [EventListener] to listen to events.
type EventListener interface {
	// OnEvent is called for every [Event] dispatched by the [EventManager].
	OnEvent(event Event)
}

// NewListenerFunc returns a new [EventListener] for the given func(e E).
func NewListenerFunc[E Event](f func(e E)) EventListener {
	return &listenerFunc[E]{f: f}
}

type listenerFunc[E Event] struct {
	f func(e E)
}

func (l *listenerFunc[E]) OnEvent(e Event) {
	if event, ok := e.(E); ok {
		l.f(event)
	}
}

// NewListenerChan returns a new [EventListener] which sends events of type E to the given chan<- E.
func NewListenerChan[E Event](c chan<- E) EventListener {
	return &listenerChan[E]{c: c}
}

type listenerChan[E Event] struct {
	c chan<- E
}

func (l *listenerChan[E]) OnEvent(e Event) {
	if event, ok := e.(E); ok {
		l.c <- event
	}
}

// Event is the basic interface each event implements.
type Event interface {
	// Client returns the [Client] which received the event.
	Client() *Client
	// SequenceNumber returns the gateway sequence number of the event.
	SequenceNumber() int
}

// GatewayEventHandler is used to handle Gateway events ([Event]).
type GatewayEventHandler interface {
	// EventType returns the [gateway.EventType] this [GatewayEventHandler] handles.
	EventType() gateway.EventType
	// HandleGatewayEvent handles the given [gateway.EventData].
	HandleGatewayEvent(client *Client, sequenceNumber int, shardID int, event gateway.EventData)
}

// NewGatewayEventHandler returns a new [GatewayEventHandler] for the given [gateway.EventType] and handler func.
func NewGatewayEventHandler[T gateway.EventData](eventType gateway.EventType, handleFunc func(client *Client, sequenceNumber int, shardID int, event T)) GatewayEventHandler {
	return &genericGatewayEventHandler[T]{eventType: eventType, handleFunc: handleFunc}
}

type genericGatewayEventHandler[T gateway.EventData] struct {
	eventType  gateway.EventType
	handleFunc func(client *Client, sequenceNumber int, shardID int, event T)
}

func (h *genericGatewayEventHandler[T]) EventType() gateway.EventType {
	return h.eventType
}

func (h *genericGatewayEventHandler[T]) HandleGatewayEvent(client *Client, sequenceNumber int, shardID int, event gateway.EventData) {
	if e, ok := event.(T); ok {
		h.handleFunc(client, sequenceNumber, shardID, e)
	}
}

// HTTPServerEventHandler is used to handle HTTP events ([Event]).
type HTTPServerEventHandler interface {
	// HandleHTTPEvent handles the given [httpserver.EventInteractionCreate].
	HandleHTTPEvent(ctx context.Context, client *Client, respondFunc httpserver.RespondFunc, event httpserver.EventInteractionCreate)
}

type eventManagerImpl struct {
	client *Client
	logger *slog.Logger
	// eventListenerMu serializes changes to eventListeners. Dispatching events only loads it and never locks.
	eventListenerMu sync.Mutex
	// eventListeners holds an immutable slice which is replaced on every change.
	eventListeners     atomic.Pointer[[]EventListener]
	asyncEventsEnabled bool
	gatewayHandlers    map[gateway.EventType]GatewayEventHandler
	httpServerHandler  HTTPServerEventHandler

	bulkMessageDeleteSplittingEnabled bool
}

func (e *eventManagerImpl) HandleGatewayEvent(gateway gateway.Gateway, eventType gateway.EventType, sequenceNumber int, event gateway.EventData) {
	if handler, ok := e.gatewayHandlers[eventType]; ok {
		handler.HandleGatewayEvent(e.client, sequenceNumber, gateway.ShardID(), event)
	} else {
		e.logger.Warn("no handler for Gateway event found", slog.Any("event_type", eventType))
	}
}

func (e *eventManagerImpl) HandleHTTPEvent(ctx context.Context, respondFunc httpserver.RespondFunc, event httpserver.EventInteractionCreate) {
	e.httpServerHandler.HandleHTTPEvent(ctx, e.client, respondFunc, event)
}

func (e *eventManagerImpl) DispatchEvent(event Event) {
	defer func() {
		if r := recover(); r != nil {
			e.logger.Error("recovered from panic in event listener", slog.Any("arg", r), slog.String("stack", string(xdebug.Stack(3))))
			return
		}
	}()
	for _, listener := range *e.eventListeners.Load() {
		if e.asyncEventsEnabled {
			go func() {
				defer func() {
					if r := recover(); r != nil {
						e.logger.Error("recovered from panic in event listener", slog.Any("arg", r), slog.String("stack", string(xdebug.Stack(3))))
						return
					}
				}()
				listener.OnEvent(event)
			}()
			continue
		}
		listener.OnEvent(event)
	}
}

func (e *eventManagerImpl) BulkMessageDeleteSplittingEnabled() bool {
	return e.bulkMessageDeleteSplittingEnabled
}

func (e *eventManagerImpl) AddEventListeners(listeners ...EventListener) {
	e.eventListenerMu.Lock()
	defer e.eventListenerMu.Unlock()
	newListeners := slices.Concat(*e.eventListeners.Load(), listeners)
	e.eventListeners.Store(&newListeners)
}

func (e *eventManagerImpl) RemoveEventListeners(listeners ...EventListener) {
	e.eventListenerMu.Lock()
	defer e.eventListenerMu.Unlock()
	newListeners := slices.Clone(*e.eventListeners.Load())
	for _, listener := range listeners {
		for i, l := range newListeners {
			if l == listener {
				newListeners = slices.Delete(newListeners, i, i+1)
				break
			}
		}
	}
	e.eventListeners.Store(&newListeners)
}
