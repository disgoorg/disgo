package events

import (
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// GenericGuildChannel is called upon receiving [GuildChannelCreate], [GuildChannelUpdate] or [GuildChannelDelete]
// (requires [gateway.IntentGuilds]).
type GenericGuildChannel struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// Channel is the [discord.GuildChannel].
	Channel discord.GuildChannel
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// Guild returns the [discord.Guild] the event happened in.
// This will only check cached guilds!
func (e *GenericGuildChannel) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}

// GuildChannelCreate indicates that a new [discord.GuildChannel] got created in a [discord.Guild].
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-create
type GuildChannelCreate struct {
	*GenericGuildChannel
}

// GuildChannelUpdate indicates that a [discord.GuildChannel] got updated in a [discord.Guild].
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-update
type GuildChannelUpdate struct {
	*GenericGuildChannel
	// OldChannel is the cached channel ([discord.GuildChannel]) before the update, if it was cached.
	OldChannel discord.GuildChannel
}

// GuildChannelDelete indicates that a [discord.GuildChannel] got deleted in a [discord.Guild].
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-delete
type GuildChannelDelete struct {
	*GenericGuildChannel
}

// GuildChannelPinsUpdate indicates a [discord.Message] got pinned or unpinned in a [discord.GuildMessageChannel]
// (requires [gateway.IntentGuilds]). This is not sent when a pinned message is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-pins-update
type GuildChannelPinsUpdate struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// NewLastPinTimestamp is the time at which the most recent pinned message was pinned.
	NewLastPinTimestamp *time.Time
	// OldLastPinTimestamp is the cached last pin timestamp of the channel before the update, if it was cached.
	OldLastPinTimestamp *time.Time
}

// GuildChannelInfo includes ephemeral data for channels in a [discord.Guild]. It is sent in response to a
// [gateway.MessageDataRequestChannelInfo] command (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-info
type GuildChannelInfo struct {
	*GenericEvent
	gateway.EventChannelInfo
}
