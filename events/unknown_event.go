package events

import "github.com/disgoorg/disgo/gateway"

// Unknown is a disgo specific event which is dispatched when the [gateway.Gateway] receives an event not known to disgo.
type Unknown struct {
	*GenericEvent
	gateway.EventUnknown
}
