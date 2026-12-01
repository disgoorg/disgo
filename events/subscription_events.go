package events

import "github.com/disgoorg/disgo/discord"

// GenericSubscriptionEvent is called upon receiving [SubscriptionCreate], [SubscriptionUpdate] or [SubscriptionDelete].
type GenericSubscriptionEvent struct {
	*GenericEvent
	discord.Subscription
}

// SubscriptionCreate is sent when a [discord.Subscription] for a Premium App is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-create
type SubscriptionCreate struct {
	*GenericSubscriptionEvent
}

// SubscriptionUpdate is sent when a [discord.Subscription] for a Premium App has been updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-update
type SubscriptionUpdate struct {
	*GenericSubscriptionEvent
}

// SubscriptionDelete is sent when a [discord.Subscription] for a Premium App has been deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-delete
type SubscriptionDelete struct {
	*GenericSubscriptionEvent
}
