package events

import "github.com/disgoorg/disgo/gateway"

// HeartbeatAck is a disgo specific event which is dispatched when the [gateway.Gateway] receives a Heartbeat ACK
// ([gateway.OpcodeHeartbeatACK]) from Discord.
type HeartbeatAck struct {
	*GenericEvent
	gateway.EventHeartbeatAck
}
