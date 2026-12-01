package events

import "github.com/disgoorg/disgo/discord"

// GenericEntitlementEvent is called upon receiving [EntitlementCreate], [EntitlementUpdate] or [EntitlementDelete].
type GenericEntitlementEvent struct {
	*GenericEvent
	discord.Entitlement
}

// EntitlementCreate is sent when a [discord.Entitlement] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-create
type EntitlementCreate struct {
	*GenericEntitlementEvent
}

// EntitlementUpdate is sent when a [discord.Entitlement] is updated. For subscription entitlements, this event is triggered
// only when a user's subscription ends, providing an ends_at timestamp that indicates the end of the entitlement.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-update
type EntitlementUpdate struct {
	*GenericEntitlementEvent
}

// EntitlementDelete is sent when a [discord.Entitlement] is deleted. Entitlements are not deleted when they expire.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-delete
type EntitlementDelete struct {
	*GenericEntitlementEvent
}
