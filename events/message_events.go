package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericMessage is called upon receiving [MessageCreate], [MessageUpdate] or [MessageDelete]
// (requires [gateway.IntentGuildMessages] and/or [gateway.IntentDirectMessages]).
type GenericMessage struct {
	*GenericEvent
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// Message is the [discord.Message]. For [MessageDelete] this is the cached message, if it was cached.
	Message discord.Message
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if the message was sent in a DM or is an ephemeral message.
	GuildID *snowflake.ID
}

// Channel returns the [discord.GuildMessageChannel] where the [GenericMessage] happened.
// This will only check cached channels!
func (e *GenericMessage) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}

// Guild returns the [discord.Guild] where the [GenericMessage] happened or false if it happened in DMs.
// This will only check cached guilds!
func (e *GenericMessage) Guild() (discord.CacheGuild, bool) {
	if e.GuildID == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID)
}

// MessageCreate indicates that a [discord.Message] got received
// (requires [gateway.IntentGuildMessages] and/or [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-create
type MessageCreate struct {
	*GenericMessage
}

// MessageUpdate indicates that a [discord.Message] got updated
// (requires [gateway.IntentGuildMessages] and/or [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-update
type MessageUpdate struct {
	*GenericMessage
	// OldMessage is the cached [discord.Message] before the update, if it was cached.
	OldMessage discord.Message
}

// MessageDelete indicates that a [discord.Message] got deleted
// (requires [gateway.IntentGuildMessages] and/or [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete
type MessageDelete struct {
	*GenericMessage
	// Bulk is whether the [discord.Message] was deleted as part of a bulk delete which got split into multiple events.
	Bulk bool
}

// MessageDeleteBulk indicates that multiple messages ([discord.Message]) got deleted at once
// (requires [gateway.IntentGuildMessages] and/or [gateway.IntentDirectMessages]).
// Additionally, [MessageDelete] is called for each message afterwards,
// unless splitting is disabled via [bot.WithBulkMessageDeleteSplittingDisabled].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete-bulk
type MessageDeleteBulk struct {
	*GenericEvent
	// MessageIDs are the IDs of all deleted messages.
	MessageIDs []snowflake.ID
	// Messages are the deleted messages by their ID. This only contains messages which were cached.
	Messages map[snowflake.ID]discord.Message
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if the messages were sent in a DM.
	GuildID *snowflake.ID
}

// Channel returns the [discord.GuildMessageChannel] where the [MessageDeleteBulk] happened.
// This will only check cached channels!
func (e *MessageDeleteBulk) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}

// Guild returns the [discord.Guild] where the [MessageDeleteBulk] happened.
// This will only check cached guilds!
func (e *MessageDeleteBulk) Guild() (discord.CacheGuild, bool) {
	if e.GuildID == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID)
}
