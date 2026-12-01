package events

import "github.com/disgoorg/disgo/gateway"

// GatewayRateLimited is sent when an app encounters a gateway rate limit for an event, such as Request Guild Members ([gateway.OpcodeRequestGuildMembers]).
//
// See: https://discord.com/developers/docs/events/gateway-events#rate-limited
type GatewayRateLimited struct {
	*GenericEvent
	gateway.EventRateLimited
}
