package events

import (
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericUser is called upon receiving [UserUpdate].
type GenericUser struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// User is the updated [discord.User].
	User discord.User
}

// UserUpdate indicates that a [discord.User] was updated.
type UserUpdate struct {
	*GenericUser
	// OldUser is the cached [discord.User] before the update, if it was cached.
	OldUser discord.User
}

// UserTypingStart indicates that a [discord.User] started typing in a [discord.DMChannel] or [discord.MessageChannel]
// (requires [gateway.IntentDirectMessageTyping] and/or [gateway.IntentGuildMessageTyping]).
//
// See: https://discord.com/developers/docs/events/gateway-events#typing-start
type UserTypingStart struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if this happened in a DM.
	GuildID *snowflake.ID
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// Timestamp is when the user started typing.
	Timestamp time.Time
}

// Channel returns the [discord.GuildMessageChannel] the [discord.User] started typing in.
// This will only check cached channels!
func (e *UserTypingStart) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}
