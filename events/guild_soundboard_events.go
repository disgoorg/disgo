package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuildSoundboardSound is called upon receiving [GuildSoundboardSoundCreate] and [GuildSoundboardSoundUpdate]
// (requires [gateway.IntentGuildExpressions]).
type GenericGuildSoundboardSound struct {
	*GenericEvent
	discord.SoundboardSound
}

// GuildSoundboardSoundCreate indicates that a [discord.SoundboardSound] was created in a [discord.Guild]
// (requires [gateway.IntentGuildExpressions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-create
type GuildSoundboardSoundCreate struct {
	*GenericGuildSoundboardSound
}

// GuildSoundboardSoundUpdate indicates that a [discord.SoundboardSound] was updated in a [discord.Guild]
// (requires [gateway.IntentGuildExpressions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-update
type GuildSoundboardSoundUpdate struct {
	*GenericGuildSoundboardSound
	// OldGuildSoundboardSound is the cached [discord.SoundboardSound] before the update, if it was cached.
	OldGuildSoundboardSound discord.SoundboardSound
}

// GuildSoundboardSoundDelete indicates that a [discord.SoundboardSound] was deleted in a [discord.Guild]
// (requires [gateway.IntentGuildExpressions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-delete
type GuildSoundboardSoundDelete struct {
	*GenericEvent
	// SoundID is the ID of the [discord.SoundboardSound] that was deleted.
	SoundID snowflake.ID
	// GuildID is the ID of the [discord.Guild] the sound was in.
	GuildID snowflake.ID
}

// GuildSoundboardSoundsUpdate indicates that multiple [discord.Guild] soundboard sounds were updated
// (requires [gateway.IntentGuildExpressions]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sounds-update
type GuildSoundboardSoundsUpdate struct {
	*GenericEvent
	// SoundboardSounds are the guild's soundboard sounds ([discord.SoundboardSound]).
	SoundboardSounds []discord.SoundboardSound
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// SoundboardSounds includes a guild's list of soundboard sounds ([discord.SoundboardSound]). It is sent in response to
// [gateway.OpcodeRequestSoundboardSounds].
//
// See: https://discord.com/developers/docs/events/gateway-events#soundboard-sounds
type SoundboardSounds struct {
	*GenericEvent
	// SoundboardSounds are the guild's soundboard sounds ([discord.SoundboardSound]).
	SoundboardSounds []discord.SoundboardSound
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}
