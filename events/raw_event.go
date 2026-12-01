package events

import "github.com/disgoorg/disgo/gateway"

// Raw is a disgo specific event which contains the raw payload of a dispatch event. It is only dispatched when raw
// events are enabled via [gateway.WithEnableRawEvents].
type Raw struct {
	*GenericEvent
	gateway.EventRaw
}
