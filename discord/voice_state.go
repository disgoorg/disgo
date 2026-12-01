package discord

import (
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// VoiceState is used to represent a [User]'s voice connection status.
//
// See: https://discord.com/developers/docs/resources/voice#voice-state-object
type VoiceState struct {
	// GuildID is the [Guild] id this voice state is for.
	GuildID snowflake.ID `json:"guild_id,omitempty"`
	// ChannelID is the [Channel] id this user is connected to.
	ChannelID *snowflake.ID `json:"channel_id"`
	// UserID is the [User] id this voice state is for.
	UserID snowflake.ID `json:"user_id"`
	// SessionID is the session id for this voice state.
	SessionID string `json:"session_id"`
	// GuildDeaf is whether this user is deafened by the server.
	GuildDeaf bool `json:"deaf"`
	// GuildMute is whether this user is muted by the server.
	GuildMute bool `json:"mute"`
	// SelfDeaf is whether this user is locally deafened.
	SelfDeaf bool `json:"self_deaf"`
	// SelfMute is whether this user is locally muted.
	SelfMute bool `json:"self_mute"`
	// SelfStream is whether this user is streaming using "Go Live".
	SelfStream bool `json:"self_stream"`
	// SelfVideo is whether this user's camera is enabled.
	SelfVideo bool `json:"self_video"`
	// Suppress is whether this user's permission to speak is denied.
	Suppress bool `json:"suppress"`
	// RequestToSpeakTimestamp is the time at which the user requested to speak.
	RequestToSpeakTimestamp *time.Time `json:"request_to_speak_timestamp"`
}

// CurrentUserVoiceStateUpdate is used to update the current user's [VoiceState].
//
// See: https://discord.com/developers/docs/resources/voice#modify-current-user-voice-state
type CurrentUserVoiceStateUpdate struct {
	// ChannelID is the id of the [Channel] the user is currently in.
	ChannelID *snowflake.ID `json:"channel_id,omitempty"`
	// Suppress toggles the user's suppress state.
	Suppress *bool `json:"suppress,omitempty"`
	// RequestToSpeakTimestamp sets the user's request to speak.
	RequestToSpeakTimestamp omit.Omit[*time.Time] `json:"request_to_speak_timestamp,omitzero"`
}

// UserVoiceStateUpdate is used to update another user's [VoiceState].
//
// See: https://discord.com/developers/docs/resources/voice#modify-user-voice-state
type UserVoiceStateUpdate struct {
	// ChannelID is the id of the [Channel] the user is currently in.
	ChannelID *snowflake.ID `json:"channel_id,omitempty"`
	// Suppress toggles the user's suppress state.
	Suppress *bool `json:"suppress,omitempty"`
}
