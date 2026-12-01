package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildMessagePollVote is called upon receiving [GuildMessagePollVoteAdd] or [GuildMessagePollVoteRemove]
// (requires [gateway.IntentGuildMessagePolls]).
type GenericGuildMessagePollVote struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// AnswerID is the ID of the [discord.PollAnswer].
	AnswerID int
}

// Guild returns the [discord.Guild] where the [GenericGuildMessagePollVote] happened.
// This will only check cached guilds!
func (e *GenericGuildMessagePollVote) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}

// Channel returns the [discord.GuildMessageChannel] where the [GenericGuildMessagePollVote] happened.
// This will only check cached channels!
func (e *GenericGuildMessagePollVote) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}

// GuildMessagePollVoteAdd indicates that a [discord.User] voted on a [discord.Poll] in a [discord.Guild]
// (requires [gateway.IntentGuildMessagePolls]). If the poll allows multiple selection, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-add
type GuildMessagePollVoteAdd struct {
	*GenericGuildMessagePollVote
}

// GuildMessagePollVoteRemove indicates that a [discord.User] removed their vote on a [discord.Poll] in a [discord.Guild]
// (requires [gateway.IntentGuildMessagePolls]). If the poll allows for multiple selections, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-remove
type GuildMessagePollVoteRemove struct {
	*GenericGuildMessagePollVote
}
