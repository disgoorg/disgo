package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericReaction is called upon receiving [MessageReactionAdd] or [MessageReactionRemove]
// (requires [gateway.IntentGuildMessageReactions] and/or [gateway.IntentDirectMessageReactions]).
type GenericReaction struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if the reaction happened in a DM.
	GuildID *snowflake.ID
	// Emoji is the [discord.PartialEmoji] used to react.
	Emoji discord.PartialEmoji
	// BurstColors are the colors used for super-reaction animation in "#rrggbb" format.
	BurstColors []string
	// Burst is true if this is a super-reaction.
	Burst bool
}

// MessageReactionAdd indicates that a [discord.User] added a [discord.MessageReaction] to a [discord.Message] in a
// [discord.Channel] (requires [gateway.IntentGuildMessageReactions] and/or [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-add
type MessageReactionAdd struct {
	*GenericReaction
	// Member is the [discord.Member] who reacted if this happened in a guild.
	Member *discord.Member
}

// MessageReactionRemove indicates that a [discord.User] removed a [discord.MessageReaction] from a [discord.Message] in a
// [discord.Channel] (requires [gateway.IntentGuildMessageReactions] and/or [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove
type MessageReactionRemove struct {
	*GenericReaction
}

// MessageReactionRemoveEmoji indicates someone removed all reactions ([discord.MessageReaction]) of a specific [discord.Emoji] from
// a [discord.Message] in a [discord.Channel] (requires [gateway.IntentGuildMessageReactions] and/or
// [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-emoji
type MessageReactionRemoveEmoji struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if this happened in a DM.
	GuildID *snowflake.ID
	// Emoji is the [discord.PartialEmoji] that was removed.
	Emoji discord.PartialEmoji
}

// MessageReactionRemoveAll indicates someone removed all reactions ([discord.MessageReaction]) from a [discord.Message] in a
// [discord.Channel] (requires [gateway.IntentGuildMessageReactions] and/or [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-all
type MessageReactionRemoveAll struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if this happened in a DM.
	GuildID *snowflake.ID
}
