package discord

import (
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

var _ Mentionable = (*Member)(nil)

// Member represents a guild member's information.
//
// See: https://discord.com/developers/docs/resources/guild#guild-member-object
type Member struct {
	// User is the [User] this guild member represents.
	User User `json:"user"`
	// Nick is this user's guild nickname.
	Nick *string `json:"nick"`
	// Avatar is the member's guild avatar hash.
	Avatar *string `json:"avatar"`
	// Banner is the member's guild banner hash.
	Banner *string `json:"banner"`
	// RoleIDs is an array of [Role] ids.
	RoleIDs []snowflake.ID `json:"roles,omitempty"`
	// JoinedAt is when the user joined the guild.
	// Members retrieved from [github.com/disgoorg/disgo/gateway.EventTypeVoiceStateUpdate] events have this set to nil if they were invited as a guest.
	JoinedAt *time.Time `json:"joined_at"`
	// PremiumSince is when the user started boosting the guild.
	PremiumSince *time.Time `json:"premium_since,omitempty"`
	// Deaf is whether the user is deafened in voice channels.
	Deaf bool `json:"deaf,omitempty"`
	// Mute is whether the user is muted in voice channels.
	Mute bool `json:"mute,omitempty"`
	// Flags are the guild [MemberFlags] represented as a bit set, defaults to 0.
	Flags MemberFlags `json:"flags"`
	// Pending is whether the user has not yet passed the guild's Membership Screening requirements.
	Pending bool `json:"pending"`
	// CommunicationDisabledUntil is when the user's timeout will expire and the user will be able to communicate in the guild again,
	// nil or a time in the past if the user is not timed out.
	CommunicationDisabledUntil *time.Time `json:"communication_disabled_until"`
	// AvatarDecorationData is the [AvatarDecorationData] for the member's guild avatar decoration.
	AvatarDecorationData *AvatarDecorationData `json:"avatar_decoration_data"`
	// Collectibles is the data for the member's [Collectibles].
	Collectibles *Collectibles `json:"collectibles"`

	// GuildID is the id of the [Guild] this member belongs to.
	// It is not present everywhere in the API and often populated by disgo.
	GuildID snowflake.ID `json:"guild_id"`
}

// String returns a mention of the [User].
func (m Member) String() string {
	return m.User.String()
}

// Mention returns a mention of the [User].
func (m Member) Mention() string {
	return m.String()
}

// EffectiveName returns the nickname of the member if set, falling back to [User.EffectiveName].
func (m Member) EffectiveName() string {
	if m.Nick != nil {
		return *m.Nick
	}
	return m.User.EffectiveName()
}

// EffectiveAvatarURL returns the guild-specific avatar URL of the user if set, falling back to [User.EffectiveAvatarURL].
func (m Member) EffectiveAvatarURL(opts ...CDNOpt) string {
	if m.Avatar == nil {
		return m.User.EffectiveAvatarURL(opts...)
	}
	return formatAssetURL(MemberAvatar, opts, m.GuildID, m.User.ID, *m.Avatar)
}

// AvatarURL returns the guild-specific avatar URL of the user if set or nil.
func (m Member) AvatarURL(opts ...CDNOpt) *string {
	if m.Avatar == nil {
		return nil
	}
	url := formatAssetURL(MemberAvatar, opts, m.GuildID, m.User.ID, *m.Avatar)
	return &url
}

// EffectiveBannerURL returns the guild-specific banner URL of the user if set, falling back to [User.BannerURL].
func (m Member) EffectiveBannerURL(opts ...CDNOpt) string {
	if m.Banner == nil {
		if banner := m.User.BannerURL(opts...); banner != nil {
			return *banner
		}
		return ""
	}
	return formatAssetURL(MemberBanner, opts, m.GuildID, m.User.ID, *m.Banner)
}

// BannerURL returns the guild-specific banner URL of the user if set or nil.
func (m Member) BannerURL(opts ...CDNOpt) *string {
	if m.Banner == nil {
		return nil
	}
	url := formatAssetURL(MemberBanner, opts, m.GuildID, m.User.ID, *m.Banner)
	return &url
}

// AvatarDecorationURL returns the avatar decoration URL if set or nil.
func (m Member) AvatarDecorationURL(opts ...CDNOpt) *string {
	if m.AvatarDecorationData == nil {
		return nil
	}
	url := formatAssetURL(AvatarDecoration, opts, m.AvatarDecorationData.Asset)
	return &url
}

// CollectiblesNameplateURL returns the nameplate asset URL if set or nil.
func (m Member) CollectiblesNameplateURL(opts ...CDNOpt) *string {
	if m.Collectibles == nil || m.Collectibles.Nameplate == nil {
		return nil
	}
	url := formatAssetURL(NameplateAsset, opts, m.Collectibles.Nameplate.Asset)
	return &url
}

// EffectiveCollectiblesNameplateURL returns the guild-specific nameplate URL if set, falling back to the user-level nameplate URL from [User.CollectiblesNameplateURL].
func (m Member) EffectiveCollectiblesNameplateURL(opts ...CDNOpt) *string {
	if url := m.CollectiblesNameplateURL(opts...); url != nil {
		return url
	}
	return m.User.CollectiblesNameplateURL(opts...)
}

// CreatedAt returns the creation time of the member's [User], derived from the user's ID.
func (m Member) CreatedAt() time.Time {
	return m.User.CreatedAt()
}

// MemberAdd is used to add a [User] to a [Guild], provided you have a valid oauth2 access token for the user with the guilds.join scope.
//
// See: https://discord.com/developers/docs/resources/guild#add-guild-member
type MemberAdd struct {
	// AccessToken is an oauth2 access token granted with the guilds.join scope to the bot's application for the user you want to add to the guild.
	AccessToken string `json:"access_token"`
	// Nick is the value to set the user's nickname to. Requires the [PermissionManageNicknames] permission.
	Nick string `json:"nick,omitempty"`
	// Roles is an array of [Role] ids the member is assigned. Requires the [PermissionManageRoles] permission.
	Roles []snowflake.ID `json:"roles,omitempty"`
	// Mute is whether the user is muted in voice channels. Requires the [PermissionMuteMembers] permission.
	Mute bool `json:"mute,omitempty"`
	// Deaf is whether the user is deafened in voice channels. Requires the [PermissionDeafenMembers] permission.
	Deaf bool `json:"deaf,omitempty"`
}

// MemberUpdate is used to modify attributes of a guild [Member].
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-member
type MemberUpdate struct {
	// ChannelID is the id of the [Channel] to move the user to (if they are connected to voice). Requires the [PermissionMoveMembers] permission.
	ChannelID omit.Omit[*snowflake.ID] `json:"channel_id,omitzero"`
	// Nick is the value to set the user's nickname to. Requires the [PermissionManageNicknames] permission.
	Nick *string `json:"nick,omitempty"`
	// Roles is an array of [Role] ids the member is assigned. Requires the [PermissionManageRoles] permission.
	Roles *[]snowflake.ID `json:"roles,omitempty"`
	// Mute is whether the user is muted in voice channels. Will throw a 400 error if the user is not in a voice channel.
	// Requires the [PermissionMuteMembers] permission.
	Mute *bool `json:"mute,omitempty"`
	// Deaf is whether the user is deafened in voice channels. Will throw a 400 error if the user is not in a voice channel.
	// Requires the [PermissionDeafenMembers] permission.
	Deaf *bool `json:"deaf,omitempty"`
	// Flags are the guild [MemberFlags].
	// Requires the [PermissionManageGuild] or [PermissionManageRoles] or ([PermissionModerateMembers] and [PermissionKickMembers] and [PermissionBanMembers]) permission.
	Flags *MemberFlags `json:"flags,omitempty"`
	// CommunicationDisabledUntil is when the user's timeout will expire and the user will be able to communicate in the guild again
	// (up to 28 days in the future), set to null to remove the timeout. Will throw a 403 error if the user has the [PermissionAdministrator]
	// permission or is the owner of the guild. Requires the [PermissionModerateMembers] permission.
	CommunicationDisabledUntil omit.Omit[*time.Time] `json:"communication_disabled_until,omitzero"`
}

// CurrentMemberUpdate is used to modify the current [Member] in a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#modify-current-member
type CurrentMemberUpdate struct {
	// Nick is the value to set the user's nickname to. Requires the [PermissionChangeNickname] permission.
	Nick *string `json:"nick,omitempty"`
	// Banner is the banner image as an [Icon].
	Banner omit.Omit[*Icon] `json:"banner,omitzero"`
	// Avatar is the avatar image as an [Icon].
	Avatar omit.Omit[*Icon] `json:"avatar,omitzero"`
	// Bio is the guild member bio.
	Bio *string `json:"bio,omitempty"`
}

// MemberFlags are the guild member flags represented as a bit set.
//
// See: https://discord.com/developers/docs/resources/guild#guild-member-object-guild-member-flags
type MemberFlags int

const (
	// MemberFlagDidRejoin means the member has left and rejoined the guild.
	MemberFlagDidRejoin MemberFlags = 1 << iota
	// MemberFlagCompletedOnboarding means the member has completed onboarding.
	MemberFlagCompletedOnboarding
	// MemberFlagBypassesVerification means the member is exempt from guild verification requirements.
	MemberFlagBypassesVerification
	// MemberFlagStartedOnboarding means the member has started onboarding.
	MemberFlagStartedOnboarding
	// MemberFlagIsGuest means the member is a guest and can only access the voice channel they were invited to.
	MemberFlagIsGuest
	// MemberFlagStartedHomeActions means the member has started Server Guide new member actions.
	MemberFlagStartedHomeActions
	// MemberFlagCompletedHomeActions means the member has completed Server Guide new member actions.
	MemberFlagCompletedHomeActions
	// MemberFlagAutomodQuarantinedUsername means the member's username, display name, or nickname is blocked by AutoMod.
	MemberFlagAutomodQuarantinedUsername
	_
	// MemberFlagDMSettingsUpsellAcknowledged means the member has dismissed the DM settings upsell.
	MemberFlagDMSettingsUpsellAcknowledged
	// MemberFlagAutomodQuarantinedGuildTag means the member's guild tag is blocked by AutoMod.
	MemberFlagAutomodQuarantinedGuildTag
	// MemberFlagsNone is the zero value of [MemberFlags].
	MemberFlagsNone MemberFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f MemberFlags) Add(bits ...MemberFlags) MemberFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f MemberFlags) Remove(bits ...MemberFlags) MemberFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f MemberFlags) Has(bits ...MemberFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f MemberFlags) Missing(bits ...MemberFlags) bool {
	return flags.Missing(f, bits...)
}
