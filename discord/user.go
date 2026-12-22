package discord

import (
	"strconv"
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// UserFlags defines certain flags/badges a [User] can have.
//
// See: https://discord.com/developers/docs/resources/user#user-object-user-flags
type UserFlags int

// All [UserFlags].
const (
	// UserFlagDiscordEmployee is the STAFF flag (Discord Employee).
	UserFlagDiscordEmployee UserFlags = 1 << iota
	// UserFlagPartneredServerOwner is the PARTNER flag (Partnered Server Owner).
	UserFlagPartneredServerOwner
	// UserFlagHypeSquadEvents is the HYPESQUAD flag (HypeSquad Events Member).
	UserFlagHypeSquadEvents
	// UserFlagBugHunterLevel1 is the BUG_HUNTER_LEVEL_1 flag (Bug Hunter Level 1).
	UserFlagBugHunterLevel1
	_
	_
	// UserFlagHouseBravery is the HYPESQUAD_ONLINE_HOUSE_1 flag (House Bravery Member).
	UserFlagHouseBravery
	// UserFlagHouseBrilliance is the HYPESQUAD_ONLINE_HOUSE_2 flag (House Brilliance Member).
	UserFlagHouseBrilliance
	// UserFlagHouseBalance is the HYPESQUAD_ONLINE_HOUSE_3 flag (House Balance Member).
	UserFlagHouseBalance
	// UserFlagEarlySupporter is the PREMIUM_EARLY_SUPPORTER flag (Early Nitro Supporter).
	UserFlagEarlySupporter
	// UserFlagTeamUser is the TEAM_PSEUDO_USER flag, meaning the user is a team.
	UserFlagTeamUser
	_
	_
	_
	// UserFlagBugHunterLevel2 is the BUG_HUNTER_LEVEL_2 flag (Bug Hunter Level 2).
	UserFlagBugHunterLevel2
	_
	// UserFlagVerifiedBot is the VERIFIED_BOT flag (Verified Bot).
	UserFlagVerifiedBot
	// UserFlagEarlyVerifiedBotDeveloper is the VERIFIED_DEVELOPER flag (Early Verified Bot Developer).
	UserFlagEarlyVerifiedBotDeveloper
	// UserFlagDiscordCertifiedModerator is the CERTIFIED_MODERATOR flag (Moderator Programs Alumni).
	UserFlagDiscordCertifiedModerator
	// UserFlagBotHTTPInteractions is the BOT_HTTP_INTERACTIONS flag, meaning the bot uses only HTTP interactions and is shown in the online member list.
	UserFlagBotHTTPInteractions
	_
	_
	// UserFlagsNone is the zero value of [UserFlags].
	UserFlagsNone UserFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f UserFlags) Add(bits ...UserFlags) UserFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f UserFlags) Remove(bits ...UserFlags) UserFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f UserFlags) Has(bits ...UserFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f UserFlags) Missing(bits ...UserFlags) bool {
	return flags.Missing(f, bits...)
}

var _ Mentionable = (*User)(nil)

// User represents a Discord user.
//
// See: https://discord.com/developers/docs/resources/user#user-object
type User struct {
	// ID is the user's id.
	ID snowflake.ID `json:"id"`
	// Username is the user's username, not unique across the platform.
	Username string `json:"username"`
	// Discriminator is the user's Discord-tag.
	Discriminator string `json:"discriminator"`
	// GlobalName is the user's display name, if it is set.
	GlobalName *string `json:"global_name"`
	// Avatar is the user's avatar hash.
	Avatar *string `json:"avatar"`
	// Banner is the user's banner hash.
	Banner *string `json:"banner"`
	// AccentColor is the user's banner color encoded as an integer representation of hexadecimal color code.
	AccentColor *int `json:"accent_color"`
	// Bot is whether the user belongs to an OAuth2 [Application].
	Bot bool `json:"bot"`
	// System is whether the user is an Official Discord System user (part of the urgent message system).
	System bool `json:"system"`
	// PublicFlags are the public flags ([UserFlags]) on a user's account.
	PublicFlags UserFlags `json:"public_flags"`
	// AvatarDecorationData is the [AvatarDecorationData] for the user's avatar decoration.
	AvatarDecorationData *AvatarDecorationData `json:"avatar_decoration_data"`
	// Collectibles is the data for the user's [Collectibles].
	Collectibles *Collectibles `json:"collectibles"`
	// PrimaryGuild is the user's primary guild ([PrimaryGuild]).
	PrimaryGuild *PrimaryGuild `json:"primary_guild"`
}

func (User) isMentionableValue() {}

// String returns a mention of the user.
func (u User) String() string {
	return UserMention(u.ID)
}

// Mention returns a mention of the user.
func (u User) Mention() string {
	return u.String()
}

// Tag returns a formatted string of "Username#Discriminator", falling back to the username if discriminator is "0".
func (u User) Tag() string {
	return UserTag(u.Username, u.Discriminator)
}

// EffectiveName returns the global (display) name of the user if set, falling back to the username.
func (u User) EffectiveName() string {
	if u.GlobalName != nil {
		return *u.GlobalName
	}
	return u.Username
}

// EffectiveAvatarURL returns the avatar URL of the user if set, falling back to the default avatar URL ([User.DefaultAvatarURL]).
func (u User) EffectiveAvatarURL(opts ...CDNOpt) string {
	if u.Avatar == nil {
		return u.DefaultAvatarURL(opts...)
	}
	return formatAssetURL(UserAvatar, opts, u.ID, *u.Avatar)
}

// AvatarURL returns the avatar URL of the user if set or nil.
func (u User) AvatarURL(opts ...CDNOpt) *string {
	if u.Avatar == nil {
		return nil
	}
	url := formatAssetURL(UserAvatar, opts, u.ID, *u.Avatar)
	return &url
}

// DefaultAvatarURL calculates and returns the default avatar URL.
func (u User) DefaultAvatarURL(opts ...CDNOpt) string {
	discriminator, err := strconv.Atoi(u.Discriminator)
	if err != nil {
		return ""
	}
	index := discriminator % 5
	if index == 0 { // new username system
		index = int((u.ID >> 22) % 6)
	}
	return formatAssetURL(DefaultUserAvatar, opts, index)
}

// BannerURL returns the banner URL if set or nil.
func (u User) BannerURL(opts ...CDNOpt) *string {
	if u.Banner == nil {
		return nil
	}
	url := formatAssetURL(UserBanner, opts, u.ID, *u.Banner)
	return &url
}

// AvatarDecorationURL returns the avatar decoration URL if set or nil.
func (u User) AvatarDecorationURL(opts ...CDNOpt) *string {
	if u.AvatarDecorationData == nil {
		return nil
	}
	url := formatAssetURL(AvatarDecoration, opts, u.AvatarDecorationData.Asset)
	return &url
}

// CollectiblesNameplateURL returns the nameplate asset URL if set or nil.
func (u User) CollectiblesNameplateURL(opts ...CDNOpt) *string {
	if u.Collectibles == nil || u.Collectibles.Nameplate == nil {
		return nil
	}
	url := formatAssetURL(NameplateAsset, opts, u.Collectibles.Nameplate.Asset)
	return &url
}

// GuildTagURL returns the server tag badge URL if the user has a primary [Guild] ([User.PrimaryGuild]) or nil.
func (u User) GuildTagURL(opts ...CDNOpt) *string {
	if u.PrimaryGuild == nil {
		return nil
	}
	url := formatAssetURL(GuildTagBadge, opts, u.PrimaryGuild.IdentityGuildID, u.PrimaryGuild.Badge)
	return &url
}

// CreatedAt returns the creation time of the user, derived from its ID.
func (u User) CreatedAt() time.Time {
	return u.ID.Time()
}

// OAuth2User represents a full [User] returned by the oauth2 endpoints.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user
type OAuth2User struct {
	User

	// MfaEnabled is whether the user has two factor enabled on their account.
	// Requires [OAuth2ScopeIdentify].
	MfaEnabled bool `json:"mfa_enabled"`
	// Locale is the user's chosen language option ([Locale]).
	// Requires [OAuth2ScopeIdentify].
	Locale string `json:"locale"`
	// Flags are the flags ([UserFlags]) on a user's account.
	// Requires [OAuth2ScopeIdentify].
	Flags UserFlags `json:"flags"`

	// PremiumType is the type of Nitro subscription ([PremiumType]) on a user's account.
	// Requires [OAuth2ScopeIdentifyPremium].
	PremiumType PremiumType `json:"premium_type"`

	// Verified is whether the email on this account has been verified.
	// Requires [OAuth2ScopeEmail].
	Verified bool `json:"verified"`
	// Email is the user's email.
	// Requires [OAuth2ScopeEmail].
	Email string `json:"email"`
}

// PremiumType defines the different discord nitro tiers a [User] can have.
//
// See: https://discord.com/developers/docs/resources/user#user-object-premium-types
type PremiumType int

// All [PremiumType] values.
const (
	// PremiumTypeNone means the user has no Nitro subscription.
	PremiumTypeNone PremiumType = iota
	// PremiumTypeNitroClassic means the user has Nitro Classic.
	PremiumTypeNitroClassic
	// PremiumTypeNitro means the user has Nitro.
	PremiumTypeNitro
	// PremiumTypeNitroBasic means the user has Nitro Basic.
	PremiumTypeNitroBasic
)

// UserUpdate is the payload used to modify the requester's [User] account settings.
//
// See: https://discord.com/developers/docs/resources/user#modify-current-user
type UserUpdate struct {
	// Username is the user's username, if changed may cause the user's discriminator to be randomized.
	Username string `json:"username,omitzero"`
	// Avatar modifies the user's avatar ([Icon]), if passed.
	Avatar omit.Omit[*Icon] `json:"avatar,omitzero"`
	// Banner modifies the user's banner ([Icon]), if passed.
	Banner omit.Omit[*Icon] `json:"banner,omitzero"`
}

// ApplicationRoleConnection is the role connection object that an [Application] has attached to a [User].
//
// See: https://discord.com/developers/docs/resources/user#application-role-connection-object
type ApplicationRoleConnection struct {
	// PlatformName is the vanity name of the platform a bot has connected (max 50 characters).
	PlatformName *string `json:"platform_name"`
	// PlatformUsername is the username on the platform a bot has connected (max 100 characters).
	PlatformUsername *string `json:"platform_username"`
	// Metadata is an object mapping application role connection metadata keys ([ApplicationRoleConnectionMetadata]) to their string-ified value (max 100 characters)
	// for the user on the platform a bot has connected.
	Metadata map[string]string `json:"metadata"`
}

// ApplicationRoleConnectionUpdate is used to update the application role connection ([ApplicationRoleConnection]) for the [User].
//
// See: https://discord.com/developers/docs/resources/user#update-current-user-application-role-connection
type ApplicationRoleConnectionUpdate struct {
	// PlatformName is the vanity name of the platform a bot has connected (max 50 characters).
	PlatformName *string `json:"platform_name,omitzero"`
	// PlatformUsername is the username on the platform a bot has connected (max 100 characters).
	PlatformUsername *string `json:"platform_username,omitzero"`
	// Metadata is an object mapping application role connection metadata keys ([ApplicationRoleConnectionMetadata]) to their string-ified value (max 100 characters)
	// for the user on the platform a bot has connected.
	Metadata omit.Omit[map[string]string] `json:"metadata,omitzero"`
}

// AvatarDecorationData is the data for the [User]'s avatar decoration.
//
// See: https://discord.com/developers/docs/resources/user#avatar-decoration-data-object
type AvatarDecorationData struct {
	// Asset is the avatar decoration hash.
	Asset string `json:"asset"`
	// SkuID is the id of the avatar decoration's [SKU].
	SkuID snowflake.ID `json:"sku_id"`
}

// Collectibles are the collectibles the [User] has, excluding Avatar Decorations and Profile Effects.
//
// See: https://discord.com/developers/docs/resources/user#collectibles
type Collectibles struct {
	// Nameplate is the [Nameplate] data.
	Nameplate *Nameplate `json:"nameplate"`
}

// Nameplate is the nameplate the [User] has.
//
// See: https://discord.com/developers/docs/resources/user#nameplate
type Nameplate struct {
	// SkuID is the id of the nameplate [SKU].
	SkuID snowflake.ID `json:"sku_id"`
	// Asset is the path to the nameplate asset.
	Asset string `json:"asset"`
	// Label is the label of this nameplate. Currently unused.
	Label string `json:"label"`
	// Palette is the background color ([NameplatePalette]) of the nameplate.
	Palette NameplatePalette `json:"palette"`
}

// AssetURL returns the URL of the nameplate asset.
func (n Nameplate) AssetURL(opts ...CDNOpt) string {
	return formatAssetURL(NameplateAsset, opts, n.Asset)
}

// NameplatePalette is the background color of a [Nameplate].
//
// See: https://discord.com/developers/docs/resources/user#nameplate-nameplate-structure
type NameplatePalette string

const (
	// NameplatePaletteBerry is the berry nameplate background color.
	NameplatePaletteBerry NameplatePalette = "berry"
	// NameplatePaletteBubbleGum is the bubble_gum nameplate background color.
	NameplatePaletteBubbleGum NameplatePalette = "bubble_gum"
	// NameplatePaletteClover is the clover nameplate background color.
	NameplatePaletteClover NameplatePalette = "clover"
	// NameplatePaletteCobalt is the cobalt nameplate background color.
	NameplatePaletteCobalt NameplatePalette = "cobalt"
	// NameplatePaletteCrimson is the crimson nameplate background color.
	NameplatePaletteCrimson NameplatePalette = "crimson"
	// NameplatePaletteForest is the forest nameplate background color.
	NameplatePaletteForest NameplatePalette = "forest"
	// NameplatePaletteLemon is the lemon nameplate background color.
	NameplatePaletteLemon NameplatePalette = "lemon"
	// NameplatePaletteSky is the sky nameplate background color.
	NameplatePaletteSky NameplatePalette = "sky"
	// NameplatePaletteTeal is the teal nameplate background color.
	NameplatePaletteTeal NameplatePalette = "teal"
	// NameplatePaletteViolet is the violet nameplate background color.
	NameplatePaletteViolet NameplatePalette = "violet"
	// NameplatePaletteWhite is the white nameplate background color.
	NameplatePaletteWhite NameplatePalette = "white"
)

// PrimaryGuild is the [User]'s primary [Guild].
//
// See: https://discord.com/developers/docs/resources/user#user-object-user-primary-guild
type PrimaryGuild struct {
	// IdentityGuildID is the id of the user's primary [Guild].
	IdentityGuildID *snowflake.ID `json:"identity_guild_id"`
	// IdentityEnabled is whether the user is displaying the primary guild's server tag.
	// This can be nil if the system clears the identity, e.g. the server no longer supports tags.
	// This will be false if the user manually removes their tag.
	IdentityEnabled *bool `json:"identity_enabled"`
	// Tag is the text of the user's server tag. Limited to 4 characters.
	Tag *string `json:"tag"`
	// Badge is the server tag badge hash.
	Badge *string `json:"badge"`
}
