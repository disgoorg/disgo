package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericMessagePollVote is called upon receiving [MessagePollVoteAdd] or [MessagePollVoteRemove]
// (requires [gateway.IntentGuildMessagePolls] and/or [gateway.IntentDirectMessagePolls]).
type GenericMessagePollVote struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// GuildID is the ID of the [discord.Guild], or nil if the vote happened in a DM.
	GuildID *snowflake.ID
	// AnswerID is the ID of the [discord.PollAnswer].
	AnswerID int
}

// Guild returns the [discord.Guild] where the [GenericMessagePollVote] happened or false if it happened in DMs.
// This will only check cached guilds!
func (e *GenericMessagePollVote) Guild() (discord.CacheGuild, bool) {
	if e.GuildID == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID)
}

// MessagePollVoteAdd indicates that a [discord.User] voted on a [discord.Poll]
// (requires [gateway.IntentGuildMessagePolls] and/or [gateway.IntentDirectMessagePolls]).
// If the poll allows multiple selection, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-add
type MessagePollVoteAdd struct {
	*GenericMessagePollVote
}

// MessagePollVoteRemove indicates that a [discord.User] removed their vote on a [discord.Poll]
// (requires [gateway.IntentGuildMessagePolls] and/or [gateway.IntentDirectMessagePolls]).
// If the poll allows for multiple selections, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-remove
type MessagePollVoteRemove struct {
	*GenericMessagePollVote
}
