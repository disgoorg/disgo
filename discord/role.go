package discord

import (
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

var _ Mentionable = (*Role)(nil)

// Role represents a set of [Permissions] attached to a group of users.
// The @everyone role has the same ID as the [Guild] it belongs to.
//
// See: https://discord.com/developers/docs/topics/permissions#role-object
type Role struct {
	// ID is the role id.
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [Guild] this role belongs to.
	// It is not present in the API and populated by disgo.
	GuildID snowflake.ID `json:"guild_id,omitempty"`
	// Name is the role name.
	Name string `json:"name"`
	// Description is the role description. It is not documented by Discord.
	Description *string `json:"description,omitempty"`
	// Color is the integer representation of the hexadecimal color code.
	// It is deprecated by Discord, using [RoleColors] is recommended.
	Color int `json:"color"`
	// RoleColors are the role's colors.
	RoleColors RoleColors `json:"colors"`
	// Hoist is if this role is pinned in the user listing.
	Hoist bool `json:"hoist"`
	// Position is the position of this role (roles with the same position are sorted by id).
	Position int `json:"position"`
	// Permissions is the permission bit set.
	Permissions Permissions `json:"permissions"`
	// Managed is whether this role is managed by an [Integration].
	Managed bool `json:"managed"`
	// Icon is the role icon hash.
	Icon *string `json:"icon"`
	// Emoji is the role unicode emoji.
	Emoji *string `json:"unicode_emoji"`
	// Mentionable is whether this role is mentionable.
	Mentionable bool `json:"mentionable"`
	// Tags are the tags ([RoleTag]) this role has.
	Tags *RoleTag `json:"tags,omitempty"`
	// Flags are the [RoleFlags] combined as a bitfield.
	Flags RoleFlags `json:"flags"`
}

func (Role) isMentionableValue() {}

// String returns a mention of the role.
func (r Role) String() string {
	return RoleMention(r.ID)
}

// Mention returns a mention of the role.
func (r Role) Mention() string {
	return r.String()
}

// IconURL returns the role icon URL if set or nil.
func (r Role) IconURL(opts ...CDNOpt) *string {
	if r.Icon == nil {
		return nil
	}
	url := formatAssetURL(RoleIcon, opts, r.ID, *r.Icon)
	return &url
}

// CreatedAt returns the creation time of the role, derived from its ID.
func (r Role) CreatedAt() time.Time {
	return r.ID.Time()
}

// RoleColors are the colors of a [Role].
// PrimaryColor will always be filled with the role's color. Other fields can only be set to a non-null value
// if the [Guild] has the [GuildFeatureEnhancedRoleColors] guild feature.
//
// See: https://discord.com/developers/docs/topics/permissions#role-object-role-colors-object
type RoleColors struct {
	// PrimaryColor is the primary color for the role.
	PrimaryColor int `json:"primary_color"`
	// SecondaryColor is the secondary color for the role, this will make the role a gradient between the other provided colors.
	SecondaryColor *int `json:"secondary_color"`
	// TertiaryColor is the tertiary color for the role, this will turn the gradient into a holographic style.
	TertiaryColor *int `json:"tertiary_color"`
}

// RoleTag are the tags a [Role] has.
//
// See: https://discord.com/developers/docs/topics/permissions#role-object-role-tags-structure
type RoleTag struct {
	// BotID is the id of the bot this role belongs to.
	BotID *snowflake.ID `json:"bot_id,omitempty"`
	// IntegrationID is the id of the [Integration] this role belongs to.
	IntegrationID *snowflake.ID `json:"integration_id,omitempty"`
	// PremiumSubscriber is whether this is the guild's Booster role.
	PremiumSubscriber bool `json:"premium_subscriber"`
	// SubscriptionListingID is the id of this role's subscription [SKU] and listing.
	SubscriptionListingID *snowflake.ID `json:"subscription_listing_id,omitempty"`
	// AvailableForPurchase is whether this role is available for purchase.
	AvailableForPurchase bool `json:"available_for_purchase"`
	// GuildConnections is whether this role is a guild's linked role.
	GuildConnections bool `json:"guild_connections"`
}

// roleTagJSON overrides the boolean tags of a [RoleTag] with how Discord represents them.
type roleTagJSON struct {
	roleTag
	PremiumSubscriber    nullBool `json:"premium_subscriber,omitzero"`
	AvailableForPurchase nullBool `json:"available_for_purchase,omitzero"`
	GuildConnections     nullBool `json:"guild_connections,omitzero"`
}

type roleTag RoleTag

func (t RoleTag) MarshalJSON() ([]byte, error) {
	return json.Marshal(roleTagJSON{
		roleTag:              roleTag(t),
		PremiumSubscriber:    nullBool(t.PremiumSubscriber),
		AvailableForPurchase: nullBool(t.AvailableForPurchase),
		GuildConnections:     nullBool(t.GuildConnections),
	})
}

func (t *RoleTag) UnmarshalJSON(data []byte) error {
	var v roleTagJSON
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*t = RoleTag(v.roleTag)
	t.PremiumSubscriber = bool(v.PremiumSubscriber)
	t.AvailableForPurchase = bool(v.AvailableForPurchase)
	t.GuildConnections = bool(v.GuildConnections)
	return nil
}

// RoleFlags are the flags of a [Role] combined as a bitfield.
//
// See: https://discord.com/developers/docs/topics/permissions#role-object-role-flags
type RoleFlags int

const (
	// RoleFlagInPrompt means the role can be selected by members in an onboarding prompt.
	RoleFlagInPrompt RoleFlags = 1 << iota
	// RoleFlagsNone is the zero value of [RoleFlags].
	RoleFlagsNone RoleFlags = 0
)

// RoleCreate is the payload to create a new [Role] for the [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-role
type RoleCreate struct {
	// Name is the name of the role, max 100 characters. Defaults to "new role".
	Name string `json:"name,omitempty"`
	// Permissions is the bitwise value of the enabled/disabled permissions. Defaults to the @everyone permissions in the guild.
	Permissions *Permissions `json:"permissions,omitempty"`
	// Color is the RGB color value. It is deprecated by Discord, using [RoleCreate.Colors] is recommended.
	Color int `json:"color,omitempty"`
	// Colors are the role's colors ([RoleColors]).
	Colors RoleColors `json:"colors,omitempty"`
	// Hoist is whether the role should be displayed separately in the sidebar.
	Hoist bool `json:"hoist,omitempty"`
	// Icon is the role's icon image ([Icon]) (if the guild has the [GuildFeatureRoleIcons] feature).
	Icon *Icon `json:"icon,omitempty"`
	// Emoji is the role's unicode emoji as a standard emoji (if the guild has the [GuildFeatureRoleIcons] feature).
	Emoji string `json:"unicode_emoji,omitempty"`
	// Mentionable is whether the role should be mentionable.
	Mentionable bool `json:"mentionable,omitempty"`
}

// RoleUpdate is the payload to modify a guild [Role].
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-role
type RoleUpdate struct {
	// Name is the name of the role, max 100 characters.
	Name *string `json:"name,omitempty"`
	// Permissions is the bitwise value of the enabled/disabled permissions.
	Permissions *Permissions `json:"permissions,omitempty"`
	// Color is the RGB color value. It is deprecated by Discord, using [RoleUpdate.Colors] is recommended.
	Color *int `json:"color,omitempty"`
	// Colors are the role's colors ([RoleColors]).
	Colors omit.Omit[*RoleColors] `json:"colors,omitzero"`
	// Hoist is whether the role should be displayed separately in the sidebar.
	Hoist *bool `json:"hoist,omitempty"`
	// Icon is the role's icon image ([Icon]) (if the guild has the [GuildFeatureRoleIcons] feature).
	Icon omit.Omit[*Icon] `json:"icon,omitzero"`
	// Emoji is the role's unicode emoji as a standard emoji (if the guild has the [GuildFeatureRoleIcons] feature).
	Emoji *string `json:"unicode_emoji,omitempty"`
	// Mentionable is whether the role should be mentionable.
	Mentionable *bool `json:"mentionable,omitempty"`
}

// RolePositionUpdate is the payload to modify the position of a guild [Role].
//
// See: https://discord.com/developers/docs/resources/guild#modify-guild-role-positions
type RolePositionUpdate struct {
	// ID is the role id.
	ID snowflake.ID `json:"id"`
	// Position is the sorting position of the role (roles with the same position are sorted by id).
	Position *int `json:"position,omitempty"`
}

// PartialRole holds basic info about a [Role].
// It is used in audit log changes of [AuditLogChangeKeyRoleAdd] and [AuditLogChangeKeyRoleRemove].
type PartialRole struct {
	// ID is the role id.
	ID snowflake.ID `json:"id"`
	// Name is the role name.
	Name string `json:"name"`
}
