package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericDMMessage is called upon receiving [DMMessageCreate], [DMMessageUpdate] or [DMMessageDelete]
// (requires [gateway.IntentDirectMessages]).
type GenericDMMessage struct {
	*GenericEvent
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID
	// Message is the [discord.Message]. For [DMMessageDelete] this is the cached message, if it was cached.
	Message discord.Message
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
}

// DMMessageCreate is called upon receiving a [discord.Message] in a [discord.DMChannel] (requires [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-create
type DMMessageCreate struct {
	*GenericDMMessage
}

// DMMessageUpdate is called upon editing a [discord.Message] in a [discord.DMChannel] (requires [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-update
type DMMessageUpdate struct {
	*GenericDMMessage
	// OldMessage is the cached [discord.Message] before the update, if it was cached.
	OldMessage discord.Message
}

// DMMessageDelete is called upon deleting a [discord.Message] in a [discord.DMChannel] (requires [gateway.IntentDirectMessages]).
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete
type DMMessageDelete struct {
	*GenericDMMessage
}
