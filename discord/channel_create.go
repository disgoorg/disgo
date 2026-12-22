package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ChannelCreate is the interface implemented by all channel create payloads.
type ChannelCreate interface {
	json.MarshalerTo
	// Type returns the [ChannelType] of the channel to create.
	Type() ChannelType
	channelCreate()
}

// GuildChannelCreate is the interface implemented by all guild channel create payloads.
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildChannelCreate interface {
	ChannelCreate
	guildChannelCreate()
}

// unmarshalChannelCreate unmarshals the next value of dec into the concrete [ChannelCreate] type depending on its [ChannelType].
func unmarshalChannelCreate(dec *jsontext.Decoder) (ChannelCreate, error) {
	var t ChannelType
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case ChannelTypeGuildText:
		return unmarshalTo[GuildTextChannelCreate](dec)
	case ChannelTypeGuildVoice:
		return unmarshalTo[GuildVoiceChannelCreate](dec)
	case ChannelTypeGuildCategory:
		return unmarshalTo[GuildCategoryChannelCreate](dec)
	case ChannelTypeGuildNews:
		return unmarshalTo[GuildNewsChannelCreate](dec)
	case ChannelTypeGuildStageVoice:
		return unmarshalTo[GuildStageVoiceChannelCreate](dec)
	case ChannelTypeGuildForum:
		return unmarshalTo[GuildForumChannelCreate](dec)
	case ChannelTypeGuildMedia:
		return unmarshalTo[GuildMediaChannelCreate](dec)
	default:
		return nil, fmt.Errorf("unknown channel type %d", t)
	}
}

var (
	_ ChannelCreate      = (*GuildTextChannelCreate)(nil)
	_ GuildChannelCreate = (*GuildTextChannelCreate)(nil)
)

// GuildTextChannelCreate is used to create a [GuildTextChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildTextChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Topic is the channel topic (0-1024 characters).
	Topic string `json:"topic,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW bool `json:"nsfw,omitzero"`
	// DefaultAutoArchiveDuration is the default [AutoArchiveDuration] that the clients use (not the API) for newly created threads in the channel,
	// in minutes, to automatically archive the thread after recent activity.
	DefaultAutoArchiveDuration AutoArchiveDuration `json:"default_auto_archive_duration,omitzero"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int `json:"default_thread_rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitzero"`
}

// Type returns [ChannelTypeGuildText].
func (c GuildTextChannelCreate) Type() ChannelType {
	return ChannelTypeGuildText
}

// MarshalJSONTo marshals the [GuildTextChannelCreate] to JSON including its channel type.
func (c GuildTextChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildTextChannelCreate GuildTextChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildTextChannelCreate
	}{
		Type:                   c.Type(),
		guildTextChannelCreate: guildTextChannelCreate(c),
	})
}

func (GuildTextChannelCreate) channelCreate()      {}
func (GuildTextChannelCreate) guildChannelCreate() {}

var (
	_ ChannelCreate      = (*GuildVoiceChannelCreate)(nil)
	_ GuildChannelCreate = (*GuildVoiceChannelCreate)(nil)
)

// GuildVoiceChannelCreate is used to create a [GuildVoiceChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildVoiceChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Bitrate is the bitrate (in bits per second) of the voice or stage channel; min 8000.
	Bitrate int `json:"bitrate,omitzero"`
	// UserLimit is the user limit of the voice channel.
	UserLimit int `json:"user_limit,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW bool `json:"nsfw,omitzero"`
	// RTCRegion is the channel [VoiceRegion] id of the voice or stage channel, automatic when set to null.
	RTCRegion string `json:"rtc_region,omitzero"`
	// VideoQualityMode is the camera [VideoQualityMode] of the voice channel.
	VideoQualityMode VideoQualityMode `json:"video_quality_mode,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitzero"`
}

// Type returns [ChannelTypeGuildVoice].
func (c GuildVoiceChannelCreate) Type() ChannelType {
	return ChannelTypeGuildVoice
}

// MarshalJSONTo marshals the [GuildVoiceChannelCreate] to JSON including its channel type.
func (c GuildVoiceChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildVoiceChannelCreate GuildVoiceChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildVoiceChannelCreate
	}{
		Type:                    c.Type(),
		guildVoiceChannelCreate: guildVoiceChannelCreate(c),
	})
}

func (GuildVoiceChannelCreate) channelCreate()      {}
func (GuildVoiceChannelCreate) guildChannelCreate() {}

var (
	_ ChannelCreate      = (*GuildCategoryChannelCreate)(nil)
	_ GuildChannelCreate = (*GuildCategoryChannelCreate)(nil)
)

// GuildCategoryChannelCreate is used to create a [GuildCategoryChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildCategoryChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Topic is the channel topic (0-1024 characters).
	Topic string `json:"topic,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
}

// Type returns [ChannelTypeGuildCategory].
func (c GuildCategoryChannelCreate) Type() ChannelType {
	return ChannelTypeGuildCategory
}

// MarshalJSONTo marshals the [GuildCategoryChannelCreate] to JSON including its channel type.
func (c GuildCategoryChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildCategoryChannelCreate GuildCategoryChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildCategoryChannelCreate
	}{
		Type:                       c.Type(),
		guildCategoryChannelCreate: guildCategoryChannelCreate(c),
	})
}

func (GuildCategoryChannelCreate) channelCreate()      {}
func (GuildCategoryChannelCreate) guildChannelCreate() {}

var (
	_ ChannelCreate      = (*GuildNewsChannelCreate)(nil)
	_ GuildChannelCreate = (*GuildNewsChannelCreate)(nil)
)

// GuildNewsChannelCreate is used to create a [GuildNewsChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildNewsChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Topic is the channel topic (0-1024 characters).
	Topic string `json:"topic,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW bool `json:"nsfw,omitzero"`
	// DefaultAutoArchiveDuration is the default [AutoArchiveDuration] that the clients use (not the API) for newly created threads in the channel,
	// in minutes, to automatically archive the thread after recent activity.
	DefaultAutoArchiveDuration AutoArchiveDuration `json:"default_auto_archive_duration,omitzero"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int `json:"default_thread_rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitzero"`
}

// Type returns [ChannelTypeGuildNews].
func (c GuildNewsChannelCreate) Type() ChannelType {
	return ChannelTypeGuildNews
}

// MarshalJSONTo marshals the [GuildNewsChannelCreate] to JSON including its channel type.
func (c GuildNewsChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildNewsChannelCreate GuildNewsChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildNewsChannelCreate
	}{
		Type:                   c.Type(),
		guildNewsChannelCreate: guildNewsChannelCreate(c),
	})
}

func (GuildNewsChannelCreate) channelCreate()      {}
func (GuildNewsChannelCreate) guildChannelCreate() {}

var (
	_ ChannelCreate      = (*GuildStageVoiceChannelCreate)(nil)
	_ GuildChannelCreate = (*GuildStageVoiceChannelCreate)(nil)
)

// GuildStageVoiceChannelCreate is used to create a [GuildStageVoiceChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildStageVoiceChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Bitrate is the bitrate (in bits per second) of the voice or stage channel; min 8000.
	Bitrate int `json:"bitrate,omitzero"`
	// UserLimit is the user limit of the voice channel.
	UserLimit int `json:"user_limit,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW bool `json:"nsfw,omitzero"`
	// RTCRegion is the channel [VoiceRegion] id of the voice or stage channel, automatic when set to null.
	RTCRegion string `json:"rtc_region,omitzero"`
	// VideoQualityMode is the camera [VideoQualityMode] of the voice channel.
	VideoQualityMode VideoQualityMode `json:"video_quality_mode,omitzero"`
}

// Type returns [ChannelTypeGuildStageVoice].
func (c GuildStageVoiceChannelCreate) Type() ChannelType {
	return ChannelTypeGuildStageVoice
}

// MarshalJSONTo marshals the [GuildStageVoiceChannelCreate] to JSON including its channel type.
func (c GuildStageVoiceChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildStageVoiceChannelCreate GuildStageVoiceChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildStageVoiceChannelCreate
	}{
		Type:                         c.Type(),
		guildStageVoiceChannelCreate: guildStageVoiceChannelCreate(c),
	})
}

func (GuildStageVoiceChannelCreate) channelCreate()      {}
func (GuildStageVoiceChannelCreate) guildChannelCreate() {}

// GuildForumChannelCreate is used to create a [GuildForumChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildForumChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Topic is the channel topic (0-1024 characters).
	Topic string `json:"topic,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	DefaultReactionEmoji DefaultReactionEmoji `json:"default_reaction_emoji"`
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	AvailableTags []ChannelTag `json:"available_tags"`
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels.
	DefaultSortOrder DefaultSortOrder `json:"default_sort_order"`
	// DefaultForumLayout is the default forum layout view ([DefaultForumLayout]) used to display posts in [ChannelTypeGuildForum] channels.
	DefaultForumLayout DefaultForumLayout `json:"default_forum_layout"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int `json:"default_thread_rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitzero"`
}

// Type returns [ChannelTypeGuildForum].
func (c GuildForumChannelCreate) Type() ChannelType {
	return ChannelTypeGuildForum
}

// MarshalJSONTo marshals the [GuildForumChannelCreate] to JSON including its channel type.
func (c GuildForumChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildForumChannelCreate GuildForumChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildForumChannelCreate
	}{
		Type:                    c.Type(),
		guildForumChannelCreate: guildForumChannelCreate(c),
	})
}

func (GuildForumChannelCreate) channelCreate()      {}
func (GuildForumChannelCreate) guildChannelCreate() {}

// GuildMediaChannelCreate is used to create a [GuildMediaChannel].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
type GuildMediaChannelCreate struct {
	// Name is the channel name (1-100 characters).
	Name string `json:"name"`
	// Topic is the channel topic (0-1024 characters).
	Topic string `json:"topic,omitzero"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position int `json:"position,omitzero"`
	// PermissionOverwrites are the channel's [PermissionOverwrite] values.
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	// ParentID is the id of the parent [GuildCategoryChannel] for a channel.
	ParentID snowflake.ID `json:"parent_id,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	DefaultReactionEmoji DefaultReactionEmoji `json:"default_reaction_emoji"`
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	AvailableTags []ChannelTag `json:"available_tags"`
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels.
	DefaultSortOrder DefaultSortOrder `json:"default_sort_order"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int `json:"default_thread_rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitzero"`
}

// Type returns [ChannelTypeGuildMedia].
func (c GuildMediaChannelCreate) Type() ChannelType {
	return ChannelTypeGuildMedia
}

// MarshalJSONTo marshals the [GuildMediaChannelCreate] to JSON including its channel type.
func (c GuildMediaChannelCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildMediaChannelCreate GuildMediaChannelCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildMediaChannelCreate
	}{
		Type:                    c.Type(),
		guildMediaChannelCreate: guildMediaChannelCreate(c),
	})
}

func (GuildMediaChannelCreate) channelCreate()      {}
func (GuildMediaChannelCreate) guildChannelCreate() {}

// DMChannelCreate is used to create a new [DMChannel] with a [User].
//
// See: https://discord.com/developers/docs/resources/user#create-dm
type DMChannelCreate struct {
	// RecipientID is the id of the [User] to open a DM channel with.
	RecipientID snowflake.ID `json:"recipient_id"`
}
