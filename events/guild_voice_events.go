package events

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// GuildVoiceChannelEffectSend indicates that someone sent an effect, such as an emoji reaction or a soundboard sound,
// in a [discord.GuildVoiceChannel] the current user is connected to (requires [gateway.IntentGuildVoiceStates]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-effect-send
type GuildVoiceChannelEffectSend struct {
	*GenericEvent
	gateway.EventVoiceChannelEffectSend
}

// GenericGuildVoiceState is called upon receiving [GuildVoiceStateUpdate], [GuildVoiceJoin], [GuildVoiceMove] and
// [GuildVoiceLeave] (requires [gateway.IntentGuildVoiceStates]).
type GenericGuildVoiceState struct {
	*GenericEvent
	// VoiceState is the new [discord.VoiceState].
	VoiceState discord.VoiceState
	// Member is the [discord.Member] the voice state is for.
	Member discord.Member
}

// GuildVoiceStateUpdate indicates that the [discord.VoiceState] of a [discord.Member] has updated
// (requires [gateway.IntentGuildVoiceStates]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-state-update
type GuildVoiceStateUpdate struct {
	*GenericGuildVoiceState
	// OldVoiceState is the cached [discord.VoiceState] before the update, if it was cached.
	OldVoiceState discord.VoiceState
}

// GuildVoiceJoin indicates that a [discord.Member] joined a [discord.GuildVoiceChannel] (requires [gateway.IntentGuildVoiceStates]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-state-update
type GuildVoiceJoin struct {
	*GenericGuildVoiceState
}

// GuildVoiceMove indicates that a [discord.Member] was moved to a different [discord.GuildVoiceChannel]
// (requires [gateway.IntentGuildVoiceStates]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-state-update
type GuildVoiceMove struct {
	*GenericGuildVoiceState
	// OldVoiceState is the cached [discord.VoiceState] before the move.
	OldVoiceState discord.VoiceState
}

// GuildVoiceLeave indicates that a [discord.Member] left a [discord.GuildVoiceChannel] (requires [gateway.IntentGuildVoiceStates]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-state-update
type GuildVoiceLeave struct {
	*GenericGuildVoiceState
	// OldVoiceState is the cached [discord.VoiceState] before leaving.
	OldVoiceState discord.VoiceState
}

// VoiceServerUpdate indicates that a [discord.Guild]'s voice server was updated. This is sent when initially connecting to
// voice, and when the current voice instance fails over to a new server.
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-server-update
type VoiceServerUpdate struct {
	*GenericEvent
	gateway.EventVoiceServerUpdate
}

// GuildVoiceChannelStatusUpdate indicates that the status of a [discord.GuildVoiceChannel] has changed
// (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-status-update
type GuildVoiceChannelStatusUpdate struct {
	*GenericEvent
	gateway.EventVoiceChannelStatusUpdate
}

// GuildVoiceChannelStartTimeUpdate indicates that the voice session start time of a [discord.GuildVoiceChannel] has
// changed (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-start-time-update
type GuildVoiceChannelStartTimeUpdate struct {
	*GenericEvent
	gateway.EventVoiceChannelStartTimeUpdate
}
