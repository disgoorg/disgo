package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ApplicationCommandType is the type of an [ApplicationCommand].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-types
type ApplicationCommandType int

// All [ApplicationCommandType] values.
const (
	// ApplicationCommandTypeSlash (CHAT_INPUT) are slash commands ([SlashCommand]); a text-based command that shows up when a user types /.
	ApplicationCommandTypeSlash ApplicationCommandType = iota + 1
	// ApplicationCommandTypeUser is a UI-based command ([UserCommand]) that shows up when you right click or tap on a [User].
	ApplicationCommandTypeUser
	// ApplicationCommandTypeMessage is a UI-based command ([MessageCommand]) that shows up when you right click or tap on a [Message].
	ApplicationCommandTypeMessage
	// ApplicationCommandTypePrimaryEntryPoint is a UI-based command ([EntryPointCommand]) that represents the primary way to invoke an app's Activity.
	ApplicationCommandTypePrimaryEntryPoint
)

// ApplicationCommand is a native way to interact with apps in the Discord client.
// It is implemented by [SlashCommand], [UserCommand], [MessageCommand], [EntryPointCommand] and [UnknownApplicationCommand].
//
// Unmarshalling JSON into an ApplicationCommand needs [UnmarshalOptions]. disgo types containing an ApplicationCommand apply them on their own.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object
type ApplicationCommand interface {
	json.MarshalerTo
	// ID returns the unique ID of the command.
	ID() snowflake.ID
	// Type returns the [ApplicationCommandType] of the command.
	Type() ApplicationCommandType
	// ApplicationID returns the ID of the parent [Application].
	ApplicationID() snowflake.ID
	// GuildID returns the [Guild] ID of the command, if not global.
	GuildID() *snowflake.ID
	// Name returns the name of the command, 1-32 characters.
	Name() string
	// NameLocalizations returns the localization dictionary for the name field.
	// Values follow the same restrictions as [ApplicationCommand.Name].
	NameLocalizations() map[Locale]string
	// NameLocalized returns the name localized to the requester's [Locale].
	// It is only supplied by endpoints which do not return the full [ApplicationCommand.NameLocalizations].
	NameLocalized() string
	// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
	// which members ([Member]) need to use the command by default.
	DefaultMemberPermissions() Permissions
	// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
	//
	// Deprecated: Discord deprecated this field in favor of [ApplicationCommand.Contexts].
	DMPermission() bool
	// Version returns the autoincrementing version identifier updated during substantial record changes.
	Version() snowflake.ID
	// CreatedAt returns the creation time of the command, derived from its ID.
	CreatedAt() time.Time
	// NSFW returns whether the command is age-restricted.
	NSFW() bool
	// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
	IntegrationTypes() []ApplicationIntegrationType
	// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
	Contexts() []InteractionContextType
	applicationCommand()
}

// unmarshalApplicationCommand unmarshals the next value of dec into the concrete [ApplicationCommand] type.
// It unmarshals the [ApplicationCommand] into the concrete type depending on its [ApplicationCommandType].
func unmarshalApplicationCommand(dec *jsontext.Decoder) (ApplicationCommand, error) {
	data, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	var cType ApplicationCommandType
	if err := jsonhelper.UnmarshalField(data, "type", &cType); err != nil {
		return nil, err
	}

	var applicationCommand ApplicationCommand

	switch cType {
	case ApplicationCommandTypeSlash:
		var v SlashCommand
		err = json.Unmarshal(data, &v)
		applicationCommand = v

	case ApplicationCommandTypeUser:
		var v UserCommand
		err = json.Unmarshal(data, &v)
		applicationCommand = v

	case ApplicationCommandTypeMessage:
		var v MessageCommand
		err = json.Unmarshal(data, &v)
		applicationCommand = v

	case ApplicationCommandTypePrimaryEntryPoint:
		var v EntryPointCommand
		err = json.Unmarshal(data, &v)
		applicationCommand = v

	default:
		var v UnknownApplicationCommand
		err = json.Unmarshal(data, &v)
		applicationCommand = v
	}

	if err != nil {
		return nil, err
	}

	return applicationCommand, nil
}

var _ ApplicationCommand = (*SlashCommand)(nil)

// SlashCommand (CHAT_INPUT) is a text-based [ApplicationCommand] that shows up when a user types /.
// Slash commands are made up of a name, description, and a block of options.
//
// See: https://discord.com/developers/docs/interactions/application-commands#slash-commands
type SlashCommand struct {
	id                snowflake.ID
	applicationID     snowflake.ID
	guildID           *snowflake.ID
	name              string
	nameLocalizations map[Locale]string
	nameLocalized     string
	// Description is the description of the command, 1-100 characters.
	Description string
	// DescriptionLocalizations is the localization dictionary for the [SlashCommand.Description] field.
	// Values follow the same restrictions as Description.
	DescriptionLocalizations map[Locale]string
	// DescriptionLocalized is the description localized to the requester's [Locale].
	// It is only supplied by endpoints which do not return the full [SlashCommand.DescriptionLocalizations].
	DescriptionLocalized string
	// Options are the parameters ([ApplicationCommandOption]) for the command, max of 25.
	Options                  []ApplicationCommandOption
	defaultMemberPermissions Permissions
	dmPermission             bool
	nsfw                     bool
	integrationTypes         []ApplicationIntegrationType
	contexts                 []InteractionContextType
	version                  snowflake.ID
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *SlashCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawSlashCommand
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.applicationID = v.ApplicationID
	c.guildID = v.GuildID
	c.name = v.Name
	c.nameLocalizations = v.NameLocalizations
	c.nameLocalized = v.NameLocalized
	c.Description = v.Description
	c.DescriptionLocalizations = v.DescriptionLocalizations
	c.DescriptionLocalized = v.DescriptionLocalized
	c.Options = v.Options
	c.defaultMemberPermissions = v.DefaultMemberPermissions
	c.dmPermission = v.DMPermission
	c.nsfw = v.NSFW
	c.integrationTypes = v.IntegrationTypes
	c.contexts = v.Contexts
	c.version = v.Version
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c SlashCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawSlashCommand{
		ID:                       c.id,
		Type:                     c.Type(),
		ApplicationID:            c.applicationID,
		GuildID:                  c.guildID,
		Name:                     c.name,
		NameLocalizations:        c.nameLocalizations,
		NameLocalized:            c.nameLocalized,
		Description:              c.Description,
		DescriptionLocalizations: c.DescriptionLocalizations,
		DescriptionLocalized:     c.DescriptionLocalized,
		Options:                  c.Options,
		DefaultMemberPermissions: c.defaultMemberPermissions,
		DMPermission:             c.dmPermission,
		NSFW:                     c.nsfw,
		IntegrationTypes:         c.integrationTypes,
		Contexts:                 c.contexts,
		Version:                  c.version,
	})
}

// ID returns the unique ID of the command.
func (c SlashCommand) ID() snowflake.ID {
	return c.id
}

// Type returns [ApplicationCommandTypeSlash].
func (SlashCommand) Type() ApplicationCommandType {
	return ApplicationCommandTypeSlash
}

// ApplicationID returns the ID of the parent [Application].
func (c SlashCommand) ApplicationID() snowflake.ID {
	return c.applicationID
}

// GuildID returns the [Guild] ID of the command, if not global.
func (c SlashCommand) GuildID() *snowflake.ID {
	return c.guildID
}

// Name returns the name of the command, 1-32 characters.
func (c SlashCommand) Name() string {
	return c.name
}

// NameLocalizations returns the localization dictionary for the name field.
// Values follow the same restrictions as [SlashCommand.Name].
func (c SlashCommand) NameLocalizations() map[Locale]string {
	return c.nameLocalizations
}

// NameLocalized returns the name localized to the requester's [Locale].
// It is only supplied by endpoints which do not return the full [SlashCommand.NameLocalizations].
func (c SlashCommand) NameLocalized() string {
	return c.nameLocalized
}

// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
// which members ([Member]) need to use the command by default.
func (c SlashCommand) DefaultMemberPermissions() Permissions {
	return c.defaultMemberPermissions
}

// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
//
// Deprecated: Discord deprecated this field in favor of [SlashCommand.Contexts].
func (c SlashCommand) DMPermission() bool {
	return c.dmPermission
}

// NSFW returns whether the command is age-restricted.
func (c SlashCommand) NSFW() bool {
	return c.nsfw
}

// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
func (c SlashCommand) IntegrationTypes() []ApplicationIntegrationType {
	return c.integrationTypes
}

// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
func (c SlashCommand) Contexts() []InteractionContextType {
	return c.contexts
}

// Version returns the autoincrementing version identifier updated during substantial record changes.
func (c SlashCommand) Version() snowflake.ID {
	return c.version
}

// CreatedAt returns the creation time of the command, derived from its ID.
func (c SlashCommand) CreatedAt() time.Time {
	return c.id.Time()
}

// Mention returns the mention string of the [SlashCommand], which can be used in messages ([Message]).
func (c SlashCommand) Mention() string {
	return SlashCommandMention(c.id, c.name)
}

func (SlashCommand) applicationCommand() {}

var _ ApplicationCommand = (*UserCommand)(nil)

// UserCommand is a UI-based [ApplicationCommand] that shows up on the context menu (right click or tap) of users ([User]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#user-commands
type UserCommand struct {
	id                       snowflake.ID
	applicationID            snowflake.ID
	guildID                  *snowflake.ID
	name                     string
	nameLocalizations        map[Locale]string
	nameLocalized            string
	defaultMemberPermissions Permissions
	dmPermission             bool
	nsfw                     bool
	integrationTypes         []ApplicationIntegrationType
	contexts                 []InteractionContextType
	version                  snowflake.ID
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *UserCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawContextCommand
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.applicationID = v.ApplicationID
	c.guildID = v.GuildID
	c.name = v.Name
	c.nameLocalizations = v.NameLocalizations
	c.nameLocalized = v.NameLocalized
	c.defaultMemberPermissions = v.DefaultMemberPermissions
	c.dmPermission = v.DMPermission
	c.nsfw = v.NSFW
	c.integrationTypes = v.IntegrationTypes
	c.contexts = v.Contexts
	c.version = v.Version
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c UserCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawContextCommand{
		ID:                       c.id,
		Type:                     c.Type(),
		ApplicationID:            c.applicationID,
		GuildID:                  c.guildID,
		Name:                     c.name,
		NameLocalizations:        c.nameLocalizations,
		NameLocalized:            c.nameLocalized,
		DefaultMemberPermissions: c.defaultMemberPermissions,
		DMPermission:             c.dmPermission,
		NSFW:                     c.nsfw,
		IntegrationTypes:         c.integrationTypes,
		Contexts:                 c.contexts,
		Version:                  c.version,
	})
}

// ID returns the unique ID of the command.
func (c UserCommand) ID() snowflake.ID {
	return c.id
}

// Type returns [ApplicationCommandTypeUser].
func (c UserCommand) Type() ApplicationCommandType {
	return ApplicationCommandTypeUser
}

// ApplicationID returns the ID of the parent [Application].
func (c UserCommand) ApplicationID() snowflake.ID {
	return c.applicationID
}

// GuildID returns the [Guild] ID of the command, if not global.
func (c UserCommand) GuildID() *snowflake.ID {
	return c.guildID
}

// Name returns the name of the command, 1-32 characters.
func (c UserCommand) Name() string {
	return c.name
}

// NameLocalizations returns the localization dictionary for the name field.
// Values follow the same restrictions as [UserCommand.Name].
func (c UserCommand) NameLocalizations() map[Locale]string {
	return c.nameLocalizations
}

// NameLocalized returns the name localized to the requester's [Locale].
// It is only supplied by endpoints which do not return the full [UserCommand.NameLocalizations].
func (c UserCommand) NameLocalized() string {
	return c.nameLocalized
}

// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
// which members ([Member]) need to use the command by default.
func (c UserCommand) DefaultMemberPermissions() Permissions {
	return c.defaultMemberPermissions
}

// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
//
// Deprecated: Discord deprecated this field in favor of [UserCommand.Contexts].
func (c UserCommand) DMPermission() bool {
	return c.dmPermission
}

// NSFW returns whether the command is age-restricted.
func (c UserCommand) NSFW() bool {
	return c.nsfw
}

// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
func (c UserCommand) IntegrationTypes() []ApplicationIntegrationType {
	return c.integrationTypes
}

// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
func (c UserCommand) Contexts() []InteractionContextType {
	return c.contexts
}

// Version returns the autoincrementing version identifier updated during substantial record changes.
func (c UserCommand) Version() snowflake.ID {
	return c.version
}

// CreatedAt returns the creation time of the command, derived from its ID.
func (c UserCommand) CreatedAt() time.Time {
	return c.id.Time()
}

func (UserCommand) applicationCommand() {}

var _ ApplicationCommand = (*MessageCommand)(nil)

// MessageCommand is a UI-based [ApplicationCommand] that shows up on the context menu (right click or tap) of messages ([Message]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#message-commands
type MessageCommand struct {
	id                       snowflake.ID
	applicationID            snowflake.ID
	guildID                  *snowflake.ID
	name                     string
	nameLocalizations        map[Locale]string
	nameLocalized            string
	defaultMemberPermissions Permissions
	dmPermission             bool
	nsfw                     bool
	integrationTypes         []ApplicationIntegrationType
	contexts                 []InteractionContextType
	version                  snowflake.ID
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *MessageCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawContextCommand
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.applicationID = v.ApplicationID
	c.guildID = v.GuildID
	c.name = v.Name
	c.nameLocalizations = v.NameLocalizations
	c.nameLocalized = v.NameLocalized
	c.defaultMemberPermissions = v.DefaultMemberPermissions
	c.dmPermission = v.DMPermission
	c.nsfw = v.NSFW
	c.integrationTypes = v.IntegrationTypes
	c.contexts = v.Contexts
	c.version = v.Version
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c MessageCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawContextCommand{
		ID:                       c.id,
		Type:                     c.Type(),
		ApplicationID:            c.applicationID,
		GuildID:                  c.guildID,
		Name:                     c.name,
		NameLocalizations:        c.nameLocalizations,
		NameLocalized:            c.nameLocalized,
		DefaultMemberPermissions: c.defaultMemberPermissions,
		DMPermission:             c.dmPermission,
		NSFW:                     c.nsfw,
		IntegrationTypes:         c.integrationTypes,
		Contexts:                 c.contexts,
		Version:                  c.version,
	})
}

// ID returns the unique ID of the command.
func (c MessageCommand) ID() snowflake.ID {
	return c.id
}

// Type returns [ApplicationCommandTypeMessage].
func (MessageCommand) Type() ApplicationCommandType {
	return ApplicationCommandTypeMessage
}

// ApplicationID returns the ID of the parent [Application].
func (c MessageCommand) ApplicationID() snowflake.ID {
	return c.applicationID
}

// GuildID returns the [Guild] ID of the command, if not global.
func (c MessageCommand) GuildID() *snowflake.ID {
	return c.guildID
}

// Name returns the name of the command, 1-32 characters.
func (c MessageCommand) Name() string {
	return c.name
}

// NameLocalizations returns the localization dictionary for the name field.
// Values follow the same restrictions as [MessageCommand.Name].
func (c MessageCommand) NameLocalizations() map[Locale]string {
	return c.nameLocalizations
}

// NameLocalized returns the name localized to the requester's [Locale].
// It is only supplied by endpoints which do not return the full [MessageCommand.NameLocalizations].
func (c MessageCommand) NameLocalized() string {
	return c.nameLocalized
}

// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
// which members ([Member]) need to use the command by default.
func (c MessageCommand) DefaultMemberPermissions() Permissions {
	return c.defaultMemberPermissions
}

// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
//
// Deprecated: Discord deprecated this field in favor of [MessageCommand.Contexts].
func (c MessageCommand) DMPermission() bool {
	return c.dmPermission
}

// NSFW returns whether the command is age-restricted.
func (c MessageCommand) NSFW() bool {
	return c.nsfw
}

// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
func (c MessageCommand) IntegrationTypes() []ApplicationIntegrationType {
	return c.integrationTypes
}

// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
func (c MessageCommand) Contexts() []InteractionContextType {
	return c.contexts
}

// Version returns the autoincrementing version identifier updated during substantial record changes.
func (c MessageCommand) Version() snowflake.ID {
	return c.version
}

// CreatedAt returns the creation time of the command, derived from its ID.
func (c MessageCommand) CreatedAt() time.Time {
	return c.id.Time()
}

func (MessageCommand) applicationCommand() {}

var _ ApplicationCommand = (*EntryPointCommand)(nil)

// EntryPointCommand (PRIMARY_ENTRY_POINT) is a UI-based [ApplicationCommand] that serves as the primary way
// for users to open an app's Activity from the App Launcher.
//
// See: https://discord.com/developers/docs/interactions/application-commands#entry-point-commands
type EntryPointCommand struct {
	id                       snowflake.ID
	applicationID            snowflake.ID
	guildID                  *snowflake.ID
	name                     string
	nameLocalizations        map[Locale]string
	nameLocalized            string
	defaultMemberPermissions Permissions
	dmPermission             bool
	nsfw                     bool
	integrationTypes         []ApplicationIntegrationType
	contexts                 []InteractionContextType
	version                  snowflake.ID
	// Handler is the [EntryPointCommandHandlerType] that determines whether the interaction is handled by the app's interactions handler or by Discord.
	Handler EntryPointCommandHandlerType
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *EntryPointCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v rawEntryPointCommand
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.applicationID = v.ApplicationID
	c.guildID = v.GuildID
	c.name = v.Name
	c.nameLocalizations = v.NameLocalizations
	c.nameLocalized = v.NameLocalized
	c.defaultMemberPermissions = v.DefaultMemberPermissions
	c.dmPermission = v.DMPermission
	c.nsfw = v.NSFW
	c.integrationTypes = v.IntegrationTypes
	c.contexts = v.Contexts
	c.version = v.Version
	c.Handler = v.Handler
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (c EntryPointCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawEntryPointCommand{
		ID:                       c.id,
		Type:                     c.Type(),
		ApplicationID:            c.applicationID,
		GuildID:                  c.guildID,
		Name:                     c.name,
		NameLocalizations:        c.nameLocalizations,
		NameLocalized:            c.nameLocalized,
		DefaultMemberPermissions: c.defaultMemberPermissions,
		DMPermission:             c.dmPermission,
		NSFW:                     c.nsfw,
		IntegrationTypes:         c.integrationTypes,
		Contexts:                 c.contexts,
		Version:                  c.version,
		Handler:                  c.Handler,
	})
}

// ID returns the unique ID of the command.
func (c EntryPointCommand) ID() snowflake.ID {
	return c.id
}

// Type returns [ApplicationCommandTypePrimaryEntryPoint].
func (EntryPointCommand) Type() ApplicationCommandType {
	return ApplicationCommandTypePrimaryEntryPoint
}

// ApplicationID returns the ID of the parent [Application].
func (c EntryPointCommand) ApplicationID() snowflake.ID {
	return c.applicationID
}

// GuildID returns the [Guild] ID of the command, if not global.
func (c EntryPointCommand) GuildID() *snowflake.ID {
	return c.guildID
}

// Name returns the name of the command, 1-32 characters.
func (c EntryPointCommand) Name() string {
	return c.name
}

// NameLocalizations returns the localization dictionary for the name field.
// Values follow the same restrictions as [EntryPointCommand.Name].
func (c EntryPointCommand) NameLocalizations() map[Locale]string {
	return c.nameLocalizations
}

// NameLocalized returns the name localized to the requester's [Locale].
// It is only supplied by endpoints which do not return the full [EntryPointCommand.NameLocalizations].
func (c EntryPointCommand) NameLocalized() string {
	return c.nameLocalized
}

// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
// which members ([Member]) need to use the command by default.
func (c EntryPointCommand) DefaultMemberPermissions() Permissions {
	return c.defaultMemberPermissions
}

// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
//
// Deprecated: Discord deprecated this field in favor of [EntryPointCommand.Contexts].
func (c EntryPointCommand) DMPermission() bool {
	return c.dmPermission
}

// NSFW returns whether the command is age-restricted.
func (c EntryPointCommand) NSFW() bool {
	return c.nsfw
}

// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
func (c EntryPointCommand) IntegrationTypes() []ApplicationIntegrationType {
	return c.integrationTypes
}

// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
func (c EntryPointCommand) Contexts() []InteractionContextType {
	return c.contexts
}

// Version returns the autoincrementing version identifier updated during substantial record changes.
func (c EntryPointCommand) Version() snowflake.ID {
	return c.version
}

// CreatedAt returns the creation time of the command, derived from its ID.
func (c EntryPointCommand) CreatedAt() time.Time {
	return c.id.Time()
}

func (EntryPointCommand) applicationCommand() {}

// EntryPointCommandHandlerType determines how the [Interaction] of an [EntryPointCommand] is handled.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-entry-point-command-handler-types
type EntryPointCommandHandlerType int

// All [EntryPointCommandHandlerType] values.
const (
	// EntryPointCommandHandlerTypeAppHandler means the app handles the interaction using an interaction token.
	EntryPointCommandHandlerTypeAppHandler EntryPointCommandHandlerType = iota + 1
	// EntryPointCommandHandlerTypeDiscordLaunchActivity means Discord handles the interaction by launching an Activity
	// and sending a follow-up [Message] without coordinating with the app.
	EntryPointCommandHandlerTypeDiscordLaunchActivity
)

var _ ApplicationCommand = (*UnknownApplicationCommand)(nil)

// UnknownApplicationCommand is an [ApplicationCommand] with a type the library does not recognize yet.
// [UnknownApplicationCommand.Data] holds the full payload.
type UnknownApplicationCommand struct {
	id                       snowflake.ID
	commandType              ApplicationCommandType
	applicationID            snowflake.ID
	guildID                  *snowflake.ID
	name                     string
	nameLocalizations        map[Locale]string
	nameLocalized            string
	defaultMemberPermissions Permissions
	dmPermission             bool
	nsfw                     bool
	integrationTypes         []ApplicationIntegrationType
	contexts                 []InteractionContextType
	version                  snowflake.ID
	// Data is the full raw JSON payload of the command.
	Data jsontext.Value
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (c *UnknownApplicationCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var v rawContextCommand
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.commandType = v.Type
	c.applicationID = v.ApplicationID
	c.guildID = v.GuildID
	c.name = v.Name
	c.nameLocalizations = v.NameLocalizations
	c.nameLocalized = v.NameLocalized
	c.defaultMemberPermissions = v.DefaultMemberPermissions
	c.dmPermission = v.DMPermission
	c.nsfw = v.NSFW
	c.integrationTypes = v.IntegrationTypes
	c.contexts = v.Contexts
	c.version = v.Version
	c.Data = data.Clone()
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
// It returns Data if present, otherwise the known fields are marshalled.
func (c UnknownApplicationCommand) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(c.Data) > 0 {
		return enc.WriteValue(c.Data)
	}
	return json.MarshalEncode(enc, rawContextCommand{
		ID:                       c.id,
		Type:                     c.commandType,
		ApplicationID:            c.applicationID,
		GuildID:                  c.guildID,
		Name:                     c.name,
		NameLocalizations:        c.nameLocalizations,
		NameLocalized:            c.nameLocalized,
		DefaultMemberPermissions: c.defaultMemberPermissions,
		DMPermission:             c.dmPermission,
		NSFW:                     c.nsfw,
		IntegrationTypes:         c.integrationTypes,
		Contexts:                 c.contexts,
		Version:                  c.version,
	})
}

// ID returns the unique ID of the command.
func (c UnknownApplicationCommand) ID() snowflake.ID {
	return c.id
}

// Type returns the [ApplicationCommandType] of the command.
func (c UnknownApplicationCommand) Type() ApplicationCommandType {
	return c.commandType
}

// ApplicationID returns the ID of the parent [Application].
func (c UnknownApplicationCommand) ApplicationID() snowflake.ID {
	return c.applicationID
}

// GuildID returns the [Guild] ID of the command, if not global.
func (c UnknownApplicationCommand) GuildID() *snowflake.ID {
	return c.guildID
}

// Name returns the name of the command, 1-32 characters.
func (c UnknownApplicationCommand) Name() string {
	return c.name
}

// NameLocalizations returns the localization dictionary for the name field.
// Values follow the same restrictions as [UnknownApplicationCommand.Name].
func (c UnknownApplicationCommand) NameLocalizations() map[Locale]string {
	return c.nameLocalizations
}

// NameLocalized returns the name localized to the requester's [Locale].
// It is only supplied by endpoints which do not return the full [UnknownApplicationCommand.NameLocalizations].
func (c UnknownApplicationCommand) NameLocalized() string {
	return c.nameLocalized
}

// DefaultMemberPermissions returns the set of [Permissions] represented as a bit set,
// which members ([Member]) need to use the command by default.
func (c UnknownApplicationCommand) DefaultMemberPermissions() Permissions {
	return c.defaultMemberPermissions
}

// DMPermission returns whether the command is available in DMs with the app, only for globally-scoped commands.
//
// Deprecated: Discord deprecated this field in favor of [UnknownApplicationCommand.Contexts].
func (c UnknownApplicationCommand) DMPermission() bool {
	return c.dmPermission
}

// NSFW returns whether the command is age-restricted.
func (c UnknownApplicationCommand) NSFW() bool {
	return c.nsfw
}

// IntegrationTypes returns the installation contexts ([ApplicationIntegrationType]) where the command is available, only for globally-scoped commands.
func (c UnknownApplicationCommand) IntegrationTypes() []ApplicationIntegrationType {
	return c.integrationTypes
}

// Contexts returns the interaction contexts ([InteractionContextType]) where the command can be used, only for globally-scoped commands.
func (c UnknownApplicationCommand) Contexts() []InteractionContextType {
	return c.contexts
}

// Version returns the autoincrementing version identifier updated during substantial record changes.
func (c UnknownApplicationCommand) Version() snowflake.ID {
	return c.version
}

// CreatedAt returns the creation time of the command, derived from its ID.
func (c UnknownApplicationCommand) CreatedAt() time.Time {
	return c.id.Time()
}

func (UnknownApplicationCommand) applicationCommand() {}
