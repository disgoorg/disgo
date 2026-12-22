package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/omit"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ApplicationCommandUpdate is used to edit a global or [Guild] [ApplicationCommand].
// All fields are optional, but any fields provided will entirely overwrite the existing values of those fields.
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command-json-params
type ApplicationCommandUpdate interface {
	json.MarshalerTo
	// Type returns the [ApplicationCommandType] of the command.
	Type() ApplicationCommandType
	// CommandName returns the name of the command.
	CommandName() *string
	applicationCommandUpdate()
}

// unmarshalApplicationCommandUpdate unmarshals the next value of dec into the concrete [ApplicationCommandUpdate] type depending on its [ApplicationCommandType].
// A missing type is a slash command, like for Discord.
func unmarshalApplicationCommandUpdate(dec *jsontext.Decoder) (ApplicationCommandUpdate, error) {
	t := ApplicationCommandTypeSlash
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case ApplicationCommandTypeSlash:
		return unmarshalTo[SlashCommandUpdate](dec)
	case ApplicationCommandTypeUser:
		return unmarshalTo[UserCommandUpdate](dec)
	case ApplicationCommandTypeMessage:
		return unmarshalTo[MessageCommandUpdate](dec)
	case ApplicationCommandTypePrimaryEntryPoint:
		return unmarshalTo[EntryPointCommandUpdate](dec)
	default:
		return nil, fmt.Errorf("unknown application command type %d", t)
	}
}

// SlashCommandUpdate is used to edit a [SlashCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command-json-params
type SlashCommandUpdate struct {
	// Name is the name of the command, 1-32 characters.
	Name *string `json:"name,omitzero"`
	// NameLocalizations is the [Locale] localization dictionary for the [SlashCommandUpdate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations omit.Omit[map[Locale]string] `json:"name_localizations,omitzero"`
	// Description is the 1-100 character description of the command.
	Description *string `json:"description,omitzero"`
	// DescriptionLocalizations is the [Locale] localization dictionary for the [SlashCommandUpdate.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations omit.Omit[map[Locale]string] `json:"description_localizations,omitzero"`
	// Options are the parameters ([ApplicationCommandOption]) for the command, max of 25.
	Options omit.Omit[[]ApplicationCommandOption] `json:"options,omitzero"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes omit.Omit[[]ApplicationIntegrationType] `json:"integration_types,omitzero"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts omit.Omit[[]InteractionContextType] `json:"contexts,omitzero"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c SlashCommandUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type slashCommandUpdate SlashCommandUpdate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		slashCommandUpdate
	}{
		Type:               c.Type(),
		slashCommandUpdate: slashCommandUpdate(c),
	})
}

// Type returns [ApplicationCommandTypeSlash].
func (SlashCommandUpdate) Type() ApplicationCommandType {
	return ApplicationCommandTypeSlash
}

// CommandName returns the name of the command.
func (c SlashCommandUpdate) CommandName() *string {
	return c.Name
}

func (SlashCommandUpdate) applicationCommandUpdate() {}

// UserCommandUpdate is used to edit a [UserCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command-json-params
type UserCommandUpdate struct {
	// Name is the name of the command, 1-32 characters.
	Name *string `json:"name,omitzero"`
	// NameLocalizations is the [Locale] localization dictionary for the [UserCommandUpdate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations omit.Omit[map[Locale]string] `json:"name_localizations,omitzero"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes omit.Omit[[]ApplicationIntegrationType] `json:"integration_types,omitzero"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts omit.Omit[[]InteractionContextType] `json:"contexts,omitzero"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c UserCommandUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type userCommandUpdate UserCommandUpdate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		userCommandUpdate
	}{
		Type:              c.Type(),
		userCommandUpdate: userCommandUpdate(c),
	})
}

// Type returns [ApplicationCommandTypeUser].
func (UserCommandUpdate) Type() ApplicationCommandType {
	return ApplicationCommandTypeUser
}

// CommandName returns the name of the command.
func (c UserCommandUpdate) CommandName() *string {
	return c.Name
}

func (UserCommandUpdate) applicationCommandUpdate() {}

// MessageCommandUpdate is used to edit a [MessageCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command-json-params
type MessageCommandUpdate struct {
	// Name is the name of the command, 1-32 characters.
	Name *string `json:"name,omitzero"`
	// NameLocalizations is the [Locale] localization dictionary for the [MessageCommandUpdate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations omit.Omit[map[Locale]string] `json:"name_localizations,omitzero"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes omit.Omit[[]ApplicationIntegrationType] `json:"integration_types,omitzero"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts omit.Omit[[]InteractionContextType] `json:"contexts,omitzero"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c MessageCommandUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type messageCommandUpdate MessageCommandUpdate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		messageCommandUpdate
	}{
		Type:                 c.Type(),
		messageCommandUpdate: messageCommandUpdate(c),
	})
}

// Type returns [ApplicationCommandTypeMessage].
func (MessageCommandUpdate) Type() ApplicationCommandType {
	return ApplicationCommandTypeMessage
}

// CommandName returns the name of the command.
func (c MessageCommandUpdate) CommandName() *string {
	return c.Name
}

func (MessageCommandUpdate) applicationCommandUpdate() {}

// EntryPointCommandUpdate is used to edit an [EntryPointCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command-json-params
type EntryPointCommandUpdate struct {
	// Name is the name of the command, 1-32 characters.
	Name *string `json:"name,omitzero"`
	// NameLocalizations is the [Locale] localization dictionary for the [EntryPointCommandUpdate.Name] field.
	// Values follow the same restrictions as Name.
	NameLocalizations omit.Omit[map[Locale]string] `json:"name_localizations,omitzero"`
	// DefaultMemberPermissions is the set of [Permissions] represented as a bit set.
	DefaultMemberPermissions omit.Omit[*Permissions] `json:"default_member_permissions,omitzero"`
	// IntegrationTypes are the installation contexts ([ApplicationIntegrationType]) where the command is available.
	IntegrationTypes omit.Omit[[]ApplicationIntegrationType] `json:"integration_types,omitzero"`
	// Contexts are the interaction contexts ([InteractionContextType]) where the command can be used.
	Contexts omit.Omit[[]InteractionContextType] `json:"contexts,omitzero"`
	// NSFW indicates whether the command is age-restricted.
	NSFW *bool `json:"nsfw,omitzero"`
	// Handler is the [EntryPointCommandHandlerType] that determines whether the interaction is handled by the app's interactions handler or by Discord.
	Handler *EntryPointCommandHandlerType `json:"handler,omitzero"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c EntryPointCommandUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type entryPointCommandUpdate EntryPointCommandUpdate
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandType `json:"type"`
		entryPointCommandUpdate
	}{
		Type:                    c.Type(),
		entryPointCommandUpdate: entryPointCommandUpdate(c),
	})
}

// Type returns [ApplicationCommandTypePrimaryEntryPoint].
func (EntryPointCommandUpdate) Type() ApplicationCommandType {
	return ApplicationCommandTypePrimaryEntryPoint
}

// CommandName returns the name of the command.
func (c EntryPointCommandUpdate) CommandName() *string {
	return c.Name
}

func (EntryPointCommandUpdate) applicationCommandUpdate() {}
