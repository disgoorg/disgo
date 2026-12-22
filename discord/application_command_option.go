package discord

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ApplicationCommandOptionType specifies the type of an [ApplicationCommandOption].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-type
type ApplicationCommandOptionType int

// All [ApplicationCommandOptionType] values.
const (
	// ApplicationCommandOptionTypeSubCommand is a subcommand (SUB_COMMAND).
	ApplicationCommandOptionTypeSubCommand ApplicationCommandOptionType = iota + 1
	// ApplicationCommandOptionTypeSubCommandGroup is a subcommand group (SUB_COMMAND_GROUP).
	ApplicationCommandOptionTypeSubCommandGroup
	// ApplicationCommandOptionTypeString is a string option (STRING).
	ApplicationCommandOptionTypeString
	// ApplicationCommandOptionTypeInt is an integer option (INTEGER). Any integer between -2^53+1 and 2^53-1.
	ApplicationCommandOptionTypeInt
	// ApplicationCommandOptionTypeBool is a boolean option (BOOLEAN).
	ApplicationCommandOptionTypeBool
	// ApplicationCommandOptionTypeUser is a [User] option (USER).
	ApplicationCommandOptionTypeUser
	// ApplicationCommandOptionTypeChannel is a [Channel] option (CHANNEL). Includes all channel types ([ChannelType]) + categories.
	ApplicationCommandOptionTypeChannel
	// ApplicationCommandOptionTypeRole is a [Role] option (ROLE).
	ApplicationCommandOptionTypeRole
	// ApplicationCommandOptionTypeMentionable is a mentionable option (MENTIONABLE). Includes users ([User]) and roles ([Role]).
	ApplicationCommandOptionTypeMentionable
	// ApplicationCommandOptionTypeFloat is a number option (NUMBER). Any double between -2^53 and 2^53.
	ApplicationCommandOptionTypeFloat
	// ApplicationCommandOptionTypeAttachment is an [Attachment] option (ATTACHMENT).
	ApplicationCommandOptionTypeAttachment
)

// ApplicationCommandOption is an option (parameter, subcommand or subcommand group) of a [SlashCommand].
// Required options must be listed before optional options.
//
// Unmarshalling JSON into an ApplicationCommandOption needs [UnmarshalOptions]. disgo types containing an ApplicationCommandOption apply them on their own.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOption interface {
	json.MarshalerTo
	// Type returns the [ApplicationCommandOptionType] of the option.
	Type() ApplicationCommandOptionType
	// OptionName returns the 1-32 character name of the option.
	OptionName() string
	// OptionDescription returns the 1-100 character description of the option.
	OptionDescription() string
	applicationCommandOption()
}

// unmarshalApplicationCommandOption unmarshals the next value of dec into the concrete [ApplicationCommandOption] type.
// It unmarshals the [ApplicationCommandOption] into the concrete type depending on its [ApplicationCommandOptionType].
func unmarshalApplicationCommandOption(dec *jsontext.Decoder) (ApplicationCommandOption, error) {
	var oType ApplicationCommandOptionType
	dec, err := jsonhelper.PeekField(dec, "type", &oType)
	if err != nil {
		return nil, err
	}

	var applicationCommandOption ApplicationCommandOption

	switch oType {
	case ApplicationCommandOptionTypeSubCommand:
		var v ApplicationCommandOptionSubCommand
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeSubCommandGroup:
		var v ApplicationCommandOptionSubCommandGroup
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeString:
		var v ApplicationCommandOptionString
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeInt:
		var v ApplicationCommandOptionInt
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeBool:
		var v ApplicationCommandOptionBool
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeUser:
		var v ApplicationCommandOptionUser
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeChannel:
		var v ApplicationCommandOptionChannel
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeRole:
		var v ApplicationCommandOptionRole
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeMentionable:
		var v ApplicationCommandOptionMentionable
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeFloat:
		var v ApplicationCommandOptionFloat
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	case ApplicationCommandOptionTypeAttachment:
		var v ApplicationCommandOptionAttachment
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v

	default:
		var v UnknownApplicationCommandOption
		err = json.UnmarshalDecode(dec, &v)
		applicationCommandOption = v
	}

	if err != nil {
		return nil, err
	}

	return applicationCommandOption, nil
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionSubCommand)(nil)

// ApplicationCommandOptionSubCommand is a subcommand [ApplicationCommandOption] ([ApplicationCommandOptionTypeSubCommand]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionSubCommand struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionSubCommand.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionSubCommand.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Options are the parameters ([ApplicationCommandOption]) of the subcommand; up to 25.
	Options []ApplicationCommandOption `json:"options,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionSubCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionSubCommand ApplicationCommandOptionSubCommand
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionSubCommand
	}{
		Type:                               o.Type(),
		applicationCommandOptionSubCommand: applicationCommandOptionSubCommand(o),
	})
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (o *ApplicationCommandOptionSubCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type applicationCommandOptionSubCommand ApplicationCommandOptionSubCommand
	*o = ApplicationCommandOptionSubCommand{}
	return json.UnmarshalDecode(dec, (*applicationCommandOptionSubCommand)(o), UnmarshalOptions)
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionSubCommand) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionSubCommand) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionSubCommand) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeSubCommand].
func (ApplicationCommandOptionSubCommand) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeSubCommand
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionSubCommandGroup)(nil)

// ApplicationCommandOptionSubCommandGroup is a subcommand group [ApplicationCommandOption] ([ApplicationCommandOptionTypeSubCommandGroup]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionSubCommandGroup struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionSubCommandGroup.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionSubCommandGroup.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Options are the subcommands ([ApplicationCommandOptionSubCommand]) of the subcommand group; up to 25.
	Options []ApplicationCommandOptionSubCommand `json:"options,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionSubCommandGroup) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionSubCommandGroup ApplicationCommandOptionSubCommandGroup
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionSubCommandGroup
	}{
		Type:                                    o.Type(),
		applicationCommandOptionSubCommandGroup: applicationCommandOptionSubCommandGroup(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionSubCommandGroup) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionSubCommandGroup) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionSubCommandGroup) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeSubCommandGroup].
func (ApplicationCommandOptionSubCommandGroup) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeSubCommandGroup
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionString)(nil)

// ApplicationCommandOptionString is a string [ApplicationCommandOption] ([ApplicationCommandOptionTypeString]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionString struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionString.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionString.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
	// Choices are the choices ([ApplicationCommandOptionChoiceString]) for the user to pick from, max 25.
	Choices []ApplicationCommandOptionChoiceString `json:"choices,omitempty"`
	// Autocomplete is whether autocomplete interactions are enabled for this option.
	// It may not be set to true if [ApplicationCommandOptionString.Choices] are present.
	Autocomplete bool `json:"autocomplete,omitzero"`
	// MinLength is the minimum allowed length (minimum of 0, maximum of 6000).
	MinLength *int `json:"min_length,omitzero"`
	// MaxLength is the maximum allowed length (minimum of 1, maximum of 6000).
	MaxLength *int `json:"max_length,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionString) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionString ApplicationCommandOptionString
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionString
	}{
		Type:                           o.Type(),
		applicationCommandOptionString: applicationCommandOptionString(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionString) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionString) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionString) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeString].
func (ApplicationCommandOptionString) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeString
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionInt)(nil)

// ApplicationCommandOptionInt is an integer [ApplicationCommandOption] ([ApplicationCommandOptionTypeInt]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionInt struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionInt.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionInt.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
	// Choices are the choices ([ApplicationCommandOptionChoiceInt]) for the user to pick from, max 25.
	Choices []ApplicationCommandOptionChoiceInt `json:"choices,omitempty"`
	// Autocomplete is whether autocomplete interactions are enabled for this option.
	// It may not be set to true if [ApplicationCommandOptionInt.Choices] are present.
	Autocomplete bool `json:"autocomplete,omitzero"`
	// MinValue is the minimum value permitted.
	MinValue *int `json:"min_value,omitzero"`
	// MaxValue is the maximum value permitted.
	MaxValue *int `json:"max_value,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionInt) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionInt ApplicationCommandOptionInt
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionInt
	}{
		Type:                        o.Type(),
		applicationCommandOptionInt: applicationCommandOptionInt(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionInt) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionInt) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionInt) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeInt].
func (ApplicationCommandOptionInt) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeInt
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionBool)(nil)

// ApplicationCommandOptionBool is a boolean [ApplicationCommandOption] ([ApplicationCommandOptionTypeBool]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionBool struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionBool.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionBool.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionBool) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionBool ApplicationCommandOptionBool
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionBool
	}{
		Type:                         o.Type(),
		applicationCommandOptionBool: applicationCommandOptionBool(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionBool) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionBool) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionBool) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeBool].
func (ApplicationCommandOptionBool) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeBool
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionUser)(nil)

// ApplicationCommandOptionUser is a user [ApplicationCommandOption] ([ApplicationCommandOptionTypeUser]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionUser struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionUser.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionUser.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionUser) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionUser ApplicationCommandOptionUser
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionUser
	}{
		Type:                         o.Type(),
		applicationCommandOptionUser: applicationCommandOptionUser(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionUser) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionUser) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionUser) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeUser].
func (ApplicationCommandOptionUser) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeUser
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionChannel)(nil)

// ApplicationCommandOptionChannel is a channel [ApplicationCommandOption] ([ApplicationCommandOptionTypeChannel]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionChannel struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionChannel.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionChannel.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
	// ChannelTypes restricts the channels shown to these channel types ([ChannelType]).
	ChannelTypes []ChannelType `json:"channel_types,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionChannel ApplicationCommandOptionChannel
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionChannel
	}{
		Type:                            o.Type(),
		applicationCommandOptionChannel: applicationCommandOptionChannel(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionChannel) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionChannel) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionChannel) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeChannel].
func (ApplicationCommandOptionChannel) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeChannel
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionRole)(nil)

// ApplicationCommandOptionRole is a role [ApplicationCommandOption] ([ApplicationCommandOptionTypeRole]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionRole struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionRole.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionRole.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionRole) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionRole ApplicationCommandOptionRole
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionRole
	}{
		Type:                         o.Type(),
		applicationCommandOptionRole: applicationCommandOptionRole(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionRole) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionRole) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionRole) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeRole].
func (ApplicationCommandOptionRole) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeRole
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionMentionable)(nil)

// ApplicationCommandOptionMentionable is a mentionable [ApplicationCommandOption] ([ApplicationCommandOptionTypeMentionable]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionMentionable struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionMentionable.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionMentionable.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionMentionable) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionMentionable ApplicationCommandOptionMentionable
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionMentionable
	}{
		Type:                                o.Type(),
		applicationCommandOptionMentionable: applicationCommandOptionMentionable(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionMentionable) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionMentionable) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionMentionable) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeMentionable].
func (ApplicationCommandOptionMentionable) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeMentionable
}

var _ ApplicationCommandOption = (*ApplicationCommandOptionFloat)(nil)

// ApplicationCommandOptionFloat is a number [ApplicationCommandOption] ([ApplicationCommandOptionTypeFloat]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionFloat struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionFloat.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionFloat.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
	// Choices are the choices ([ApplicationCommandOptionChoiceFloat]) for the user to pick from, max 25.
	Choices []ApplicationCommandOptionChoiceFloat `json:"choices,omitempty"`
	// Autocomplete is whether autocomplete interactions are enabled for this option.
	// It may not be set to true if [ApplicationCommandOptionFloat.Choices] are present.
	Autocomplete bool `json:"autocomplete,omitzero"`
	// MinValue is the minimum value permitted.
	MinValue *float64 `json:"min_value,omitzero"`
	// MaxValue is the maximum value permitted.
	MaxValue *float64 `json:"max_value,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionFloat) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionFloat ApplicationCommandOptionFloat
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionFloat
	}{
		Type:                          o.Type(),
		applicationCommandOptionFloat: applicationCommandOptionFloat(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionFloat) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionFloat) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionFloat) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeFloat].
func (ApplicationCommandOptionFloat) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeFloat
}

// ApplicationCommandOptionChoice is a choice for the user to pick from for an [ApplicationCommandOption].
// If you specify choices for an option, they are the only valid values for a user to pick.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type ApplicationCommandOptionChoice interface {
	// ChoiceName returns the 1-100 character name of the choice.
	ChoiceName() string

	applicationCommandOptionChoice()
}

// unmarshalApplicationCommandOptionChoice unmarshals the next value of dec into the concrete [ApplicationCommandOptionChoice] type depending on its value.
// JSON does not tell whole floats from integers, so those become an [ApplicationCommandOptionChoiceInt].
func unmarshalApplicationCommandOptionChoice(dec *jsontext.Decoder) (ApplicationCommandOptionChoice, error) {
	var value jsontext.Value
	dec, err := jsonhelper.PeekField(dec, "value", &value)
	if err != nil {
		return nil, err
	}
	switch {
	case value.Kind() == '"':
		return unmarshalTo[ApplicationCommandOptionChoiceString](dec)
	case bytes.ContainsAny(value, ".eE"):
		return unmarshalTo[ApplicationCommandOptionChoiceFloat](dec)
	default:
		return unmarshalTo[ApplicationCommandOptionChoiceInt](dec)
	}
}

var _ ApplicationCommandOptionChoice = (*ApplicationCommandOptionChoiceInt)(nil)

// ApplicationCommandOptionChoiceInt is a choice for an [ApplicationCommandOptionInt].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type ApplicationCommandOptionChoiceInt struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionChoiceInt.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice.
	Value int `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c ApplicationCommandOptionChoiceInt) ChoiceName() string {
	return c.Name
}

func (ApplicationCommandOptionChoiceInt) applicationCommandOptionChoice() {}

var _ ApplicationCommandOptionChoice = (*ApplicationCommandOptionChoiceString)(nil)

// ApplicationCommandOptionChoiceString is a choice for an [ApplicationCommandOptionString].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type ApplicationCommandOptionChoiceString struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionChoiceString.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice, up to 100 characters.
	Value string `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c ApplicationCommandOptionChoiceString) ChoiceName() string {
	return c.Name
}

func (ApplicationCommandOptionChoiceString) applicationCommandOptionChoice() {}

var _ ApplicationCommandOptionChoice = (*ApplicationCommandOptionChoiceInt)(nil)

// ApplicationCommandOptionChoiceFloat is a choice for an [ApplicationCommandOptionFloat].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type ApplicationCommandOptionChoiceFloat struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionChoiceFloat.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice.
	Value float64 `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c ApplicationCommandOptionChoiceFloat) ChoiceName() string {
	return c.Name
}

func (ApplicationCommandOptionChoiceFloat) applicationCommandOptionChoice() {}

// ApplicationCommandOptionAttachment is an attachment [ApplicationCommandOption] ([ApplicationCommandOptionTypeAttachment]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-structure
type ApplicationCommandOptionAttachment struct {
	// Name is the 1-32 character name of the option.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionAttachment.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the option.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [ApplicationCommandOptionAttachment.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Required is whether the parameter is required or optional, default false.
	Required bool `json:"required,omitzero"`
	// FileTypes are the file types ([FileType]) to filter for; can be [FileTypeGroupImage], [FileTypeGroupVideo], [FileTypeGroupAudio],
	// or any dot-prefixed extension such as ".pdf"; max 10. It only matches against the file extension.
	FileTypes []FileType `json:"file_types,omitempty"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (o ApplicationCommandOptionAttachment) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandOptionAttachment ApplicationCommandOptionAttachment
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandOptionType `json:"type"`
		applicationCommandOptionAttachment
	}{
		Type:                               o.Type(),
		applicationCommandOptionAttachment: applicationCommandOptionAttachment(o),
	})
}

// OptionName returns the name of the option.
func (o ApplicationCommandOptionAttachment) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o ApplicationCommandOptionAttachment) OptionDescription() string {
	return o.Description
}

func (ApplicationCommandOptionAttachment) applicationCommandOption() {}

// Type returns [ApplicationCommandOptionTypeAttachment].
func (ApplicationCommandOptionAttachment) Type() ApplicationCommandOptionType {
	return ApplicationCommandOptionTypeAttachment
}

var _ ApplicationCommandOption = (*UnknownApplicationCommandOption)(nil)

// UnknownApplicationCommandOption is an [ApplicationCommandOption] with a type the library does not recognize yet.
// [UnknownApplicationCommandOption.Data] holds the full payload, and [UnknownApplicationCommandOption.MarshalJSON] returns it when set.
type UnknownApplicationCommandOption struct {
	// OptionType is the [ApplicationCommandOptionType] of the option.
	OptionType ApplicationCommandOptionType `json:"type"`
	// Name is the name of the option.
	Name string `json:"name"`
	// Description is the description of the option.
	Description string `json:"description"`
	// Data is the full raw JSON payload of the option.
	Data jsontext.Value `json:"-"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (o *UnknownApplicationCommandOption) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	type unknownApplicationCommandOption UnknownApplicationCommandOption
	var v unknownApplicationCommandOption
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*o = UnknownApplicationCommandOption(v)
	o.Data = data.Clone()
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
// It returns Data if present, otherwise the known fields are marshalled.
func (o UnknownApplicationCommandOption) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(o.Data) > 0 {
		return enc.WriteValue(o.Data)
	}
	type unknownApplicationCommandOption UnknownApplicationCommandOption
	return json.MarshalEncode(enc, unknownApplicationCommandOption(o))
}

// OptionName returns the name of the option.
func (o UnknownApplicationCommandOption) OptionName() string {
	return o.Name
}

// OptionDescription returns the description of the option.
func (o UnknownApplicationCommandOption) OptionDescription() string {
	return o.Description
}

func (UnknownApplicationCommandOption) applicationCommandOption() {}

// Type returns the [ApplicationCommandOptionType] of the option.
func (o UnknownApplicationCommandOption) Type() ApplicationCommandOptionType {
	return o.OptionType
}
