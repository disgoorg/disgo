package discord

import (
	"bytes"
	"encoding/csv"
	"errors"
	"mime/multipart"
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// InviteTargetType is the type of target for a voice channel [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-invite-target-types
type InviteTargetType int

// Constants for [InviteTargetType].
const (
	InviteTargetTypeStream InviteTargetType = iota + 1
	InviteTargetTypeEmbeddedApplication
	InviteTargetTypeRoleSubscriptionsPurchase
)

// Invite represents a code that when used, adds a [User] to a [Guild] or group DM channel.
//
// See: https://discord.com/developers/docs/resources/invite#invite-object
type Invite struct {
	// Type is the [InviteType] of the invite.
	Type InviteType `json:"type"`
	// Code is the invite code (unique ID).
	Code string `json:"code"`
	// Guild is the guild this invite is for, as an [InviteGuild].
	Guild *InviteGuild `json:"guild"`
	// Channel is the channel this invite is for, as an [InviteChannel].
	Channel *InviteChannel `json:"channel"`
	// Inviter is the [User] who created the invite.
	Inviter *User `json:"inviter"`
	// TargetUser is the [User] whose stream to display for this voice channel stream invite.
	TargetUser *User `json:"target_user"`
	// TargetType is the [InviteTargetType] for this voice channel invite.
	TargetType InviteTargetType `json:"target_type"`
	// TargetApplication is the embedded [PartialApplication] to open for this voice channel embedded application invite.
	TargetApplication *PartialApplication `json:"target_application"`
	// ApproximatePresenceCount is the approximate count of online members, returned when fetching the invite with with_counts set to true.
	ApproximatePresenceCount int `json:"approximate_presence_count"`
	// ApproximateMemberCount is the approximate count of total members, returned when fetching the invite with with_counts set to true.
	ApproximateMemberCount int `json:"approximate_member_count"`
	// ExpiresAt is the expiration date of this invite.
	ExpiresAt *time.Time `json:"expires_at"`
	// GuildScheduledEvent is the [GuildScheduledEvent] data, only included if a valid guild scheduled event id was requested.
	GuildScheduledEvent *GuildScheduledEvent `json:"guild_scheduled_event"`
	// Flags are the guild [InviteFlags] for guild invites.
	Flags InviteFlags `json:"flags"`
	// Roles are the roles ([InviteRole]) assigned to the user upon accepting the invite.
	Roles []InviteRole `json:"roles"`
}

// URL returns the invite URL of the [Invite].
func (i Invite) URL() string {
	return InviteURL(i.Code)
}

// InviteType is the type of an [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-invite-types
type InviteType int

const (
	// InviteTypeGuild is an invite to a [Guild].
	InviteTypeGuild InviteType = iota
	// InviteTypeGroupDM is an invite to a group DM channel.
	InviteTypeGroupDM
	// InviteTypeFriend is a friend invite.
	InviteTypeFriend
)

// InviteFlags are the guild invite flags of an [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-guild-invite-flags
type InviteFlags int

const (
	// InviteFlagIsGuestInvite means this invite is a guest invite for a voice channel.
	InviteFlagIsGuestInvite InviteFlags = 1 << iota
	// InviteFlagsNone means no flags are set.
	InviteFlagsNone InviteFlags = 0
)

// ExtendedInvite is an [Invite] including its invite metadata.
//
// See: https://discord.com/developers/docs/resources/invite#invite-metadata-object
type ExtendedInvite struct {
	Invite
	// Uses is the number of times this invite has been used.
	Uses int `json:"uses"`
	// MaxUses is the max number of times this invite can be used.
	MaxUses int `json:"max_uses"`
	// MaxAge is the duration (in seconds) after which the invite expires.
	MaxAge int `json:"max_age"`
	// Temporary is whether this invite only grants temporary membership.
	Temporary bool `json:"temporary"`
	// CreatedAt is when this invite was created.
	CreatedAt time.Time `json:"created_at"`
}

// PartialInvite is the partial invite returned for a guild's vanity URL.
//
// See: https://discord.com/developers/docs/resources/guild#get-guild-vanity-url
type PartialInvite struct {
	// Code is the vanity invite code, or nil if a vanity url for the guild is not set.
	Code *string `json:"code"`
	// Uses is the number of times this invite has been used.
	Uses int `json:"uses"`
}

// InviteChannel is the partial channel an [Invite] is for.
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-invite-structure
type InviteChannel struct {
	// ID is the id of this channel.
	ID snowflake.ID `json:"id"`
	// Type is the [ChannelType] of the channel.
	Type ChannelType `json:"type"`
	// Name is the name of the channel.
	Name string `json:"name"`
	// Icon is the icon hash of the group DM.
	Icon *string `json:"icon,omitempty"`
}

// IconURL returns the Icon URL of this channel.
// This will be nil for every [ChannelType] except [ChannelTypeGroupDM].
func (c InviteChannel) IconURL(opts ...CDNOpt) *string {
	if c.Icon == nil {
		return nil
	}
	url := formatAssetURL(ChannelIcon, opts, c.ID, *c.Icon)
	return &url
}

// InviteRole is a partial [Role] assigned to the user upon accepting an [Invite].
// It only contains the id, name, position, color, colors, icon and unicode_emoji fields.
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-invite-structure
type InviteRole struct {
	// ID is the role id.
	ID snowflake.ID `json:"id"`
	// Name is the role name.
	Name string `json:"name"`
	// Color is the integer representation of the hexadecimal color code.
	// It is deprecated by Discord, using [RoleColors] is recommended.
	Color int `json:"color"`
	// RoleColors are the role's colors.
	RoleColors RoleColors `json:"colors"`
	// Position is the position of this role (roles with the same position are sorted by id).
	Position int `json:"position"`
	// Icon is the role icon hash.
	Icon *string `json:"icon"`
	// Emoji is the role unicode emoji.
	Emoji *string `json:"unicode_emoji"`
}

// String returns the role mention of the [InviteRole].
func (r InviteRole) String() string {
	return RoleMention(r.ID)
}

// Mention returns the role mention of the [InviteRole].
func (r InviteRole) Mention() string {
	return r.String()
}

// IconURL returns the role icon URL if set or nil.
func (r InviteRole) IconURL(opts ...CDNOpt) *string {
	if r.Icon == nil {
		return nil
	}
	url := formatAssetURL(RoleIcon, opts, r.ID, *r.Icon)
	return &url
}

// CreatedAt returns the creation time of the [InviteRole], derived from its ID.
func (r InviteRole) CreatedAt() time.Time {
	return r.ID.Time()
}

// InviteGuild is the partial guild an [Invite] is for.
//
// See: https://discord.com/developers/docs/resources/invite#invite-object-invite-structure
type InviteGuild struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Name is the guild name.
	Name string `json:"name"`
	// Splash is the splash hash.
	Splash *string `json:"splash"`
	// Banner is the banner hash.
	Banner *string `json:"banner"`
	// Description is the description of the guild.
	Description *string `json:"description"`
	// Icon is the icon hash.
	Icon *string `json:"icon"`
	// Features are the enabled [GuildFeature] values of the guild.
	Features []GuildFeature `json:"features"`
	// VerificationLevel is the verification level required for the guild.
	VerificationLevel VerificationLevel `json:"verification_level"`
	// VanityURLCode is the vanity url code for the guild.
	VanityURLCode *string `json:"vanity_url_code"`
	// NSFWLevel is the guild age-restriction level.
	NSFWLevel NSFWLevel `json:"nsfw_level"`
	// PremiumSubscriptionCount is the number of boosts this guild currently has.
	PremiumSubscriptionCount int `json:"premium_subscription_count"`
}

// IconURL returns the guild icon URL if set or nil.
func (g InviteGuild) IconURL(opts ...CDNOpt) *string {
	if g.Icon == nil {
		return nil
	}
	url := formatAssetURL(GuildIcon, opts, g.ID, *g.Icon)
	return &url
}

// SplashURL returns the guild splash URL if set or nil.
func (g InviteGuild) SplashURL(opts ...CDNOpt) *string {
	if g.Splash == nil {
		return nil
	}
	url := formatAssetURL(GuildSplash, opts, g.ID, *g.Splash)
	return &url
}

// InviteCreate is the data used to create an [Invite] for a channel.
//
// See: https://discord.com/developers/docs/resources/channel#create-channel-invite
type InviteCreate struct {
	// MaxAge is the duration of the invite in seconds before expiry, or 0 for never. Between 0 and 604800 (7 days), defaults to 86400 (24 hours).
	MaxAge *int `json:"max_age,omitempty"`
	// MaxUses is the max number of uses or 0 for unlimited. Between 0 and 100, defaults to 0.
	MaxUses *int `json:"max_uses,omitempty"`
	// Temporary is whether this invite only grants temporary membership.
	Temporary bool `json:"temporary,omitempty"`
	// Unique is whether to not try to reuse a similar invite (useful for creating many unique one time use invites).
	Unique bool `json:"unique,omitempty"`
	// TargetType is the [InviteTargetType] for this voice channel invite.
	TargetType InviteTargetType `json:"target_type,omitempty"`
	// TargetUserID is the id of the [User] whose stream to display for this invite, required if TargetType is [InviteTargetTypeStream].
	// The user must be streaming in the channel.
	TargetUserID snowflake.ID `json:"target_user_id,omitempty"`
	// TargetApplicationID is the id of the embedded application to open for this invite, required if TargetType is [InviteTargetTypeEmbeddedApplication].
	// The application must have the [ApplicationFlagEmbedded] flag.
	TargetApplicationID snowflake.ID `json:"target_application_id,omitempty"`
	// TargetUsersFile are the users able to see and accept this invite, uploaded as a target_users_file CSV.
	// Mutually exclusive with [InviteCreate.TargetUserIDs].
	TargetUsersFile []snowflake.ID `json:"-"`
	// TargetUserIDs are the users able to see and accept this invite (max 1000), sent as the JSON
	// target_user_ids field. Mutually exclusive with [InviteCreate.TargetUsersFile].
	TargetUserIDs []snowflake.ID `json:"target_user_ids,omitempty"`
	// RoleIDs are the IDs of the [Role] objects in the guild given to the users that accept this invite.
	// Requires the [PermissionManageRoles] permission and cannot assign roles with higher permissions than the sender.
	RoleIDs []snowflake.ID `json:"role_ids,omitempty"`
}

// ToBody returns the [InviteCreate] ready for body.
func (i InviteCreate) ToBody() (any, error) {
	if len(i.TargetUsersFile) > 0 && len(i.TargetUserIDs) > 0 {
		return nil, errors.New("TargetUsersFile and TargetUserIDs are mutually exclusive, only one can be sent")
	}
	if len(i.TargetUsersFile) > 0 {
		return payloadWithTargetUserIDs(i, i.TargetUsersFile)
	}
	return i, nil
}

// InviteTargetUsersUpdate are the IDs of the users able to accept an [Invite], uploaded as a target_users_file CSV.
//
// See: https://discord.com/developers/docs/resources/invite#update-target-users
type InviteTargetUsersUpdate []snowflake.ID

// ToBody returns the [InviteTargetUsersUpdate] ready for body.
func (i InviteTargetUsersUpdate) ToBody() (any, error) {
	return payloadWithTargetUserIDs(nil, i)
}

// InviteTargetUsersBulk is used to bulk add or remove target users from an [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#bulk-add-target-users
type InviteTargetUsersBulk struct {
	// UserIDs are the IDs of users to add or remove, max of 1000 users.
	UserIDs []snowflake.ID `json:"user_ids"`
}

func payloadWithTargetUserIDs(v any, targetUsersIDs []snowflake.ID) (*MultipartBuffer, error) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	defer func() {
		_ = writer.Close()
	}()

	if v != nil {
		payload, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}

		part, err := writer.CreatePart(partHeader(`form-data; name="payload_json"`, "application/json"))
		if err != nil {
			return nil, err
		}

		if _, err = part.Write(payload); err != nil {
			return nil, err
		}
	}

	part, err := writer.CreatePart(partHeader(`form-data; name="target_users_file"; filename="users.csv"`, "text/csv"))
	if err != nil {
		return nil, err
	}

	csvWriter := csv.NewWriter(part)
	defer csvWriter.Flush()

	if err := csvWriter.Write([]string{"Users"}); err != nil {
		return nil, err
	}

	for _, userID := range targetUsersIDs {
		if err := csvWriter.Write([]string{userID.String()}); err != nil {
			return nil, err
		}
	}

	return &MultipartBuffer{
		Buffer:      buffer,
		ContentType: writer.FormDataContentType(),
	}, nil
}

// TargetUsersJobStatus is the status of the asynchronous job processing the target users of an [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#get-target-users-job-status
type TargetUsersJobStatus struct {
	// Status is the [TargetUsersJobStatusCode] of the job.
	Status TargetUsersJobStatusCode `json:"status"`
	// TotalUsers is the total number of users to process.
	TotalUsers int `json:"total_users"`
	// ProcessedUsers is the number of users processed so far.
	ProcessedUsers int `json:"processed_users"`
	// CreatedAt is when the job was created.
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt is when the job was completed.
	CompletedAt *time.Time `json:"completed_at"`
	// ErrorMessage contains more details if the job has failed.
	ErrorMessage *string `json:"error_message"`
}

// TargetUsersJobStatusCode indicates the status of creating or updating target users of an [Invite].
//
// See: https://discord.com/developers/docs/resources/invite#get-target-users-job-status-status-codes
type TargetUsersJobStatusCode int

// All [TargetUsersJobStatusCode] values.
const (
	// TargetUsersJobStatusCodeUnspecified is the default value.
	TargetUsersJobStatusCodeUnspecified TargetUsersJobStatusCode = iota
	// TargetUsersJobStatusCodeProcessing means the job is still being processed.
	TargetUsersJobStatusCodeProcessing
	// TargetUsersJobStatusCodeCompleted means the job has been completed successfully.
	TargetUsersJobStatusCodeCompleted
	// TargetUsersJobStatusCodeFailed means the job has failed, see [TargetUsersJobStatus.ErrorMessage] for more details.
	TargetUsersJobStatusCodeFailed
)
