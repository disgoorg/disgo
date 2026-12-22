package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/snowflake/v2"
)

// SelectMenuComponent is an interface for all components that are select menus.
//
//   - [StringSelectMenuComponent]
//   - [UserSelectMenuComponent]
//   - [RoleSelectMenuComponent]
//   - [MentionableSelectMenuComponent]
//   - [ChannelSelectMenuComponent]
//   - [UnknownComponent]
//
// Unmarshalling JSON into a SelectMenuComponent needs [UnmarshalOptions]. disgo types containing a SelectMenuComponent apply them on their own.
type SelectMenuComponent interface {
	InteractiveComponent
	// selectMenuComponent is a marker to simulate unions.
	selectMenuComponent()
}

var (
	_ Component            = (*StringSelectMenuComponent)(nil)
	_ InteractiveComponent = (*StringSelectMenuComponent)(nil)
	_ SelectMenuComponent  = (*StringSelectMenuComponent)(nil)
	_ LabelSubComponent    = (*StringSelectMenuComponent)(nil)
)

// NewStringSelectMenu builds a new [StringSelectMenuComponent] from the provided values.
func NewStringSelectMenu(customID string, placeholder string, options ...StringSelectMenuOption) StringSelectMenuComponent {
	return StringSelectMenuComponent{
		CustomID:    customID,
		Placeholder: placeholder,
		Options:     options,
	}
}

// StringSelectMenuComponent is an interactive component that allows users to select one or more provided options from a list of [StringSelectMenuOption].
//
// See: https://discord.com/developers/docs/components/reference#string-select
type StringSelectMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitzero"`
	// CustomID is the ID for the select menu; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Placeholder is the placeholder text if nothing is selected or default; max 150 characters.
	Placeholder string `json:"placeholder,omitzero"`
	// MinValues is the minimum number of items that must be chosen (defaults to 1); min 0, max 25.
	MinValues *int `json:"min_values,omitzero"`
	// MaxValues is the maximum number of items that can be chosen (defaults to 1); max 25.
	MaxValues int `json:"max_values,omitzero"`
	// Options are the specified [StringSelectMenuOption] choices in a select menu; max 25.
	Options []StringSelectMenuOption `json:"options,omitempty"`
	// Required is whether the string select is required to answer in a modal (defaults to true).
	Required bool `json:"required"`
	// Disabled is whether the select menu is disabled in a message (defaults to false).
	Disabled bool `json:"disabled"`
	// Values is the text of the selected options.
	// Only set when the [StringSelectMenuComponent] is received from an [InteractionTypeModalSubmit].
	Values []string `json:"values,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c StringSelectMenuComponent) MarshalJSONTo(enc *jsontext.Encoder) error {
	type component StringSelectMenuComponent
	return json.MarshalEncode(enc, struct {
		Type ComponentType `json:"type"`
		component
	}{
		Type:      c.Type(),
		component: component(c),
	})
}

// Type returns the [ComponentType] of the [StringSelectMenuComponent].
func (StringSelectMenuComponent) Type() ComponentType {
	return ComponentTypeStringSelectMenu
}

// GetID returns the id of the [StringSelectMenuComponent].
func (c StringSelectMenuComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [StringSelectMenuComponent].
func (c StringSelectMenuComponent) GetCustomID() string {
	return c.CustomID
}

func (StringSelectMenuComponent) component()             {}
func (StringSelectMenuComponent) interactiveComponent()  {}
func (StringSelectMenuComponent) actionRowSubComponent() {}
func (StringSelectMenuComponent) selectMenuComponent()   {}
func (StringSelectMenuComponent) labelSubComponent()     {}

// WithCustomID returns a new [StringSelectMenuComponent] with the provided customID.
func (c StringSelectMenuComponent) WithCustomID(customID string) StringSelectMenuComponent {
	c.CustomID = customID
	return c
}

// WithPlaceholder returns a new [StringSelectMenuComponent] with the provided placeholder.
func (c StringSelectMenuComponent) WithPlaceholder(placeholder string) StringSelectMenuComponent {
	c.Placeholder = placeholder
	return c
}

// WithMinValues returns a new [StringSelectMenuComponent] with the provided minValue.
func (c StringSelectMenuComponent) WithMinValues(minValue int) StringSelectMenuComponent {
	c.MinValues = &minValue
	return c
}

// WithMaxValues returns a new [StringSelectMenuComponent] with the provided maxValue.
func (c StringSelectMenuComponent) WithMaxValues(maxValue int) StringSelectMenuComponent {
	c.MaxValues = maxValue
	return c
}

// AsEnabled returns a new [StringSelectMenuComponent] but enabled.
func (c StringSelectMenuComponent) AsEnabled() StringSelectMenuComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [StringSelectMenuComponent] but disabled.
func (c StringSelectMenuComponent) AsDisabled() StringSelectMenuComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [StringSelectMenuComponent] with the provided disabled.
func (c StringSelectMenuComponent) WithDisabled(disabled bool) StringSelectMenuComponent {
	c.Disabled = disabled
	return c
}

// SetOptions returns a new [StringSelectMenuComponent] with the provided [StringSelectMenuOption] values.
func (c StringSelectMenuComponent) SetOptions(options ...StringSelectMenuOption) StringSelectMenuComponent {
	c.Options = options
	return c
}

// SetOption returns a new [StringSelectMenuComponent] with the [StringSelectMenuOption] which has the value replaced.
func (c StringSelectMenuComponent) SetOption(value string, option StringSelectMenuOption) StringSelectMenuComponent {
	for i, o := range c.Options {
		if o.Value == value {
			c.Options[i] = option
			break
		}
	}
	return c
}

// AddOptions returns a new [StringSelectMenuComponent] with the provided [StringSelectMenuOption] values added.
func (c StringSelectMenuComponent) AddOptions(options ...StringSelectMenuOption) StringSelectMenuComponent {
	c.Options = append(c.Options, options...)
	return c
}

// RemoveOption returns a new [StringSelectMenuComponent] with the [StringSelectMenuOption] at the index removed.
func (c StringSelectMenuComponent) RemoveOption(index int) StringSelectMenuComponent {
	if len(c.Options) > index {
		c.Options = append(c.Options[:index], c.Options[index+1:]...)
	}
	return c
}

// WithID returns a new [StringSelectMenuComponent] with the provided ID.
func (c StringSelectMenuComponent) WithID(id int) StringSelectMenuComponent {
	c.ID = id
	return c
}

// WithRequired returns a new [StringSelectMenuComponent] with the provided required value.
func (c StringSelectMenuComponent) WithRequired(required bool) StringSelectMenuComponent {
	c.Required = required
	return c
}

// NewStringSelectMenuOption builds a new [StringSelectMenuOption].
func NewStringSelectMenuOption(label string, value string) StringSelectMenuOption {
	return StringSelectMenuOption{
		Label: label,
		Value: value,
	}
}

// StringSelectMenuOption represents an option in a [StringSelectMenuComponent].
//
// See: https://discord.com/developers/docs/components/reference#string-select-select-option-structure
type StringSelectMenuOption struct {
	// ID is an optional identifier of the option. This is not documented by Discord.
	ID int `json:"id,omitzero"`
	// Label is the user-facing name of the option; max 100 characters.
	Label string `json:"label"`
	// Value is the dev-defined value of the option; max 100 characters.
	Value string `json:"value"`
	// Description is an additional description of the option; max 100 characters.
	Description string `json:"description,omitzero"`
	// Emoji is the [ComponentEmoji] of the option (`id`, `name`, and `animated`).
	Emoji *ComponentEmoji `json:"emoji,omitzero"`
	// Default will show this option as selected by default.
	Default bool `json:"default,omitzero"`
}

// WithLabel returns a new [StringSelectMenuOption] with the provided label.
func (o StringSelectMenuOption) WithLabel(label string) StringSelectMenuOption {
	o.Label = label
	return o
}

// WithValue returns a new [StringSelectMenuOption] with the provided value.
func (o StringSelectMenuOption) WithValue(value string) StringSelectMenuOption {
	o.Value = value
	return o
}

// WithDescription returns a new [StringSelectMenuOption] with the provided description.
func (o StringSelectMenuOption) WithDescription(description string) StringSelectMenuOption {
	o.Description = description
	return o
}

// WithEmoji returns a new [StringSelectMenuOption] with the provided [ComponentEmoji].
func (o StringSelectMenuOption) WithEmoji(emoji ComponentEmoji) StringSelectMenuOption {
	o.Emoji = &emoji
	return o
}

// WithDefault returns a new [StringSelectMenuOption] as default/non-default.
func (o StringSelectMenuOption) WithDefault(defaultOption bool) StringSelectMenuOption {
	o.Default = defaultOption
	return o
}

var (
	_ Component            = (*UserSelectMenuComponent)(nil)
	_ InteractiveComponent = (*UserSelectMenuComponent)(nil)
	_ SelectMenuComponent  = (*UserSelectMenuComponent)(nil)
	_ LabelSubComponent    = (*UserSelectMenuComponent)(nil)
)

// NewUserSelectMenu builds a new [UserSelectMenuComponent] from the provided values.
func NewUserSelectMenu(customID string, placeholder string) UserSelectMenuComponent {
	return UserSelectMenuComponent{
		CustomID:    customID,
		Placeholder: placeholder,
	}
}

// UserSelectMenuComponent is an interactive component that allows users to select one or more [User] values in a [Message] or modal.
// Options are automatically populated based on the server's available users.
//
// See: https://discord.com/developers/docs/components/reference#user-select
type UserSelectMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitzero"`
	// CustomID is the ID for the select menu; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Placeholder is the placeholder text if nothing is selected; max 150 characters.
	Placeholder string `json:"placeholder,omitzero"`
	// DefaultValues is a list of [SelectMenuDefaultValue] values for auto-populated select menu components;
	// the number of default values must be in the range defined by MinValues and MaxValues.
	DefaultValues []SelectMenuDefaultValue `json:"default_values,omitempty"`
	// MinValues is the minimum number of items that must be chosen (defaults to 1); min 0, max 25.
	MinValues *int `json:"min_values,omitzero"`
	// MaxValues is the maximum number of items that can be chosen (defaults to 1); max 25.
	MaxValues int `json:"max_values,omitzero"`
	// Required is whether the user select is required to answer in a modal (defaults to true).
	Required bool `json:"required"`
	// Disabled is whether the select menu is disabled in a message (defaults to false).
	Disabled bool `json:"disabled"`
	// Values are the IDs of the selected users ([User]).
	// Only set when the [UserSelectMenuComponent] is received from an [InteractionTypeModalSubmit].
	Values []snowflake.ID `json:"values,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c UserSelectMenuComponent) MarshalJSONTo(enc *jsontext.Encoder) error {
	type component UserSelectMenuComponent
	return json.MarshalEncode(enc, struct {
		Type ComponentType `json:"type"`
		component
	}{
		Type:      c.Type(),
		component: component(c),
	})
}

// Type returns the [ComponentType] of the [UserSelectMenuComponent].
func (UserSelectMenuComponent) Type() ComponentType {
	return ComponentTypeUserSelectMenu
}

// GetID returns the id of the [UserSelectMenuComponent].
func (c UserSelectMenuComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [UserSelectMenuComponent].
func (c UserSelectMenuComponent) GetCustomID() string {
	return c.CustomID
}

func (UserSelectMenuComponent) component()             {}
func (UserSelectMenuComponent) interactiveComponent()  {}
func (UserSelectMenuComponent) actionRowSubComponent() {}
func (UserSelectMenuComponent) selectMenuComponent()   {}
func (UserSelectMenuComponent) labelSubComponent()     {}

// WithCustomID returns a new [UserSelectMenuComponent] with the provided customID.
func (c UserSelectMenuComponent) WithCustomID(customID string) UserSelectMenuComponent {
	c.CustomID = customID
	return c
}

// WithPlaceholder returns a new [UserSelectMenuComponent] with the provided placeholder.
func (c UserSelectMenuComponent) WithPlaceholder(placeholder string) UserSelectMenuComponent {
	c.Placeholder = placeholder
	return c
}

// WithMinValues returns a new [UserSelectMenuComponent] with the provided minValue.
func (c UserSelectMenuComponent) WithMinValues(minValue int) UserSelectMenuComponent {
	c.MinValues = &minValue
	return c
}

// WithMaxValues returns a new [UserSelectMenuComponent] with the provided maxValue.
func (c UserSelectMenuComponent) WithMaxValues(maxValue int) UserSelectMenuComponent {
	c.MaxValues = maxValue
	return c
}

// AsEnabled returns a new [UserSelectMenuComponent] but enabled.
func (c UserSelectMenuComponent) AsEnabled() UserSelectMenuComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [UserSelectMenuComponent] but disabled.
func (c UserSelectMenuComponent) AsDisabled() UserSelectMenuComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [UserSelectMenuComponent] with the provided disabled.
func (c UserSelectMenuComponent) WithDisabled(disabled bool) UserSelectMenuComponent {
	c.Disabled = disabled
	return c
}

// SetDefaultValues returns a new [UserSelectMenuComponent] with the provided default values.
func (c UserSelectMenuComponent) SetDefaultValues(defaultValues ...snowflake.ID) UserSelectMenuComponent {
	values := make([]SelectMenuDefaultValue, 0, len(defaultValues))
	for _, value := range defaultValues {
		values = append(values, NewSelectMenuDefaultUser(value))
	}
	c.DefaultValues = values
	return c
}

// AddDefaultValue returns a new [UserSelectMenuComponent] with the provided default value added.
func (c UserSelectMenuComponent) AddDefaultValue(defaultValue snowflake.ID) UserSelectMenuComponent {
	c.DefaultValues = append(c.DefaultValues, NewSelectMenuDefaultUser(defaultValue))
	return c
}

// RemoveDefaultValue returns a new [UserSelectMenuComponent] with the provided default value at the index removed.
func (c UserSelectMenuComponent) RemoveDefaultValue(index int) UserSelectMenuComponent {
	if len(c.DefaultValues) > index {
		c.DefaultValues = append(c.DefaultValues[:index], c.DefaultValues[index+1:]...)
	}
	return c
}

// WithID returns a new [UserSelectMenuComponent] with the provided ID.
func (c UserSelectMenuComponent) WithID(id int) UserSelectMenuComponent {
	c.ID = id
	return c
}

// WithRequired returns a new [UserSelectMenuComponent] with the provided required value.
func (c UserSelectMenuComponent) WithRequired(required bool) UserSelectMenuComponent {
	c.Required = required
	return c
}

var (
	_ Component            = (*RoleSelectMenuComponent)(nil)
	_ InteractiveComponent = (*RoleSelectMenuComponent)(nil)
	_ SelectMenuComponent  = (*RoleSelectMenuComponent)(nil)
	_ LabelSubComponent    = (*RoleSelectMenuComponent)(nil)
)

// NewRoleSelectMenu builds a new [RoleSelectMenuComponent] from the provided values.
func NewRoleSelectMenu(customID string, placeholder string) RoleSelectMenuComponent {
	return RoleSelectMenuComponent{
		CustomID:    customID,
		Placeholder: placeholder,
	}
}

// RoleSelectMenuComponent is an interactive component that allows users to select one or more [Role] values in a [Message] or modal.
// Options are automatically populated based on the server's available roles.
//
// See: https://discord.com/developers/docs/components/reference#role-select
type RoleSelectMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitzero"`
	// CustomID is the ID for the select menu; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Placeholder is the placeholder text if nothing is selected; max 150 characters.
	Placeholder string `json:"placeholder,omitzero"`
	// DefaultValues is a list of [SelectMenuDefaultValue] values for auto-populated select menu components;
	// the number of default values must be in the range defined by MinValues and MaxValues.
	DefaultValues []SelectMenuDefaultValue `json:"default_values,omitempty"`
	// MinValues is the minimum number of items that must be chosen (defaults to 1); min 0, max 25.
	MinValues *int `json:"min_values,omitzero"`
	// MaxValues is the maximum number of items that can be chosen (defaults to 1); max 25.
	MaxValues int `json:"max_values,omitzero"`
	// Required is whether the role select is required to answer in a modal (defaults to true).
	Required bool `json:"required"`
	// Disabled is whether the select menu is disabled in a message (defaults to false).
	Disabled bool `json:"disabled"`
	// Values are the IDs of the selected roles ([Role]).
	// Only set when the [RoleSelectMenuComponent] is received from an [InteractionTypeModalSubmit].
	Values []snowflake.ID `json:"values,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c RoleSelectMenuComponent) MarshalJSONTo(enc *jsontext.Encoder) error {
	type component RoleSelectMenuComponent
	return json.MarshalEncode(enc, struct {
		Type ComponentType `json:"type"`
		component
	}{
		Type:      c.Type(),
		component: component(c),
	})
}

// Type returns the [ComponentType] of the [RoleSelectMenuComponent].
func (RoleSelectMenuComponent) Type() ComponentType {
	return ComponentTypeRoleSelectMenu
}

// GetID returns the id of the [RoleSelectMenuComponent].
func (c RoleSelectMenuComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [RoleSelectMenuComponent].
func (c RoleSelectMenuComponent) GetCustomID() string {
	return c.CustomID
}

func (RoleSelectMenuComponent) component()             {}
func (RoleSelectMenuComponent) interactiveComponent()  {}
func (RoleSelectMenuComponent) actionRowSubComponent() {}
func (RoleSelectMenuComponent) selectMenuComponent()   {}
func (RoleSelectMenuComponent) labelSubComponent()     {}

// WithCustomID returns a new [RoleSelectMenuComponent] with the provided customID.
func (c RoleSelectMenuComponent) WithCustomID(customID string) RoleSelectMenuComponent {
	c.CustomID = customID
	return c
}

// WithPlaceholder returns a new [RoleSelectMenuComponent] with the provided placeholder.
func (c RoleSelectMenuComponent) WithPlaceholder(placeholder string) RoleSelectMenuComponent {
	c.Placeholder = placeholder
	return c
}

// WithMinValues returns a new [RoleSelectMenuComponent] with the provided minValue.
func (c RoleSelectMenuComponent) WithMinValues(minValue int) RoleSelectMenuComponent {
	c.MinValues = &minValue
	return c
}

// WithMaxValues returns a new [RoleSelectMenuComponent] with the provided maxValue.
func (c RoleSelectMenuComponent) WithMaxValues(maxValue int) RoleSelectMenuComponent {
	c.MaxValues = maxValue
	return c
}

// AsEnabled returns a new [RoleSelectMenuComponent] but enabled.
func (c RoleSelectMenuComponent) AsEnabled() RoleSelectMenuComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [RoleSelectMenuComponent] but disabled.
func (c RoleSelectMenuComponent) AsDisabled() RoleSelectMenuComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [RoleSelectMenuComponent] with the provided disabled.
func (c RoleSelectMenuComponent) WithDisabled(disabled bool) RoleSelectMenuComponent {
	c.Disabled = disabled
	return c
}

// SetDefaultValues returns a new [RoleSelectMenuComponent] with the provided default values.
func (c RoleSelectMenuComponent) SetDefaultValues(defaultValues ...snowflake.ID) RoleSelectMenuComponent {
	values := make([]SelectMenuDefaultValue, 0, len(defaultValues))
	for _, value := range defaultValues {
		values = append(values, NewSelectMenuDefaultRole(value))
	}
	c.DefaultValues = values
	return c
}

// AddDefaultValue returns a new [RoleSelectMenuComponent] with the provided default value added.
func (c RoleSelectMenuComponent) AddDefaultValue(defaultValue snowflake.ID) RoleSelectMenuComponent {
	c.DefaultValues = append(c.DefaultValues, NewSelectMenuDefaultRole(defaultValue))
	return c
}

// RemoveDefaultValue returns a new [RoleSelectMenuComponent] with the provided default value at the index removed.
func (c RoleSelectMenuComponent) RemoveDefaultValue(index int) RoleSelectMenuComponent {
	if len(c.DefaultValues) > index {
		c.DefaultValues = append(c.DefaultValues[:index], c.DefaultValues[index+1:]...)
	}
	return c
}

// WithID returns a new [RoleSelectMenuComponent] with the provided ID.
func (c RoleSelectMenuComponent) WithID(id int) RoleSelectMenuComponent {
	c.ID = id
	return c
}

// WithRequired returns a new [RoleSelectMenuComponent] with the provided required value.
func (c RoleSelectMenuComponent) WithRequired(required bool) RoleSelectMenuComponent {
	c.Required = required
	return c
}

var (
	_ Component            = (*MentionableSelectMenuComponent)(nil)
	_ InteractiveComponent = (*MentionableSelectMenuComponent)(nil)
	_ SelectMenuComponent  = (*MentionableSelectMenuComponent)(nil)
	_ LabelSubComponent    = (*MentionableSelectMenuComponent)(nil)
)

// NewMentionableSelectMenu builds a new [MentionableSelectMenuComponent] from the provided values.
func NewMentionableSelectMenu(customID string, placeholder string) MentionableSelectMenuComponent {
	return MentionableSelectMenuComponent{
		CustomID:    customID,
		Placeholder: placeholder,
	}
}

// MentionableSelectMenuComponent is an interactive component that allows users to select one or more mentionables ([User] and [Role] values) in a [Message] or modal.
// Options are automatically populated based on available mentionables in the server.
//
// See: https://discord.com/developers/docs/components/reference#mentionable-select
type MentionableSelectMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitzero"`
	// CustomID is the ID for the select menu; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Placeholder is the placeholder text if nothing is selected; max 150 characters.
	Placeholder string `json:"placeholder,omitzero"`
	// DefaultValues is a list of [SelectMenuDefaultValue] values for auto-populated select menu components;
	// the number of default values must be in the range defined by MinValues and MaxValues.
	DefaultValues []SelectMenuDefaultValue `json:"default_values,omitempty"`
	// MinValues is the minimum number of items that must be chosen (defaults to 1); min 0, max 25.
	MinValues *int `json:"min_values,omitzero"`
	// MaxValues is the maximum number of items that can be chosen (defaults to 1); max 25.
	MaxValues int `json:"max_values,omitzero"`
	// Required is whether the mentionable select is required to answer in a modal (defaults to true).
	Required bool `json:"required"`
	// Disabled is whether the select menu is disabled in a message (defaults to false).
	Disabled bool `json:"disabled"`
	// Values are the IDs of the selected mentionables.
	// Only set when the [MentionableSelectMenuComponent] is received from an [InteractionTypeModalSubmit].
	Values []snowflake.ID `json:"values,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c MentionableSelectMenuComponent) MarshalJSONTo(enc *jsontext.Encoder) error {
	type component MentionableSelectMenuComponent
	return json.MarshalEncode(enc, struct {
		Type ComponentType `json:"type"`
		component
	}{
		Type:      c.Type(),
		component: component(c),
	})
}

// Type returns the [ComponentType] of the [MentionableSelectMenuComponent].
func (MentionableSelectMenuComponent) Type() ComponentType {
	return ComponentTypeMentionableSelectMenu
}

// GetID returns the id of the [MentionableSelectMenuComponent].
func (c MentionableSelectMenuComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [MentionableSelectMenuComponent].
func (c MentionableSelectMenuComponent) GetCustomID() string {
	return c.CustomID
}

func (MentionableSelectMenuComponent) component()             {}
func (MentionableSelectMenuComponent) interactiveComponent()  {}
func (MentionableSelectMenuComponent) actionRowSubComponent() {}
func (MentionableSelectMenuComponent) selectMenuComponent()   {}
func (MentionableSelectMenuComponent) labelSubComponent()     {}

// WithCustomID returns a new [MentionableSelectMenuComponent] with the provided customID.
func (c MentionableSelectMenuComponent) WithCustomID(customID string) MentionableSelectMenuComponent {
	c.CustomID = customID
	return c
}

// WithPlaceholder returns a new [MentionableSelectMenuComponent] with the provided placeholder.
func (c MentionableSelectMenuComponent) WithPlaceholder(placeholder string) MentionableSelectMenuComponent {
	c.Placeholder = placeholder
	return c
}

// WithMinValues returns a new [MentionableSelectMenuComponent] with the provided minValue.
func (c MentionableSelectMenuComponent) WithMinValues(minValue int) MentionableSelectMenuComponent {
	c.MinValues = &minValue
	return c
}

// WithMaxValues returns a new [MentionableSelectMenuComponent] with the provided maxValue.
func (c MentionableSelectMenuComponent) WithMaxValues(maxValue int) MentionableSelectMenuComponent {
	c.MaxValues = maxValue
	return c
}

// AsEnabled returns a new [MentionableSelectMenuComponent] but enabled.
func (c MentionableSelectMenuComponent) AsEnabled() MentionableSelectMenuComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [MentionableSelectMenuComponent] but disabled.
func (c MentionableSelectMenuComponent) AsDisabled() MentionableSelectMenuComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [MentionableSelectMenuComponent] with the provided disabled.
func (c MentionableSelectMenuComponent) WithDisabled(disabled bool) MentionableSelectMenuComponent {
	c.Disabled = disabled
	return c
}

// SetDefaultValues returns a new [MentionableSelectMenuComponent] with the provided [SelectMenuDefaultValue] values.
func (c MentionableSelectMenuComponent) SetDefaultValues(defaultValues ...SelectMenuDefaultValue) MentionableSelectMenuComponent {
	c.DefaultValues = defaultValues
	return c
}

// AddDefaultValue returns a new [MentionableSelectMenuComponent] with the provided default value added.
// A [SelectMenuDefaultValue] can easily be constructed using helpers like [NewSelectMenuDefaultUser] or [NewSelectMenuDefaultRole].
func (c MentionableSelectMenuComponent) AddDefaultValue(value SelectMenuDefaultValue) MentionableSelectMenuComponent {
	c.DefaultValues = append(c.DefaultValues, value)
	return c
}

// RemoveDefaultValue returns a new [MentionableSelectMenuComponent] with the provided default value at the index removed.
func (c MentionableSelectMenuComponent) RemoveDefaultValue(index int) MentionableSelectMenuComponent {
	if len(c.DefaultValues) > index {
		c.DefaultValues = append(c.DefaultValues[:index], c.DefaultValues[index+1:]...)
	}
	return c
}

// WithID returns a new [MentionableSelectMenuComponent] with the provided ID.
func (c MentionableSelectMenuComponent) WithID(id int) MentionableSelectMenuComponent {
	c.ID = id
	return c
}

// WithRequired returns a new [MentionableSelectMenuComponent] with the provided required value.
func (c MentionableSelectMenuComponent) WithRequired(required bool) MentionableSelectMenuComponent {
	c.Required = required
	return c
}

var (
	_ Component            = (*ChannelSelectMenuComponent)(nil)
	_ InteractiveComponent = (*ChannelSelectMenuComponent)(nil)
	_ SelectMenuComponent  = (*ChannelSelectMenuComponent)(nil)
	_ LabelSubComponent    = (*ChannelSelectMenuComponent)(nil)
)

// NewChannelSelectMenu builds a new [ChannelSelectMenuComponent] from the provided values.
func NewChannelSelectMenu(customID string, placeholder string) ChannelSelectMenuComponent {
	return ChannelSelectMenuComponent{
		CustomID:    customID,
		Placeholder: placeholder,
	}
}

// ChannelSelectMenuComponent is an interactive component that allows users to select one or more [Channel] values in a [Message] or modal.
// Options are automatically populated based on available channels in the server and can be filtered by [ChannelType].
//
// See: https://discord.com/developers/docs/components/reference#channel-select
type ChannelSelectMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitzero"`
	// CustomID is the ID for the select menu; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Placeholder is the placeholder text if nothing is selected; max 150 characters.
	Placeholder string `json:"placeholder,omitzero"`
	// DefaultValues is a list of [SelectMenuDefaultValue] values for auto-populated select menu components;
	// the number of default values must be in the range defined by MinValues and MaxValues.
	DefaultValues []SelectMenuDefaultValue `json:"default_values,omitempty"`
	// MinValues is the minimum number of items that must be chosen (defaults to 1); min 0, max 25.
	MinValues *int `json:"min_values,omitzero"`
	// MaxValues is the maximum number of items that can be chosen (defaults to 1); max 25.
	MaxValues int `json:"max_values,omitzero"`
	// ChannelTypes is the list of [ChannelType] values to include in the channel select component.
	ChannelTypes []ChannelType `json:"channel_types,omitempty"`
	// Required is whether the channel select is required to answer in a modal (defaults to true).
	Required bool `json:"required"`
	// Disabled is whether the select menu is disabled in a message (defaults to false).
	Disabled bool `json:"disabled"`
	// Values are the IDs of the selected channels ([Channel]).
	// Only set when the [ChannelSelectMenuComponent] is received from an [InteractionTypeModalSubmit].
	Values []snowflake.ID `json:"values,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c ChannelSelectMenuComponent) MarshalJSONTo(enc *jsontext.Encoder) error {
	type component ChannelSelectMenuComponent
	return json.MarshalEncode(enc, struct {
		Type ComponentType `json:"type"`
		component
	}{
		Type:      c.Type(),
		component: component(c),
	})
}

// Type returns the [ComponentType] of the [ChannelSelectMenuComponent].
func (ChannelSelectMenuComponent) Type() ComponentType {
	return ComponentTypeChannelSelectMenu
}

// GetID returns the id of the [ChannelSelectMenuComponent].
func (c ChannelSelectMenuComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [ChannelSelectMenuComponent].
func (c ChannelSelectMenuComponent) GetCustomID() string {
	return c.CustomID
}

func (ChannelSelectMenuComponent) component()             {}
func (ChannelSelectMenuComponent) interactiveComponent()  {}
func (ChannelSelectMenuComponent) actionRowSubComponent() {}
func (ChannelSelectMenuComponent) selectMenuComponent()   {}
func (ChannelSelectMenuComponent) labelSubComponent()     {}

// WithCustomID returns a new [ChannelSelectMenuComponent] with the provided customID.
func (c ChannelSelectMenuComponent) WithCustomID(customID string) ChannelSelectMenuComponent {
	c.CustomID = customID
	return c
}

// WithPlaceholder returns a new [ChannelSelectMenuComponent] with the provided placeholder.
func (c ChannelSelectMenuComponent) WithPlaceholder(placeholder string) ChannelSelectMenuComponent {
	c.Placeholder = placeholder
	return c
}

// WithMinValues returns a new [ChannelSelectMenuComponent] with the provided minValue.
func (c ChannelSelectMenuComponent) WithMinValues(minValue int) ChannelSelectMenuComponent {
	c.MinValues = &minValue
	return c
}

// WithMaxValues returns a new [ChannelSelectMenuComponent] with the provided maxValue.
func (c ChannelSelectMenuComponent) WithMaxValues(maxValue int) ChannelSelectMenuComponent {
	c.MaxValues = maxValue
	return c
}

// AsEnabled returns a new [ChannelSelectMenuComponent] but enabled.
func (c ChannelSelectMenuComponent) AsEnabled() ChannelSelectMenuComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [ChannelSelectMenuComponent] but disabled.
func (c ChannelSelectMenuComponent) AsDisabled() ChannelSelectMenuComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [ChannelSelectMenuComponent] with the provided disabled.
func (c ChannelSelectMenuComponent) WithDisabled(disabled bool) ChannelSelectMenuComponent {
	c.Disabled = disabled
	return c
}

// WithChannelTypes returns a new [ChannelSelectMenuComponent] with the provided [ChannelType] values.
func (c ChannelSelectMenuComponent) WithChannelTypes(channelTypes ...ChannelType) ChannelSelectMenuComponent {
	c.ChannelTypes = channelTypes
	return c
}

// SetDefaultValues returns a new [ChannelSelectMenuComponent] with the provided default values.
func (c ChannelSelectMenuComponent) SetDefaultValues(defaultValues ...snowflake.ID) ChannelSelectMenuComponent {
	values := make([]SelectMenuDefaultValue, 0, len(defaultValues))
	for _, value := range defaultValues {
		values = append(values, NewSelectMenuDefaultChannel(value))
	}
	c.DefaultValues = values
	return c
}

// AddDefaultValue returns a new [ChannelSelectMenuComponent] with the provided default value added.
func (c ChannelSelectMenuComponent) AddDefaultValue(defaultValue snowflake.ID) ChannelSelectMenuComponent {
	c.DefaultValues = append(c.DefaultValues, NewSelectMenuDefaultChannel(defaultValue))
	return c
}

// RemoveDefaultValue returns a new [ChannelSelectMenuComponent] with the provided default value at the index removed.
func (c ChannelSelectMenuComponent) RemoveDefaultValue(index int) ChannelSelectMenuComponent {
	if len(c.DefaultValues) > index {
		c.DefaultValues = append(c.DefaultValues[:index], c.DefaultValues[index+1:]...)
	}
	return c
}

// WithID returns a new [ChannelSelectMenuComponent] with the provided ID.
func (c ChannelSelectMenuComponent) WithID(id int) ChannelSelectMenuComponent {
	c.ID = id
	return c
}

// WithRequired returns a new [ChannelSelectMenuComponent] with the provided required value.
func (c ChannelSelectMenuComponent) WithRequired(required bool) ChannelSelectMenuComponent {
	c.Required = required
	return c
}

// SelectMenuDefaultValue is a default value for auto-populated select menu components.
//
// See: https://discord.com/developers/docs/components/reference#user-select-select-default-value-structure
type SelectMenuDefaultValue struct {
	// Type is the [SelectMenuDefaultValueType] of value that ID represents.
	Type SelectMenuDefaultValueType `json:"type"`
	// ID is the ID of a [User], [Role], or [Channel].
	ID snowflake.ID `json:"id"`
}

// SelectMenuDefaultValueType is the type of value a [SelectMenuDefaultValue] represents.
//
// See: https://discord.com/developers/docs/components/reference#user-select-select-default-value-structure
type SelectMenuDefaultValueType string

// Supported [SelectMenuDefaultValueType] values.
const (
	// SelectMenuDefaultValueTypeUser means the ID represents a [User].
	SelectMenuDefaultValueTypeUser SelectMenuDefaultValueType = "user"
	// SelectMenuDefaultValueTypeRole means the ID represents a [Role].
	SelectMenuDefaultValueTypeRole SelectMenuDefaultValueType = "role"
	// SelectMenuDefaultValueTypeChannel means the ID represents a [Channel].
	SelectMenuDefaultValueTypeChannel SelectMenuDefaultValueType = "channel"
)

// NewSelectMenuDefaultUser returns a new [SelectMenuDefaultValue] of type [SelectMenuDefaultValueTypeUser].
func NewSelectMenuDefaultUser(id snowflake.ID) SelectMenuDefaultValue {
	return SelectMenuDefaultValue{
		Type: SelectMenuDefaultValueTypeUser,
		ID:   id,
	}
}

// NewSelectMenuDefaultRole returns a new [SelectMenuDefaultValue] of type [SelectMenuDefaultValueTypeRole].
func NewSelectMenuDefaultRole(id snowflake.ID) SelectMenuDefaultValue {
	return SelectMenuDefaultValue{
		Type: SelectMenuDefaultValueTypeRole,
		ID:   id,
	}
}

// NewSelectMenuDefaultChannel returns a new [SelectMenuDefaultValue] of type [SelectMenuDefaultValueTypeChannel].
func NewSelectMenuDefaultChannel(id snowflake.ID) SelectMenuDefaultValue {
	return SelectMenuDefaultValue{
		Type: SelectMenuDefaultValueTypeChannel,
		ID:   id,
	}
}
