package discord

import (
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// ChannelUpdate is the interface implemented by all channel update payloads.
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel
type ChannelUpdate interface {
	channelUpdate()
}

// GuildChannelUpdate is the interface implemented by all guild channel and thread update payloads.
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel
type GuildChannelUpdate interface {
	ChannelUpdate
	guildChannelUpdate()
}

// GuildTextChannelUpdate is used to modify a [GuildTextChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildTextChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Type is the [ChannelType] of the channel; only conversion between text and announcement is supported and only in guilds with the "NEWS" feature ([GuildFeatureNews]).
	Type *ChannelType `json:"type,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// Topic is the 0-1024 character channel topic (0-4096 characters for [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels).
	Topic *string `json:"topic,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// DefaultAutoArchiveDuration is the default [AutoArchiveDuration] that the clients use (not the API) for newly created threads in the channel,
	// in minutes, to automatically archive the thread after recent activity.
	DefaultAutoArchiveDuration *AutoArchiveDuration `json:"default_auto_archive_duration,omitzero"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser *int `json:"default_thread_rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags *ChannelFlags `json:"flags,omitzero"`
}

func (GuildTextChannelUpdate) channelUpdate()      {}
func (GuildTextChannelUpdate) guildChannelUpdate() {}

// GuildVoiceChannelUpdate is used to modify a [GuildVoiceChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildVoiceChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// Bitrate is the bitrate (in bits per second) of the voice or stage channel; min 8000.
	Bitrate *int `json:"bitrate,omitzero"`
	// UserLimit is the user limit of the voice or stage channel, max 99 for voice channels and 10,000 for stage channels (0 refers to no limit).
	UserLimit *int `json:"user_limit,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// RTCRegion is the channel [VoiceRegion] id, automatic when set to null.
	RTCRegion *string `json:"rtc_region,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// VideoQualityMode is the camera [VideoQualityMode] of the voice channel.
	VideoQualityMode *VideoQualityMode `json:"video_quality_mode,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags *ChannelFlags `json:"flags,omitzero"`
}

func (GuildVoiceChannelUpdate) channelUpdate()      {}
func (GuildVoiceChannelUpdate) guildChannelUpdate() {}

// GuildCategoryChannelUpdate is used to modify a [GuildCategoryChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildCategoryChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
}

func (GuildCategoryChannelUpdate) channelUpdate()      {}
func (GuildCategoryChannelUpdate) guildChannelUpdate() {}

// GuildNewsChannelUpdate is used to modify a [GuildNewsChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildNewsChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Type is the [ChannelType] of the channel; only conversion between text and announcement is supported and only in guilds with the "NEWS" feature ([GuildFeatureNews]).
	Type *ChannelType `json:"type,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// Topic is the 0-1024 character channel topic (0-4096 characters for [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels).
	Topic *string `json:"topic,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// DefaultAutoArchiveDuration is the default [AutoArchiveDuration] that the clients use (not the API) for newly created threads in the channel,
	// in minutes, to automatically archive the thread after recent activity.
	DefaultAutoArchiveDuration *int `json:"default_auto_archive_duration,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags *ChannelFlags `json:"flags,omitzero"`
}

func (GuildNewsChannelUpdate) channelUpdate()      {}
func (GuildNewsChannelUpdate) guildChannelUpdate() {}

// GuildThreadUpdate is used to modify a [GuildThread].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-thread
type GuildThreadUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Archived is whether the thread is archived.
	Archived *bool `json:"archived,omitzero"`
	// AutoArchiveDuration is the duration ([AutoArchiveDuration]) in minutes of inactivity after which the thread will stop showing in the channel list,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration *AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// Locked is whether the thread is locked; when a thread is locked, only users with [PermissionManageThreads] can unarchive it.
	Locked *bool `json:"locked,omitzero"`
	// Invitable is whether non-moderators can add other non-moderators to a thread; only available on private threads.
	Invitable *bool `json:"invitable,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield; [ChannelFlagPinned] can only be set for threads in forum and media channels.
	Flags *ChannelFlags `json:"flags,omitzero"`
	// AppliedTags are the IDs of the set of tags ([ChannelTag]) that have been applied to a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel; limited to 5.
	AppliedTags omit.Omit[[]snowflake.ID] `json:"applied_tags,omitzero"`
}

func (GuildThreadUpdate) channelUpdate()      {}
func (GuildThreadUpdate) guildChannelUpdate() {}

// GuildStageVoiceChannelUpdate is used to modify a [GuildStageVoiceChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildStageVoiceChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// Bitrate is the bitrate (in bits per second) of the voice or stage channel; min 8000.
	Bitrate *int `json:"bitrate,omitzero"`
	// UserLimit is the user limit of the voice or stage channel, max 99 for voice channels and 10,000 for stage channels (0 refers to no limit).
	UserLimit *int `json:"user_limit,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// RTCRegion is the channel [VoiceRegion] id, automatic when set to null.
	RTCRegion *string `json:"rtc_region,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// VideoQualityMode is the camera [VideoQualityMode] of the voice channel.
	VideoQualityMode *VideoQualityMode `json:"video_quality_mode,omitzero"`
}

func (GuildStageVoiceChannelUpdate) channelUpdate()      {}
func (GuildStageVoiceChannelUpdate) guildChannelUpdate() {}

// GuildForumChannelUpdate is used to modify a [GuildForumChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildForumChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// Topic is the 0-1024 character channel topic (0-4096 characters for [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels).
	Topic *string `json:"topic,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel; limited to 20.
	AvailableTags omit.Omit[[]ChannelTag] `json:"available_tags,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags *ChannelFlags `json:"flags,omitzero"`
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	DefaultReactionEmoji omit.Omit[*DefaultReactionEmoji] `json:"default_reaction_emoji,omitzero"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser *int `json:"default_thread_rate_limit_per_user,omitzero"`
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels.
	DefaultSortOrder omit.Omit[*DefaultSortOrder] `json:"default_sort_order,omitzero"`
	// DefaultForumLayout is the default forum layout type ([DefaultForumLayout]) used to display posts in [ChannelTypeGuildForum] channels.
	DefaultForumLayout omit.Omit[*DefaultForumLayout] `json:"default_forum_layout,omitzero"`
}

func (GuildForumChannelUpdate) channelUpdate()      {}
func (GuildForumChannelUpdate) guildChannelUpdate() {}

// GuildMediaChannelUpdate is used to modify a [GuildMediaChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-guild-channel
type GuildMediaChannelUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Position is the position of the channel in the left-hand listing (channels with the same position are sorted by id).
	Position *int `json:"position,omitzero"`
	// Topic is the 0-1024 character channel topic (0-4096 characters for [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels).
	Topic *string `json:"topic,omitzero"`
	// NSFW is whether the channel is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// PermissionOverwrites are the channel or category-specific permissions as [PermissionOverwrite] values.
	PermissionOverwrites omit.Omit[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
	// ParentID is the id of the new parent [GuildCategoryChannel] for a channel.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel; limited to 20.
	AvailableTags omit.Omit[[]ChannelTag] `json:"available_tags,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags *ChannelFlags `json:"flags,omitzero"`
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	DefaultReactionEmoji omit.Omit[*DefaultReactionEmoji] `json:"default_reaction_emoji,omitzero"`
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in a channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser *int `json:"default_thread_rate_limit_per_user,omitzero"`
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels.
	DefaultSortOrder omit.Omit[*DefaultSortOrder] `json:"default_sort_order,omitzero"`
}

func (GuildMediaChannelUpdate) channelUpdate()      {}
func (GuildMediaChannelUpdate) guildChannelUpdate() {}

// GuildPostUpdate is used to modify a [GuildThread] (post) in a [GuildForumChannel] or [GuildMediaChannel].
//
// See: https://discord.com/developers/docs/resources/channel#modify-channel-json-params-thread
type GuildPostUpdate struct {
	// Name is the 1-100 character channel name.
	Name *string `json:"name,omitzero"`
	// Archived is whether the thread is archived.
	Archived *bool `json:"archived,omitzero"`
	// AutoArchiveDuration is the duration ([AutoArchiveDuration]) in minutes of inactivity after which the thread will stop showing in the channel list,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration *AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// Locked is whether the thread is locked; when a thread is locked, only users with [PermissionManageThreads] can unarchive it.
	Locked *bool `json:"locked,omitzero"`
	// Invitable is whether non-moderators can add other non-moderators to a thread; only available on private threads.
	Invitable *bool `json:"invitable,omitzero"`
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600);
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser *int `json:"rate_limit_per_user,omitzero"`
	// Flags are the [ChannelFlags] combined as a bitfield; [ChannelFlagPinned] can only be set for threads in forum and media channels.
	Flags *ChannelFlags `json:"flags,omitzero"`
	// AppliedTags are the IDs of the set of tags ([ChannelTag]) that have been applied to a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel; limited to 5.
	AppliedTags omit.Omit[[]snowflake.ID] `json:"applied_tags,omitzero"`
}

func (GuildPostUpdate) channelUpdate()      {}
func (GuildPostUpdate) guildChannelUpdate() {}

// GuildChannelPositionUpdate is used to modify the position of a guild channel.
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-channel-positions
type GuildChannelPositionUpdate struct {
	// ID is the channel id.
	ID snowflake.ID `json:"id"`
	// Position is the sorting position of the channel (channels with the same position are sorted by id).
	Position omit.Omit[*int] `json:"position,omitzero"`
	// LockPermissions syncs the [PermissionOverwrite] values with the new parent, if moving to a new category.
	LockPermissions omit.Omit[*bool] `json:"lock_permissions,omitzero"`
	// ParentID is the new parent ID for the channel that is moved.
	ParentID *snowflake.ID `json:"parent_id,omitzero"`
}

// VoiceChannelStatusUpdate is used to set the status of a [GuildVoiceChannel].
//
// See: https://discord.com/developers/docs/resources/channel#set-voice-channel-status
type VoiceChannelStatusUpdate struct {
	// Status is the new voice channel status (up to 500 characters).
	// Pass an empty string to clear the status.
	Status string `json:"status"`
}
