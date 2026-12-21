package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

var _ Interaction = (*ComponentInteraction)(nil)

// ComponentInteraction is an [Interaction] of type [InteractionTypeComponent], sent when a user interacts with a message [Component].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object
type ComponentInteraction struct {
	baseInteraction
	// Data is the interaction data payload as [ComponentInteractionData].
	Data ComponentInteractionData `json:"data"`
	// Message is the [Message] the component was attached to.
	// Its [Message.GuildID] is populated by disgo.
	Message Message `json:"message"`
}

// UnmarshalJSONFrom unmarshals the [ComponentInteraction] and its data into the concrete [ComponentInteractionData] type.
func (i *ComponentInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var interaction struct {
		rawInteraction
		Data    jsontext.Value `json:"data"`
		Message Message        `json:"message"`
	}
	if err := json.UnmarshalDecode(dec, &interaction); err != nil {
		return err
	}

	var cType ComponentType
	if err := jsonhelper.UnmarshalField(interaction.Data, "component_type", &cType); err != nil {
		return err
	}

	var (
		interactionData ComponentInteractionData
		err             error
	)
	switch cType {
	case ComponentTypeButton:
		var v ButtonInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeMenuActionItem:
		var v MenuActionItemInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeStringSelectMenu:
		var v StringSelectMenuInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeUserSelectMenu:
		var v UserSelectMenuInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeRoleSelectMenu:
		var v RoleSelectMenuInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeMentionableSelectMenu:
		var v MentionableSelectMenuInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	case ComponentTypeChannelSelectMenu:
		var v ChannelSelectMenuInteractionData
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v

	default:
		v := UnknownComponentInteractionData{}
		err = json.Unmarshal(interaction.Data, &v)
		interactionData = v
	}
	if err != nil {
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

	i.Data = interactionData
	i.Message = interaction.Message
	i.Message.GuildID = i.guildID
	return nil
}

// MarshalJSONTo marshals the [ComponentInteraction].
func (i ComponentInteraction) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, struct {
		rawInteraction
		Data    ComponentInteractionData `json:"data"`
		Message Message                  `json:"message"`
	}{
		rawInteraction: rawInteraction{
			ID:                           i.id,
			Type:                         i.Type(),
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
		},
		Data:    i.Data,
		Message: i.Message,
	})
}

// Type returns [InteractionTypeComponent].
func (ComponentInteraction) Type() InteractionType {
	return InteractionTypeComponent
}

// ButtonInteractionData returns the [ComponentInteraction.Data] as [ButtonInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) ButtonInteractionData() ButtonInteractionData {
	return i.Data.(ButtonInteractionData)
}

// MenuActionItemInteractionData returns the [ComponentInteraction.Data] as [MenuActionItemInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) MenuActionItemInteractionData() MenuActionItemInteractionData {
	return i.Data.(MenuActionItemInteractionData)
}

// SelectMenuInteractionData returns the [ComponentInteraction.Data] as [SelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) SelectMenuInteractionData() SelectMenuInteractionData {
	return i.Data.(SelectMenuInteractionData)
}

// StringSelectMenuInteractionData returns the [ComponentInteraction.Data] as [StringSelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) StringSelectMenuInteractionData() StringSelectMenuInteractionData {
	return i.Data.(StringSelectMenuInteractionData)
}

// UserSelectMenuInteractionData returns the [ComponentInteraction.Data] as [UserSelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) UserSelectMenuInteractionData() UserSelectMenuInteractionData {
	return i.Data.(UserSelectMenuInteractionData)
}

// RoleSelectMenuInteractionData returns the [ComponentInteraction.Data] as [RoleSelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) RoleSelectMenuInteractionData() RoleSelectMenuInteractionData {
	return i.Data.(RoleSelectMenuInteractionData)
}

// MentionableSelectMenuInteractionData returns the [ComponentInteraction.Data] as [MentionableSelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) MentionableSelectMenuInteractionData() MentionableSelectMenuInteractionData {
	return i.Data.(MentionableSelectMenuInteractionData)
}

// ChannelSelectMenuInteractionData returns the [ComponentInteraction.Data] as [ChannelSelectMenuInteractionData].
// It panics if the Data is not of that type.
func (i ComponentInteraction) ChannelSelectMenuInteractionData() ChannelSelectMenuInteractionData {
	return i.Data.(ChannelSelectMenuInteractionData)
}

func (ComponentInteraction) interaction() {}

// ComponentInteractionData is the data of a [ComponentInteraction].
// It is implemented by [ButtonInteractionData], [MenuActionItemInteractionData], [StringSelectMenuInteractionData], [UserSelectMenuInteractionData],
// [RoleSelectMenuInteractionData], [MentionableSelectMenuInteractionData] and [ChannelSelectMenuInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-message-component-data-structure
type ComponentInteractionData interface {
	// Type returns the [ComponentType] of the component.
	Type() ComponentType
	// CustomID returns the developer-defined identifier of the component.
	CustomID() string

	componentInteractionData()
}

type rawButtonInteractionData struct {
	ComponentType ComponentType `json:"component_type"`
	Custom        string        `json:"custom_id"`
}

// ButtonInteractionData is the [ComponentInteractionData] of a [ButtonComponent].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-message-component-data-structure
type ButtonInteractionData struct {
	customID string
}

// UnmarshalJSONFrom unmarshals the [ButtonInteractionData].
func (d *ButtonInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawButtonInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.Custom
	return nil
}

// MarshalJSONTo marshals the [ButtonInteractionData].
func (d *ButtonInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawButtonInteractionData{
		Custom: d.customID,
	})
}

// Type returns [ComponentTypeButton].
func (ButtonInteractionData) Type() ComponentType {
	return ComponentTypeButton
}

// CustomID returns the developer-defined identifier of the button.
func (d ButtonInteractionData) CustomID() string {
	return d.customID
}

func (ButtonInteractionData) componentInteractionData() {}

type rawMenuActionItemInteractionData struct {
	ComponentType ComponentType `json:"component_type"`
	CustomID      string        `json:"custom_id"`
}

// MenuActionItemInteractionData is the [ComponentInteractionData] of a [MenuActionItemComponent].
type MenuActionItemInteractionData struct {
	customID string
}

// UnmarshalJSONFrom unmarshals the [MenuActionItemInteractionData].
func (d *MenuActionItemInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawMenuActionItemInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	return nil
}

// MarshalJSONTo marshals the [MenuActionItemInteractionData].
func (d MenuActionItemInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawMenuActionItemInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
	})
}

// Type returns the [ComponentType] of the [MenuActionItemInteractionData].
func (MenuActionItemInteractionData) Type() ComponentType {
	return ComponentTypeMenuActionItem
}

// CustomID returns the developer-defined identifier of the menu action item.
func (d MenuActionItemInteractionData) CustomID() string {
	return d.customID
}

func (MenuActionItemInteractionData) componentInteractionData() {}

type stringSelectMenuInteractionData struct {
	ComponentType ComponentType `json:"component_type"`
	CustomID      string        `json:"custom_id"`
	Values        []string      `json:"values"`
}

type snowflakeSelectMenuInteractionData struct {
	ComponentType ComponentType      `json:"component_type"`
	CustomID      string             `json:"custom_id"`
	Resolved      selectMenuResolved `json:"resolved"`
	Values        []snowflake.ID     `json:"values"`
}

type selectMenuResolved struct {
	Users    map[snowflake.ID]User            `json:"users"`
	Members  map[snowflake.ID]ResolvedMember  `json:"members"`
	Roles    map[snowflake.ID]Role            `json:"roles"`
	Channels map[snowflake.ID]ResolvedChannel `json:"channels"`
}

// SelectMenuInteractionData is the [ComponentInteractionData] of a select menu.
// It is implemented by [StringSelectMenuInteractionData], [UserSelectMenuInteractionData], [RoleSelectMenuInteractionData],
// [MentionableSelectMenuInteractionData] and [ChannelSelectMenuInteractionData].
type SelectMenuInteractionData interface {
	ComponentInteractionData
	selectMenuInteractionData()
}

// StringSelectMenuInteractionData is the [ComponentInteractionData] of a string select ([StringSelectMenuComponent]).
//
// See: https://discord.com/developers/docs/components/reference#string-select-string-select-interaction-response-structure
type StringSelectMenuInteractionData struct {
	customID string
	// Values are the text of the selected options.
	Values []string
}

// UnmarshalJSONFrom unmarshals the [StringSelectMenuInteractionData].
func (d *StringSelectMenuInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v stringSelectMenuInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	d.Values = v.Values
	return nil
}

// MarshalJSONTo marshals the [StringSelectMenuInteractionData].
func (d StringSelectMenuInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, stringSelectMenuInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
		Values:        d.Values,
	})
}

// Type returns [ComponentTypeStringSelectMenu].
func (StringSelectMenuInteractionData) Type() ComponentType {
	return ComponentTypeStringSelectMenu
}

// CustomID returns the developer-defined identifier of the select menu.
func (d StringSelectMenuInteractionData) CustomID() string {
	return d.customID
}

func (StringSelectMenuInteractionData) componentInteractionData()  {}
func (StringSelectMenuInteractionData) selectMenuInteractionData() {}

// UserSelectMenuInteractionData is the [ComponentInteractionData] of a user select ([UserSelectMenuComponent]).
//
// See: https://discord.com/developers/docs/components/reference#user-select-user-select-interaction-response-structure
type UserSelectMenuInteractionData struct {
	customID string
	// Resolved contains the resolved entities from selected options as [UserSelectMenuResolved].
	Resolved UserSelectMenuResolved `json:"resolved"`
	// Values are the IDs of the selected [User] objects.
	Values []snowflake.ID `json:"values"`
}

// UserSelectMenuResolved contains the resolved entities from the selected options of a [UserSelectMenuInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type UserSelectMenuResolved struct {
	// Users are the IDs and [User] objects.
	Users map[snowflake.ID]User `json:"users"`
	// Members are the IDs and partial [Member] objects.
	Members map[snowflake.ID]ResolvedMember `json:"members"`
}

// UnmarshalJSONFrom unmarshals the [UserSelectMenuInteractionData].
func (d *UserSelectMenuInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v snowflakeSelectMenuInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	d.Resolved = UserSelectMenuResolved{
		Users:   v.Resolved.Users,
		Members: v.Resolved.Members,
	}
	d.Values = v.Values
	return nil
}

// MarshalJSONTo marshals the [UserSelectMenuInteractionData].
func (d UserSelectMenuInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, snowflakeSelectMenuInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
		Resolved: selectMenuResolved{
			Users:   d.Resolved.Users,
			Members: d.Resolved.Members,
		},
		Values: d.Values,
	})
}

// Users returns the resolved [User] values of the selected values.
func (d UserSelectMenuInteractionData) Users() []User {
	users := make([]User, 0, len(d.Resolved.Users))
	for _, userID := range d.Values {
		if user, ok := d.Resolved.Users[userID]; ok {
			users = append(users, user)
		}
	}
	return users
}

// Members returns the resolved [ResolvedMember] values of the selected values.
// It is empty if the interaction was not invoked in a guild.
func (d UserSelectMenuInteractionData) Members() []ResolvedMember {
	members := make([]ResolvedMember, 0, len(d.Resolved.Members))
	for _, userID := range d.Values {
		if member, ok := d.Resolved.Members[userID]; ok {
			members = append(members, member)
		}
	}
	return members
}

// Type returns [ComponentTypeUserSelectMenu].
func (UserSelectMenuInteractionData) Type() ComponentType {
	return ComponentTypeUserSelectMenu
}

// CustomID returns the developer-defined identifier of the select menu.
func (d UserSelectMenuInteractionData) CustomID() string {
	return d.customID
}

func (UserSelectMenuInteractionData) componentInteractionData()  {}
func (UserSelectMenuInteractionData) selectMenuInteractionData() {}

// RoleSelectMenuInteractionData is the [ComponentInteractionData] of a role select ([RoleSelectMenuComponent]).
//
// See: https://discord.com/developers/docs/components/reference#role-select-role-select-interaction-response-structure
type RoleSelectMenuInteractionData struct {
	customID string
	// Resolved contains the resolved entities from selected options as [RoleSelectMenuResolved].
	Resolved RoleSelectMenuResolved `json:"resolved"`
	// Values are the IDs of the selected [Role] objects.
	Values []snowflake.ID `json:"values"`
}

// RoleSelectMenuResolved contains the resolved entities from the selected options of a [RoleSelectMenuInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type RoleSelectMenuResolved struct {
	// Roles are the IDs and [Role] objects.
	Roles map[snowflake.ID]Role `json:"roles"`
}

// UnmarshalJSONFrom unmarshals the [RoleSelectMenuInteractionData].
func (d *RoleSelectMenuInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v snowflakeSelectMenuInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	d.Resolved = RoleSelectMenuResolved{
		Roles: v.Resolved.Roles,
	}
	d.Values = v.Values
	return nil
}

// MarshalJSONTo marshals the [RoleSelectMenuInteractionData].
func (d RoleSelectMenuInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, snowflakeSelectMenuInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
		Resolved: selectMenuResolved{
			Roles: d.Resolved.Roles,
		},
		Values: d.Values,
	})
}

// Roles returns the resolved [Role] values of the selected values.
func (d RoleSelectMenuInteractionData) Roles() []Role {
	roles := make([]Role, 0, len(d.Values))
	for _, roleID := range d.Values {
		if role, ok := d.Resolved.Roles[roleID]; ok {
			roles = append(roles, role)
		}
	}
	return roles
}

// Type returns [ComponentTypeRoleSelectMenu].
func (RoleSelectMenuInteractionData) Type() ComponentType {
	return ComponentTypeRoleSelectMenu
}

// CustomID returns the developer-defined identifier of the select menu.
func (d RoleSelectMenuInteractionData) CustomID() string {
	return d.customID
}

func (RoleSelectMenuInteractionData) componentInteractionData()  {}
func (RoleSelectMenuInteractionData) selectMenuInteractionData() {}

// MentionableSelectMenuInteractionData is the [ComponentInteractionData] of a mentionable select ([MentionableSelectMenuComponent]).
//
// See: https://discord.com/developers/docs/components/reference#mentionable-select-mentionable-select-interaction-response-structure
type MentionableSelectMenuInteractionData struct {
	customID string
	// Resolved contains the resolved entities from selected options as [MentionableSelectMenuResolved].
	Resolved MentionableSelectMenuResolved `json:"resolved"`
	// Values are the IDs of the selected mentionables.
	Values []snowflake.ID `json:"values"`
}

// MentionableSelectMenuResolved contains the resolved entities from the selected options of a [MentionableSelectMenuInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type MentionableSelectMenuResolved struct {
	// Users are the IDs and [User] objects.
	Users map[snowflake.ID]User `json:"users"`
	// Members are the IDs and partial [Member] objects.
	Members map[snowflake.ID]ResolvedMember `json:"members"`
	// Roles are the IDs and [Role] objects.
	Roles map[snowflake.ID]Role `json:"roles"`
}

// UnmarshalJSONFrom unmarshals the [MentionableSelectMenuInteractionData].
func (d *MentionableSelectMenuInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v snowflakeSelectMenuInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	d.Resolved = MentionableSelectMenuResolved{
		Users:   v.Resolved.Users,
		Members: v.Resolved.Members,
		Roles:   v.Resolved.Roles,
	}
	d.Values = v.Values
	return nil
}

// MarshalJSONTo marshals the [MentionableSelectMenuInteractionData].
func (d MentionableSelectMenuInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, snowflakeSelectMenuInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
		Resolved: selectMenuResolved{
			Users:   d.Resolved.Users,
			Members: d.Resolved.Members,
			Roles:   d.Resolved.Roles,
		},
		Values: d.Values,
	})
}

// Users returns the resolved [User] values of the selected values.
func (d MentionableSelectMenuInteractionData) Users() []User {
	users := make([]User, 0, len(d.Resolved.Users))
	for _, userID := range d.Values {
		if user, ok := d.Resolved.Users[userID]; ok {
			users = append(users, user)
		}
	}
	return users
}

// Members returns the resolved [ResolvedMember] values of the selected values.
func (d MentionableSelectMenuInteractionData) Members() []ResolvedMember {
	members := make([]ResolvedMember, 0, len(d.Resolved.Members))
	for _, userID := range d.Values {
		if member, ok := d.Resolved.Members[userID]; ok {
			members = append(members, member)
		}
	}
	return members
}

// Roles returns the resolved [Role] values of the selected values.
func (d MentionableSelectMenuInteractionData) Roles() []Role {
	roles := make([]Role, 0, len(d.Resolved.Roles))
	for _, roleID := range d.Values {
		if role, ok := d.Resolved.Roles[roleID]; ok {
			roles = append(roles, role)
		}
	}
	return roles
}

// Type returns [ComponentTypeMentionableSelectMenu].
func (MentionableSelectMenuInteractionData) Type() ComponentType {
	return ComponentTypeMentionableSelectMenu
}

// CustomID returns the developer-defined identifier of the select menu.
func (d MentionableSelectMenuInteractionData) CustomID() string {
	return d.customID
}

func (MentionableSelectMenuInteractionData) componentInteractionData()  {}
func (MentionableSelectMenuInteractionData) selectMenuInteractionData() {}

// ChannelSelectMenuInteractionData is the [ComponentInteractionData] of a channel select ([ChannelSelectMenuComponent]).
//
// See: https://discord.com/developers/docs/components/reference#channel-select-channel-select-interaction-response-structure
type ChannelSelectMenuInteractionData struct {
	customID string
	// Resolved contains the resolved entities from selected options as [ChannelSelectMenuResolved].
	Resolved ChannelSelectMenuResolved `json:"resolved"`
	// Values are the IDs of the selected [Channel] objects.
	Values []snowflake.ID `json:"values"`
}

// ChannelSelectMenuResolved contains the resolved entities from the selected options of a [ChannelSelectMenuInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type ChannelSelectMenuResolved struct {
	// Channels are the IDs and partial [Channel] objects.
	Channels map[snowflake.ID]ResolvedChannel `json:"channels"`
}

// UnmarshalJSONFrom unmarshals the [ChannelSelectMenuInteractionData].
func (d *ChannelSelectMenuInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v snowflakeSelectMenuInteractionData
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	d.customID = v.CustomID
	d.Resolved.Channels = v.Resolved.Channels
	d.Values = v.Values
	return nil
}

// MarshalJSONTo marshals the [ChannelSelectMenuInteractionData].
func (d ChannelSelectMenuInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, snowflakeSelectMenuInteractionData{
		ComponentType: d.Type(),
		CustomID:      d.customID,
		Resolved: selectMenuResolved{
			Channels: d.Resolved.Channels,
		},
		Values: d.Values,
	})
}

// Channels returns the resolved [ResolvedChannel] values of the selected values.
func (d ChannelSelectMenuInteractionData) Channels() []ResolvedChannel {
	channels := make([]ResolvedChannel, 0, len(d.Values))
	for _, channelID := range d.Values {
		if channel, ok := d.Resolved.Channels[channelID]; ok {
			channels = append(channels, channel)
		}
	}
	return channels
}

// Type returns [ComponentTypeChannelSelectMenu].
func (ChannelSelectMenuInteractionData) Type() ComponentType {
	return ComponentTypeChannelSelectMenu
}

// CustomID returns the developer-defined identifier of the select menu.
func (d ChannelSelectMenuInteractionData) CustomID() string {
	return d.customID
}

func (ChannelSelectMenuInteractionData) componentInteractionData()  {}
func (ChannelSelectMenuInteractionData) selectMenuInteractionData() {}

var _ ComponentInteractionData = (*UnknownComponentInteractionData)(nil)

// UnknownComponentInteractionData is the [ComponentInteractionData] of a [ComponentType] not known to disgo.
type UnknownComponentInteractionData struct {
	// ComponentType is the [ComponentType] of the component.
	ComponentType ComponentType
	customID      string
	// Data is the raw JSON of the interaction data.
	Data jsontext.Value
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (d *UnknownComponentInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var v struct {
		ComponentType ComponentType `json:"component_type"`
		CustomID      string        `json:"custom_id"`
	}
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}
	d.ComponentType = v.ComponentType
	d.customID = v.CustomID
	d.Data = data.Clone()
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo]. It writes [UnknownComponentInteractionData.Data] if set.
func (d UnknownComponentInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(d.Data) > 0 {
		return enc.WriteValue(d.Data)
	}
	return json.MarshalEncode(enc, struct {
		ComponentType ComponentType `json:"component_type"`
		CustomID      string        `json:"custom_id"`
	}{
		ComponentType: d.ComponentType,
		CustomID:      d.customID,
	})
}

// Type returns the [ComponentType] of the component.
func (d UnknownComponentInteractionData) Type() ComponentType {
	return d.ComponentType
}

// CustomID returns the developer-defined identifier of the component.
func (d UnknownComponentInteractionData) CustomID() string {
	return d.customID
}

func (UnknownComponentInteractionData) componentInteractionData() {}
