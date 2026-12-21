package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// GuildOnboarding represents the onboarding flow for a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-onboarding-object
type GuildOnboarding struct {
	// GuildID is the ID of the [Guild] this onboarding is part of.
	GuildID snowflake.ID `json:"guild_id"`
	// Prompts are the [GuildOnboardingPrompt] values shown during onboarding and in customize community.
	Prompts []GuildOnboardingPrompt `json:"prompts"`
	// DefaultChannelIDs are the channel IDs that members get opted into automatically.
	DefaultChannelIDs []snowflake.ID `json:"default_channel_ids"`
	// Enabled is whether onboarding is enabled in the guild.
	Enabled bool `json:"enabled"`
	// Mode is the current [GuildOnboardingMode] of onboarding.
	Mode GuildOnboardingMode `json:"mode"`
}

// GuildOnboardingPrompt is a prompt shown during onboarding.
//
// See: https://discord.com/developers/docs/resources/guild#guild-onboarding-object-onboarding-prompt-structure
type GuildOnboardingPrompt struct {
	// ID is the ID of the prompt.
	ID snowflake.ID `json:"id"`
	// Options are the [GuildOnboardingPromptOption] values available within the prompt.
	Options []GuildOnboardingPromptOption `json:"options"`
	// Title is the title of the prompt.
	Title string `json:"title"`
	// SingleSelect indicates whether users are limited to selecting one option for the prompt.
	SingleSelect bool `json:"single_select"`
	// Required indicates whether the prompt is required before a user completes the onboarding flow.
	Required bool `json:"required"`
	// InOnboarding indicates whether the prompt is present in the onboarding flow.
	// If false, the prompt will only appear in the Channels & Roles tab.
	InOnboarding bool `json:"in_onboarding"`
	// Type is the [GuildOnboardingPromptType] of the prompt.
	Type GuildOnboardingPromptType `json:"type"`
}

// GuildOnboardingPromptOption is an option of a [GuildOnboardingPrompt].
//
// See: https://discord.com/developers/docs/resources/guild#guild-onboarding-object-prompt-option-structure
type GuildOnboardingPromptOption struct {
	// ID is the ID of the prompt option.
	ID snowflake.ID `json:"id"`
	// ChannelIDs are the IDs for channels a [Member] is added to when the option is selected.
	ChannelIDs []snowflake.ID `json:"channel_ids"`
	// RoleIDs are the IDs for [Role] values assigned to a [Member] when the option is selected.
	RoleIDs []snowflake.ID `json:"role_ids"`
	// Emoji is the [PartialEmoji] of the option.
	// When creating or updating prompts and their options, disgo sends this field as the separate
	// emoji_id, emoji_name and emoji_animated fields, as required by Discord.
	Emoji PartialEmoji `json:"emoji"`
	// Title is the title of the option.
	Title string `json:"title"`
	// Description is the description of the option.
	Description *string `json:"description"`
}

// MarshalJSONTo implements [json.MarshalerTo].
// It breaks the [GuildOnboardingPromptOption.Emoji] down into the emoji_id, emoji_name and emoji_animated fields.
func (o GuildOnboardingPromptOption) MarshalJSONTo(enc *jsontext.Encoder) error {
	type onboardingPromptOption GuildOnboardingPromptOption
	return json.MarshalEncode(enc, struct {
		EmojiID       *snowflake.ID `json:"emoji_id,omitzero"`
		EmojiName     *string       `json:"emoji_name,omitzero"`
		EmojiAnimated bool          `json:"emoji_animated"`
		onboardingPromptOption
	}{
		EmojiID:                o.Emoji.ID,
		EmojiName:              o.Emoji.Name,
		EmojiAnimated:          o.Emoji.Animated,
		onboardingPromptOption: onboardingPromptOption(o),
	})
}

// GuildOnboardingPromptType is the type of [GuildOnboardingPrompt].
//
// See: https://discord.com/developers/docs/resources/guild#guild-onboarding-object-prompt-types
type GuildOnboardingPromptType int

// Supported [GuildOnboardingPromptType] values.
const (
	// GuildOnboardingPromptTypeMultipleChoice is a multiple choice prompt.
	GuildOnboardingPromptTypeMultipleChoice GuildOnboardingPromptType = iota
	// GuildOnboardingPromptTypeDropdown is a dropdown prompt.
	GuildOnboardingPromptTypeDropdown
)

// GuildOnboardingMode defines the criteria used to satisfy Onboarding constraints that are required for enabling.
//
// See: https://discord.com/developers/docs/resources/guild#guild-onboarding-object-onboarding-mode
type GuildOnboardingMode int

// Supported [GuildOnboardingMode] values.
const (
	// GuildOnboardingModeDefault counts only Default Channels towards constraints.
	GuildOnboardingModeDefault GuildOnboardingMode = iota
	// GuildOnboardingModeAdvanced counts Default Channels and Questions towards constraints.
	GuildOnboardingModeAdvanced
)

// GuildOnboardingUpdate is the payload used to modify the onboarding configuration ([GuildOnboarding]) of a [Guild].
// All fields are optional.
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-onboarding
type GuildOnboardingUpdate struct {
	// Prompts are the [GuildOnboardingPrompt] values shown during onboarding and in customize community.
	Prompts omit.Omit[[]GuildOnboardingPrompt] `json:"prompts,omitzero"`
	// DefaultChannelIDs are the channel IDs that members get opted into automatically.
	DefaultChannelIDs omit.Omit[[]snowflake.ID] `json:"default_channel_ids,omitzero"`
	// Enabled is whether onboarding is enabled in the guild.
	Enabled *bool `json:"enabled,omitzero"`
	// Mode is the current [GuildOnboardingMode] of onboarding.
	Mode *GuildOnboardingMode `json:"mode,omitzero"`
}
