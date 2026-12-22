package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"

	"github.com/disgoorg/snowflake/v2"
)

var _ Interaction = (*PingInteraction)(nil)

// PingInteraction is an [Interaction] of type [InteractionTypePing].
// It is sent by Discord to validate the interactions endpoint URL and must be answered with [InteractionResponseTypePong].
// Most fields of an [Interaction] are not present on a [PingInteraction], and their methods return zero values.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object
type PingInteraction struct {
	id            snowflake.ID
	applicationID snowflake.ID
	token         string
	version       int
}

// UnmarshalJSONFrom unmarshals the [PingInteraction].
func (i *PingInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawInteraction

	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	i.id = v.ID
	i.applicationID = v.ApplicationID
	i.token = v.Token
	i.version = v.Version
	return nil
}

// MarshalJSONTo marshals the [PingInteraction].
func (i PingInteraction) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawInteraction{
		ID:            i.id,
		Type:          i.Type(),
		ApplicationID: i.applicationID,
		Token:         i.token,
		Version:       i.version,
	})
}

// Type returns [InteractionTypePing].
func (PingInteraction) Type() InteractionType {
	return InteractionTypePing
}

// ID returns the ID of the interaction.
func (i PingInteraction) ID() snowflake.ID {
	return i.id
}

// ApplicationID returns the ID of the application this interaction is for.
func (i PingInteraction) ApplicationID() snowflake.ID {
	return i.applicationID
}

// Token returns the continuation token for responding to the interaction.
func (i PingInteraction) Token() string {
	return i.token
}

// Version returns the version of the interaction, which is always 1.
func (i PingInteraction) Version() int {
	return i.version
}

// CreatedAt returns the creation time of the interaction, derived from its ID.
func (i PingInteraction) CreatedAt() time.Time {
	return i.id.Time()
}

// PartialGuild always returns nil for a [PingInteraction].
func (PingInteraction) PartialGuild() *InteractionGuild {
	return nil
}

// GuildID always returns nil for a [PingInteraction].
func (PingInteraction) GuildID() *snowflake.ID {
	return nil
}

// ChannelID always returns 0 for a [PingInteraction].
func (PingInteraction) ChannelID() snowflake.ID {
	return 0
}

// Channel always returns an empty [InteractionChannel] for a [PingInteraction].
func (PingInteraction) Channel() InteractionChannel {
	return InteractionChannel{}
}

// Locale always returns an empty [Locale] for a [PingInteraction].
func (PingInteraction) Locale() Locale {
	return ""
}

// GuildLocale always returns nil for a [PingInteraction].
func (PingInteraction) GuildLocale() *Locale {
	return nil
}

// Member always returns nil for a [PingInteraction].
func (PingInteraction) Member() *ResolvedMember {
	return nil
}

// User always returns an empty [User] for a [PingInteraction].
func (PingInteraction) User() User {
	return User{}
}

// AppPermissions always returns nil for a [PingInteraction].
func (PingInteraction) AppPermissions() *Permissions {
	return nil
}

// Entitlements always returns nil for a [PingInteraction].
func (PingInteraction) Entitlements() []Entitlement {
	return nil
}

// AuthorizingIntegrationOwners always returns nil for a [PingInteraction].
func (PingInteraction) AuthorizingIntegrationOwners() map[ApplicationIntegrationType]snowflake.ID {
	return nil
}

// Context always returns 0 for a [PingInteraction].
func (PingInteraction) Context() InteractionContextType {
	return 0
}

// AttachmentSizeLimit always returns 0 for a [PingInteraction].
func (PingInteraction) AttachmentSizeLimit() int {
	return 0
}

func (PingInteraction) interaction() {}
