package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

type baseInteraction struct {
	id                           snowflake.ID
	applicationID                snowflake.ID
	token                        string
	version                      int
	guild                        *InteractionGuild
	guildID                      *snowflake.ID
	channel                      InteractionChannel
	locale                       Locale
	guildLocale                  *Locale
	member                       *ResolvedMember
	user                         *User
	appPermissions               *Permissions
	entitlements                 []Entitlement
	authorizingIntegrationOwners map[ApplicationIntegrationType]snowflake.ID
	context                      InteractionContextType
	attachmentSizeLimit          int
}

// ID returns the ID of the interaction.
func (i baseInteraction) ID() snowflake.ID {
	return i.id
}

// ApplicationID returns the ID of the [Application] this interaction is for.
func (i baseInteraction) ApplicationID() snowflake.ID {
	return i.applicationID
}

// Token returns the continuation token for responding to the interaction.
func (i baseInteraction) Token() string {
	return i.token
}

// Version returns the version of the interaction, which is always 1.
func (i baseInteraction) Version() int {
	return i.version
}

// PartialGuild returns the partial guild ([InteractionGuild]) that the interaction was sent from, if any.
func (i baseInteraction) PartialGuild() *InteractionGuild {
	return i.guild
}

// GuildID returns the ID of the [Guild] that the interaction was sent from, if any.
func (i baseInteraction) GuildID() *snowflake.ID {
	return i.guildID
}

// Channel returns the [InteractionChannel] that the interaction was sent from.
func (i baseInteraction) Channel() InteractionChannel {
	return i.channel
}

// Locale returns the selected [Locale] of the invoking user.
func (i baseInteraction) Locale() Locale {
	return i.locale
}

// GuildLocale returns the guild's preferred locale, if invoked in a guild.
func (i baseInteraction) GuildLocale() *Locale {
	return i.guildLocale
}

// Member returns the guild member data ([ResolvedMember]) for the invoking user, including permissions, if invoked in a guild.
func (i baseInteraction) Member() *ResolvedMember {
	return i.member
}

// User returns the invoking [User]. If the interaction was invoked in a guild, the user of the [Member] is returned.
func (i baseInteraction) User() User {
	if i.user != nil {
		return *i.user
	}
	return i.member.User
}

// AppPermissions returns the bitwise set of [Permissions] the app has in the source location of the interaction.
func (i baseInteraction) AppPermissions() *Permissions {
	return i.appPermissions
}

// Entitlements returns, for monetized apps, any [Entitlement] values for the invoking user, representing access to premium SKUs.
func (i baseInteraction) Entitlements() []Entitlement {
	return i.entitlements
}

// AuthorizingIntegrationOwners returns the mapping of installation contexts ([ApplicationIntegrationType]) that the interaction was authorized for to related user or guild IDs.
func (i baseInteraction) AuthorizingIntegrationOwners() map[ApplicationIntegrationType]snowflake.ID {
	return i.authorizingIntegrationOwners
}

// Context returns the [InteractionContextType] where the interaction was triggered from.
func (i baseInteraction) Context() InteractionContextType {
	return i.context
}

// AttachmentSizeLimit returns the attachment size limit in bytes.
func (i baseInteraction) AttachmentSizeLimit() int {
	return i.attachmentSizeLimit
}

// CreatedAt returns the creation time of the interaction, derived from its ID.
func (i baseInteraction) CreatedAt() time.Time {
	return i.id.Time()
}
