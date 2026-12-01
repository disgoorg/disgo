package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericRole is called upon receiving [RoleCreate], [RoleUpdate] or [RoleDelete] (requires [gateway.IntentGuilds]).
type GenericRole struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// RoleID is the ID of the [discord.Role].
	RoleID snowflake.ID
	// Role is the [discord.Role]. For [RoleDelete] this is the cached role, if it was cached.
	Role discord.Role
}

// RoleCreate indicates that a [discord.Role] got created (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-create
type RoleCreate struct {
	*GenericRole
}

// RoleUpdate indicates that a [discord.Role] got updated (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-update
type RoleUpdate struct {
	*GenericRole
	// OldRole is the cached [discord.Role] before the update, if it was cached.
	OldRole discord.Role
}

// RoleDelete indicates that a [discord.Role] got deleted (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-delete
type RoleDelete struct {
	*GenericRole
}
