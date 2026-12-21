package discord

import (
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// AutoModerationEventType indicates in what event context an [AutoModerationRule] should be checked.
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-rule-object-event-types
type AutoModerationEventType int

// All [AutoModerationEventType] values.
const (
	// AutoModerationEventTypeMessageSend is when a [Member] sends or edits a [Message] in the [Guild].
	AutoModerationEventTypeMessageSend AutoModerationEventType = iota + 1
	// AutoModerationEventTypeMemberUpdate is when a [Member] edits their profile.
	AutoModerationEventTypeMemberUpdate
)

// AutoModerationTriggerType characterizes the type of content which can trigger an [AutoModerationRule].
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-rule-object-trigger-types
type AutoModerationTriggerType int

// All [AutoModerationTriggerType] values.
const (
	// AutoModerationTriggerTypeKeyword checks if content contains words from a user defined list of keywords (max 6 per guild).
	AutoModerationTriggerTypeKeyword AutoModerationTriggerType = iota + 1
	_
	// AutoModerationTriggerTypeSpam checks if content represents generic spam (max 1 per guild).
	AutoModerationTriggerTypeSpam
	// AutoModerationTriggerTypeKeywordPresent (KEYWORD_PRESET) checks if content contains words from internal pre-defined wordsets (max 1 per guild).
	AutoModerationTriggerTypeKeywordPresent
	// AutoModerationTriggerTypeMentionSpam checks if content contains more unique mentions than allowed (max 1 per guild).
	AutoModerationTriggerTypeMentionSpam
	// AutoModerationTriggerTypeMemberProfile checks if [Member] profile contains words from a user defined list of keywords (max 1 per guild).
	AutoModerationTriggerTypeMemberProfile
)

// AutoModerationTriggerMetadata is additional data used to determine whether an [AutoModerationRule] should be triggered.
// Different fields are relevant based on the value of [AutoModerationTriggerType].
//
// Nil slices are not sent, empty slices are sent as empty arrays.
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-rule-object-trigger-metadata
type AutoModerationTriggerMetadata struct {
	// KeywordFilter are substrings which will be searched for in content (Maximum of 1000).
	// Each keyword must be 60 characters or less.
	// Associated trigger types: [AutoModerationTriggerTypeKeyword], [AutoModerationTriggerTypeMemberProfile].
	KeywordFilter []string `json:"keyword_filter,omitzero"`
	// RegexPatterns are regular expression patterns which will be matched against content (Maximum of 10).
	// Only Rust flavored regex is currently supported. Each regex pattern must be 260 characters or less.
	// Associated trigger types: [AutoModerationTriggerTypeKeyword], [AutoModerationTriggerTypeMemberProfile].
	RegexPatterns []string `json:"regex_patterns,omitzero"`
	// Presets are the internally pre-defined wordsets ([AutoModerationKeywordPreset]) which will be searched for in content.
	// Associated trigger types: [AutoModerationTriggerTypeKeywordPresent].
	Presets []AutoModerationKeywordPreset `json:"presets,omitzero"`
	// AllowList are substrings which should not trigger the rule (Maximum of 100 or 1000).
	// Associated trigger types: [AutoModerationTriggerTypeKeyword], [AutoModerationTriggerTypeKeywordPresent], [AutoModerationTriggerTypeMemberProfile].
	AllowList []string `json:"allow_list,omitzero"`
	// MentionTotalLimit is the total number of unique [Role] and [User] mentions allowed per [Message] (Maximum of 50).
	// Associated trigger types: [AutoModerationTriggerTypeMentionSpam].
	MentionTotalLimit int `json:"mention_total_limit"`
	// MentionRaidProtectionEnabled is whether to automatically detect mention raids.
	// Associated trigger types: [AutoModerationTriggerTypeMentionSpam].
	MentionRaidProtectionEnabled bool `json:"mention_raid_protection_enabled"`
}

// AutoModerationKeywordPreset is an internally pre-defined wordset which will be searched for in content.
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-rule-object-keyword-preset-types
type AutoModerationKeywordPreset int

// All [AutoModerationKeywordPreset] values.
const (
	// AutoModerationKeywordPresetProfanity are words that may be considered forms of swearing or cursing.
	AutoModerationKeywordPresetProfanity AutoModerationKeywordPreset = iota + 1
	// AutoModerationKeywordPresetSexualContent are words that refer to sexually explicit behavior or activity.
	AutoModerationKeywordPresetSexualContent
	// AutoModerationKeywordPresetSlurs are personal insults or words that may be considered hate speech.
	AutoModerationKeywordPresetSlurs
)

// AutoModerationActionType is the type of an [AutoModerationAction].
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-action-object-action-types
type AutoModerationActionType int

// All [AutoModerationActionType] values.
const (
	// AutoModerationActionTypeBlockMessage blocks a [Member]'s [Message] and prevents it from being posted.
	// A custom explanation can be specified and shown to members whenever their message is blocked.
	AutoModerationActionTypeBlockMessage AutoModerationActionType = iota + 1
	// AutoModerationActionTypeSendAlertMessage logs user content to a specified [Channel].
	AutoModerationActionTypeSendAlertMessage
	// AutoModerationActionTypeTimeout times out the [User] for a specified duration.
	// It can only be set up for [AutoModerationTriggerTypeKeyword] and [AutoModerationTriggerTypeMentionSpam] rules,
	// and the [PermissionModerateMembers] permission is required to use it.
	AutoModerationActionTypeTimeout
	// AutoModerationActionTypeBlockMemberInteraction prevents a [Member] from using text, voice, or other interactions.
	AutoModerationActionTypeBlockMemberInteraction
)

// AutoModerationAction is an action which will execute whenever an [AutoModerationRule] is triggered.
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-action-object-auto-moderation-action-structure
type AutoModerationAction struct {
	// Type is the [AutoModerationActionType] of action.
	Type AutoModerationActionType `json:"type"`
	// Metadata is additional metadata ([AutoModerationActionMetadata]) needed during execution for this specific action type.
	// It can be omitted based on [AutoModerationAction.Type].
	Metadata *AutoModerationActionMetadata `json:"metadata,omitzero"`
}

// AutoModerationActionMetadata is additional data used when an [AutoModerationAction] is executed.
// Different fields are relevant based on the value of [AutoModerationActionType].
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-action-object-action-metadata
type AutoModerationActionMetadata struct {
	// ChannelID is the [Channel] to which user content should be logged.
	// Associated action types: [AutoModerationActionTypeSendAlertMessage].
	ChannelID snowflake.ID `json:"channel_id"`
	// DurationSeconds is the timeout duration in seconds (maximum of 2419200 seconds (4 weeks)).
	// Associated action types: [AutoModerationActionTypeTimeout].
	DurationSeconds int `json:"duration_seconds"`
	// CustomMessage is an additional explanation that will be shown to members ([Member]) whenever their [Message] is blocked (maximum of 150 characters).
	// Associated action types: [AutoModerationActionTypeBlockMessage].
	CustomMessage *string `json:"custom_message"`
}

// AutoModerationRule is an Auto Moderation rule of a [Guild], which triggers based on some criteria and executes actions.
//
// See: https://discord.com/developers/docs/resources/auto-moderation#auto-moderation-rule-object-auto-moderation-rule-structure
type AutoModerationRule struct {
	// ID is the id of this rule.
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [Guild] which this rule belongs to.
	GuildID snowflake.ID `json:"guild_id"`
	// Name is the rule name.
	Name string `json:"name"`
	// CreatorID is the [User] which first created this rule.
	CreatorID snowflake.ID `json:"creator_id"`
	// EventType is the rule [AutoModerationEventType].
	EventType AutoModerationEventType `json:"event_type"`
	// TriggerType is the rule [AutoModerationTriggerType].
	TriggerType AutoModerationTriggerType `json:"trigger_type"`
	// TriggerMetadata is the rule [AutoModerationTriggerMetadata].
	TriggerMetadata AutoModerationTriggerMetadata `json:"trigger_metadata"`
	// Actions are the actions ([AutoModerationAction]) which will execute when the rule is triggered.
	Actions []AutoModerationAction `json:"actions"`
	// Enabled is whether the rule is enabled.
	Enabled bool `json:"enabled"`
	// ExemptRoles are the [Role] ids that should not be affected by the rule (Maximum of 20).
	ExemptRoles []snowflake.ID `json:"exempt_roles"`
	// ExemptChannels are the [Channel] ids that should not be affected by the rule (Maximum of 50).
	ExemptChannels []snowflake.ID `json:"exempt_channels"`
}

// CreatedAt returns the creation time of the [AutoModerationRule], derived from its ID.
func (r AutoModerationRule) CreatedAt() time.Time {
	return r.ID.Time()
}

// AutoModerationRuleCreate is used to create a new [AutoModerationRule].
//
// See: https://discord.com/developers/docs/resources/auto-moderation#create-auto-moderation-rule-json-params
type AutoModerationRuleCreate struct {
	// Name is the rule name.
	Name string `json:"name"`
	// EventType is the [AutoModerationEventType].
	EventType AutoModerationEventType `json:"event_type"`
	// TriggerType is the [AutoModerationTriggerType].
	TriggerType AutoModerationTriggerType `json:"trigger_type"`
	// TriggerMetadata is the [AutoModerationTriggerMetadata]. It can be omitted based on [AutoModerationRuleCreate.TriggerType].
	TriggerMetadata *AutoModerationTriggerMetadata `json:"trigger_metadata,omitzero"`
	// Actions are the actions ([AutoModerationAction]) which will execute when the rule is triggered.
	Actions []AutoModerationAction `json:"actions"`
	// Enabled is whether the rule is enabled (False by default).
	Enabled *bool `json:"enabled,omitzero"`
	// ExemptRoles are the [Role] ids that should not be affected by the rule (Maximum of 20).
	ExemptRoles []snowflake.ID `json:"exempt_roles,omitempty"`
	// ExemptChannels are the [Channel] ids that should not be affected by the rule (Maximum of 50).
	ExemptChannels []snowflake.ID `json:"exempt_channels,omitempty"`
}

// AutoModerationRuleUpdate is used to modify an existing [AutoModerationRule].
//
// See: https://discord.com/developers/docs/resources/auto-moderation#modify-auto-moderation-rule-json-params
type AutoModerationRuleUpdate struct {
	// Name is the rule name.
	Name *string `json:"name,omitzero"`
	// EventType is the [AutoModerationEventType].
	EventType *AutoModerationEventType `json:"event_type,omitzero"`
	// TriggerMetadata is the [AutoModerationTriggerMetadata]. It can be omitted based on the trigger type.
	TriggerMetadata *AutoModerationTriggerMetadata `json:"trigger_metadata,omitzero"`
	// Actions are the actions ([AutoModerationAction]) which will execute when the rule is triggered.
	Actions omit.Omit[[]AutoModerationAction] `json:"actions,omitzero"`
	// Enabled is whether the rule is enabled.
	Enabled *bool `json:"enabled,omitzero"`
	// ExemptRoles are the [Role] ids that should not be affected by the rule (Maximum of 20).
	ExemptRoles omit.Omit[[]snowflake.ID] `json:"exempt_roles,omitzero"`
	// ExemptChannels are the [Channel] ids that should not be affected by the rule (Maximum of 50).
	ExemptChannels omit.Omit[[]snowflake.ID] `json:"exempt_channels,omitzero"`
}
