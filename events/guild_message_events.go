package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildMessage is called upon receiving [GuildMessageCreate], [GuildMessageUpdate] or [GuildMessageDelete]
// (requires [gateway.IntentGuildMessages]).
type GenericGuildMessage struct {
	*GenericEvent
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// Message is the [discord.Message]. For [GuildMessageDelete] this is the cached message, if it was cached.
	Message discord.Message
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// Guild returns the [discord.Guild] the [GenericGuildMessage] happened in.
// This will only check cached guilds!
func (e *GenericGuildMessage) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}

// Channel returns the [discord.GuildMessageChannel] where the [GenericGuildMessage] happened.
// This will only check cached channels!
func (e *GenericGuildMessage) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}

// GuildMessageCreate is called upon receiving a [discord.Message] in a [discord.GuildMessageChannel]
// (requires [gateway.IntentGuildMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-create
type GuildMessageCreate struct {
	*GenericGuildMessage
}

// GuildMessageUpdate is called upon editing a [discord.Message] in a [discord.GuildMessageChannel]
// (requires [gateway.IntentGuildMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-update
type GuildMessageUpdate struct {
	*GenericGuildMessage
	// OldMessage is the cached [discord.Message] before the update, if it was cached.
	OldMessage discord.Message
}

// GuildMessageDelete is called upon deleting a [discord.Message] in a [discord.GuildMessageChannel]
// (requires [gateway.IntentGuildMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete
type GuildMessageDelete struct {
	*GenericGuildMessage
	// Bulk is whether the [discord.Message] was deleted as part of a bulk delete which got split into multiple events.
	Bulk bool
}

// GuildMessageDeleteBulk indicates that multiple messages ([discord.Message]) got deleted at once in a [discord.GuildMessageChannel]
// (requires [gateway.IntentGuildMessages]).
// Additionally, [GuildMessageDelete] is called for each message afterwards,
// unless splitting is disabled via [bot.WithBulkMessageDeleteSplittingDisabled].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete-bulk
type GuildMessageDeleteBulk struct {
	*GenericEvent
	// MessageIDs are the IDs of all deleted messages.
	MessageIDs []snowflake.ID
	// Messages are the deleted messages by their ID. This only contains messages which were cached.
	Messages map[snowflake.ID]discord.Message
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// Channel returns the [discord.GuildMessageChannel] where the [GuildMessageDeleteBulk] happened.
// This will only check cached channels!
func (e *GuildMessageDeleteBulk) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}

// Guild returns the [discord.Guild] where the [GuildMessageDeleteBulk] happened.
// This will only check cached guilds!
func (e *GuildMessageDeleteBulk) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}
