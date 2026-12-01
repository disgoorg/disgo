package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// InviteCreate is called upon creation of a new [discord.Invite] (requires [gateway.IntentGuildInvites]).
// This event is only sent to bot users with the [discord.PermissionManageChannels] permission on the channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#invite-create
type InviteCreate struct {
	*GenericEvent

	gateway.EventInviteCreate
}

// Channel returns the [discord.GuildChannel] the invite was created for.
// This will only check cached channels!
func (e *InviteCreate) Channel() (discord.GuildChannel, bool) {
	return e.Client().Caches.Channel(e.ChannelID)
}

// Guild returns the [discord.Guild] the invite was created in, if any.
// This will only check cached guilds!
func (e *InviteCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID)
}

// InviteDelete is called upon deletion of a [discord.Invite] (requires [gateway.IntentGuildInvites]).
// This event is only sent to bot users with the [discord.PermissionManageChannels] permission on the channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#invite-delete
type InviteDelete struct {
	*GenericEvent

	// GuildID is the [discord.Guild] of the invite.
	GuildID *snowflake.ID
	// ChannelID is the [discord.Channel] of the invite.
	ChannelID snowflake.ID
	// Code is the unique invite code.
	Code string
}

// Channel returns the [discord.GuildChannel] the invite was deleted from.
// This will only check cached channels!
func (e *InviteDelete) Channel() (discord.GuildChannel, bool) {
	return e.Client().Caches.Channel(e.ChannelID)
}

// Guild returns the [discord.Guild] the invite was deleted from, if any.
// This will only check cached guilds!
func (e *InviteDelete) Guild() (discord.CacheGuild, bool) {
	if e.GuildID == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID)
}
