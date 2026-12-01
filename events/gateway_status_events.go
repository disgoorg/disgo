package events

import "github.com/disgoorg/disgo/gateway"

// Ready is dispatched when the [gateway.Gateway] has completed the initial handshake with the gateway (for new sessions).
//
// See: https://discord.com/developers/docs/events/gateway-events#ready
type Ready struct {
	*GenericEvent
	gateway.EventReady
}

// Resumed is dispatched when the [gateway.Gateway] has successfully resumed an existing session.
//
// See: https://discord.com/developers/docs/events/gateway-events#resumed
type Resumed struct {
	*GenericEvent
}
