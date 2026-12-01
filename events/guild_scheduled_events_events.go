package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildScheduledEvent is the base struct for all GuildScheduledEvent events (requires [gateway.IntentGuildScheduledEvents]).
type GenericGuildScheduledEvent struct {
	*GenericEvent
	// GuildScheduled is the [discord.GuildScheduledEvent].
	GuildScheduled discord.GuildScheduledEvent
}

// GuildScheduledEventCreate is dispatched when a guild scheduled event is created (requires [gateway.IntentGuildScheduledEvents]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-create
type GuildScheduledEventCreate struct {
	*GenericGuildScheduledEvent
}

// GuildScheduledEventUpdate is dispatched when a guild scheduled event is updated (requires [gateway.IntentGuildScheduledEvents]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-update
type GuildScheduledEventUpdate struct {
	*GenericGuildScheduledEvent
	// OldGuildScheduled is the cached [discord.GuildScheduledEvent] before the update, if it was cached.
	OldGuildScheduled discord.GuildScheduledEvent
}

// GuildScheduledEventDelete is dispatched when a guild scheduled event is deleted (requires [gateway.IntentGuildScheduledEvents]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-delete
type GuildScheduledEventDelete struct {
	*GenericGuildScheduledEvent
}

// GenericGuildScheduledEventUser is the base struct for all [GuildScheduledEventUserAdd] and [GuildScheduledEventUserRemove] events
// (requires [gateway.IntentGuildScheduledEvents]).
type GenericGuildScheduledEventUser struct {
	*GenericEvent
	// GuildScheduledEventID is the ID of the [discord.GuildScheduledEvent].
	GuildScheduledEventID snowflake.ID
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// GuildScheduledEvent returns the [discord.GuildScheduledEvent] the event is for.
// This will only check cached guild scheduled events!
func (e *GenericGuildScheduledEventUser) GuildScheduledEvent() (discord.GuildScheduledEvent, bool) {
	return e.Client().Caches.GuildScheduledEvent(e.GuildID, e.GuildScheduledEventID)
}

// Member returns the [discord.Member] who was added/removed from the [discord.GuildScheduledEvent] from the cache.
func (e *GenericGuildScheduledEventUser) Member() (discord.Member, bool) {
	return e.Client().Caches.Member(e.GuildID, e.UserID)
}

// GuildScheduledEventUserAdd is dispatched when a user has subscribed to a [discord.GuildScheduledEvent]
// (requires [gateway.IntentGuildScheduledEvents]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-user-add
type GuildScheduledEventUserAdd struct {
	*GenericGuildScheduledEventUser
}

// GuildScheduledEventUserRemove is dispatched when a user has unsubscribed from a [discord.GuildScheduledEvent]
// (requires [gateway.IntentGuildScheduledEvents]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-user-remove
type GuildScheduledEventUserRemove struct {
	*GenericGuildScheduledEventUser
}
