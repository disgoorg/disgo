package discord

import (
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// VoiceChannelEffectAnimationType is the type of emoji animation of a voice channel effect
// ([github.com/disgoorg/disgo/gateway.EventVoiceChannelEffectSend]).
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-effect-send-animation-types
type VoiceChannelEffectAnimationType int

const (
	// VoiceChannelEffectAnimationTypePremium is a fun animation, sent by a Nitro subscriber.
	VoiceChannelEffectAnimationTypePremium VoiceChannelEffectAnimationType = iota
	// VoiceChannelEffectAnimationTypeBasic is the standard animation.
	VoiceChannelEffectAnimationTypeBasic
)

// SoundboardSound is a sound users can play in voice channels.
//
// See: https://discord.com/developers/docs/resources/soundboard#soundboard-sound-object
type SoundboardSound struct {
	// Name is the name of this sound.
	Name string `json:"name"`
	// SoundID is the id of this sound.
	SoundID snowflake.ID `json:"sound_id"`
	// Volume is the volume of this sound, from 0 to 1.
	Volume float64 `json:"volume"`
	// EmojiID is the id of this sound's custom [Emoji].
	EmojiID *snowflake.ID `json:"emoji_id"`
	// EmojiName is the unicode character of this sound's standard emoji.
	EmojiName *string `json:"emoji_name"`
	// GuildID is the id of the [Guild] this sound is in.
	GuildID *snowflake.ID `json:"guild_id,omitempty"`
	// Available is whether this sound can be used, may be false due to loss of Server Boosts.
	Available *bool `json:"available,omitempty"`
	// User is the [User] who created this sound.
	User *User `json:"user,omitempty"`
}

// URL returns the URL of the sound file, which can be retrieved in MP3 or Ogg format.
//
// See: https://discord.com/developers/docs/resources/soundboard#sound-files
func (s SoundboardSound) URL(opts ...CDNOpt) string {
	return formatAssetURL(SoundboardSoundFile, opts, s.SoundID)
}

// SoundboardSoundCreate is used to create a new [SoundboardSound] for the [Guild].
//
// See: https://discord.com/developers/docs/resources/soundboard#create-guild-soundboard-sound
type SoundboardSoundCreate struct {
	// Name is the name of the soundboard sound (2-32 characters).
	Name string `json:"name"`
	// Sound is the mp3 or ogg sound data, base64 encoded, similar to image data ([Sound]).
	Sound Sound `json:"sound"`
	// Volume is the volume of the soundboard sound, from 0 to 1, defaults to 1.
	Volume *float64 `json:"volume,omitempty"`
	// EmojiID is the id of the custom [Emoji] for the soundboard sound.
	EmojiID snowflake.ID `json:"emoji_id,omitempty"`
	// EmojiName is the unicode character of a standard emoji for the soundboard sound.
	EmojiName string `json:"emoji_name,omitempty"`
}

// SoundboardSoundUpdate is used to modify the given [SoundboardSound].
//
// See: https://discord.com/developers/docs/resources/soundboard#modify-guild-soundboard-sound
type SoundboardSoundUpdate struct {
	// Name is the name of the soundboard sound (2-32 characters).
	Name *string `json:"name,omitempty"`
	// Volume is the volume of the soundboard sound, from 0 to 1.
	Volume omit.Omit[*float64] `json:"volume,omitzero"`
	// EmojiID is the id of the custom [Emoji] for the soundboard sound.
	EmojiID omit.Omit[*snowflake.ID] `json:"emoji_id,omitzero"`
	// EmojiName is the unicode character of a standard emoji for the soundboard sound.
	EmojiName omit.Omit[*string] `json:"emoji_name,omitzero"`
}

// SendSoundboardSound is used to send a [SoundboardSound] to a voice channel the user is connected to.
//
// See: https://discord.com/developers/docs/resources/soundboard#send-soundboard-sound
type SendSoundboardSound struct {
	// SoundID is the id of the soundboard sound to play.
	SoundID snowflake.ID `json:"sound_id"`
	// SourceGuildID is the id of the [Guild] the soundboard sound is from, required to play sounds from different servers.
	SourceGuildID *snowflake.ID `json:"source_guild_id,omitempty"`
}
