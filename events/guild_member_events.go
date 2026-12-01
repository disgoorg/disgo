package events

import (
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildMember is called upon receiving [GuildMemberJoin] or [GuildMemberUpdate] (requires [gateway.IntentGuildMembers]).
type GenericGuildMember struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Member is the guild member ([discord.Member]).
	Member discord.Member
}

// GuildMemberJoin indicates that a [discord.Member] joined the [discord.Guild] (requires [gateway.IntentGuildMembers]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-add
type GuildMemberJoin struct {
	*GenericGuildMember
}

// GuildMemberUpdate indicates that a [discord.Member] was updated (requires [gateway.IntentGuildMembers]).
// This will also fire when the user object ([discord.User]) of a guild member changes.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-update
type GuildMemberUpdate struct {
	*GenericGuildMember
	// OldMember is the cached [discord.Member] before the update, if it was cached.
	OldMember discord.Member
}

// GuildMemberLeave indicates that a [discord.Member] was removed from the [discord.Guild] (leave/kick/ban)
// (requires [gateway.IntentGuildMembers]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-remove
type GuildMemberLeave struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// User is the [discord.User] who was removed.
	User discord.User
	// Member is the cached [discord.Member] before it was removed, if it was cached.
	Member discord.Member
}

// GuildMemberTypingStart indicates that a [discord.Member] started typing in a discord.BaseGuildMessageChannel
// (requires [gateway.IntentGuildMessageTyping]).
// Member will be empty when event is triggered by [Clyde bot].
//
// See: https://discord.com/developers/docs/events/gateway-events#typing-start
//
// [Clyde bot]: https://support.discord.com/hc/en-us/articles/13066317497239-Clyde-Discord-s-AI-Chatbot
type GuildMemberTypingStart struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Timestamp is when the user started typing.
	Timestamp time.Time
	// Member is the [discord.Member] who started typing.
	Member discord.Member
}

// Channel returns the [discord.GuildMessageChannel] the [GuildMemberTypingStart] happened in.
// This will only check cached channels!
func (e *GuildMemberTypingStart) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}
