package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// EmojisUpdate is dispatched when a guild's emojis are updated (requires [gateway.IntentGuildExpressions]).
// This event does not depend on a cache like [EmojiCreate], [EmojiUpdate] or [EmojiDelete].
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-emojis-update
type EmojisUpdate struct {
	*GenericEvent
	gateway.EventGuildEmojisUpdate
}

// GenericEmoji is called upon receiving [EmojiCreate], [EmojiUpdate] or [EmojiDelete] (requires [gateway.IntentGuildExpressions]).
// These events are computed by disgo from Guild Emojis Update events ([gateway.EventTypeGuildEmojisUpdate]) and the cached emojis.
type GenericEmoji struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Emoji is the [discord.Emoji].
	Emoji discord.Emoji
}

// EmojiCreate indicates that a new [discord.Emoji] got created in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type EmojiCreate struct {
	*GenericEmoji
}

// EmojiUpdate indicates that a [discord.Emoji] got updated in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type EmojiUpdate struct {
	*GenericEmoji
	// OldEmoji is the cached [discord.Emoji] before the update.
	OldEmoji discord.Emoji
}

// EmojiDelete indicates that a [discord.Emoji] got deleted in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type EmojiDelete struct {
	*GenericEmoji
}
