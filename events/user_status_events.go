package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// UserStatusUpdate indicates that a [discord.User]'s [discord.OnlineStatus] changed (requires [gateway.IntentGuildPresences]).
// It is computed by disgo from Presence Update events ([gateway.EventTypePresenceUpdate]) and the cached presences.
type UserStatusUpdate struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// OldStatus is the cached status ([discord.OnlineStatus]) before the update.
	OldStatus discord.OnlineStatus
	// Status is the new status ([discord.OnlineStatus]).
	Status discord.OnlineStatus
}

// UserClientStatusUpdate indicates that a [discord.User]'s platform-dependent [discord.ClientStatus] changed
// (requires [gateway.IntentGuildPresences]). It is computed by disgo from Presence Update events ([gateway.EventTypePresenceUpdate]) and the cached presences.
type UserClientStatusUpdate struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// OldClientStatus is the cached [discord.ClientStatus] before the update.
	OldClientStatus discord.ClientStatus
	// ClientStatus is the new [discord.ClientStatus].
	ClientStatus discord.ClientStatus
}
