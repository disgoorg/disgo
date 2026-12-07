package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// StagePrivacyLevel is the privacy level of a [StageInstance].
//
// See: https://discord.com/developers/docs/resources/stage-instance#stage-instance-object-privacy-level
type StagePrivacyLevel int

const (
	// StagePrivacyLevelPublic means the Stage instance is visible publicly. It is deprecated by Discord.
	StagePrivacyLevelPublic StagePrivacyLevel = iota + 1
	// StagePrivacyLevelGuildOnly means the Stage instance is visible to only guild members.
	StagePrivacyLevelGuildOnly
)

// StageInstance holds information about a live stage in a Stage channel ([GuildStageVoiceChannel]).
//
// See: https://discord.com/developers/docs/resources/stage-instance#stage-instance-object
type StageInstance struct {
	// ID is the id of this Stage instance.
	ID snowflake.ID `json:"id"`
	// GuildID is the [Guild] id of the associated Stage channel.
	GuildID snowflake.ID `json:"guild_id"`
	// ChannelID is the id of the associated Stage channel ([GuildStageVoiceChannel]).
	ChannelID snowflake.ID `json:"channel_id"`
	// Topic is the topic of the Stage instance (1-120 characters).
	Topic string `json:"topic"`
	// PrivacyLevel is the privacy level ([StagePrivacyLevel]) of the Stage instance.
	PrivacyLevel StagePrivacyLevel `json:"privacy_level"`
	// DiscoverableDisabled is whether or not Stage Discovery is disabled. It is deprecated by Discord.
	DiscoverableDisabled bool `json:"discoverable_disabled"`
}

// CreatedAt returns the creation time of the [StageInstance], derived from its ID.
func (e StageInstance) CreatedAt() time.Time {
	return e.ID.Time()
}

// StageInstanceCreate is used to create a new [StageInstance] associated to a Stage channel ([GuildStageVoiceChannel]).
//
// See: https://discord.com/developers/docs/resources/stage-instance#create-stage-instance
type StageInstanceCreate struct {
	// ChannelID is the id of the Stage channel ([GuildStageVoiceChannel]).
	ChannelID snowflake.ID `json:"channel_id"`
	// Topic is the topic of the Stage instance (1-120 characters).
	Topic string `json:"topic,omitempty"`
	// PrivacyLevel is the privacy level of the Stage instance (default [StagePrivacyLevelGuildOnly]).
	PrivacyLevel StagePrivacyLevel `json:"privacy_level,omitempty"`
	// SendStartNotification is whether to notify @everyone that a Stage instance has started.
	// The stage moderator must have the [PermissionMentionEveryone] permission for this notification to be sent.
	SendStartNotification bool `json:"send_start_notification,omitempty"`
	// GuildScheduledEventID is the [GuildScheduledEvent] associated with this Stage instance.
	GuildScheduledEventID snowflake.ID `json:"guild_scheduled_event_id,omitempty"`
}

// StageInstanceUpdate is used to update fields of an existing [StageInstance].
//
// See: https://discord.com/developers/docs/resources/stage-instance#modify-stage-instance
type StageInstanceUpdate struct {
	// Topic is the topic of the Stage instance (1-120 characters).
	Topic *string `json:"topic,omitempty"`
	// PrivacyLevel is the privacy level of the Stage instance.
	PrivacyLevel *StagePrivacyLevel `json:"privacy_level,omitempty"`
}
