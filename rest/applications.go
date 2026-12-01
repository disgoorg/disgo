package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/slicehelper"
)

var _ Applications = (*applicationsImpl)(nil)

// NewApplications returns a new [Applications] which uses the given [Client] to make requests.
func NewApplications(client Client) Applications {
	return &applicationsImpl{client: client}
}

// Applications provides access to Discord's application, application command, application role connection metadata, entitlement and application emoji endpoints.
//
// See: https://discord.com/developers/docs/resources/application
type Applications interface {
	// GetCurrentApplication returns the [discord.Application] associated with the requesting bot user.
	//
	// See: https://discord.com/developers/docs/resources/application#get-current-application
	GetCurrentApplication(opts ...RequestOpt) (*discord.Application, error)
	// UpdateCurrentApplication edits properties of the app associated with the requesting bot user.
	// Only properties that are passed will be updated. Returns the updated [discord.Application] on success.
	//
	// See: https://discord.com/developers/docs/resources/application#edit-current-application
	UpdateCurrentApplication(applicationUpdate discord.ApplicationUpdate, opts ...RequestOpt) (*discord.Application, error)

	// GetGlobalCommands fetches all of the global commands for your application. Returns an array of [discord.ApplicationCommand] objects.
	//
	// withLocalizations is whether to include full localization dictionaries (name_localizations and description_localizations)
	// in the returned objects, instead of the name_localized and description_localized fields.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-global-application-commands
	GetGlobalCommands(applicationID snowflake.ID, withLocalizations bool, opts ...RequestOpt) ([]discord.ApplicationCommand, error)
	// GetGlobalCommand fetches a global command for your application. Returns a [discord.ApplicationCommand].
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-global-application-command
	GetGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// CreateGlobalCommand creates a new global command. Returns 201 if a command with the same name does not already exist,
	// or a 200 if it does (in which case the previous command will be overwritten). Both responses include a [discord.ApplicationCommand].
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command
	CreateGlobalCommand(applicationID snowflake.ID, commandCreate discord.ApplicationCommandCreate, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// SetGlobalCommands takes a list of [discord.ApplicationCommandCreate], overwriting the existing global command list for this application.
	// Returns 200 and a list of [discord.ApplicationCommand] objects.
	// Commands that do not already exist will count toward daily application command create limits.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#bulk-overwrite-global-application-commands
	SetGlobalCommands(applicationID snowflake.ID, commandCreates []discord.ApplicationCommandCreate, opts ...RequestOpt) ([]discord.ApplicationCommand, error)
	// UpdateGlobalCommand edits a global command. Returns 200 and a [discord.ApplicationCommand].
	// All fields are optional, but any fields provided will entirely overwrite the existing values of those fields.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command
	UpdateGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, commandUpdate discord.ApplicationCommandUpdate, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// DeleteGlobalCommand deletes a global command. Returns 204 No Content on success.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#delete-global-application-command
	DeleteGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) error

	// GetGuildCommands fetches all of the guild commands for your application for a specific guild. Returns an array of [discord.ApplicationCommand] objects.
	//
	// withLocalizations is whether to include full localization dictionaries (name_localizations and description_localizations)
	// in the returned objects, instead of the name_localized and description_localized fields.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-commands
	GetGuildCommands(applicationID snowflake.ID, guildID snowflake.ID, withLocalizations bool, opts ...RequestOpt) ([]discord.ApplicationCommand, error)
	// GetGuildCommand fetches a guild command for your application. Returns a [discord.ApplicationCommand].
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-command
	GetGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// CreateGuildCommand creates a new guild command. New guild commands will be available in the guild immediately.
	// Returns 201 if a command with the same name does not already exist, or a 200 if it does (in which case the previous command will be overwritten).
	// Both responses include a [discord.ApplicationCommand].
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#create-guild-application-command
	CreateGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, command discord.ApplicationCommandCreate, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// SetGuildCommands takes a list of [discord.ApplicationCommandCreate], overwriting the existing command list for this application for the targeted guild.
	// Returns 200 and a list of [discord.ApplicationCommand] objects.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#bulk-overwrite-guild-application-commands
	SetGuildCommands(applicationID snowflake.ID, guildID snowflake.ID, commands []discord.ApplicationCommandCreate, opts ...RequestOpt) ([]discord.ApplicationCommand, error)
	// UpdateGuildCommand edits a guild command. Updates for guild commands will be available immediately. Returns 200 and a [discord.ApplicationCommand].
	// All fields are optional, but any fields provided will entirely overwrite the existing values of those fields.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-guild-application-command
	UpdateGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, command discord.ApplicationCommandUpdate, opts ...RequestOpt) (discord.ApplicationCommand, error)
	// DeleteGuildCommand deletes a guild command. Returns 204 No Content on success.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#delete-guild-application-command
	DeleteGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) error

	// GetGuildCommandsPermissions fetches permissions for all commands for your application in a guild.
	// Returns an array of [discord.ApplicationCommandPermissions] objects.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-command-permissions
	GetGuildCommandsPermissions(applicationID snowflake.ID, guildID snowflake.ID, opts ...RequestOpt) ([]discord.ApplicationCommandPermissions, error)
	// GetGuildCommandPermissions fetches permissions for a specific command for your application in a guild.
	// Returns a [discord.ApplicationCommandPermissions].
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-application-command-permissions
	GetGuildCommandPermissions(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (*discord.ApplicationCommandPermissions, error)

	// GetApplicationRoleConnectionMetadata returns a list of [discord.ApplicationRoleConnectionMetadata] objects for the given application.
	//
	// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#get-application-role-connection-metadata-records
	GetApplicationRoleConnectionMetadata(applicationID snowflake.ID, opts ...RequestOpt) ([]discord.ApplicationRoleConnectionMetadata, error)
	// UpdateApplicationRoleConnectionMetadata updates and returns a list of [discord.ApplicationRoleConnectionMetadata] objects for the given application.
	//
	// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#update-application-role-connection-metadata-records
	UpdateApplicationRoleConnectionMetadata(applicationID snowflake.ID, newRecords []discord.ApplicationRoleConnectionMetadata, opts ...RequestOpt) ([]discord.ApplicationRoleConnectionMetadata, error)

	// GetEntitlements returns all [discord.Entitlement] objects for a given app, active and expired.
	//
	// See [GetEntitlementsParams] for the supported query parameters.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#list-entitlements
	GetEntitlements(applicationID snowflake.ID, params GetEntitlementsParams, opts ...RequestOpt) ([]discord.Entitlement, error)
	// GetEntitlement returns a [discord.Entitlement].
	//
	// See: https://discord.com/developers/docs/resources/entitlement#get-entitlement
	GetEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) (*discord.Entitlement, error)
	// CreateTestEntitlement creates a test [discord.Entitlement] to a given [discord.SKU] for a given guild or user.
	// Discord will act as though that user or guild has entitlement to your premium offering.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#create-test-entitlement
	CreateTestEntitlement(applicationID snowflake.ID, entitlementCreate discord.TestEntitlementCreate, opts ...RequestOpt) (*discord.Entitlement, error)
	// DeleteTestEntitlement deletes a currently-active test entitlement.
	// Discord will act as though that user or guild no longer has entitlement to your premium offering.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#delete-test-entitlement
	DeleteTestEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) error
	// ConsumeEntitlement marks a given entitlement for the user as consumed, for One-Time Purchase consumable SKUs.
	// The entitlement will have consumed: true when using [Applications.GetEntitlements].
	//
	// See: https://discord.com/developers/docs/resources/entitlement#consume-an-entitlement
	ConsumeEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) error

	// GetApplicationEmojis returns a list of [discord.Emoji] objects for the given application.
	// Includes a [discord.User] for the team member that uploaded the emoji from the app's settings, or for the bot user if uploaded using the API.
	//
	// See: https://discord.com/developers/docs/resources/emoji#list-application-emojis
	GetApplicationEmojis(applicationID snowflake.ID, opts ...RequestOpt) ([]discord.Emoji, error)
	// GetApplicationEmoji returns a [discord.Emoji] for the given application and emoji IDs. Includes the user field.
	//
	// See: https://discord.com/developers/docs/resources/emoji#get-application-emoji
	GetApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) (*discord.Emoji, error)
	// CreateApplicationEmoji creates a new emoji for the application. Returns the new [discord.Emoji] on success.
	//
	// See: https://discord.com/developers/docs/resources/emoji#create-application-emoji
	CreateApplicationEmoji(applicationID snowflake.ID, emojiCreate discord.EmojiCreate, opts ...RequestOpt) (*discord.Emoji, error)
	// UpdateApplicationEmoji modifies the given emoji. Returns the updated [discord.Emoji] on success.
	//
	// See: https://discord.com/developers/docs/resources/emoji#modify-application-emoji
	UpdateApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, emojiUpdate discord.EmojiUpdate, opts ...RequestOpt) (*discord.Emoji, error)
	// DeleteApplicationEmoji deletes the given emoji. Returns 204 No Content on success.
	//
	// See: https://discord.com/developers/docs/resources/emoji#delete-application-emoji
	DeleteApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) error

	// GetActivityInstance returns a serialized [discord.ActivityInstance], if it exists. Useful for preventing unwanted activity sessions.
	//
	// See: https://discord.com/developers/docs/resources/application#get-application-activity-instance
	GetActivityInstance(applicationID snowflake.ID, instanceID string, opts ...RequestOpt) (*discord.ActivityInstance, error)
}

// GetEntitlementsParams holds query parameters for [Applications.GetEntitlements].
//
// See: https://discord.com/developers/docs/resources/entitlement#list-entitlements-query-string-params
type GetEntitlementsParams struct {
	// UserID is the user ID to look up entitlements for.
	UserID snowflake.ID
	// SkuIDs is an optional list of SKU IDs to check entitlements for.
	SkuIDs []snowflake.ID
	// Before retrieves entitlements before this entitlement ID.
	Before snowflake.ID
	// After retrieves entitlements after this entitlement ID.
	After snowflake.ID
	// Limit is the number of entitlements to return, 1-100, default 100.
	Limit int
	// GuildID is the guild ID to look up entitlements for.
	GuildID snowflake.ID
	// ExcludeEnded is whether ended entitlements should be omitted. Defaults to false, ended entitlements are included by default.
	ExcludeEnded bool
	// ExcludeDeleted is whether deleted entitlements should be omitted.
	// Discord defaults this to true, but disgo always sends this value, so the zero value false includes deleted entitlements.
	ExcludeDeleted bool
}

// ToQueryValues implements [QueryParams].
func (p GetEntitlementsParams) ToQueryValues() discord.QueryValues {
	queryValues := discord.QueryValues{
		"exclude_ended":   p.ExcludeEnded,
		"exclude_deleted": p.ExcludeDeleted,
	}
	if len(p.SkuIDs) > 0 {
		queryValues["sku_ids"] = slicehelper.JoinSnowflakes(p.SkuIDs)
	}
	if p.UserID != 0 {
		queryValues["user_id"] = p.UserID
	}
	if p.Before != 0 {
		queryValues["before"] = p.Before
	}
	if p.After != 0 {
		queryValues["after"] = p.After
	}
	if p.Limit != 0 {
		queryValues["limit"] = p.Limit
	}
	if p.GuildID != 0 {
		queryValues["guild_id"] = p.GuildID
	}
	return queryValues
}

type applicationsImpl struct {
	client Client
}

func (s *applicationsImpl) GetCurrentApplication(opts ...RequestOpt) (application *discord.Application, err error) {
	err = s.client.Do(GetCurrentApplication.Compile(nil), nil, &application, opts...)
	return
}

func (s *applicationsImpl) UpdateCurrentApplication(applicationUpdate discord.ApplicationUpdate, opts ...RequestOpt) (application *discord.Application, err error) {
	err = s.client.Do(UpdateCurrentApplication.Compile(nil), applicationUpdate, &application, opts...)
	return
}

func (s *applicationsImpl) GetGlobalCommands(applicationID snowflake.ID, withLocalizations bool, opts ...RequestOpt) (commands []discord.ApplicationCommand, err error) {
	var unmarshalCommands []discord.UnmarshalApplicationCommand
	err = s.client.Do(GetGlobalCommands.Compile(discord.QueryValues{"with_localizations": withLocalizations}, applicationID), nil, &unmarshalCommands, opts...)
	if err == nil {
		commands = unmarshalApplicationCommandsToApplicationCommands(unmarshalCommands)
	}
	return
}

func (s *applicationsImpl) GetGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(GetGlobalCommand.Compile(nil, applicationID, commandID), nil, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) CreateGlobalCommand(applicationID snowflake.ID, commandCreate discord.ApplicationCommandCreate, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(CreateGlobalCommand.Compile(nil, applicationID), commandCreate, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) SetGlobalCommands(applicationID snowflake.ID, commandCreates []discord.ApplicationCommandCreate, opts ...RequestOpt) (commands []discord.ApplicationCommand, err error) {
	var unmarshalCommands []discord.UnmarshalApplicationCommand
	err = s.client.Do(SetGlobalCommands.Compile(nil, applicationID), commandCreates, &unmarshalCommands, opts...)
	if err == nil {
		commands = unmarshalApplicationCommandsToApplicationCommands(unmarshalCommands)
	}
	return
}

func (s *applicationsImpl) UpdateGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, commandUpdate discord.ApplicationCommandUpdate, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(UpdateGlobalCommand.Compile(nil, applicationID, commandID), commandUpdate, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) DeleteGlobalCommand(applicationID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteGlobalCommand.Compile(nil, applicationID, commandID), nil, nil, opts...)
}

func (s *applicationsImpl) GetGuildCommands(applicationID snowflake.ID, guildID snowflake.ID, withLocalizations bool, opts ...RequestOpt) (commands []discord.ApplicationCommand, err error) {
	var unmarshalCommands []discord.UnmarshalApplicationCommand
	err = s.client.Do(GetGuildCommands.Compile(discord.QueryValues{"with_localizations": withLocalizations}, applicationID, guildID), nil, &unmarshalCommands, opts...)
	if err == nil {
		commands = unmarshalApplicationCommandsToApplicationCommands(unmarshalCommands)
	}
	return
}

func (s *applicationsImpl) GetGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(GetGuildCommand.Compile(nil, applicationID, guildID, commandID), nil, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) CreateGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandCreate discord.ApplicationCommandCreate, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(CreateGuildCommand.Compile(nil, applicationID, guildID), commandCreate, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) SetGuildCommands(applicationID snowflake.ID, guildID snowflake.ID, commandCreates []discord.ApplicationCommandCreate, opts ...RequestOpt) (commands []discord.ApplicationCommand, err error) {
	var unmarshalCommands []discord.UnmarshalApplicationCommand
	err = s.client.Do(SetGuildCommands.Compile(nil, applicationID, guildID), commandCreates, &unmarshalCommands, opts...)
	if err == nil {
		commands = unmarshalApplicationCommandsToApplicationCommands(unmarshalCommands)
	}
	return
}

func (s *applicationsImpl) UpdateGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, commandUpdate discord.ApplicationCommandUpdate, opts ...RequestOpt) (command discord.ApplicationCommand, err error) {
	var unmarshalCommand discord.UnmarshalApplicationCommand
	err = s.client.Do(UpdateGuildCommand.Compile(nil, applicationID, guildID, commandID), commandUpdate, &unmarshalCommand, opts...)
	if err == nil {
		command = unmarshalCommand.ApplicationCommand
	}
	return
}

func (s *applicationsImpl) DeleteGuildCommand(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteGuildCommand.Compile(nil, applicationID, guildID, commandID), nil, nil, opts...)
}

func (s *applicationsImpl) GetGuildCommandsPermissions(applicationID snowflake.ID, guildID snowflake.ID, opts ...RequestOpt) (commandsPerms []discord.ApplicationCommandPermissions, err error) {
	err = s.client.Do(GetGuildCommandsPermissions.Compile(nil, applicationID, guildID), nil, &commandsPerms, opts...)
	return
}

func (s *applicationsImpl) GetGuildCommandPermissions(applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, opts ...RequestOpt) (commandPerms *discord.ApplicationCommandPermissions, err error) {
	err = s.client.Do(GetGuildCommandPermissions.Compile(nil, applicationID, guildID, commandID), nil, &commandPerms, opts...)
	return
}

func (s *applicationsImpl) GetApplicationRoleConnectionMetadata(applicationID snowflake.ID, opts ...RequestOpt) (metadata []discord.ApplicationRoleConnectionMetadata, err error) {
	err = s.client.Do(GetApplicationRoleConnectionMetadata.Compile(nil, applicationID), nil, &metadata, opts...)
	return
}

func (s *applicationsImpl) UpdateApplicationRoleConnectionMetadata(applicationID snowflake.ID, newRecords []discord.ApplicationRoleConnectionMetadata, opts ...RequestOpt) (metadata []discord.ApplicationRoleConnectionMetadata, err error) {
	err = s.client.Do(UpdateApplicationRoleConnectionMetadata.Compile(nil, applicationID), newRecords, &metadata, opts...)
	return
}

func (s *applicationsImpl) GetEntitlements(applicationID snowflake.ID, params GetEntitlementsParams, opts ...RequestOpt) (entitlements []discord.Entitlement, err error) {
	err = s.client.Do(GetEntitlements.Compile(params.ToQueryValues(), applicationID), nil, &entitlements, opts...)
	return
}

func (s *applicationsImpl) GetEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) (entitlement *discord.Entitlement, err error) {
	err = s.client.Do(GetEntitlement.Compile(nil, applicationID, entitlementID), nil, &entitlement, opts...)
	return
}

func (s *applicationsImpl) CreateTestEntitlement(applicationID snowflake.ID, entitlementCreate discord.TestEntitlementCreate, opts ...RequestOpt) (entitlement *discord.Entitlement, err error) {
	err = s.client.Do(CreateTestEntitlement.Compile(nil, applicationID), entitlementCreate, &entitlement, opts...)
	return
}

func (s *applicationsImpl) DeleteTestEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteTestEntitlement.Compile(nil, applicationID, entitlementID), nil, nil, opts...)
}

func (s *applicationsImpl) ConsumeEntitlement(applicationID snowflake.ID, entitlementID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(ConsumeEntitlement.Compile(nil, applicationID, entitlementID), nil, nil, opts...)
}

func (s *applicationsImpl) GetApplicationEmojis(applicationID snowflake.ID, opts ...RequestOpt) (emojis []discord.Emoji, err error) {
	var rs emojisResponse
	err = s.client.Do(GetApplicationEmojis.Compile(nil, applicationID), nil, &rs, opts...)
	if err == nil {
		emojis = rs.Items
	}
	return
}

func (s *applicationsImpl) GetApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(GetApplicationEmoji.Compile(nil, applicationID, emojiID), nil, &emoji, opts...)
	return
}

func (s *applicationsImpl) CreateApplicationEmoji(applicationID snowflake.ID, emojiCreate discord.EmojiCreate, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(CreateApplicationEmoji.Compile(nil, applicationID), emojiCreate, &emoji, opts...)
	return
}

func (s *applicationsImpl) UpdateApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, emojiUpdate discord.EmojiUpdate, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(UpdateApplicationEmoji.Compile(nil, applicationID, emojiID), emojiUpdate, &emoji, opts...)
	return
}

func (s *applicationsImpl) DeleteApplicationEmoji(applicationID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteApplicationEmoji.Compile(nil, applicationID, emojiID), nil, nil, opts...)
}

func (s *applicationsImpl) GetActivityInstance(applicationID snowflake.ID, instanceID string, opts ...RequestOpt) (instance *discord.ActivityInstance, err error) {
	err = s.client.Do(GetActivityInstance.Compile(nil, applicationID, instanceID), nil, &instance, opts...)
	return
}

func unmarshalApplicationCommandsToApplicationCommands(unmarshalCommands []discord.UnmarshalApplicationCommand) []discord.ApplicationCommand {
	commands := make([]discord.ApplicationCommand, len(unmarshalCommands))
	for i := range unmarshalCommands {
		commands[i] = unmarshalCommands[i].ApplicationCommand
	}
	return commands
}

type emojisResponse struct {
	Items []discord.Emoji `json:"items"`
}
