package events

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// DMChannelPinsUpdate indicates that a [discord.Message] got pinned or unpinned in a [discord.DMChannel]
// (requires [gateway.IntentDirectMessages]). This is not sent when a pinned message is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-pins-update
type DMChannelPinsUpdate struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// NewLastPinTimestamp is the time at which the most recent pinned message was pinned.
	NewLastPinTimestamp *time.Time
}

// DMUserTypingStart indicates that a [discord.User] started typing in a [discord.DMChannel]
// (requires [gateway.IntentDirectMessageTyping]).
//
// See: https://discord.com/developers/docs/events/gateway-events#typing-start
type DMUserTypingStart struct {
	*GenericEvent
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID
	// Timestamp is when the user started typing.
	Timestamp time.Time
}
