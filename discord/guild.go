package discord

import (
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
	"github.com/disgoorg/disgo/internal/slicehelper"
)

// PremiumTier is the Server Boost level of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-premium-tier
type PremiumTier int

// Constants for [PremiumTier]
const (
	// PremiumTierNone means the guild has not unlocked any Server Boost perks.
	PremiumTierNone PremiumTier = iota
	// PremiumTier1 means the guild has unlocked Server Boost level 1 perks.
	PremiumTier1
	// PremiumTier2 means the guild has unlocked Server Boost level 2 perks.
	PremiumTier2
	// PremiumTier3 means the guild has unlocked Server Boost level 3 perks.
	PremiumTier3
)

// SystemChannelFlags contains the settings for the system channel of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-system-channel-flags
type SystemChannelFlags int

// Constants for [SystemChannelFlags]
const (
	// SystemChannelFlagSuppressJoinNotifications suppresses member join notifications.
	SystemChannelFlagSuppressJoinNotifications SystemChannelFlags = 1 << iota
	// SystemChannelFlagSuppressPremiumSubscriptions suppresses server boost notifications.
	SystemChannelFlagSuppressPremiumSubscriptions
	// SystemChannelFlagSuppressGuildReminderNotifications suppresses server setup tips.
	SystemChannelFlagSuppressGuildReminderNotifications
	// SystemChannelFlagSuppressJoinNotificationReplies hides member join sticker reply buttons.
	SystemChannelFlagSuppressJoinNotificationReplies
	// SystemChannelFlagSuppressRoleSubscriptionPurchaseNotifications suppresses role subscription purchase and renewal notifications.
	SystemChannelFlagSuppressRoleSubscriptionPurchaseNotifications
	// SystemChannelFlagSuppressRoleSubscriptionPurchaseNotificationReplies hides role subscription sticker reply buttons.
	SystemChannelFlagSuppressRoleSubscriptionPurchaseNotificationReplies
)

// Add allows you to add multiple bits together, producing a new bit.
func (f SystemChannelFlags) Add(bits ...SystemChannelFlags) SystemChannelFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f SystemChannelFlags) Remove(bits ...SystemChannelFlags) SystemChannelFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f SystemChannelFlags) Has(bits ...SystemChannelFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f SystemChannelFlags) Missing(bits ...SystemChannelFlags) bool {
	return flags.Missing(f, bits...)
}

// VerificationLevel is the verification level required for the [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-verification-level
type VerificationLevel int

// Constants for [VerificationLevel]
const (
	// VerificationLevelNone is unrestricted.
	VerificationLevelNone VerificationLevel = iota
	// VerificationLevelLow means members must have a verified email on their account.
	VerificationLevelLow
	// VerificationLevelMedium means members must be registered on Discord for longer than 5 minutes.
	VerificationLevelMedium
	// VerificationLevelHigh means members must be a member of the server for longer than 10 minutes.
	VerificationLevelHigh
	// VerificationLevelVeryHigh means members must have a verified phone number.
	VerificationLevelVeryHigh
)

// MessageNotificationsLevel is the default message notification level of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-default-message-notification-level
type MessageNotificationsLevel int

// Constants for [MessageNotificationsLevel]
const (
	// MessageNotificationsLevelAllMessages means members will receive notifications for all messages by default.
	MessageNotificationsLevelAllMessages MessageNotificationsLevel = iota
	// MessageNotificationsLevelOnlyMentions means members will receive notifications only for messages that @mention them by default.
	MessageNotificationsLevelOnlyMentions
)

// ExplicitContentFilterLevel is the explicit content filter level of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-explicit-content-filter-level
type ExplicitContentFilterLevel int

// Constants for [ExplicitContentFilterLevel]
const (
	// ExplicitContentFilterLevelDisabled means media content will not be scanned.
	ExplicitContentFilterLevelDisabled ExplicitContentFilterLevel = iota
	// ExplicitContentFilterLevelMembersWithoutRoles means media content sent by members without roles will be scanned.
	ExplicitContentFilterLevelMembersWithoutRoles
	// ExplicitContentFilterLevelAllMembers means media content sent by all members will be scanned.
	ExplicitContentFilterLevelAllMembers
)

// MFALevel is the required MFA level of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-mfa-level
type MFALevel int

// Constants for [MFALevel]
const (
	// MFALevelNone means the guild has no MFA/2FA requirement for moderation actions.
	MFALevelNone MFALevel = iota
	// MFALevelElevated means the guild has a 2FA requirement for moderation actions.
	MFALevelElevated
)

// GuildFeature is a feature that a [Guild] has enabled.
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-guild-features
type GuildFeature string

// Constants for [GuildFeature]
const (
	// GuildFeatureAnimatedBanner means the guild has access to set an animated guild banner image.
	GuildFeatureAnimatedBanner GuildFeature = "ANIMATED_BANNER"
	// GuildFeatureAnimatedIcon means the guild has access to set an animated guild icon.
	GuildFeatureAnimatedIcon GuildFeature = "ANIMATED_ICON"
	// GuildFeatureAutoModeration means the guild has set up auto moderation rules.
	GuildFeatureAutoModeration GuildFeature = "AUTO_MODERATION"
	// GuildFeatureBanner means the guild has access to set a guild banner image.
	GuildFeatureBanner GuildFeature = "BANNER"
	// GuildFeatureCommunity means the guild can enable welcome screen, Membership Screening, stage channels and discovery, and receives community updates.
	GuildFeatureCommunity GuildFeature = "COMMUNITY"
	// GuildFeatureCreatorMonetizableProvisional means the guild has enabled monetization.
	GuildFeatureCreatorMonetizableProvisional GuildFeature = "CREATOR_MONETIZABLE_PROVISIONAL"
	// GuildFeatureCreatorStorePage means the guild has enabled the role subscription promo page.
	GuildFeatureCreatorStorePage GuildFeature = "CREATOR_STORE_PAGE"
	// GuildFeatureDeveloperSupportServer means the guild has been set as a support server on the App Directory.
	GuildFeatureDeveloperSupportServer GuildFeature = "DEVELOPER_SUPPORT_SERVER"
	// GuildFeatureDiscoverable means the guild is able to be discovered in the directory.
	GuildFeatureDiscoverable GuildFeature = "DISCOVERABLE"
	// GuildFeatureEnhancedRoleColors means the guild is able to set gradient colors to roles.
	GuildFeatureEnhancedRoleColors GuildFeature = "ENHANCED_ROLE_COLORS"
	// GuildFeatureFeaturable means the guild is able to be featured in the directory.
	GuildFeatureFeaturable GuildFeature = "FEATURABLE"
	// GuildFeatureGuestsEnabled means the guild has access to guest invites.
	GuildFeatureGuestsEnabled GuildFeature = "GUESTS_ENABLED"
	// GuildFeatureGuildTags means the guild has access to set guild tags.
	GuildFeatureGuildTags GuildFeature = "GUILD_TAGS"
	// GuildFeatureInvitesDisabled means the guild has paused invites, preventing new users from joining.
	GuildFeatureInvitesDisabled GuildFeature = "INVITES_DISABLED"
	// GuildFeatureInviteSplash means the guild has access to set an invite splash background.
	GuildFeatureInviteSplash GuildFeature = "INVITE_SPLASH"
	// GuildFeatureMemberVerificationGateEnabled means the guild has enabled Membership Screening.
	GuildFeatureMemberVerificationGateEnabled GuildFeature = "MEMBER_VERIFICATION_GATE_ENABLED"
	// GuildFeatureMoreSoundboard means the guild has increased custom soundboard sound slots.
	GuildFeatureMoreSoundboard GuildFeature = "MORE_SOUNDBOARD"
	// GuildFeatureMoreStickers means the guild has increased custom sticker slots.
	GuildFeatureMoreStickers GuildFeature = "MORE_STICKERS"
	// GuildFeatureNews means the guild has access to create announcement channels.
	GuildFeatureNews GuildFeature = "NEWS"
	// GuildFeaturePartnered means the guild is partnered.
	GuildFeaturePartnered GuildFeature = "PARTNERED"
	// GuildFeaturePreviewEnabled means the guild can be previewed before joining via Membership Screening or the directory.
	GuildFeaturePreviewEnabled GuildFeature = "PREVIEW_ENABLED"
	// GuildFeaturePruneRequiresAdmin means the guild has enabled requiring admin to prune members.
	GuildFeaturePruneRequiresAdmin GuildFeature = "PRUNE_REQUIRES_ADMIN"
	// GuildFeatureRaidAlertsDisabled means the guild has disabled alerts for join raids in the configured safety alerts channel.
	GuildFeatureRaidAlertsDisabled GuildFeature = "RAID_ALERTS_DISABLED"
	// GuildFeatureRoleIcons means the guild is able to set role icons.
	GuildFeatureRoleIcons GuildFeature = "ROLE_ICONS"
	// GuildFeatureRoleSubscriptionsAvailableForPurchase means the guild has role subscriptions that can be purchased.
	GuildFeatureRoleSubscriptionsAvailableForPurchase GuildFeature = "ROLE_SUBSCRIPTIONS_AVAILABLE_FOR_PURCHASE"
	// GuildFeatureRoleSubscriptionsEnabled means the guild has enabled role subscriptions.
	GuildFeatureRoleSubscriptionsEnabled GuildFeature = "ROLE_SUBSCRIPTIONS_ENABLED"
	// GuildFeatureSoundboard means the guild has created soundboard sounds.
	GuildFeatureSoundboard GuildFeature = "SOUNDBOARD"
	// GuildFeatureTicketedEventsEnabled means the guild has enabled ticketed events.
	GuildFeatureTicketedEventsEnabled GuildFeature = "TICKETED_EVENTS_ENABLED"
	// GuildFeatureVanityURL means the guild has access to set a vanity URL.
	GuildFeatureVanityURL GuildFeature = "VANITY_URL"
	// GuildFeatureVerified means the guild is verified.
	GuildFeatureVerified GuildFeature = "VERIFIED"
	// GuildFeatureVipRegions means the guild has access to set 384kbps bitrate in voice (previously VIP voice servers).
	GuildFeatureVipRegions GuildFeature = "VIP_REGIONS"
	// GuildFeatureWelcomeScreenEnabled means the guild has enabled the welcome screen.
	GuildFeatureWelcomeScreenEnabled GuildFeature = "WELCOME_SCREEN_ENABLED"
)

// Guild represents a discord [Guild].
// Guilds in Discord represent an isolated collection of [User] and [Channel] values, and are often referred to as "servers" in the UI.
//
// See: https://discord.com/developers/docs/resources/guild#guild-object
type Guild struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Name is the guild name (2-100 characters, excluding trailing and leading whitespace).
	Name string `json:"name"`
	// Icon is the icon hash of the guild.
	Icon *string `json:"icon"`
	// Splash is the splash hash of the guild.
	Splash *string `json:"splash"`
	// DiscoverySplash is the discovery splash hash; only present for guilds with the [GuildFeatureDiscoverable] feature.
	DiscoverySplash *string `json:"discovery_splash"`
	// OwnerID is the id of the owner.
	OwnerID snowflake.ID `json:"owner_id"`
	// AfkChannelID is the id of the afk channel.
	AfkChannelID *snowflake.ID `json:"afk_channel_id"`
	// AfkTimeout is the afk timeout in seconds.
	AfkTimeout int `json:"afk_timeout"`
	// WidgetEnabled is true if the server widget is enabled.
	WidgetEnabled bool `json:"widget_enabled"`
	// WidgetChannelID is the [GuildChannel] ID that the widget will generate an invite to, or 0 if set to no invite.
	WidgetChannelID snowflake.ID `json:"widget_channel_id"`
	// VerificationLevel is the [VerificationLevel] required for the guild.
	VerificationLevel VerificationLevel `json:"verification_level"`
	// DefaultMessageNotifications is the default [MessageNotificationsLevel].
	DefaultMessageNotifications MessageNotificationsLevel `json:"default_message_notifications"`
	// ExplicitContentFilter is the [ExplicitContentFilterLevel].
	ExplicitContentFilter ExplicitContentFilterLevel `json:"explicit_content_filter"`
	// Features are the enabled guild features ([GuildFeature]).
	Features []GuildFeature `json:"features"`
	// MFALevel is the required [MFALevel] for the guild.
	MFALevel MFALevel `json:"mfa_level"`
	// ApplicationID is the application id of the guild creator if it is bot-created.
	ApplicationID *snowflake.ID `json:"application_id"`
	// SystemChannelID is the id of the [GuildChannel] where guild notices such as welcome messages and boost events are posted.
	SystemChannelID *snowflake.ID `json:"system_channel_id"`
	// SystemChannelFlags are the [SystemChannelFlags].
	SystemChannelFlags SystemChannelFlags `json:"system_channel_flags"`
	// RulesChannelID is the id of the [GuildChannel] where Community guilds can display rules and/or guidelines.
	RulesChannelID *snowflake.ID `json:"rules_channel_id"`
	// MaxPresences is the maximum number of [Presence] values for the guild (nil is always returned, apart from the largest of guilds).
	MaxPresences *int `json:"max_presences"`
	// MaxMembers is the maximum number of members for the guild.
	MaxMembers int `json:"max_members"`
	// VanityURLCode is the vanity url code for the guild.
	VanityURLCode *string `json:"vanity_url_code"`
	// Description is the description of a guild.
	Description *string `json:"description"`
	// Banner is the banner hash of the guild.
	Banner *string `json:"banner"`
	// PremiumTier is the [PremiumTier] (Server Boost level) of the guild.
	PremiumTier PremiumTier `json:"premium_tier"`
	// PremiumSubscriptionCount is the number of boosts this guild currently has.
	PremiumSubscriptionCount int `json:"premium_subscription_count"`
	// PreferredLocale is the preferred locale of a Community guild; used in server discovery and notices from Discord, and sent in interactions; defaults to "en-US".
	PreferredLocale string `json:"preferred_locale"`
	// PublicUpdatesChannelID is the id of the [GuildChannel] where admins and moderators of Community guilds receive notices from Discord.
	PublicUpdatesChannelID *snowflake.ID `json:"public_updates_channel_id"`
	// MaxVideoChannelUsers is the maximum amount of users in a video channel.
	MaxVideoChannelUsers int `json:"max_video_channel_users"`
	// MaxStageVideoChannelUsers is the maximum amount of users in a stage video channel.
	MaxStageVideoChannelUsers int `json:"max_stage_video_channel_users"`
	// WelcomeScreen is the [GuildWelcomeScreen] of a Community guild, shown to new members.
	WelcomeScreen GuildWelcomeScreen `json:"welcome_screen"`
	// NSFWLevel is the guild age-restriction level ([NSFWLevel]).
	NSFWLevel NSFWLevel `json:"nsfw_level"`
	// PremiumProgressBarEnabled is whether the guild has the boost progress bar enabled.
	PremiumProgressBarEnabled bool `json:"premium_progress_bar_enabled"`
	// SafetyAlertsChannelID is the id of the [GuildChannel] where admins and moderators of Community guilds receive safety alerts from Discord.
	SafetyAlertsChannelID *snowflake.ID `json:"safety_alerts_channel_id"`
	// IncidentsData is the [GuildIncidentsData] for this guild.
	IncidentsData *GuildIncidentsData `json:"incidents_data"`
}

// IconURL returns the icon URL of the [Guild] or nil if the [Guild] has no icon.
func (g Guild) IconURL(opts ...CDNOpt) *string {
	if g.Icon == nil {
		return nil
	}
	url := formatAssetURL(GuildIcon, opts, g.ID, *g.Icon)
	return &url
}

// SplashURL returns the splash URL of the [Guild] or nil if the [Guild] has no splash.
func (g Guild) SplashURL(opts ...CDNOpt) *string {
	if g.Splash == nil {
		return nil
	}
	url := formatAssetURL(GuildSplash, opts, g.ID, *g.Splash)
	return &url
}

// DiscoverySplashURL returns the discovery splash URL of the [Guild] or nil if the [Guild] has no discovery splash.
func (g Guild) DiscoverySplashURL(opts ...CDNOpt) *string {
	if g.DiscoverySplash == nil {
		return nil
	}
	url := formatAssetURL(GuildDiscoverySplash, opts, g.ID, *g.DiscoverySplash)
	return &url
}

// BannerURL returns the banner URL of the [Guild] or nil if the [Guild] has no banner.
func (g Guild) BannerURL(opts ...CDNOpt) *string {
	if g.Banner == nil {
		return nil
	}
	url := formatAssetURL(GuildBanner, opts, g.ID, *g.Banner)
	return &url
}

// CreatedAt returns the creation time of the [Guild], derived from its ID.
func (g Guild) CreatedAt() time.Time {
	return g.ID.Time()
}

// RestGuild is a [Guild] returned by the REST API, including its [Sticker], [Role], [Emoji] values and approximate counts.
//
// See: https://discord.com/developers/docs/resources/guild#guild-object
type RestGuild struct {
	Guild

	// Stickers are the custom guild stickers ([Sticker]).
	Stickers []Sticker `json:"stickers"`
	// Roles are the [Role] values in the guild.
	Roles []Role `json:"roles"`
	// Emojis are the custom guild emojis ([Emoji]).
	Emojis []Emoji `json:"emojis"`
	// ApproximateMemberCount is the approximate number of members in this guild, returned when with_counts is true.
	ApproximateMemberCount int `json:"approximate_member_count"`
	// ApproximatePresenceCount is the approximate number of non-offline members in this guild, returned when with_counts is true.
	ApproximatePresenceCount int `json:"approximate_presence_count"`
}

// CacheGuild is a [Guild] with the extra fields sent in the Guild Create gateway event ([github.com/disgoorg/disgo/gateway.EventTypeGuildCreate]) which are kept in the cache by disgo.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create-guild-create-extra-fields
type CacheGuild struct {
	Guild

	// JoinedAt is when this guild was joined at.
	JoinedAt time.Time `json:"joined_at"`
	// Large is true if this is considered a large guild.
	Large bool `json:"large"`
	// MemberCount is the total number of members in this guild.
	MemberCount int `json:"member_count"`
}

// GatewayGuild is the [Guild] sent in the Guild Create gateway event ([github.com/disgoorg/disgo/gateway.EventTypeGuildCreate]), including all its extra fields.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create
type GatewayGuild struct {
	CacheGuild

	// Unavailable is true if this guild is unavailable due to an outage.
	Unavailable bool `json:"unavailable"`
	// VoiceStates are the [VoiceState] values of members currently in voice channels; lacks the guild_id key.
	VoiceStates []VoiceState `json:"voice_states"`
	// Members are the users ([Member] values) in the guild.
	Members []Member `json:"members"`
	// Channels are the channels ([GuildChannel] values) in the guild.
	Channels []GuildChannel `json:"channels"`
	// Threads are all active threads ([GuildThread] values) in the guild that the current user has permission to view.
	Threads []GuildThread `json:"threads"`
	// Presences are the [Presence] values of the members in the guild,
	// will only include non-offline members if the size is greater than the large threshold.
	Presences []Presence `json:"presences"`
	// StageInstances are the [StageInstance] values in the guild.
	StageInstances []StageInstance `json:"stage_instances"`
	// GuildScheduledEvents are the scheduled events ([GuildScheduledEvent] values) in the guild.
	GuildScheduledEvents []GuildScheduledEvent `json:"guild_scheduled_events"`
	// SoundboardSounds are the [SoundboardSound] values in the guild.
	SoundboardSounds []SoundboardSound `json:"soundboard_sounds"`
	// Stickers are the custom guild stickers ([Sticker]).
	Stickers []Sticker `json:"stickers"`
	// Roles are the [Role] values in the guild.
	Roles []Role `json:"roles"`
	// Emojis are the custom guild emojis ([Emoji]).
	Emojis []Emoji `json:"emojis"`
}

// UnmarshalJSON implements [json.Unmarshaler].
func (g *GatewayGuild) UnmarshalJSON(data []byte) error {
	type gatewayGuild GatewayGuild
	var v struct {
		Channels []UnmarshalChannel `json:"channels"`
		gatewayGuild
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*g = GatewayGuild(v.gatewayGuild)

	g.Channels = make([]GuildChannel, len(v.Channels))
	for i := range v.Channels {
		g.Channels[i] = v.Channels[i].Channel.(GuildChannel)
	}

	return nil
}

// UnavailableGuild is a partial [Guild] which represents an offline [Guild],
// or a [Guild] whose information has not been provided through Guild Create events ([github.com/disgoorg/disgo/gateway.EventTypeGuildCreate]) during the Gateway connect.
//
// See: https://discord.com/developers/docs/resources/guild#unavailable-guild-object
type UnavailableGuild struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Unavailable is true if this guild is unavailable.
	Unavailable bool `json:"unavailable"`
}

// OAuth2Guild is a partial [Guild] returned by the Get Current User Guilds endpoint.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user-guilds
type OAuth2Guild struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Name is the guild name.
	Name string `json:"name"`
	// Icon is the icon hash of the guild.
	Icon *string `json:"icon"`
	// Banner is the banner hash of the guild.
	Banner *string `json:"banner"`
	// Owner is true if the user is the owner of the guild.
	Owner bool `json:"owner"`
	// Permissions are the total [Permissions] for the user in the guild (excludes overwrites and implicit permissions).
	Permissions Permissions `json:"permissions"`
	// Features are the enabled guild features ([GuildFeature]).
	Features []GuildFeature `json:"features"`
	// ApproximateMemberCount is the approximate number of members in this guild, returned when with_counts is true.
	ApproximateMemberCount int `json:"approximate_member_count"`
	// ApproximatePresenceCount is the approximate number of non-offline members in this guild, returned when with_counts is true.
	ApproximatePresenceCount int `json:"approximate_presence_count"`
}

// IconURL returns the icon URL of the [OAuth2Guild] or nil if the [OAuth2Guild] has no icon.
func (g OAuth2Guild) IconURL(opts ...CDNOpt) *string {
	if g.Icon == nil {
		return nil
	}
	url := formatAssetURL(GuildIcon, opts, g.ID, *g.Icon)
	return &url
}

// BannerURL returns the banner URL of the [OAuth2Guild] or nil if the [OAuth2Guild] has no banner.
func (g OAuth2Guild) BannerURL(opts ...CDNOpt) *string {
	if g.Banner == nil {
		return nil
	}
	url := formatAssetURL(GuildBanner, opts, g.ID, *g.Banner)
	return &url
}

// GuildWelcomeScreen is the Welcome Screen of a Community [Guild], shown to new members.
//
// See: https://discord.com/developers/docs/resources/guild#welcome-screen-object
type GuildWelcomeScreen struct {
	// Description is the server description shown in the welcome screen.
	Description *string `json:"description,omitempty"`
	// WelcomeChannels are the channels ([GuildWelcomeChannel] values) shown in the welcome screen, up to 5.
	WelcomeChannels []GuildWelcomeChannel `json:"welcome_channels"`
}

// GuildWelcomeChannel is one of the channels in a [GuildWelcomeScreen].
//
// See: https://discord.com/developers/docs/resources/guild#welcome-screen-object-welcome-screen-channel-structure
type GuildWelcomeChannel struct {
	// ChannelID is the channel's id.
	ChannelID snowflake.ID `json:"channel_id"`
	// Description is the description shown for the channel.
	Description string `json:"description"`
	// EmojiID is the emoji id, if the emoji is custom.
	EmojiID *snowflake.ID `json:"emoji_id,omitempty"`
	// EmojiName is the emoji name if custom, the unicode character if standard, or nil if no emoji is set.
	EmojiName *string `json:"emoji_name,omitempty"`
}

// GuildWelcomeScreenUpdate is used to update the [GuildWelcomeScreen] of a [Guild].
// All fields are optional.
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-welcome-screen
type GuildWelcomeScreenUpdate struct {
	// Enabled is whether the welcome screen is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// WelcomeChannels are the channels ([GuildWelcomeChannel] values) linked in the welcome screen and their display options.
	WelcomeChannels *[]GuildWelcomeChannel `json:"welcome_channels,omitempty"`
	// Description is the server description to show in the welcome screen.
	Description *string `json:"description,omitempty"`
}

// GuildPreview is used for previewing a public [Guild] before joining it.
//
// See: https://discord.com/developers/docs/resources/guild#guild-preview-object
type GuildPreview struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Name is the guild name (2-100 characters).
	Name string `json:"name"`
	// Icon is the icon hash of the guild.
	Icon *string `json:"icon"`
	// DiscoverySplash is the discovery splash hash of the guild.
	DiscoverySplash *string `json:"discovery_splash"`
	// Splash is the splash hash of the guild.
	Splash *string `json:"splash"`
	// Features are the enabled guild features ([GuildFeature]).
	Features []GuildFeature `json:"features"`
	// Description is the description for the guild.
	Description *string `json:"description"`
	// ApproximateMemberCount is the approximate number of members in this guild.
	ApproximateMemberCount *int `json:"approximate_member_count"`
	// ApproximatePresenceCount is the approximate number of online members in this guild.
	ApproximatePresenceCount *int `json:"approximate_presence_count"`
	// Emojis are the custom guild emojis ([Emoji]).
	Emojis []Emoji `json:"emojis"`
	// Stickers are the custom guild stickers ([Sticker]).
	Stickers []Sticker `json:"stickers"`
}

// GuildIncidentsData is the incidents data of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#incidents-data-object
type GuildIncidentsData struct {
	// InvitesDisabledUntil is when invites get enabled again.
	InvitesDisabledUntil *time.Time `json:"invites_disabled_until"`
	// DMsDisabledUntil is when direct messages get enabled again.
	DMsDisabledUntil *time.Time `json:"dms_disabled_until"`
	// DMSpamDetectedAt is when the dm spam was detected.
	DMSpamDetectedAt *time.Time `json:"dm_spam_detected_at"`
	// RaidDetectedAt is when the raid was detected.
	RaidDetectedAt *time.Time `json:"raid_detected_at"`
}

// GuildIncidentActionsUpdate is the payload used to modify the incident actions ([GuildIncidentsData]) of a [Guild].
// Both fields can be set to a maximal timespan of 24 hours in the future. Supplying nil disables the action.
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-incident-actions
type GuildIncidentActionsUpdate struct {
	// InvitesDisabledUntil is when invites will be enabled again.
	InvitesDisabledUntil omit.Omit[*time.Time] `json:"invites_disabled_until,omitzero"`
	// DMsDisabledUntil is when direct messages will be enabled again.
	DMsDisabledUntil omit.Omit[*time.Time] `json:"dms_disabled_until,omitzero"`
}

// GuildUpdate is the payload used to update a [Guild]. All fields are optional.
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild
type GuildUpdate struct {
	// Name is the guild name.
	Name *string `json:"name,omitempty"`
	// VerificationLevel is the [VerificationLevel].
	VerificationLevel omit.Omit[*VerificationLevel] `json:"verification_level,omitzero"`
	// DefaultMessageNotifications is the default [MessageNotificationsLevel].
	DefaultMessageNotifications omit.Omit[*MessageNotificationsLevel] `json:"default_message_notifications,omitzero"`
	// ExplicitContentFilter is the [ExplicitContentFilterLevel].
	ExplicitContentFilter omit.Omit[*ExplicitContentFilterLevel] `json:"explicit_content_filter,omitzero"`
	// AFKChannelID is the id for the afk channel.
	AFKChannelID *snowflake.ID `json:"afk_channel_id,omitempty"`
	// AFKTimeout is the afk timeout in seconds, can be set to: 60, 300, 900, 1800, 3600.
	AFKTimeout *int `json:"afk_timeout,omitempty"`
	// Icon is a 1024x1024 png/jpeg/gif [Icon] for the guild icon (can be animated gif when the server has the [GuildFeatureAnimatedIcon] feature).
	Icon omit.Omit[*Icon] `json:"icon,omitzero"`
	// Splash is a 16:9 png/jpeg [Icon] for the guild splash (when the server has the [GuildFeatureInviteSplash] feature).
	Splash omit.Omit[*Icon] `json:"splash,omitzero"`
	// DiscoverySplash is a 16:9 png/jpeg [Icon] for the guild discovery splash (when the server has the [GuildFeatureDiscoverable] feature).
	DiscoverySplash omit.Omit[*Icon] `json:"discovery_splash,omitzero"`
	// Banner is a 16:9 png/jpeg [Icon] for the guild banner (when the server has the [GuildFeatureBanner] feature;
	// can be animated gif when the server has the [GuildFeatureAnimatedBanner] feature).
	Banner omit.Omit[*Icon] `json:"banner,omitzero"`
	// SystemChannelID is the id of the [GuildChannel] where guild notices such as welcome messages and boost events are posted.
	SystemChannelID *snowflake.ID `json:"system_channel_id,omitempty"`
	// SystemChannelFlags are the [SystemChannelFlags].
	SystemChannelFlags *SystemChannelFlags `json:"system_channel_flags,omitempty"`
	// RulesChannelID is the id of the [GuildChannel] where Community guilds display rules and/or guidelines.
	RulesChannelID *snowflake.ID `json:"rules_channel_id,omitempty"`
	// PublicUpdatesChannelID is the id of the [GuildChannel] where admins and moderators of Community guilds receive notices from Discord.
	PublicUpdatesChannelID *snowflake.ID `json:"public_updates_channel_id,omitempty"`
	// SafetyAlertsChannelID is the id of the [GuildChannel] where admins and moderators of Community guilds receive safety alerts from Discord.
	SafetyAlertsChannelID *snowflake.ID `json:"safety_alerts_channel_id,omitempty"`
	// PreferredLocale is the preferred locale of a Community guild used in server discovery and notices from Discord; defaults to "en-US".
	PreferredLocale *string `json:"preferred_locale,omitempty"`
	// Features are the enabled guild features ([GuildFeature]).
	// Attempting to add or remove the [GuildFeatureCommunity] feature requires the [PermissionAdministrator] permission.
	Features *[]GuildFeature `json:"features,omitempty"`
	// Description is the description for the guild.
	Description *string `json:"description,omitempty"`
	// PremiumProgressBarEnabled is whether the guild's boost progress bar should be enabled.
	PremiumProgressBarEnabled *bool `json:"premium_progress_bar_enabled,omitempty"`
}

// NSFWLevel is the age-restriction level of a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#guild-object-guild-nsfw-level
type NSFWLevel int

// Constants for [NSFWLevel]
const (
	// NSFWLevelDefault is the DEFAULT age-restriction level.
	NSFWLevelDefault NSFWLevel = iota
	// NSFWLevelExplicit is the EXPLICIT age-restriction level.
	NSFWLevelExplicit
	// NSFWLevelSafe is the SAFE age-restriction level.
	NSFWLevelSafe
	// NSFWLevelAgeRestricted is the AGE_RESTRICTED age-restriction level.
	NSFWLevelAgeRestricted
)

// GuildCreateRole is a role of the serialized source guild of a [GuildTemplate].
type GuildCreateRole struct {
	RoleCreate
	// ID is the placeholder id of the role within the template.
	ID int `json:"id,omitempty"`
}

// GuildCreateChannel is a channel of the serialized source guild of a [GuildTemplate].
type GuildCreateChannel struct {
	ChannelCreate
	// ID is the placeholder id of the channel within the template.
	ID int `json:"id,omitempty"`
	// ParentID is the placeholder id of the parent category channel within the template.
	ParentID int `json:"parent_id,omitempty"`
}

// GuildPrune is the payload used to begin a prune operation.
// By default, prune will not remove users with roles. You can optionally include specific roles in your prune by providing [GuildPrune.IncludeRoles].
//
// See: https://discord.com/developers/docs/resources/guild#begin-guild-prune
type GuildPrune struct {
	// Days is the number of days to prune (1-30), defaults to 7.
	Days int `json:"days"`
	// ComputePruneCount is whether pruned is returned, discouraged for large guilds.
	ComputePruneCount bool `json:"compute_prune_count"`
	// IncludeRoles are the [Role] ids to include.
	IncludeRoles []snowflake.ID `json:"include_roles"`
}

// GuildPruneResult is the result of a prune operation or a prune count request.
//
// See: https://discord.com/developers/docs/resources/guild#begin-guild-prune
type GuildPruneResult struct {
	// Pruned is the number of members that were (or would be) removed in a prune operation.
	// It is nil when [GuildPrune.ComputePruneCount] is false.
	Pruned *int `json:"pruned"`
}

// GuildActiveThreads contains all active threads in the guild, including public and private threads.
//
// See: https://discord.com/developers/docs/resources/guild#list-active-guild-threads
type GuildActiveThreads struct {
	// Threads are the active threads ([GuildThread] values).
	Threads []GuildThread `json:"threads"`
	// Members are a [ThreadMember] for each returned thread the current user has joined.
	Members []ThreadMember `json:"members"`
}

// MessageSearchAuthorType is the author type filter for guild message search ([GuildMessagesSearch]).
// All types can be negated, which means results will not include messages that match the type.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-author-types
type MessageSearchAuthorType string

// Constants for [MessageSearchAuthorType].
const (
	// MessageSearchAuthorTypeUser returns messages sent by user accounts.
	MessageSearchAuthorTypeUser MessageSearchAuthorType = "user"
	// MessageSearchAuthorTypeBot returns messages sent by bot accounts.
	MessageSearchAuthorTypeBot MessageSearchAuthorType = "bot"
	// MessageSearchAuthorTypeWebhook returns messages sent by webhooks.
	MessageSearchAuthorTypeWebhook MessageSearchAuthorType = "webhook"

	// Negated types, results will not include messages from these author types.

	// MessageSearchAuthorTypeNotUser excludes messages sent by user accounts.
	MessageSearchAuthorTypeNotUser MessageSearchAuthorType = "-" + MessageSearchAuthorTypeUser
	// MessageSearchAuthorTypeNotBot excludes messages sent by bot accounts.
	MessageSearchAuthorTypeNotBot MessageSearchAuthorType = "-" + MessageSearchAuthorTypeBot
	// MessageSearchAuthorTypeNotWebhook excludes messages sent by webhooks.
	MessageSearchAuthorTypeNotWebhook MessageSearchAuthorType = "-" + MessageSearchAuthorTypeWebhook
)

// MessageSearchHasType filters messages by whether they contain a specific type of content.
// All types can be negated, which means results will not include messages that match the type.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-search-has-types
type MessageSearchHasType string

// Constants for [MessageSearchHasType].
const (
	// MessageSearchHasTypeImage returns messages that have an image.
	MessageSearchHasTypeImage MessageSearchHasType = "image"
	// MessageSearchHasTypeSound returns messages that have a sound attachment.
	MessageSearchHasTypeSound MessageSearchHasType = "sound"
	// MessageSearchHasTypeVideo returns messages that have a video.
	MessageSearchHasTypeVideo MessageSearchHasType = "video"
	// MessageSearchHasTypeFile returns messages that have an attachment.
	MessageSearchHasTypeFile MessageSearchHasType = "file"
	// MessageSearchHasTypeSticker returns messages that have a sent sticker.
	MessageSearchHasTypeSticker MessageSearchHasType = "sticker"
	// MessageSearchHasTypeEmbed returns messages that have an embed.
	MessageSearchHasTypeEmbed MessageSearchHasType = "embed"
	// MessageSearchHasTypeLink returns messages that have a link.
	MessageSearchHasTypeLink MessageSearchHasType = "link"
	// MessageSearchHasTypePoll returns messages that have a poll.
	MessageSearchHasTypePoll MessageSearchHasType = "poll"
	// MessageSearchHasTypeSnapshot returns messages that have a forwarded message.
	MessageSearchHasTypeSnapshot MessageSearchHasType = "snapshot"

	// Negated types, results will not include messages that have these content types.

	// MessageSearchHasTypeNotImage excludes messages that have an image.
	MessageSearchHasTypeNotImage MessageSearchHasType = "-" + MessageSearchHasTypeImage
	// MessageSearchHasTypeNotSound excludes messages that have a sound attachment.
	MessageSearchHasTypeNotSound MessageSearchHasType = "-" + MessageSearchHasTypeSound
	// MessageSearchHasTypeNotVideo excludes messages that have a video.
	MessageSearchHasTypeNotVideo MessageSearchHasType = "-" + MessageSearchHasTypeVideo
	// MessageSearchHasTypeNotFile excludes messages that have an attachment.
	MessageSearchHasTypeNotFile MessageSearchHasType = "-" + MessageSearchHasTypeFile
	// MessageSearchHasTypeNotSticker excludes messages that have a sent sticker.
	MessageSearchHasTypeNotSticker MessageSearchHasType = "-" + MessageSearchHasTypeSticker
	// MessageSearchHasTypeNotEmbed excludes messages that have an embed.
	MessageSearchHasTypeNotEmbed MessageSearchHasType = "-" + MessageSearchHasTypeEmbed
	// MessageSearchHasTypeNotLink excludes messages that have a link.
	MessageSearchHasTypeNotLink MessageSearchHasType = "-" + MessageSearchHasTypeLink
	// MessageSearchHasTypeNotPoll excludes messages that have a poll.
	MessageSearchHasTypeNotPoll MessageSearchHasType = "-" + MessageSearchHasTypePoll
	// MessageSearchHasTypeNotSnapshot excludes messages that have a forwarded message.
	MessageSearchHasTypeNotSnapshot MessageSearchHasType = "-" + MessageSearchHasTypeSnapshot
)

// MessageSearchEmbedType filters messages by the type of embed they contain.
// These do not correspond 1:1 to actual embed types and encompass a wider range of actual types.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-search-embed-types
type MessageSearchEmbedType string

// Constants for [MessageSearchEmbedType].
const (
	// MessageSearchEmbedTypeImage returns messages that have an image embed.
	MessageSearchEmbedTypeImage MessageSearchEmbedType = "image"
	// MessageSearchEmbedTypeVideo returns messages that have a video embed.
	MessageSearchEmbedTypeVideo MessageSearchEmbedType = "video"
	// MessageSearchEmbedTypeGif returns messages that have a gifv embed.
	MessageSearchEmbedTypeGif MessageSearchEmbedType = "gif"
	// MessageSearchEmbedTypeSound returns messages that have a sound embed.
	MessageSearchEmbedTypeSound MessageSearchEmbedType = "sound"
	// MessageSearchEmbedTypeArticle returns messages that have an article embed.
	MessageSearchEmbedTypeArticle MessageSearchEmbedType = "article"
)

// MessageSearchSortBy is the sorting algorithm to use for search results.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-search-sort-modes
type MessageSearchSortBy string

// Constants for [MessageSearchSortBy].
const (
	// MessageSearchSortByTimestamp sorts by the message creation time (default).
	MessageSearchSortByTimestamp MessageSearchSortBy = "timestamp"
	// MessageSearchSortByRelevance sorts by the relevance of the message to the search query.
	MessageSearchSortByRelevance MessageSearchSortBy = "relevance"
)

// MessageSearchSortOrder is the direction to sort search results.
// Sort order is not respected when sorting by relevance ([MessageSearchSortByRelevance]).
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-query-string-params
type MessageSearchSortOrder string

// Constants for [MessageSearchSortOrder].
const (
	// MessageSearchSortOrderAsc sorts in ascending order.
	MessageSearchSortOrderAsc MessageSearchSortOrder = "asc"
	// MessageSearchSortOrderDesc sorts in descending order (default).
	MessageSearchSortOrderDesc MessageSearchSortOrder = "desc"
)

// GuildMessagesSearch holds the query parameters for searching guild messages.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-query-string-params
type GuildMessagesSearch struct {
	// Limit is the max number of messages to return (min 1, max 25, default 25).
	Limit int
	// Offset is the number to offset the returned messages by (max 9975).
	Offset int
	// MaxID filters messages before this message ID.
	MaxID snowflake.ID
	// MinID filters messages after this message ID.
	MinID snowflake.ID
	// Slop is the max number of words to skip between matching tokens in the search Content (max 100, default 2).
	Slop int
	// Content filters messages by content (max 1024 characters).
	Content string
	// ChannelIDs filters messages by these channel IDs (max 500).
	ChannelIDs []snowflake.ID
	// AuthorTypes filters messages by [MessageSearchAuthorType].
	AuthorTypes []MessageSearchAuthorType
	// AuthorIDs filters messages by these author IDs (max 100).
	AuthorIDs []snowflake.ID
	// Mentions filters messages that mention these user IDs (max 100).
	Mentions []snowflake.ID
	// MentionsRoleIDs filters messages that mention these role IDs (max 100).
	MentionsRoleIDs []snowflake.ID
	// MentionEveryone filters messages that do or do not mention @everyone.
	MentionEveryone *bool
	// RepliedToUserIDs filters messages that reply to these user IDs (max 100).
	RepliedToUserIDs []snowflake.ID
	// RepliedToMessageIDs filters messages that reply to these message IDs (max 100).
	RepliedToMessageIDs []snowflake.ID
	// Pinned filters messages by whether they are pinned.
	Pinned *bool
	// Has filters messages by whether they contain specific content types ([MessageSearchHasType]).
	Has []MessageSearchHasType
	// EmbedTypes filters messages by [MessageSearchEmbedType].
	EmbedTypes []MessageSearchEmbedType
	// EmbedProviders filters messages by embed provider (case-sensitive, e.g. "Tenor") (max 256 characters, max 100).
	EmbedProviders []string
	// LinkHostnames filters messages by link hostname (e.g. "discordapp.com") (max 256 characters, max 100).
	LinkHostnames []string
	// AttachmentFilenames filters messages by attachment filename (max 1024 characters, max 100).
	AttachmentFilenames []string
	// AttachmentExtensions filters messages by attachment extension (e.g. "txt") (max 256 characters, max 100).
	AttachmentExtensions []string
	// SortBy is the sorting algorithm ([MessageSearchSortBy]) to use.
	SortBy MessageSearchSortBy
	// SortOrder is the direction to sort ([MessageSearchSortOrder]; "asc" or "desc", default "desc").
	SortOrder MessageSearchSortOrder
	// IncludeNSFW controls whether to include results from age-restricted channels (default false).
	IncludeNSFW *bool
}

// ToQueryValues converts the [GuildMessagesSearch] into [QueryValues] for use in HTTP requests.
func (s GuildMessagesSearch) ToQueryValues() QueryValues {
	q := QueryValues{}
	if s.Limit != 0 {
		q["limit"] = s.Limit
	}
	if s.Offset != 0 {
		q["offset"] = s.Offset
	}
	if s.MaxID != 0 {
		q["max_id"] = s.MaxID
	}
	if s.MinID != 0 {
		q["min_id"] = s.MinID
	}
	if s.Slop != 0 {
		q["slop"] = s.Slop
	}
	if s.Content != "" {
		q["content"] = s.Content
	}
	if len(s.ChannelIDs) > 0 {
		q["channel_id"] = slicehelper.JoinSnowflakes(s.ChannelIDs)
	}
	if len(s.AuthorTypes) > 0 {
		q["author_type"] = slicehelper.JoinStrings(s.AuthorTypes)
	}
	if len(s.AuthorIDs) > 0 {
		q["author_id"] = slicehelper.JoinSnowflakes(s.AuthorIDs)
	}
	if len(s.Mentions) > 0 {
		q["mentions"] = slicehelper.JoinSnowflakes(s.Mentions)
	}
	if len(s.MentionsRoleIDs) > 0 {
		q["mentions_role_id"] = slicehelper.JoinSnowflakes(s.MentionsRoleIDs)
	}
	if s.MentionEveryone != nil {
		q["mention_everyone"] = *s.MentionEveryone
	}
	if len(s.RepliedToUserIDs) > 0 {
		q["replied_to_user_id"] = slicehelper.JoinSnowflakes(s.RepliedToUserIDs)
	}
	if len(s.RepliedToMessageIDs) > 0 {
		q["replied_to_message_id"] = slicehelper.JoinSnowflakes(s.RepliedToMessageIDs)
	}
	if s.Pinned != nil {
		q["pinned"] = *s.Pinned
	}
	if len(s.Has) > 0 {
		q["has"] = slicehelper.JoinStrings(s.Has)
	}
	if len(s.EmbedTypes) > 0 {
		q["embed_type"] = slicehelper.JoinStrings(s.EmbedTypes)
	}
	if len(s.EmbedProviders) > 0 {
		q["embed_provider"] = slicehelper.JoinStrings(s.EmbedProviders)
	}
	if len(s.LinkHostnames) > 0 {
		q["link_hostname"] = slicehelper.JoinStrings(s.LinkHostnames)
	}
	if len(s.AttachmentFilenames) > 0 {
		q["attachment_filename"] = slicehelper.JoinStrings(s.AttachmentFilenames)
	}
	if len(s.AttachmentExtensions) > 0 {
		q["attachment_extension"] = slicehelper.JoinStrings(s.AttachmentExtensions)
	}
	if s.SortBy != "" {
		q["sort_by"] = s.SortBy
	}
	if s.SortOrder != "" {
		q["sort_order"] = s.SortOrder
	}
	if s.IncludeNSFW != nil {
		q["include_nsfw"] = *s.IncludeNSFW
	}
	return q
}

// GuildMessageSearchIndexing is returned with HTTP status code 202 when the guild index is not yet available.
// You should retry the request after the timeframe specified in [GuildMessageSearchIndexing.RetryAfter], or after a short delay if it is 0.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages
type GuildMessageSearchIndexing struct {
	// Message is the description of the indexing status.
	Message string `json:"message"`
	// Code is the Discord JSON error code (110000 for index not yet available).
	Code int `json:"code"`
	// DocumentsIndexed is the number of documents indexed so far.
	DocumentsIndexed int `json:"documents_indexed"`
	// RetryAfter is the number of seconds to wait before retrying.
	RetryAfter int `json:"retry_after"`
}

// GuildMessagesSearchResult is a list of messages without the [Message.Reactions] field that match a search query in the guild.
//
// See: https://discord.com/developers/docs/resources/message#search-guild-messages-response-body
type GuildMessagesSearchResult struct {
	// GuildMessageSearchIndexing is populated when the guild index is not yet available (HTTP 202).
	GuildMessageSearchIndexing
	// DoingDeepHistoricalIndex indicates whether the guild is undergoing a deep historical indexing operation.
	DoingDeepHistoricalIndex bool `json:"doing_deep_historical_index"`
	// DocumentsIndexed is the number of documents indexed during the current index operation, if any.
	DocumentsIndexed int `json:"documents_indexed,omitempty"`
	// TotalResults is the total number of results that match the query.
	// May not be accurate when messages are actively being created or deleted.
	TotalResults int `json:"total_results"`
	// Messages is the flat list of [Message] values matching the query.
	// The API omits the Reactions field on each message. Discord returns a nested array which disgo flattens.
	Messages []Message `json:"-"`
	// Threads contains the threads ([GuildThread] values) that contain the returned messages.
	Threads []GuildThread `json:"threads,omitempty"`
	// Members contains [ThreadMember] values for each returned thread the current user has joined.
	Members []ThreadMember `json:"members,omitempty"`
}

// UnmarshalJSON implements [json.Unmarshaler]. It flattens the nested messages array returned by Discord into [GuildMessagesSearchResult.Messages].
func (r *GuildMessagesSearchResult) UnmarshalJSON(data []byte) error {
	type guildMessagesSearchResult GuildMessagesSearchResult
	var v struct {
		Messages [][]Message `json:"messages"`
		guildMessagesSearchResult
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*r = GuildMessagesSearchResult(v.guildMessagesSearchResult)
	for _, inner := range v.Messages {
		r.Messages = append(r.Messages, inner...)
	}
	return nil
}

// MarshalJSON implements [json.Marshaler]. It wraps each message in its own array to match Discord's nested messages format.
func (r GuildMessagesSearchResult) MarshalJSON() ([]byte, error) {
	type guildMessagesSearchResult GuildMessagesSearchResult
	nested := make([][]Message, len(r.Messages))
	for i, msg := range r.Messages {
		nested[i] = []Message{msg}
	}
	return json.Marshal(struct {
		Messages [][]Message `json:"messages"`
		guildMessagesSearchResult
	}{
		Messages:                  nested,
		guildMessagesSearchResult: guildMessagesSearchResult(r),
	})
}
