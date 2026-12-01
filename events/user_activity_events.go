package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// PresenceUpdate is sent when a user's presence ([discord.Presence]) or info, such as name or avatar, is updated
// (requires [gateway.IntentGuildPresences]).
//
// See: https://discord.com/developers/docs/events/gateway-events#presence-update
type PresenceUpdate struct {
	*GenericEvent
	gateway.EventPresenceUpdate
}

// GenericUserActivity is called upon receiving [UserActivityStart], [UserActivityUpdate] or [UserActivityStop]
// (requires [gateway.IntentGuildPresences]). These events are computed by disgo from Presence Update events
// ([gateway.EventTypePresenceUpdate]) and the cached presences.
type GenericUserActivity struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Activity is the [discord.Activity].
	Activity discord.Activity
}

// Member returns the [discord.Member] that changed their [discord.Activity].
// This will only check cached members!
func (g *GenericUserActivity) Member() (discord.Member, bool) {
	return g.Client().Caches.Member(g.GuildID, g.UserID)
}

// Guild returns the [discord.Guild] the [discord.Activity] changed in.
// This will only check cached guilds!
func (g *GenericUserActivity) Guild() (discord.CacheGuild, bool) {
	return g.Client().Caches.Guild(g.UserID)
}

// UserActivityStart indicates that a [discord.User] started a [discord.Activity] (requires [gateway.IntentGuildPresences]).
type UserActivityStart struct {
	*GenericUserActivity
}

// UserActivityUpdate indicates that a [discord.User] updated their [discord.Activity] (requires [gateway.IntentGuildPresences]).
type UserActivityUpdate struct {
	*GenericUserActivity
	// OldActivity is the cached [discord.Activity] before the update.
	OldActivity discord.Activity
}

// UserActivityStop indicates that a [discord.User] stopped a [discord.Activity] (requires [gateway.IntentGuildPresences]).
type UserActivityStop struct {
	*GenericUserActivity
}
