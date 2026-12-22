package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var _ Interaction = (*UnknownInteraction)(nil)

// UnknownInteraction is an [Interaction] with an [InteractionType] not known to disgo.
// Its common fields are available through the [Interaction] methods, the rest is in [UnknownInteraction.Data].
type UnknownInteraction struct {
	baseInteraction
	// InteractionType is the [InteractionType] of the interaction.
	InteractionType InteractionType
	// Data is the raw JSON of the whole interaction.
	Data jsontext.Value
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (i *UnknownInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var interaction rawInteraction
	if err = json.Unmarshal(data, &interaction); err != nil {
		return err
	}

	i.id = interaction.ID
	i.applicationID = interaction.ApplicationID
	i.token = interaction.Token
	i.version = interaction.Version
	i.guild = interaction.Guild
	i.guildID = interaction.GuildID
	i.channel = interaction.Channel
	i.locale = interaction.Locale
	i.guildLocale = interaction.GuildLocale
	i.member = interaction.Member
	i.user = interaction.User
	i.appPermissions = interaction.AppPermissions
	i.entitlements = interaction.Entitlements
	i.authorizingIntegrationOwners = interaction.AuthorizingIntegrationOwners
	i.context = interaction.Context
	i.attachmentSizeLimit = interaction.AttachmentSizeLimit
	if i.member != nil && i.guildID != nil {
		i.member.GuildID = *i.guildID
	}

	i.InteractionType = interaction.Type
	i.Data = data.Clone()
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo]. It writes [UnknownInteraction.Data] if set.
func (i UnknownInteraction) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(i.Data) > 0 {
		return enc.WriteValue(i.Data)
	}
	return json.MarshalEncode(enc, rawInteraction{
		ID:                           i.id,
		Type:                         i.InteractionType,
		ApplicationID:                i.applicationID,
		Token:                        i.token,
		Version:                      i.version,
		Guild:                        i.guild,
		GuildID:                      i.guildID,
		Channel:                      i.channel,
		Locale:                       i.locale,
		GuildLocale:                  i.guildLocale,
		Member:                       i.member,
		User:                         i.user,
		AppPermissions:               i.appPermissions,
		Entitlements:                 i.entitlements,
		AuthorizingIntegrationOwners: i.authorizingIntegrationOwners,
		Context:                      i.context,
		AttachmentSizeLimit:          i.attachmentSizeLimit,
	})
}

// Type returns the [InteractionType] of the interaction.
func (i UnknownInteraction) Type() InteractionType {
	return i.InteractionType
}

func (UnknownInteraction) interaction() {}
