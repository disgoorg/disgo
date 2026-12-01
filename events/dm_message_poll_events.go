package events

import (
	"github.com/disgoorg/snowflake/v2"
)

// GenericDMMessagePollVote is called upon receiving [DMMessagePollVoteAdd] or [DMMessagePollVoteRemove]
// (requires [gateway.IntentDirectMessagePolls]).
type GenericDMMessagePollVote struct {
	*GenericEvent
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// AnswerID is the ID of the [discord.PollAnswer].
	AnswerID int
}

// DMMessagePollVoteAdd indicates that a [discord.User] voted on a [discord.Poll] in a DM (requires [gateway.IntentDirectMessagePolls]).
// If the poll allows multiple selection, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-add
type DMMessagePollVoteAdd struct {
	*GenericDMMessagePollVote
}

// DMMessagePollVoteRemove indicates that a [discord.User] removed their vote on a [discord.Poll] in a DM
// (requires [gateway.IntentDirectMessagePolls]). If the poll allows for multiple selections, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-remove
type DMMessagePollVoteRemove struct {
	*GenericDMMessagePollVote
}
