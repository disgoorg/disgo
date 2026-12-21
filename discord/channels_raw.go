package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"

	"github.com/disgoorg/snowflake/v2"
)

type dmChannel struct {
	ID               snowflake.ID  `json:"id"`
	Type             ChannelType   `json:"type"`
	LastMessageID    *snowflake.ID `json:"last_message_id"`
	Recipients       []User        `json:"recipients"`
	LastPinTimestamp *time.Time    `json:"last_pin_timestamp"`
}

type groupDMChannel struct {
	ID               snowflake.ID  `json:"id"`
	Type             ChannelType   `json:"type"`
	OwnerID          *snowflake.ID `json:"owner_id"`
	Name             string        `json:"name"`
	LastPinTimestamp *time.Time    `json:"last_pin_timestamp"`
	LastMessageID    *snowflake.ID `json:"last_message_id"`
	Icon             *string       `json:"icon"`
}

type guildTextChannel struct {
	ID                         snowflake.ID          `json:"id"`
	Type                       ChannelType           `json:"type"`
	GuildID                    snowflake.ID          `json:"guild_id"`
	Position                   int                   `json:"position"`
	PermissionOverwrites       []PermissionOverwrite `json:"permission_overwrites"`
	Name                       string                `json:"name"`
	Topic                      *string               `json:"topic"`
	NSFW                       bool                  `json:"nsfw"`
	LastMessageID              *snowflake.ID         `json:"last_message_id"`
	RateLimitPerUser           int                   `json:"rate_limit_per_user"`
	ParentID                   *snowflake.ID         `json:"parent_id"`
	LastPinTimestamp           *time.Time            `json:"last_pin_timestamp"`
	DefaultAutoArchiveDuration AutoArchiveDuration   `json:"default_auto_archive_duration"`
	Flags                      ChannelFlags          `json:"flags"`
}

func (t *guildTextChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildTextChannelAlias guildTextChannel
	*t = guildTextChannel{}
	return json.UnmarshalDecode(dec, (*guildTextChannelAlias)(t), UnmarshalOptions)
}

type guildNewsChannel struct {
	ID                         snowflake.ID          `json:"id"`
	Type                       ChannelType           `json:"type"`
	GuildID                    snowflake.ID          `json:"guild_id"`
	Position                   int                   `json:"position"`
	PermissionOverwrites       []PermissionOverwrite `json:"permission_overwrites"`
	Name                       string                `json:"name"`
	Topic                      *string               `json:"topic"`
	NSFW                       bool                  `json:"nsfw"`
	RateLimitPerUser           int                   `json:"rate_limit_per_user"`
	ParentID                   *snowflake.ID         `json:"parent_id"`
	LastMessageID              *snowflake.ID         `json:"last_message_id"`
	LastPinTimestamp           *time.Time            `json:"last_pin_timestamp"`
	DefaultAutoArchiveDuration AutoArchiveDuration   `json:"default_auto_archive_duration"`
	Flags                      ChannelFlags          `json:"flags"`
}

func (t *guildNewsChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildNewsChannelAlias guildNewsChannel
	*t = guildNewsChannel{}
	return json.UnmarshalDecode(dec, (*guildNewsChannelAlias)(t), UnmarshalOptions)
}

type guildThread struct {
	ID               snowflake.ID   `json:"id"`
	Type             ChannelType    `json:"type"`
	GuildID          snowflake.ID   `json:"guild_id"`
	Name             string         `json:"name"`
	LastMessageID    *snowflake.ID  `json:"last_message_id"`
	RateLimitPerUser int            `json:"rate_limit_per_user"`
	OwnerID          snowflake.ID   `json:"owner_id"`
	ParentID         snowflake.ID   `json:"parent_id"`
	LastPinTimestamp *time.Time     `json:"last_pin_timestamp"`
	MessageCount     int            `json:"message_count"`
	TotalMessageSent int            `json:"total_message_sent"`
	AppliedTags      []snowflake.ID `json:"applied_tags"`
	MemberCount      int            `json:"member_count"`
	ThreadMetadata   ThreadMetadata `json:"thread_metadata"`
	Flags            ChannelFlags   `json:"flags"`
	Member           *ThreadMember  `json:"member,omitzero"`
}

type guildCategoryChannel struct {
	ID                   snowflake.ID          `json:"id"`
	Type                 ChannelType           `json:"type"`
	GuildID              snowflake.ID          `json:"guild_id"`
	Position             int                   `json:"position"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites"`
	Name                 string                `json:"name"`
	Flags                ChannelFlags          `json:"flags"`
}

func (t *guildCategoryChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildCategoryChannelAlias guildCategoryChannel
	*t = guildCategoryChannel{}
	return json.UnmarshalDecode(dec, (*guildCategoryChannelAlias)(t), UnmarshalOptions)
}

type guildVoiceChannel struct {
	ID                   snowflake.ID          `json:"id"`
	Type                 ChannelType           `json:"type"`
	GuildID              snowflake.ID          `json:"guild_id"`
	Position             int                   `json:"position"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites"`
	Name                 string                `json:"name"`
	Bitrate              int                   `json:"bitrate"`
	UserLimit            int                   `json:"user_limit"`
	ParentID             *snowflake.ID         `json:"parent_id"`
	RTCRegion            string                `json:"rtc_region"`
	VideoQualityMode     VideoQualityMode      `json:"video_quality_mode"`
	LastMessageID        *snowflake.ID         `json:"last_message_id"`
	NSFW                 bool                  `json:"nsfw"`
	RateLimitPerUser     int                   `json:"rate_limit_per_user"`
	Flags                ChannelFlags          `json:"flags"`
}

func (t *guildVoiceChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildVoiceChannelAlias guildVoiceChannel
	*t = guildVoiceChannel{}
	return json.UnmarshalDecode(dec, (*guildVoiceChannelAlias)(t), UnmarshalOptions)
}

type guildStageVoiceChannel struct {
	ID                   snowflake.ID          `json:"id"`
	Type                 ChannelType           `json:"type"`
	GuildID              snowflake.ID          `json:"guild_id"`
	Position             int                   `json:"position"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites"`
	Name                 string                `json:"name"`
	Bitrate              int                   `json:"bitrate"`
	UserLimit            int                   `json:"user_limit"`
	ParentID             *snowflake.ID         `json:"parent_id"`
	RTCRegion            string                `json:"rtc_region"`
	VideoQualityMode     VideoQualityMode      `json:"video_quality_mode"`
	LastMessageID        *snowflake.ID         `json:"last_message_id"`
	NSFW                 bool                  `json:"nsfw"`
	RateLimitPerUser     int                   `json:"rate_limit_per_user"`
	Flags                ChannelFlags          `json:"flags"`
}

func (t *guildStageVoiceChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildStageVoiceChannelAlias guildStageVoiceChannel
	*t = guildStageVoiceChannel{}
	return json.UnmarshalDecode(dec, (*guildStageVoiceChannelAlias)(t), UnmarshalOptions)
}

type guildForumChannel struct {
	ID                            snowflake.ID          `json:"id"`
	Type                          ChannelType           `json:"type"`
	GuildID                       snowflake.ID          `json:"guild_id"`
	Position                      int                   `json:"position"`
	PermissionOverwrites          []PermissionOverwrite `json:"permission_overwrites"`
	Name                          string                `json:"name"`
	ParentID                      *snowflake.ID         `json:"parent_id"`
	Topic                         *string               `json:"topic"`
	NSFW                          bool                  `json:"nsfw"`
	RateLimitPerUser              int                   `json:"rate_limit_per_user"`
	Flags                         ChannelFlags          `json:"flags"`
	AvailableTags                 []ChannelTag          `json:"available_tags"`
	DefaultReactionEmoji          *DefaultReactionEmoji `json:"default_reaction_emoji"`
	DefaultThreadRateLimitPerUser int                   `json:"default_thread_rate_limit_per_user"`
	DefaultSortOrder              *DefaultSortOrder     `json:"default_sort_order"`
	DefaultForumLayout            DefaultForumLayout    `json:"default_forum_layout"`

	// idk discord name your shit correctly
	LastPostID *snowflake.ID `json:"last_message_id"`
}

func (t *guildForumChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildForumChannelAlias guildForumChannel
	*t = guildForumChannel{}
	return json.UnmarshalDecode(dec, (*guildForumChannelAlias)(t), UnmarshalOptions)
}

type guildMediaChannel struct {
	ID                            snowflake.ID          `json:"id"`
	Type                          ChannelType           `json:"type"`
	GuildID                       snowflake.ID          `json:"guild_id"`
	Position                      int                   `json:"position"`
	PermissionOverwrites          []PermissionOverwrite `json:"permission_overwrites"`
	Name                          string                `json:"name"`
	ParentID                      *snowflake.ID         `json:"parent_id"`
	Topic                         *string               `json:"topic"`
	NSFW                          bool                  `json:"nsfw"`
	RateLimitPerUser              int                   `json:"rate_limit_per_user"`
	Flags                         ChannelFlags          `json:"flags"`
	AvailableTags                 []ChannelTag          `json:"available_tags"`
	DefaultReactionEmoji          *DefaultReactionEmoji `json:"default_reaction_emoji"`
	DefaultThreadRateLimitPerUser int                   `json:"default_thread_rate_limit_per_user"`
	DefaultSortOrder              *DefaultSortOrder     `json:"default_sort_order"`

	// idk discord name your shit correctly v2
	LastPostID *snowflake.ID `json:"last_message_id"`
}

func (t *guildMediaChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type guildMediaChannelAlias guildMediaChannel
	*t = guildMediaChannel{}
	return json.UnmarshalDecode(dec, (*guildMediaChannelAlias)(t), UnmarshalOptions)
}
