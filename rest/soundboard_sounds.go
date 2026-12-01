package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ SoundboardSounds = (*soundsImpl)(nil)

// NewSoundboardSounds returns a new [SoundboardSounds] which uses the given [Client] to make requests.
func NewSoundboardSounds(client Client) SoundboardSounds {
	return &soundsImpl{client: client}
}

// SoundboardSounds provides access to Discord's soundboard endpoints.
//
// See: https://discord.com/developers/docs/resources/soundboard
type SoundboardSounds interface {
	// GetSoundboardDefaultSounds returns an array of [discord.SoundboardSound] objects that can be used by all users.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#list-default-soundboard-sounds
	GetSoundboardDefaultSounds(opts ...RequestOpt) ([]discord.SoundboardSound, error)
	// GetGuildSoundboardSounds returns a list of the guild's [discord.SoundboardSound] objects.
	// Includes user fields if the bot has the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#list-guild-soundboard-sounds
	GetGuildSoundboardSounds(guildID snowflake.ID, opts ...RequestOpt) ([]discord.SoundboardSound, error)
	// CreateGuildSoundboardSound creates a new soundboard sound for the guild. Requires the [discord.PermissionCreateGuildExpressions] permission.
	// Returns the new [discord.SoundboardSound] on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildSoundboardSoundCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#create-guild-soundboard-sound
	CreateGuildSoundboardSound(guildID snowflake.ID, soundCreate discord.SoundboardSoundCreate, opts ...RequestOpt) (*discord.SoundboardSound, error)
	// GetGuildSoundboardSound returns a [discord.SoundboardSound] for the given sound id.
	// Includes the user field if the bot has the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#get-guild-soundboard-sound
	GetGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, opts ...RequestOpt) (*discord.SoundboardSound, error)
	// UpdateGuildSoundboardSound modifies the given soundboard sound.
	// For sounds created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other sounds, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns the updated [discord.SoundboardSound] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildSoundboardSoundUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#modify-guild-soundboard-sound
	UpdateGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, soundUpdate discord.SoundboardSoundUpdate, opts ...RequestOpt) (*discord.SoundboardSound, error)
	// DeleteGuildSoundboardSound deletes the given soundboard sound.
	// For sounds created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other sounds, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns 204 No Content on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildSoundboardSoundDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#delete-guild-soundboard-sound
	DeleteGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, opts ...RequestOpt) error
	// SendSoundboardSound sends a soundboard sound to a voice channel the user is connected to.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeVoiceChannelEffectSend] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#send-soundboard-sound
	SendSoundboardSound(channelID snowflake.ID, sendSound discord.SendSoundboardSound, opts ...RequestOpt) error
}

type soundsImpl struct {
	client Client
}

func (s *soundsImpl) GetSoundboardDefaultSounds(opts ...RequestOpt) (sounds []discord.SoundboardSound, err error) {
	err = s.client.Do(GetSoundboardDefaultSounds.Compile(nil), nil, &sounds, opts...)
	return
}

func (s *soundsImpl) GetGuildSoundboardSounds(guildID snowflake.ID, opts ...RequestOpt) (sounds []discord.SoundboardSound, err error) {
	var rs soundsResponse
	err = s.client.Do(GetGuildSoundboardSounds.Compile(nil, guildID), nil, &rs, opts...)
	if err == nil {
		sounds = rs.Items
	}
	return
}

func (s *soundsImpl) CreateGuildSoundboardSound(guildID snowflake.ID, soundCreate discord.SoundboardSoundCreate, opts ...RequestOpt) (sound *discord.SoundboardSound, err error) {
	err = s.client.Do(CreateGuildSoundboardSound.Compile(nil, guildID), soundCreate, &sound, opts...)
	return
}

func (s *soundsImpl) GetGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, opts ...RequestOpt) (sound *discord.SoundboardSound, err error) {
	err = s.client.Do(GetGuildSoundboardSound.Compile(nil, guildID, soundID), nil, &sound, opts...)
	return
}

func (s *soundsImpl) UpdateGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, soundUpdate discord.SoundboardSoundUpdate, opts ...RequestOpt) (sound *discord.SoundboardSound, err error) {
	err = s.client.Do(UpdateGuildSoundboardSound.Compile(nil, guildID, soundID), soundUpdate, &sound, opts...)
	return
}

func (s *soundsImpl) DeleteGuildSoundboardSound(guildID snowflake.ID, soundID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteGuildSoundboardSound.Compile(nil, guildID, soundID), nil, nil, opts...)
}

func (s *soundsImpl) SendSoundboardSound(channelID snowflake.ID, sendSound discord.SendSoundboardSound, opts ...RequestOpt) error {
	return s.client.Do(SendSoundboardSound.Compile(nil, channelID), sendSound, nil, opts...)
}

type soundsResponse struct {
	Items []discord.SoundboardSound `json:"items"`
}
