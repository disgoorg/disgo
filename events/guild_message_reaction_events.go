package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildMessageReaction is called upon receiving [GuildMessageReactionAdd] or [GuildMessageReactionRemove]
// (requires [gateway.IntentGuildMessageReactions]).
type GenericGuildMessageReaction struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Emoji is the [discord.PartialEmoji] used to react.
	Emoji discord.PartialEmoji
	// BurstColors are the colors used for super-reaction animation in "#rrggbb" format.
	BurstColors []string
	// Burst is true if this is a super-reaction.
	Burst bool
}

// Member returns the [discord.Member] that reacted to the [discord.Message] from the cache.
func (e *GenericGuildMessageReaction) Member() (discord.Member, bool) {
	return e.Client().Caches.Member(e.GuildID, e.UserID)
}

// GuildMessageReactionAdd indicates that a [discord.Member] added a [discord.PartialEmoji] to a [discord.Message] in a
// [discord.GuildMessageChannel] (requires [gateway.IntentGuildMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-add
type GuildMessageReactionAdd struct {
	*GenericGuildMessageReaction
	// Member is the [discord.Member] who reacted.
	Member discord.Member
	// MessageAuthorID is the ID of the [discord.User] who authored the message which was reacted to.
	MessageAuthorID *snowflake.ID
}

// GuildMessageReactionRemove indicates that a [discord.Member] removed a [discord.MessageReaction] from a [discord.Message]
// in a [discord.GuildMessageChannel] (requires [gateway.IntentGuildMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove
type GuildMessageReactionRemove struct {
	*GenericGuildMessageReaction
}

// GuildMessageReactionRemoveEmoji indicates someone removed all reactions ([discord.MessageReaction]) of a specific [discord.Emoji]
// from a [discord.Message] in a [discord.GuildMessageChannel] (requires [gateway.IntentGuildMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-emoji
type GuildMessageReactionRemoveEmoji struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Emoji is the [discord.PartialEmoji] that was removed.
	Emoji discord.PartialEmoji
}

// GuildMessageReactionRemoveAll indicates someone removed all reactions ([discord.MessageReaction]) from a [discord.Message] in a
// [discord.GuildMessageChannel] (requires [gateway.IntentGuildMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-all
type GuildMessageReactionRemoveAll struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}
