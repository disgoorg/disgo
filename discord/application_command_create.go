package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/omit"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ApplicationCommandCreate is used to create a new global or [Guild] [ApplicationCommand].
// Creating a command with the same name as an existing command for your application will overwrite the old command.
//
// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command-json-params
type ApplicationCommandCreate interface {
	json.MarshalerTo
	// Type returns the [ApplicationCommandType] of the command.
	Type() ApplicationCommandType
	// CommandName returns the name of the command.
	CommandName() string
	applicationCommandCreate()
}

// unmarshalApplicationCommandCreate unmarshals the next value of dec into the concrete [ApplicationCommandCreate] type depending on its [ApplicationCommandType].
// A missing type is a slash command, like for Discord.
func unmarshalApplicationCommandCreate(dec *jsontext.Decoder) (ApplicationCommandCreate, error) {
	t := ApplicationCommandTypeSlash
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case ApplicationCommandTypeSlash:
		return unmarshalTo[SlashCommandCreate](dec)
	case ApplicationCommandTypeUser:
		return unmarshalTo[UserCommandCreate](dec)
	case ApplicationCommandTypeMessage:
		return unmarshalTo[MessageCommandCreate](dec)
	case ApplicationCommandTypePrimaryEntryPoint:
		return unmarshalTo[EntryPointCommandCreate](dec)
	default:
		return nil, fmt.Errorf("unknown application command type %d", t)
	}
}

// SlashCommandCreate is used to create a [SlashCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command-json-params
type SlashCommandCreate struct {
	// Name is the name of the command, 1-32 characters.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [SlashCommandCreate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the 1-100 character description of the command.
	Description string `json:"description"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [SlashCommandCreate.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
	// Options are the parameters ([ApplicationCommandOption]) for the command, max of 25.
	Options []ApplicationCommandOption `json:"options,omitempty"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	// Omitting it, sending nil (null) and sending 0 behave differently.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes []ApplicationIntegrationType `json:"integration_types,omitempty"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts []InteractionContextType `json:"contexts,omitempty"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c SlashCommandCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type slashCommandCreate SlashCommandCreate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		slashCommandCreate
	}{
		Type:               c.Type(),
		slashCommandCreate: slashCommandCreate(c),
	})
}

// Type returns [ApplicationCommandTypeSlash].
func (SlashCommandCreate) Type() ApplicationCommandType {
	return ApplicationCommandTypeSlash
}

// CommandName returns the name of the command.
func (c SlashCommandCreate) CommandName() string {
	return c.Name
}

func (SlashCommandCreate) applicationCommandCreate() {}

// UserCommandCreate is used to create a [UserCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command-json-params
type UserCommandCreate struct {
	// Name is the name of the command, 1-32 characters.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [UserCommandCreate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes []ApplicationIntegrationType `json:"integration_types,omitempty"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts []InteractionContextType `json:"contexts,omitempty"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c UserCommandCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type userCommandCreate UserCommandCreate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		userCommandCreate
	}{
		Type:              c.Type(),
		userCommandCreate: userCommandCreate(c),
	})
}

// Type returns [ApplicationCommandTypeUser].
func (UserCommandCreate) Type() ApplicationCommandType {
	return ApplicationCommandTypeUser
}

// CommandName returns the name of the command.
func (c UserCommandCreate) CommandName() string {
	return c.Name
}

func (UserCommandCreate) applicationCommandCreate() {}

// MessageCommandCreate is used to create a [MessageCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command-json-params
type MessageCommandCreate struct {
	// Name is the name of the command, 1-32 characters.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [MessageCommandCreate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes []ApplicationIntegrationType `json:"integration_types,omitempty"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts []InteractionContextType `json:"contexts,omitempty"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c MessageCommandCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type messageCommandCreate MessageCommandCreate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		messageCommandCreate
	}{
		Type:                 c.Type(),
		messageCommandCreate: messageCommandCreate(c),
	})
}

// Type returns [ApplicationCommandTypeMessage].
func (MessageCommandCreate) Type() ApplicationCommandType {
	return ApplicationCommandTypeMessage
}

// CommandName returns the name of the command.
func (c MessageCommandCreate) CommandName() string {
	return c.Name
}

func (MessageCommandCreate) applicationCommandCreate() {}

// EntryPointCommandCreate is used to create an [EntryPointCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command-json-params
type EntryPointCommandCreate struct {
	// Name is the name of the command, 1-32 characters.
	Name string `json:"name"`
	// NameLocalizations is the [Locale] localization dictionary for the [EntryPointCommandCreate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes []ApplicationIntegrationType `json:"integration_types,omitempty"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts []InteractionContextType `json:"contexts,omitempty"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// Handler is the [EntryPointCommandHandlerType] that determines whether the interaction is handled by the app's interactions handler or by Discord.
	Handler EntryPointCommandHandlerType `json:"handler,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c EntryPointCommandCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type entryPointCommandCreate EntryPointCommandCreate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		entryPointCommandCreate
	}{
		Type:                    c.Type(),
		entryPointCommandCreate: entryPointCommandCreate(c),
	})
}

// Type returns [ApplicationCommandTypePrimaryEntryPoint].
func (EntryPointCommandCreate) Type() ApplicationCommandType {
	return ApplicationCommandTypePrimaryEntryPoint
}

// CommandName returns the name of the command.
func (c EntryPointCommandCreate) CommandName() string {
	return c.Name
}

func (EntryPointCommandCreate) applicationCommandCreate() {}
