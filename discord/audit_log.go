package discord

import (
	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// AuditLogEvent is the type of action that occurred in an [AuditLogEntry].
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-entry-object-audit-log-events
type AuditLogEvent int

const (
	// AuditLogEventGuildUpdate is logged when [Guild] settings were updated.
	AuditLogEventGuildUpdate AuditLogEvent = 1
)

const (
	// AuditLogEventChannelCreate is logged when [Channel] was created.
	AuditLogEventChannelCreate AuditLogEvent = iota + 10
	// AuditLogEventChannelUpdate is logged when [Channel] settings were updated.
	AuditLogEventChannelUpdate
	// AuditLogEventChannelDelete is logged when [Channel] was deleted.
	AuditLogEventChannelDelete
	// AuditLogEventChannelOverwriteCreate is logged when [PermissionOverwrite] was added to a channel.
	AuditLogEventChannelOverwriteCreate
	// AuditLogEventChannelOverwriteUpdate is logged when [PermissionOverwrite] was updated for a channel.
	AuditLogEventChannelOverwriteUpdate
	// AuditLogEventChannelOverwriteDelete is logged when [PermissionOverwrite] was deleted from a channel.
	AuditLogEventChannelOverwriteDelete
	// AuditLogEventChannelPositionUpdate is logged when channels ([Channel]) were reordered.
	AuditLogEventChannelPositionUpdate
)

const (
	// AuditLogEventMemberKick is logged when [Member] was removed from server.
	AuditLogEventMemberKick AuditLogEvent = iota + 20
	// AuditLogEventMemberPrune is logged when members ([Member]) were pruned from server.
	AuditLogEventMemberPrune
	// AuditLogEventMemberBanAdd is logged when [Member] was banned from server.
	AuditLogEventMemberBanAdd
	// AuditLogEventMemberBanRemove is logged when server [Ban] was lifted for a member.
	AuditLogEventMemberBanRemove
	// AuditLogEventMemberUpdate is logged when [Member] was updated in server.
	AuditLogEventMemberUpdate
	// AuditLogEventMemberRoleUpdate is logged when [Member] was added or removed from a role.
	AuditLogEventMemberRoleUpdate
	// AuditLogEventMemberMove is logged when member was moved to a different voice channel ([GuildVoiceChannel]).
	AuditLogEventMemberMove
	// AuditLogEventMemberDisconnect is logged when member was disconnected from a voice channel ([GuildVoiceChannel]).
	AuditLogEventMemberDisconnect
	// AuditLogEventBotAdd is logged when bot [User] was added to server.
	AuditLogEventBotAdd
)

const (
	// AuditLogEventRoleCreate is logged when [Role] was created.
	AuditLogEventRoleCreate AuditLogEvent = iota + 30
	// AuditLogEventRoleUpdate is logged when [Role] was edited.
	AuditLogEventRoleUpdate
	// AuditLogEventRoleDelete is logged when [Role] was deleted.
	AuditLogEventRoleDelete
	// AuditLogEventRolePositionUpdate is logged when roles ([Role]) were reordered.
	AuditLogEventRolePositionUpdate
)

const (
	// AuditLogEventInviteCreate is logged when server [Invite] was created.
	AuditLogEventInviteCreate AuditLogEvent = iota + 40
	// AuditLogEventInviteUpdate is logged when server [Invite] was updated.
	AuditLogEventInviteUpdate
	// AuditLogEventInviteDelete is logged when server [Invite] was deleted.
	AuditLogEventInviteDelete
)

const (
	// AuditLogEventWebhookCreate is logged when [Webhook] was created.
	AuditLogEventWebhookCreate AuditLogEvent = iota + 50
	// AuditLogEventWebhookUpdate is logged when webhook properties or [Channel] were updated.
	AuditLogEventWebhookUpdate
	// AuditLogEventWebhookDelete is logged when [Webhook] was deleted.
	AuditLogEventWebhookDelete
)

const (
	// AuditLogEventEmojiCreate is logged when [Emoji] was created.
	AuditLogEventEmojiCreate AuditLogEvent = iota + 60
	// AuditLogEventEmojiUpdate is logged when [Emoji] name was updated.
	AuditLogEventEmojiUpdate
	// AuditLogEventEmojiDelete is logged when [Emoji] was deleted.
	AuditLogEventEmojiDelete
)

const (
	// AuditLogEventMessageDelete is logged when single [Message] was deleted.
	AuditLogEventMessageDelete AuditLogEvent = iota + 72
	// AuditLogEventMessageBulkDelete is logged when multiple messages ([Message]) were deleted.
	AuditLogEventMessageBulkDelete
	// AuditLogEventMessagePin is logged when message was pinned to a [Channel].
	AuditLogEventMessagePin
	// AuditLogEventMessageUnpin is logged when message was unpinned from a [Channel].
	AuditLogEventMessageUnpin
)

const (
	// AuditLogEventIntegrationCreate is logged when app ([Integration]) was added to server.
	AuditLogEventIntegrationCreate AuditLogEvent = iota + 80
	// AuditLogEventIntegrationUpdate is logged when app ([Integration]) was updated (as an example, its scopes were updated).
	AuditLogEventIntegrationUpdate
	// AuditLogEventIntegrationDelete is logged when app ([Integration]) was removed from server.
	AuditLogEventIntegrationDelete
	// AuditLogEventStageInstanceCreate is logged when [StageInstance] was created (stage channel becomes live).
	AuditLogEventStageInstanceCreate
	// AuditLogEventStageInstanceUpdate is logged when [StageInstance] details were updated.
	AuditLogEventStageInstanceUpdate
	// AuditLogEventStageInstanceDelete is logged when [StageInstance] was deleted (stage channel no longer live).
	AuditLogEventStageInstanceDelete
)

const (
	// AuditLogEventStickerCreate is logged when [Sticker] was created.
	AuditLogEventStickerCreate AuditLogEvent = iota + 90
	// AuditLogEventStickerUpdate is logged when [Sticker] details were updated.
	AuditLogEventStickerUpdate
	// AuditLogEventStickerDelete is logged when [Sticker] was deleted.
	AuditLogEventStickerDelete
)

const (
	// AuditLogGuildScheduledEventCreate is logged when event ([GuildScheduledEvent]) was created.
	AuditLogGuildScheduledEventCreate AuditLogEvent = iota + 100
	// AuditLogGuildScheduledEventUpdate is logged when event ([GuildScheduledEvent]) was updated.
	AuditLogGuildScheduledEventUpdate
	// AuditLogGuildScheduledEventDelete is logged when event ([GuildScheduledEvent]) was cancelled.
	AuditLogGuildScheduledEventDelete
)

const (
	// AuditLogThreadCreate is logged when thread ([GuildThread]) was created in a channel.
	AuditLogThreadCreate AuditLogEvent = iota + 110
	// AuditLogThreadUpdate is logged when thread ([GuildThread]) was updated.
	AuditLogThreadUpdate
	// AuditLogThreadDelete is logged when thread ([GuildThread]) was deleted.
	AuditLogThreadDelete
)

const (
	// AuditLogApplicationCommandPermissionUpdate is logged when permissions ([ApplicationCommandPermissions]) were updated for a command.
	AuditLogApplicationCommandPermissionUpdate AuditLogEvent = 121
)

const (
	// AuditLogSoundboardSoundCreate is logged when [SoundboardSound] was created.
	AuditLogSoundboardSoundCreate AuditLogEvent = iota + 130
	// AuditLogSoundboardSoundUpdate is logged when [SoundboardSound] was updated.
	AuditLogSoundboardSoundUpdate
	// AuditLogSoundboardSoundDelete is logged when [SoundboardSound] was deleted.
	AuditLogSoundboardSoundDelete
)

const (
	// AuditLogAutoModerationRuleCreate is logged when Auto Moderation rule ([AutoModerationRule]) was created.
	AuditLogAutoModerationRuleCreate AuditLogEvent = iota + 140
	// AuditLogAutoModerationRuleUpdate is logged when Auto Moderation rule ([AutoModerationRule]) was updated.
	AuditLogAutoModerationRuleUpdate
	// AuditLogAutoModerationRuleDelete is logged when Auto Moderation rule ([AutoModerationRule]) was deleted.
	AuditLogAutoModerationRuleDelete
	// AuditLogAutoModerationBlockMessage is logged when [Message] was blocked by Auto Moderation.
	AuditLogAutoModerationBlockMessage
	// AuditLogAutoModerationFlagToChannel is logged when [Message] was flagged by Auto Moderation.
	AuditLogAutoModerationFlagToChannel
	// AuditLogAutoModerationUserCommunicationDisabled is logged when [Member] was timed out by Auto Moderation.
	AuditLogAutoModerationUserCommunicationDisabled
	// AuditLogAutoModerationQuarantineUser is logged when [Member] was quarantined by Auto Moderation.
	AuditLogAutoModerationQuarantineUser
)

const (
	// AuditLogCreatorMonetizationRequestCreated is logged when creator monetization request was created.
	AuditLogCreatorMonetizationRequestCreated AuditLogEvent = iota + 150
	// AuditLogCreatorMonetizationTermsAccepted is logged when creator monetization terms were accepted.
	AuditLogCreatorMonetizationTermsAccepted
)

const (
	// AuditLogOnboardingPromptCreate is logged when guild Onboarding Question ([GuildOnboardingPrompt]) was created.
	AuditLogOnboardingPromptCreate AuditLogEvent = iota + 163
	// AuditLogOnboardingPromptUpdate is logged when guild Onboarding Question ([GuildOnboardingPrompt]) was updated.
	AuditLogOnboardingPromptUpdate
	// AuditLogOnboardingPromptDelete is logged when guild Onboarding Question ([GuildOnboardingPrompt]) was deleted.
	AuditLogOnboardingPromptDelete
	// AuditLogOnboardingCreate is logged when guild Onboarding ([GuildOnboarding]) was created.
	AuditLogOnboardingCreate
	// AuditLogOnboardingUpdate is logged when guild Onboarding ([GuildOnboarding]) was updated.
	AuditLogOnboardingUpdate
)

const (
	// AuditLogHomeSettingsCreate is logged when guild Server Guide was created.
	AuditLogHomeSettingsCreate AuditLogEvent = iota + 190
	// AuditLogHomeSettingsUpdate is logged when guild Server Guide was updated.
	AuditLogHomeSettingsUpdate
)

const (
	// AuditLogVoiceChannelStatusCreate is logged when a voice channel ([GuildVoiceChannel]) status was set by a user.
	AuditLogVoiceChannelStatusCreate AuditLogEvent = iota + 192
	// AuditLogVoiceChannelStatusDelete is logged when a voice channel ([GuildVoiceChannel]) status was deleted by a user.
	AuditLogVoiceChannelStatusDelete
)

// AuditLogChangeKey is the name of the changed entity in an [AuditLogChange].
// For most objects, the change keys may be any field on the changed object.
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-change-object-audit-log-change-structure
type AuditLogChangeKey string

// Common [AuditLogChangeKey] values.
const (
	// AuditLogChangeKeyAFKChannelID is the "afk_channel_id" change key.
	AuditLogChangeKeyAFKChannelID AuditLogChangeKey = "afk_channel_id"
	// AuditLogChangeKeyAFKTimeout is the "afk_timeout" change key.
	AuditLogChangeKeyAFKTimeout AuditLogChangeKey = "afk_timeout"
	// AuditLogChangeKeyAllow is sent when a [Role]'s permission overwrites ([PermissionOverwrite]) changed (stringy int).
	AuditLogChangeKeyAllow AuditLogChangeKey = "allow"
	// AuditLogChangeKeyApplicationID is the "application_id" change key.
	AuditLogChangeKeyApplicationID AuditLogChangeKey = "application_id"
	// AuditLogChangeKeyArchived is sent when a channel thread ([GuildThread]) is archived/unarchived (bool).
	AuditLogChangeKeyArchived AuditLogChangeKey = "archived"
	// AuditLogChangeKeyAsset is the "asset" change key.
	AuditLogChangeKeyAsset AuditLogChangeKey = "asset"
	// AuditLogChangeKeyAutoArchiveDuration is sent when a [GuildThread]'s auto archive duration is changed (int).
	AuditLogChangeKeyAutoArchiveDuration AuditLogChangeKey = "auto_archive_duration"
	// AuditLogChangeKeyAvailable is the "available" change key.
	AuditLogChangeKeyAvailable AuditLogChangeKey = "available"
	// AuditLogChangeKeyAvatarHash is the "avatar_hash" change key.
	AuditLogChangeKeyAvatarHash AuditLogChangeKey = "avatar_hash"
	// AuditLogChangeKeyBannerHash is the "banner_hash" change key.
	AuditLogChangeKeyBannerHash AuditLogChangeKey = "banner_hash"
	// AuditLogChangeKeyBitrate is the "bitrate" change key.
	AuditLogChangeKeyBitrate AuditLogChangeKey = "bitrate"
	// AuditLogChangeKeyChannelID is the "channel_id" change key.
	AuditLogChangeKeyChannelID AuditLogChangeKey = "channel_id"
	// AuditLogChangeKeyCode is the "code" change key.
	AuditLogChangeKeyCode AuditLogChangeKey = "code"
	// AuditLogChangeKeyColor is sent when a [Role]'s color is changed (int).
	AuditLogChangeKeyColor AuditLogChangeKey = "color"
	// AuditLogChangeKeyCommunicationDisabledUntil is sent when a [User]'s communication disabled until datetime is changed (stringy ISO8601 datetime).
	AuditLogChangeKeyCommunicationDisabledUntil AuditLogChangeKey = "communication_disabled_until"
	// AuditLogChangeKeyDeaf is sent when a [User] is set to be server deafened/undeafened (bool).
	AuditLogChangeKeyDeaf AuditLogChangeKey = "deaf"
	// AuditLogChangeKeyDefaultAutoArchiveDuration is the "default_auto_archive_duration" change key.
	AuditLogChangeKeyDefaultAutoArchiveDuration AuditLogChangeKey = "default_auto_archive_duration"
	// AuditLogChangeKeyDefaultMessageNotifications is the "default_message_notifications" change key.
	AuditLogChangeKeyDefaultMessageNotifications AuditLogChangeKey = "default_message_notifications"
	// AuditLogChangeKeyDeny is sent when a [Role]'s permission overwrites ([PermissionOverwrite]) changed (stringed int).
	AuditLogChangeKeyDeny AuditLogChangeKey = "deny"
	// AuditLogChangeKeyDescription is the "description" change key.
	AuditLogChangeKeyDescription AuditLogChangeKey = "description"
	// AuditLogChangeKeyDiscoverySplashHash is the "discovery_splash_hash" change key.
	AuditLogChangeKeyDiscoverySplashHash AuditLogChangeKey = "discovery_splash_hash"
	// AuditLogChangeKeyEnableEmoticons is the "enable_emoticons" change key.
	AuditLogChangeKeyEnableEmoticons AuditLogChangeKey = "enable_emoticons"
	// AuditLogChangeKeyEntityType is the "entity_type" change key.
	AuditLogChangeKeyEntityType AuditLogChangeKey = "entity_type"
	// AuditLogChangeKeyExpireBehavior is the "expire_behavior" change key.
	AuditLogChangeKeyExpireBehavior AuditLogChangeKey = "expire_behavior"
	// AuditLogChangeKeyExpireGracePeriod is the "expire_grace_period" change key.
	AuditLogChangeKeyExpireGracePeriod AuditLogChangeKey = "expire_grace_period"
	// AuditLogChangeKeyExplicitContentFilter is the "explicit_content_filter" change key.
	AuditLogChangeKeyExplicitContentFilter AuditLogChangeKey = "explicit_content_filter"
	// AuditLogChangeKeyFormatType is the "format_type" change key.
	AuditLogChangeKeyFormatType AuditLogChangeKey = "format_type"
	// AuditLogChangeKeyGuildID is the "guild_id" change key.
	AuditLogChangeKeyGuildID AuditLogChangeKey = "guild_id"
	// AuditLogChangeKeyHoist is sent when a [Role] is set to be displayed separately from online members (bool).
	AuditLogChangeKeyHoist AuditLogChangeKey = "hoist"
	// AuditLogChangeKeyIconHash is the "icon_hash" change key.
	AuditLogChangeKeyIconHash AuditLogChangeKey = "icon_hash"
	// AuditLogChangeKeyID is the "id" change key.
	AuditLogChangeKeyID AuditLogChangeKey = "id"
	// AuditLogChangeKeyInvitable is the "invitable" change key.
	AuditLogChangeKeyInvitable AuditLogChangeKey = "invitable"
	// AuditLogChangeKeyInviterID is the "inviter_id" change key.
	AuditLogChangeKeyInviterID AuditLogChangeKey = "inviter_id"
	// AuditLogChangeKeyLocation is the "location" change key.
	AuditLogChangeKeyLocation AuditLogChangeKey = "location"
	// AuditLogChangeKeyLocked is sent when a channel thread ([GuildThread]) is locked/unlocked (bool).
	AuditLogChangeKeyLocked AuditLogChangeKey = "locked"
	// AuditLogChangeKeyMaxAge is the "max_age" change key.
	AuditLogChangeKeyMaxAge AuditLogChangeKey = "max_age"
	// AuditLogChangeKeyMaxUses is the "max_uses" change key.
	AuditLogChangeKeyMaxUses AuditLogChangeKey = "max_uses"
	// AuditLogChangeKeyMentionable is sent when a [Role] changes its mentionable state (bool).
	AuditLogChangeKeyMentionable AuditLogChangeKey = "mentionable"
	// AuditLogChangeKeyMFALevel is the "mfa_level" change key.
	AuditLogChangeKeyMFALevel AuditLogChangeKey = "mfa_level"
	// AuditLogChangeKeyMute is sent when a [User] is server muted/unmuted (bool).
	AuditLogChangeKeyMute AuditLogChangeKey = "mute"
	// AuditLogChangeKeyName is the "name" change key.
	AuditLogChangeKeyName AuditLogChangeKey = "name"
	// AuditLogChangeKeyNick is sent when a [Member]'s nickname is changed (string).
	AuditLogChangeKeyNick AuditLogChangeKey = "nick"
	// AuditLogChangeKeyNSFW is the "nsfw" change key.
	AuditLogChangeKeyNSFW AuditLogChangeKey = "nsfw"
	// AuditLogChangeKeyOwnerID is sent when owner id of a guild changed ([snowflake.ID]).
	AuditLogChangeKeyOwnerID AuditLogChangeKey = "owner_id"
	// AuditLogChangeKeyPermissionOverwrites is sent when a [Role]'s permission overwrites ([PermissionOverwrite]) changed (string).
	AuditLogChangeKeyPermissionOverwrites AuditLogChangeKey = "permission_overwrites"
	// AuditLogChangeKeyPermissions is sent when a [Role]'s permissions changed (string).
	AuditLogChangeKeyPermissions AuditLogChangeKey = "permissions"
	// AuditLogChangeKeyPosition is sent when [Channel] position changed (int).
	AuditLogChangeKeyPosition AuditLogChangeKey = "position"
	// AuditLogChangeKeyPreferredLocale is the "preferred_locale" change key.
	AuditLogChangeKeyPreferredLocale AuditLogChangeKey = "preferred_locale"
	// AuditLogChangeKeyPrivacyLevel is the "privacy_level" change key.
	AuditLogChangeKeyPrivacyLevel AuditLogChangeKey = "privacy_level"
	// AuditLogChangeKeyPruneDeleteDays is the "prune_delete_days" change key.
	AuditLogChangeKeyPruneDeleteDays AuditLogChangeKey = "prune_delete_days"
	// AuditLogChangeKeyPublicUpdatesChannelID is the "public_updates_channel_id" change key.
	AuditLogChangeKeyPublicUpdatesChannelID AuditLogChangeKey = "public_updates_channel_id"
	// AuditLogChangeKeyRateLimitPerUser is the "rate_limit_per_user" change key.
	AuditLogChangeKeyRateLimitPerUser AuditLogChangeKey = "rate_limit_per_user"
	// AuditLogChangeKeyRegion is the "region" change key.
	AuditLogChangeKeyRegion AuditLogChangeKey = "region"
	// AuditLogChangeKeyRulesChannelID is the "rules_channel_id" change key.
	AuditLogChangeKeyRulesChannelID AuditLogChangeKey = "rules_channel_id"
	// AuditLogChangeKeySplashHash is the "splash_hash" change key.
	AuditLogChangeKeySplashHash AuditLogChangeKey = "splash_hash"
	// AuditLogChangeKeyStatus is the "status" change key.
	AuditLogChangeKeyStatus AuditLogChangeKey = "status"
	// AuditLogChangeKeySystemChannelID is sent when system channel id of a guild changed ([snowflake.ID]).
	AuditLogChangeKeySystemChannelID AuditLogChangeKey = "system_channel_id"
	// AuditLogChangeKeyTags is the "tags" change key.
	AuditLogChangeKeyTags AuditLogChangeKey = "tags"
	// AuditLogChangeKeyTemporary is the "temporary" change key.
	AuditLogChangeKeyTemporary AuditLogChangeKey = "temporary"
	// AuditLogChangeKeyTopic is sent when [Channel] topic changed (string).
	AuditLogChangeKeyTopic AuditLogChangeKey = "topic"
	// AuditLogChangeKeyType is the "type" change key.
	AuditLogChangeKeyType AuditLogChangeKey = "type"
	// AuditLogChangeKeyUnicodeEmoji is the "unicode_emoji" change key.
	AuditLogChangeKeyUnicodeEmoji AuditLogChangeKey = "unicode_emoji"
	// AuditLogChangeKeyUserLimit is sent when user limit of a voice channel ([GuildVoiceChannel]) changed (int).
	AuditLogChangeKeyUserLimit AuditLogChangeKey = "user_limit"
	// AuditLogChangeKeyUses is the "uses" change key.
	AuditLogChangeKeyUses AuditLogChangeKey = "uses"
	// AuditLogChangeKeyVanityURLCode is the "vanity_url_code" change key.
	AuditLogChangeKeyVanityURLCode AuditLogChangeKey = "vanity_url_code"
	// AuditLogChangeKeyVerificationLevel is sent when verification level of the server changed (int).
	AuditLogChangeKeyVerificationLevel AuditLogChangeKey = "verification_level"
	// AuditLogChangeKeyWidgetChannelID is the "widget_channel_id" change key.
	AuditLogChangeKeyWidgetChannelID AuditLogChangeKey = "widget_channel_id"
	// AuditLogChangeKeyWidgetEnabled is sent when a server widget is enabled/disabled (bool).
	AuditLogChangeKeyWidgetEnabled AuditLogChangeKey = "widget_enabled"
	// AuditLogChangeKeyRoleAdd is sent when roles are added to a user (array of [PartialRole] JSON).
	AuditLogChangeKeyRoleAdd AuditLogChangeKey = "$add"
	// AuditLogChangeKeyRoleRemove is sent when roles are removed from a user (array of [PartialRole] JSON).
	AuditLogChangeKeyRoleRemove AuditLogChangeKey = "$remove"
)

// AuditLog contains the audit log entries ([AuditLogEntry]) of a [Guild] and the entities referenced in them.
// When an administrative action is performed in a guild, an entry is added to its audit log.
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-object-audit-log-structure
type AuditLog struct {
	// ApplicationCommands is the list of application commands ([ApplicationCommand]) referenced in the audit log.
	ApplicationCommands []ApplicationCommand `json:"application_commands"`
	// AuditLogEntries is the list of audit log entries ([AuditLogEntry]), sorted from most to least recent.
	AuditLogEntries []AuditLogEntry `json:"audit_log_entries"`
	// AutoModerationRules is the list of auto moderation rules ([AutoModerationRule]) referenced in the audit log.
	AutoModerationRules []AutoModerationRule `json:"auto_moderation_rules"`
	// GuildScheduledEvents is the list of guild scheduled events ([GuildScheduledEvent]) referenced in the audit log.
	GuildScheduledEvents []GuildScheduledEvent `json:"guild_scheduled_events"`
	// Integrations is the list of partial [Integration] objects.
	Integrations []Integration `json:"integrations"`
	// Threads is the list of threads ([GuildThread]) referenced in the audit log.
	Threads []GuildThread `json:"threads"`
	// Users is the list of users ([User]) referenced in the audit log.
	Users []User `json:"users"`
	// Webhooks is the list of webhooks ([Webhook]) referenced in the audit log.
	Webhooks []Webhook `json:"webhooks"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (l *AuditLog) UnmarshalJSON(data []byte) error {
	type auditLog AuditLog
	var v struct {
		ApplicationCommands []UnmarshalApplicationCommand `json:"application_commands"`
		Integrations        []UnmarshalIntegration        `json:"integrations"`
		Webhooks            []UnmarshalWebhook            `json:"webhooks"`
		auditLog
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*l = AuditLog(v.auditLog)

	if v.ApplicationCommands != nil {
		l.ApplicationCommands = make([]ApplicationCommand, len(v.ApplicationCommands))
		for i := range v.ApplicationCommands {
			l.ApplicationCommands[i] = v.ApplicationCommands[i].ApplicationCommand
		}
	}

	if v.Integrations != nil {
		l.Integrations = make([]Integration, len(v.Integrations))
		for i := range v.Integrations {
			l.Integrations[i] = v.Integrations[i].Integration
		}
	}

	if v.Webhooks != nil {
		l.Webhooks = make([]Webhook, len(v.Webhooks))
		for i := range v.Webhooks {
			l.Webhooks[i] = v.Webhooks[i].Webhook
		}
	}

	return nil
}

// AuditLogEntry represents a single administrative action (or [AuditLogEvent]), indicated by [AuditLogEntry.ActionType].
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-entry-object-audit-log-entry-structure
type AuditLogEntry struct {
	// TargetID is the ID of the affected entity ([Webhook], [User], [Role], etc.).
	TargetID *snowflake.ID `json:"target_id"`
	// Changes are the changes ([AuditLogChange]) made to the [AuditLogEntry.TargetID].
	Changes []AuditLogChange `json:"changes"`
	// UserID is the [User] or app that made the changes.
	UserID snowflake.ID `json:"user_id"`
	// ID is the ID of the entry.
	ID snowflake.ID `json:"id"`
	// ActionType is the type of action ([AuditLogEvent]) that occurred.
	ActionType AuditLogEvent `json:"action_type"`
	// Options is additional info ([OptionalAuditLogEntryInfo]) for certain event types.
	Options *OptionalAuditLogEntryInfo `json:"options"`
	// Reason is the reason for the change (1-512 characters).
	Reason *string `json:"reason"`
}

// AuditLogChange contains what was changed in an [AuditLogEntry].
// For a list of possible keys & values see the Discord documentation.
//
// If [AuditLogChange.NewValue] is not present while [AuditLogChange.OldValue] is, it indicates that the property has been reset or set to null.
// If OldValue isn't included, it indicates that the property was previously null.
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-change-object-audit-log-change-structure
type AuditLogChange struct {
	// NewValue is the new value of the key after the change as a [json.RawMessage].
	NewValue json.RawMessage `json:"new_value"`
	// OldValue is the old value of the key before the change as a [json.RawMessage].
	OldValue json.RawMessage `json:"old_value"`
	// Key is the name of the changed entity ([AuditLogChangeKey]), with a few exceptions.
	//
	// See: https://discord.com/developers/docs/resources/audit-log#audit-log-change-object-audit-log-change-exceptions
	Key AuditLogChangeKey `json:"key"`
}

// UnmarshalNewValue unmarshals the [AuditLogChange.NewValue] field into the provided type.
func (c *AuditLogChange) UnmarshalNewValue(v any) error {
	return json.Unmarshal(c.NewValue, v)
}

// UnmarshalOldValue unmarshals the [AuditLogChange.OldValue] field into the provided type.
func (c *AuditLogChange) UnmarshalOldValue(v any) error {
	return json.Unmarshal(c.OldValue, v)
}

// OptionalAuditLogEntryInfo is additional info for certain [AuditLogEvent] values.
//
// See: https://discord.com/developers/docs/resources/audit-log#audit-log-entry-object-optional-audit-entry-info
type OptionalAuditLogEntryInfo struct {
	// DeleteMemberDays is the number of days after which inactive members ([Member]) were kicked.
	// Event types: [AuditLogEventMemberPrune].
	DeleteMemberDays *string `json:"delete_member_days"`
	// MembersRemoved is the number of members removed by the prune.
	// Event types: [AuditLogEventMemberPrune].
	MembersRemoved *string `json:"members_removed"`
	// ChannelID is the [Channel] in which the entities were targeted.
	// Event types: [AuditLogEventMemberMove], [AuditLogEventMessagePin], [AuditLogEventMessageUnpin], [AuditLogEventMessageDelete],
	// [AuditLogEventStageInstanceCreate], [AuditLogEventStageInstanceUpdate], [AuditLogEventStageInstanceDelete],
	// [AuditLogAutoModerationBlockMessage], [AuditLogAutoModerationFlagToChannel], [AuditLogAutoModerationUserCommunicationDisabled],
	// [AuditLogAutoModerationQuarantineUser].
	ChannelID *snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [Message] that was targeted.
	// Event types: [AuditLogEventMessagePin], [AuditLogEventMessageUnpin].
	MessageID *snowflake.ID `json:"message_id"`
	// Count is the number of entities that were targeted, or number of position updates.
	// Event types: [AuditLogEventMessageDelete], [AuditLogEventMessageBulkDelete], [AuditLogEventMemberDisconnect],
	// [AuditLogEventMemberMove], [AuditLogEventChannelPositionUpdate], [AuditLogEventRolePositionUpdate].
	Count *string `json:"count"`
	// ID is the ID of the overwritten entity.
	// Event types: [AuditLogEventChannelOverwriteCreate], [AuditLogEventChannelOverwriteUpdate], [AuditLogEventChannelOverwriteDelete].
	ID *string `json:"id"`
	// Type is the type of overwritten entity ([PermissionOverwriteType]) - role ("0") or member ("1").
	// Event types: [AuditLogEventChannelOverwriteCreate], [AuditLogEventChannelOverwriteUpdate], [AuditLogEventChannelOverwriteDelete].
	Type *string `json:"type"`
	// RoleName is the name of the [Role] if type is "0" (not present if type is "1").
	// Event types: [AuditLogEventChannelOverwriteCreate], [AuditLogEventChannelOverwriteUpdate], [AuditLogEventChannelOverwriteDelete].
	RoleName *string `json:"role_name"`
	// ApplicationID is the ID of the app ([Application]) whose permissions were targeted.
	// Event types: [AuditLogApplicationCommandPermissionUpdate].
	ApplicationID *snowflake.ID `json:"application_id"`
	// AutoModerationRuleName is the name of the Auto Moderation rule ([AutoModerationRule]) that was triggered.
	// Event types: [AuditLogAutoModerationBlockMessage], [AuditLogAutoModerationFlagToChannel],
	// [AuditLogAutoModerationUserCommunicationDisabled], [AuditLogAutoModerationQuarantineUser].
	AutoModerationRuleName *string `json:"auto_moderation_rule_name"`
	// AutoModerationRuleTriggerType is the trigger type ([AutoModerationTriggerType]) of the Auto Moderation rule that was triggered.
	// Event types: [AuditLogAutoModerationBlockMessage], [AuditLogAutoModerationFlagToChannel],
	// [AuditLogAutoModerationUserCommunicationDisabled], [AuditLogAutoModerationQuarantineUser].
	AutoModerationRuleTriggerType *AutoModerationTriggerType `json:"auto_moderation_rule_trigger_type,string"`
	// IntegrationType is the type of integration ([IntegrationType]) which performed the action.
	// Event types: [AuditLogEventMemberKick], [AuditLogEventMemberRoleUpdate].
	IntegrationType *IntegrationType `json:"integration_type"`
	// Status is the new voice channel status.
	// Event types: [AuditLogVoiceChannelStatusCreate].
	Status *string `json:"status"`
}
