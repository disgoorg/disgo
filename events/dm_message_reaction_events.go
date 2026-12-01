package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericDMMessageReaction is called upon receiving [DMMessageReactionAdd] or [DMMessageReactionRemove]
// (requires [gateway.IntentDirectMessageReactions]).
type GenericDMMessageReaction struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// Emoji is the [discord.PartialEmoji] used to react.
	Emoji discord.PartialEmoji
	// BurstColors are the colors used for super-reaction animation in "#rrggbb" format.
	BurstColors []string
	// Burst is true if this is a super-reaction.
	Burst bool
}

// DMMessageReactionAdd indicates that a [discord.User] added a [discord.MessageReaction] to a [discord.Message] in a
// [discord.DMChannel] (requires [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-add
type DMMessageReactionAdd struct {
	*GenericDMMessageReaction
	// MessageAuthorID is the ID of the [discord.User] who authored the message which was reacted to.
	MessageAuthorID *snowflake.ID
}

// DMMessageReactionRemove indicates that a [discord.User] removed a [discord.MessageReaction] from a [discord.Message] in a
// [discord.DMChannel] (requires [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove
type DMMessageReactionRemove struct {
	*GenericDMMessageReaction
}

// DMMessageReactionRemoveEmoji indicates someone removed all reactions ([discord.MessageReaction]) of a specific [discord.Emoji]
// from a [discord.Message] in a [discord.DMChannel] (requires [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-emoji
type DMMessageReactionRemoveEmoji struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// Emoji is the [discord.PartialEmoji] that was removed.
	Emoji discord.PartialEmoji
}

// DMMessageReactionRemoveAll indicates someone removed all reactions ([discord.MessageReaction]) from a [discord.Message] in a
// [discord.DMChannel] (requires [gateway.IntentDirectMessageReactions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-all
type DMMessageReactionRemoveAll struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
}
