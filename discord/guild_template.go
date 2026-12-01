package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// GuildTemplate represents a code that when used, creates a [Guild] based on a snapshot of an existing guild.
//
// See: https://discord.com/developers/docs/resources/guild-template#guild-template-object
type GuildTemplate struct {
	// Code is the template code (unique ID).
	Code string `json:"code"`
	// Name is the template name.
	Name string `json:"name"`
	// Description is the description for the template.
	Description *string `json:"description,omitempty"`
	// UsageCount is the number of times this template has been used.
	UsageCount int `json:"usage_count"`
	// CreatorID is the ID of the [User] who created the template.
	CreatorID snowflake.ID `json:"creator_id"`
	// Creator is the [User] who created the template.
	Creator User `json:"creator"`
	// CreatedAt is when this template was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when this template was last synced to the source guild.
	UpdatedAt time.Time `json:"updated_at"`
	// GuildID is the ID of the [Guild] this template is based on.
	GuildID snowflake.ID `json:"source_guild_id"`
	// Guild is the [TemplateGuild] snapshot this template contains; placeholder IDs are given as integers.
	Guild TemplateGuild `json:"serialized_source_guild"`
	// IsDirty is whether the template has unsynced changes.
	IsDirty bool `json:"is_dirty,omitempty"`
}

// TemplateGuild is the partial guild snapshot contained in a [GuildTemplate].
//
// See: https://discord.com/developers/docs/resources/guild-template#guild-template-object-guild-template-structure
type TemplateGuild struct {
	// Name is the guild name.
	Name string `json:"name"`
	// Description is the description of the guild.
	Description *string `json:"description"`
	// Icon is the icon hash of the guild.
	Icon *string `json:"icon_hash"`
	// VerificationLevel is the verification level required for the guild.
	VerificationLevel VerificationLevel `json:"verification_level"`
	// DefaultMessageNotifications is the default message notifications level.
	DefaultMessageNotifications MessageNotificationsLevel `json:"default_message_notifications"`
	// ExplicitContentFilter is the explicit content filter level.
	ExplicitContentFilter ExplicitContentFilterLevel `json:"explicit_content_filter"`
	// SystemChannelID is the id of the [Channel] where guild notices such as welcome messages and boost events are posted.
	SystemChannelID *snowflake.ID `json:"system_channel_id"`
	// SystemChannelFlags are the system channel flags.
	SystemChannelFlags SystemChannelFlags `json:"system_channel_flags"`
	// PreferredLocale is the preferred [Locale] of the guild.
	PreferredLocale string `json:"preferred_locale"`
	// AfkChannelID is the id of the afk [Channel].
	AfkChannelID *snowflake.ID `json:"afk_channel_id"`
	// AfkTimeout is the afk timeout in seconds.
	AfkTimeout int `json:"afk_timeout"`
	// Roles are the roles in the guild, as [GuildCreateRole] values.
	Roles []GuildCreateRole `json:"roles"`
	// Channels are the channels in the guild, as [GuildCreateChannel] values.
	Channels []GuildCreateChannel `json:"channels"`
}

// GuildTemplateCreate is the data used to create a [GuildTemplate].
//
// See: https://discord.com/developers/docs/resources/guild-template#create-guild-template
type GuildTemplateCreate struct {
	// Name is the name of the template (1-100 characters).
	Name string `json:"name"`
	// Description is the description for the template (0-120 characters).
	Description string `json:"description,omitempty"`
}

// GuildTemplateUpdate is the data used to update a [GuildTemplate].
//
// See: https://discord.com/developers/docs/resources/guild-template#modify-guild-template
type GuildTemplateUpdate struct {
	// Name is the name of the template (1-100 characters).
	Name *string `json:"name,omitempty"`
	// Description is the description for the template (0-120 characters).
	Description *string `json:"description,omitempty"`
}

// GuildFromTemplateCreate is the data used to create a [Guild] from a [GuildTemplate].
type GuildFromTemplateCreate struct {
	// Name is the name of the guild.
	Name string `json:"name"`
	// Icon is the icon of the guild.
	Icon *Icon `json:"icon,omitempty"`
}
