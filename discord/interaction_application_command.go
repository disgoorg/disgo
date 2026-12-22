package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

var _ Interaction = (*ApplicationCommandInteraction)(nil)

// ApplicationCommandInteraction is an [Interaction] of type [InteractionTypeApplicationCommand], sent when a user invokes an [ApplicationCommand].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object
type ApplicationCommandInteraction struct {
	baseInteraction
	// Data is the interaction data payload as [ApplicationCommandInteractionData].
	Data ApplicationCommandInteractionData `json:"data"`
}

// UnmarshalJSONFrom unmarshals the [ApplicationCommandInteraction] and its data into the concrete [ApplicationCommandInteractionData] type.
// For message commands in a guild, the [Message.GuildID] of the resolved messages is populated by disgo.
func (i *ApplicationCommandInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var interaction struct {
		rawInteraction
		Data ApplicationCommandInteractionData `json:"data"`
	}
	if err := json.UnmarshalDecode(dec, &interaction, UnmarshalOptions); err != nil {
		return err
	}
	if interaction.Data == nil {
		return errors.New("interaction has no data")
	}
	if v, ok := interaction.Data.(MessageCommandInteractionData); ok && interaction.GuildID != nil {
		for id := range v.Resolved.Messages {
			msg := v.Resolved.Messages[id]
			msg.GuildID = interaction.GuildID
			v.Resolved.Messages[id] = msg
		}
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

	i.Data = interaction.Data
	return nil
}

// MarshalJSONTo marshals the [ApplicationCommandInteraction].
func (i ApplicationCommandInteraction) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, struct {
		rawInteraction
		Data ApplicationCommandInteractionData `json:"data"`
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
		Data: i.Data,
	})
}

// Type returns [InteractionTypeApplicationCommand].
func (ApplicationCommandInteraction) Type() InteractionType {
	return InteractionTypeApplicationCommand
}

// SlashCommandInteractionData returns the [ApplicationCommandInteraction.Data] as [SlashCommandInteractionData].
// It panics if the Data is not of that type.
func (i ApplicationCommandInteraction) SlashCommandInteractionData() SlashCommandInteractionData {
	return i.Data.(SlashCommandInteractionData)
}

// UserCommandInteractionData returns the [ApplicationCommandInteraction.Data] as [UserCommandInteractionData].
// It panics if the Data is not of that type.
func (i ApplicationCommandInteraction) UserCommandInteractionData() UserCommandInteractionData {
	return i.Data.(UserCommandInteractionData)
}

// MessageCommandInteractionData returns the [ApplicationCommandInteraction.Data] as [MessageCommandInteractionData].
// It panics if the Data is not of that type.
func (i ApplicationCommandInteraction) MessageCommandInteractionData() MessageCommandInteractionData {
	return i.Data.(MessageCommandInteractionData)
}

// EntryPointCommandInteractionData returns the [ApplicationCommandInteraction.Data] as [EntryPointCommandInteractionData].
// It panics if the Data is not of that type.
func (i ApplicationCommandInteraction) EntryPointCommandInteractionData() EntryPointCommandInteractionData {
	return i.Data.(EntryPointCommandInteractionData)
}

func (ApplicationCommandInteraction) interaction() {}

// ApplicationCommandInteractionData is the data of an [ApplicationCommandInteraction].
// It is implemented by [SlashCommandInteractionData], [UserCommandInteractionData], [MessageCommandInteractionData] and [EntryPointCommandInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-application-command-data-structure
type ApplicationCommandInteractionData interface {
	// Type returns the [ApplicationCommandType] of the invoked command.
	Type() ApplicationCommandType
	// CommandID returns the ID of the invoked command.
	CommandID() snowflake.ID
	// CommandName returns the name of the invoked command.
	CommandName() string
	// GuildID returns the ID of the [Guild] the command is registered to, if any.
	GuildID() *snowflake.ID

	applicationCommandInteractionData()
}

// unmarshalApplicationCommandInteractionData unmarshals the next value of dec into the concrete [ApplicationCommandInteractionData] type depending on its [ApplicationCommandType].
func unmarshalApplicationCommandInteractionData(dec *jsontext.Decoder) (ApplicationCommandInteractionData, error) {
	var t ApplicationCommandType
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case ApplicationCommandTypeSlash:
		return unmarshalTo[SlashCommandInteractionData](dec)
	case ApplicationCommandTypeUser:
		return unmarshalTo[UserCommandInteractionData](dec)
	case ApplicationCommandTypeMessage:
		return unmarshalTo[MessageCommandInteractionData](dec)
	case ApplicationCommandTypePrimaryEntryPoint:
		return unmarshalTo[EntryPointCommandInteractionData](dec)
	default:
		return unmarshalTo[UnknownApplicationCommandInteractionData](dec)
	}
}

type rawSlashCommandInteractionData struct {
	ID       snowflake.ID                 `json:"id"`
	Name     string                       `json:"name"`
	Type     ApplicationCommandType       `json:"type"`
	GuildID  *snowflake.ID                `json:"guild_id,omitzero"`
	Resolved ResolvedData                 `json:"resolved"`
	Options  []internalSlashCommandOption `json:"options"`
}

func (d *rawSlashCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type alias rawSlashCommandInteractionData
	*d = rawSlashCommandInteractionData{}
	return json.UnmarshalDecode(dec, (*alias)(d), UnmarshalOptions)
}

// SlashCommandInteractionData is the [ApplicationCommandInteractionData] of a slash command ([ApplicationCommandTypeSlash]).
// disgo flattens sub command groups and sub commands into [SlashCommandInteractionData.SubCommandGroupName] and [SlashCommandInteractionData.SubCommandName], and the remaining options into [SlashCommandInteractionData.Options].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-application-command-data-structure
type SlashCommandInteractionData struct {
	id      snowflake.ID
	name    string
	guildID *snowflake.ID
	// SubCommandName is the name of the invoked sub command, if any.
	SubCommandName *string
	// SubCommandGroupName is the name of the invoked sub command group, if any.
	SubCommandGroupName *string
	// Resolved contains the converted users, roles, channels and attachments as [ResolvedData].
	Resolved ResolvedData
	// Options are the params and values from the user as [SlashCommandOption] values, keyed by option name.
	Options map[string]SlashCommandOption
}

// UnmarshalJSONFrom unmarshals the [SlashCommandInteractionData] and flattens its sub command group, sub command and options.
func (d *SlashCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var iData rawSlashCommandInteractionData

	if err := json.UnmarshalDecode(dec, &iData); err != nil {
		return err
	}
	d.id = iData.ID
	d.name = iData.Name
	d.guildID = iData.GuildID
	d.Resolved = iData.Resolved

	d.Options = make(map[string]SlashCommandOption)
	if len(iData.Options) > 0 {
		flattenedOptions := iData.Options

		unmarshalOption := flattenedOptions[0]
		if option, ok := unmarshalOption.(SlashCommandOptionSubCommandGroup); ok {
			d.SubCommandGroupName = &option.Name
			flattenedOptions = make([]internalSlashCommandOption, len(option.Options))
			for ii := range option.Options {
				flattenedOptions[ii] = option.Options[ii]
			}
			unmarshalOption = option.Options[0]
		}
		if option, ok := unmarshalOption.(SlashCommandOptionSubCommand); ok {
			d.SubCommandName = &option.Name

			flattenedOptions = make([]internalSlashCommandOption, len(option.Options))
			for i := range option.Options {
				flattenedOptions[i] = option.Options[i]
			}
		}

		for _, option := range flattenedOptions {
			d.Options[option.name()] = option.(SlashCommandOption)
		}
	}
	return nil
}

// MarshalJSONTo marshals the [SlashCommandInteractionData], nesting the options into its sub command and sub command group again.
func (d SlashCommandInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	options := make([]internalSlashCommandOption, 0, len(d.Options))
	for _, option := range d.Options {
		options = append(options, option)
	}

	if d.SubCommandName != nil {
		subCmd := SlashCommandOptionSubCommand{
			Name:    *d.SubCommandName,
			Options: make([]SlashCommandOption, 0, len(options)),
			Type:    ApplicationCommandOptionTypeSubCommand,
		}
		for _, option := range options {
			subCmd.Options = append(subCmd.Options, option.(SlashCommandOption))
		}
		options = []internalSlashCommandOption{subCmd}
	}

	if d.SubCommandGroupName != nil {
		groupCmd := SlashCommandOptionSubCommandGroup{
			Name:    *d.SubCommandGroupName,
			Options: make([]SlashCommandOptionSubCommand, 0, len(options)),
			Type:    ApplicationCommandOptionTypeSubCommandGroup,
		}
		for _, option := range options {
			groupCmd.Options = append(groupCmd.Options, option.(SlashCommandOptionSubCommand))
		}
		options = []internalSlashCommandOption{groupCmd}
	}

	return json.MarshalEncode(enc, rawSlashCommandInteractionData{
		ID:       d.id,
		Name:     d.name,
		Type:     d.Type(),
		GuildID:  d.guildID,
		Resolved: d.Resolved,
		Options:  options,
	})
}

// Type returns [ApplicationCommandTypeSlash].
func (SlashCommandInteractionData) Type() ApplicationCommandType {
	return ApplicationCommandTypeSlash
}

// CommandID returns the ID of the invoked command.
func (d SlashCommandInteractionData) CommandID() snowflake.ID {
	return d.id
}

// CommandName returns the name of the invoked command.
func (d SlashCommandInteractionData) CommandName() string {
	return d.name
}

// CommandPath returns the full path of the invoked command in the format /<command>/<sub command group>/<sub command>.
func (d SlashCommandInteractionData) CommandPath() string {
	path := "/" + d.name
	if d.SubCommandGroupName != nil {
		path += "/" + *d.SubCommandGroupName
	}
	if d.SubCommandName != nil {
		path += "/" + *d.SubCommandName
	}
	return path
}

// GuildID returns the ID of the [Guild] the command is registered to, if any.
func (d SlashCommandInteractionData) GuildID() *snowflake.ID {
	return d.guildID
}

// Option returns the [SlashCommandOption] with the given name and whether it was found.
func (d SlashCommandInteractionData) Option(name string) (SlashCommandOption, bool) {
	option, ok := d.Options[name]
	return option, ok
}

// OptString returns the string value of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptString(name string) (string, bool) {
	if option, ok := d.Option(name); ok {
		return option.String(), true
	}
	return "", false
}

// String returns the string value of the option with the given name, or an empty string if not found.
func (d SlashCommandInteractionData) String(name string) string {
	if option, ok := d.OptString(name); ok {
		return option
	}
	return ""
}

// OptInt returns the int value of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptInt(name string) (int, bool) {
	if option, ok := d.Option(name); ok {
		return option.Int(), true
	}
	return 0, false
}

// Int returns the int value of the option with the given name, or 0 if not found.
func (d SlashCommandInteractionData) Int(name string) int {
	if option, ok := d.OptInt(name); ok {
		return option
	}
	return 0
}

// OptBool returns the bool value of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptBool(name string) (bool, bool) {
	if option, ok := d.Option(name); ok {
		return option.Bool(), true
	}
	return false, false
}

// Bool returns the bool value of the option with the given name, or false if not found.
func (d SlashCommandInteractionData) Bool(name string) bool {
	if option, ok := d.OptBool(name); ok {
		return option
	}
	return false
}

// OptUser returns the resolved [User] of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptUser(name string) (User, bool) {
	if option, ok := d.Option(name); ok {
		userID := option.Snowflake()
		user, ok := d.Resolved.Users[userID]
		return user, ok
	}
	return User{}, false
}

// User returns the resolved [User] of the option with the given name, or an empty [User] if not found.
func (d SlashCommandInteractionData) User(name string) User {
	if user, ok := d.OptUser(name); ok {
		return user
	}
	return User{}
}

// OptMember returns the resolved [ResolvedMember] of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptMember(name string) (ResolvedMember, bool) {
	if option, ok := d.Option(name); ok {
		userID := option.Snowflake()
		member, ok := d.Resolved.Members[userID]
		return member, ok
	}
	return ResolvedMember{}, false
}

// Member returns the resolved [ResolvedMember] of the option with the given name, or an empty [ResolvedMember] if not found.
func (d SlashCommandInteractionData) Member(name string) ResolvedMember {
	if member, ok := d.OptMember(name); ok {
		return member
	}
	return ResolvedMember{}
}

// OptChannel returns the resolved [ResolvedChannel] of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptChannel(name string) (ResolvedChannel, bool) {
	if option, ok := d.Option(name); ok {
		channelID := option.Snowflake()
		channel, ok := d.Resolved.Channels[channelID]
		return channel, ok
	}
	return ResolvedChannel{}, false
}

// Channel returns the resolved [ResolvedChannel] of the option with the given name, or an empty [ResolvedChannel] if not found.
func (d SlashCommandInteractionData) Channel(name string) ResolvedChannel {
	if channel, ok := d.OptChannel(name); ok {
		return channel
	}
	return ResolvedChannel{}
}

// OptRole returns the resolved [Role] of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptRole(name string) (Role, bool) {
	if option, ok := d.Option(name); ok {
		roleID := option.Snowflake()
		role, ok := d.Resolved.Roles[roleID]
		return role, ok
	}
	return Role{}, false
}

// Role returns the resolved [Role] of the option with the given name, or an empty [Role] if not found.
func (d SlashCommandInteractionData) Role(name string) Role {
	if role, ok := d.OptRole(name); ok {
		return role
	}
	return Role{}
}

// OptMentionable tries to resolve the mentionable option by checking members, users, roles, and channels in that order.
// It either returns: [ResolvedMember], [User], [Role] or [ResolvedChannel].
func (d SlashCommandInteractionData) OptMentionable(name string) (MentionableValue, bool) {
	if option, ok := d.Option(name); ok {
		id := option.Snowflake()
		if member, ok := d.Resolved.Members[id]; ok {
			return member, true
		}
		if user, ok := d.Resolved.Users[id]; ok {
			return user, true
		}
		if role, ok := d.Resolved.Roles[id]; ok {
			return role, true
		}
		if channel, ok := d.Resolved.Channels[id]; ok {
			return channel, true
		}
	}
	return nil, false
}

// Mentionable tries to resolve the mentionable option by checking members, users, roles, and channels in that order.
// It either returns: [ResolvedMember], [User], [Role] or [ResolvedChannel].
func (d SlashCommandInteractionData) Mentionable(name string) MentionableValue {
	mentionable, _ := d.OptMentionable(name)
	return mentionable
}

// OptSnowflake returns the [snowflake.ID] value of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptSnowflake(name string) (snowflake.ID, bool) {
	if option, ok := d.Option(name); ok {
		return option.Snowflake(), true
	}
	return 0, false
}

// Snowflake returns the [snowflake.ID] value of the option with the given name, or 0 if not found.
func (d SlashCommandInteractionData) Snowflake(name string) snowflake.ID {
	if id, ok := d.OptSnowflake(name); ok {
		return id
	}
	return 0
}

// OptFloat returns the float64 value of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptFloat(name string) (float64, bool) {
	if option, ok := d.Option(name); ok {
		return option.Float(), true
	}
	return 0, false
}

// Float returns the float64 value of the option with the given name, or 0 if not found.
func (d SlashCommandInteractionData) Float(name string) float64 {
	if value, ok := d.OptFloat(name); ok {
		return value
	}
	return 0
}

// OptAttachment returns the resolved [Attachment] of the option with the given name and whether it was found.
func (d SlashCommandInteractionData) OptAttachment(name string) (Attachment, bool) {
	if option, ok := d.Option(name); ok {
		attachmentID := option.Snowflake()
		attachment, ok := d.Resolved.Attachments[attachmentID]
		return attachment, ok
	}
	return Attachment{}, false
}

// Attachment returns the resolved [Attachment] of the option with the given name, or an empty [Attachment] if not found.
func (d SlashCommandInteractionData) Attachment(name string) Attachment {
	if attachment, ok := d.OptAttachment(name); ok {
		return attachment
	}
	return Attachment{}
}

// All returns all options as a slice of [SlashCommandOption] in no particular order.
func (d SlashCommandInteractionData) All() []SlashCommandOption {
	options := make([]SlashCommandOption, len(d.Options))
	i := 0
	for _, option := range d.Options {
		options[i] = option
		i++
	}
	return options
}

// GetByType returns all options with the given [ApplicationCommandOptionType].
func (d SlashCommandInteractionData) GetByType(optionType ApplicationCommandOptionType) []SlashCommandOption {
	return d.FindAll(func(option SlashCommandOption) bool {
		return option.Type == optionType
	})
}

// Find returns the first option for which optionFindFunc returns true and whether one was found.
func (d SlashCommandInteractionData) Find(optionFindFunc func(option SlashCommandOption) bool) (SlashCommandOption, bool) {
	for _, option := range d.Options {
		if optionFindFunc(option) {
			return option, true
		}
	}
	return SlashCommandOption{}, false
}

// FindAll returns all options for which optionFindFunc returns true.
func (d SlashCommandInteractionData) FindAll(optionFindFunc func(option SlashCommandOption) bool) []SlashCommandOption {
	var options []SlashCommandOption
	for _, option := range d.Options {
		if optionFindFunc(option) {
			options = append(options, option)
		}
	}
	return options
}

func (SlashCommandInteractionData) applicationCommandInteractionData() {}

// ContextCommandInteractionData is the [ApplicationCommandInteractionData] of a context menu command (user or message command).
// It is implemented by [UserCommandInteractionData] and [MessageCommandInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-application-command-data-structure
type ContextCommandInteractionData interface {
	ApplicationCommandInteractionData
	// TargetID returns the ID of the [User] or [Message] targeted by the command.
	TargetID() snowflake.ID

	contextCommandInteractionData()
}

var (
	_ ApplicationCommandInteractionData = (*UserCommandInteractionData)(nil)
	_ ContextCommandInteractionData     = (*UserCommandInteractionData)(nil)
)

type rawUserCommandInteractionData struct {
	ID       snowflake.ID           `json:"id"`
	Name     string                 `json:"name"`
	Type     ApplicationCommandType `json:"type"`
	GuildID  *snowflake.ID          `json:"guild_id,omitzero"`
	Resolved UserCommandResolved    `json:"resolved"`
	TargetID snowflake.ID           `json:"target_id"`
}

// UserCommandInteractionData is the [ApplicationCommandInteractionData] of a user command ([ApplicationCommandTypeUser]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#user-commands
type UserCommandInteractionData struct {
	id      snowflake.ID
	name    string
	guildID *snowflake.ID
	// Resolved contains the targeted user and member as [UserCommandResolved].
	Resolved UserCommandResolved `json:"resolved"`
	targetID snowflake.ID
}

// UnmarshalJSONFrom unmarshals the [UserCommandInteractionData].
func (d *UserCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var iData rawUserCommandInteractionData
	if err := json.UnmarshalDecode(dec, &iData); err != nil {
		return err
	}
	d.id = iData.ID
	d.name = iData.Name
	d.guildID = iData.GuildID
	d.Resolved = iData.Resolved
	d.targetID = iData.TargetID
	return nil
}

// MarshalJSONTo marshals the [UserCommandInteractionData].
func (d *UserCommandInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawUserCommandInteractionData{
		ID:       d.id,
		Name:     d.name,
		Type:     d.Type(),
		GuildID:  d.guildID,
		Resolved: d.Resolved,
		TargetID: d.targetID,
	})
}

// Type returns [ApplicationCommandTypeUser].
func (UserCommandInteractionData) Type() ApplicationCommandType {
	return ApplicationCommandTypeUser
}

// CommandID returns the ID of the invoked command.
func (d UserCommandInteractionData) CommandID() snowflake.ID {
	return d.id
}

// CommandName returns the name of the invoked command.
func (d UserCommandInteractionData) CommandName() string {
	return d.name
}

// GuildID returns the ID of the [Guild] the command is registered to, if any.
func (d UserCommandInteractionData) GuildID() *snowflake.ID {
	return d.guildID
}

// TargetID returns the ID of the [User] targeted by the command.
func (d UserCommandInteractionData) TargetID() snowflake.ID {
	return d.targetID
}

// TargetUser returns the resolved [User] targeted by the command.
func (d UserCommandInteractionData) TargetUser() User {
	return d.Resolved.Users[d.targetID]
}

// TargetMember returns the resolved [ResolvedMember] targeted by the command.
// It is empty if the command was not invoked in a guild.
func (d UserCommandInteractionData) TargetMember() ResolvedMember {
	return d.Resolved.Members[d.targetID]
}

func (UserCommandInteractionData) applicationCommandInteractionData() {}
func (UserCommandInteractionData) contextCommandInteractionData()     {}

// UserCommandResolved is the resolved data of a [UserCommandInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type UserCommandResolved struct {
	// Users are the IDs and [User] objects.
	Users map[snowflake.ID]User `json:"users,omitempty"`
	// Members are the IDs and partial [Member] objects.
	Members map[snowflake.ID]ResolvedMember `json:"members,omitempty"`
}

// UnmarshalJSONFrom unmarshals the [UserCommandResolved] and populates the [User] of each [ResolvedMember] from [UserCommandResolved.Users].
func (r *UserCommandResolved) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type userCommandResolved UserCommandResolved
	var v userCommandResolved
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*r = UserCommandResolved(v)
	for id, member := range r.Members {
		if user, ok := r.Users[id]; ok {
			member.User = user
			r.Members[id] = member
		}
	}
	return nil
}

var (
	_ ApplicationCommandInteractionData = (*MessageCommandInteractionData)(nil)
	_ ContextCommandInteractionData     = (*MessageCommandInteractionData)(nil)
)

type rawMessageCommandInteractionData struct {
	ID       snowflake.ID           `json:"id"`
	Name     string                 `json:"name"`
	Type     ApplicationCommandType `json:"type"`
	GuildID  *snowflake.ID          `json:"guild_id,omitzero"`
	Resolved MessageCommandResolved `json:"resolved"`
	TargetID snowflake.ID           `json:"target_id"`
}

// MessageCommandInteractionData is the [ApplicationCommandInteractionData] of a message command ([ApplicationCommandTypeMessage]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#message-commands
type MessageCommandInteractionData struct {
	id      snowflake.ID
	name    string
	guildID *snowflake.ID
	// Resolved contains the targeted message as [MessageCommandResolved].
	Resolved MessageCommandResolved `json:"resolved"`
	targetID snowflake.ID
}

// UnmarshalJSONFrom unmarshals the [MessageCommandInteractionData].
func (d *MessageCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var iData rawMessageCommandInteractionData
	if err := json.UnmarshalDecode(dec, &iData); err != nil {
		return err
	}
	d.id = iData.ID
	d.name = iData.Name
	d.guildID = iData.GuildID
	d.Resolved = iData.Resolved
	d.targetID = iData.TargetID
	return nil
}

// MarshalJSONTo marshals the [MessageCommandInteractionData].
func (d *MessageCommandInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawMessageCommandInteractionData{
		ID:       d.id,
		Name:     d.name,
		Type:     d.Type(),
		GuildID:  d.guildID,
		Resolved: d.Resolved,
		TargetID: d.targetID,
	})
}

// Type returns [ApplicationCommandTypeMessage].
func (MessageCommandInteractionData) Type() ApplicationCommandType {
	return ApplicationCommandTypeMessage
}

// CommandID returns the ID of the invoked command.
func (d MessageCommandInteractionData) CommandID() snowflake.ID {
	return d.id
}

// CommandName returns the name of the invoked command.
func (d MessageCommandInteractionData) CommandName() string {
	return d.name
}

// GuildID returns the ID of the [Guild] the command is registered to, if any.
func (d MessageCommandInteractionData) GuildID() *snowflake.ID {
	return d.guildID
}

// TargetID returns the ID of the [Message] targeted by the command.
func (d MessageCommandInteractionData) TargetID() snowflake.ID {
	return d.targetID
}

// TargetMessage returns the resolved [Message] targeted by the command.
func (d MessageCommandInteractionData) TargetMessage() Message {
	return d.Resolved.Messages[d.targetID]
}

func (MessageCommandInteractionData) applicationCommandInteractionData() {}
func (MessageCommandInteractionData) contextCommandInteractionData()     {}

// MessageCommandResolved is the resolved data of a [MessageCommandInteractionData].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type MessageCommandResolved struct {
	// Messages are the IDs and partial [Message] objects.
	Messages map[snowflake.ID]Message `json:"messages,omitempty"`
}

var _ ApplicationCommandInteractionData = (*EntryPointCommandInteractionData)(nil)

type rawEntryPointCommandInteractionData struct {
	ID   snowflake.ID           `json:"id"`
	Name string                 `json:"name"`
	Type ApplicationCommandType `json:"type"`
}

// EntryPointCommandInteractionData is the [ApplicationCommandInteractionData] of a primary entry point command ([ApplicationCommandTypePrimaryEntryPoint]).
//
// See: https://discord.com/developers/docs/interactions/application-commands#entry-point-commands
type EntryPointCommandInteractionData struct {
	id   snowflake.ID
	name string
}

// UnmarshalJSONFrom unmarshals the [EntryPointCommandInteractionData].
func (d *EntryPointCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var iData rawEntryPointCommandInteractionData
	if err := json.UnmarshalDecode(dec, &iData); err != nil {
		return err
	}
	d.id = iData.ID
	d.name = iData.Name
	return nil
}

// MarshalJSONTo marshals the [EntryPointCommandInteractionData].
func (d *EntryPointCommandInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, rawEntryPointCommandInteractionData{
		ID:   d.id,
		Name: d.name,
		Type: d.Type(),
	})
}

// Type returns [ApplicationCommandTypePrimaryEntryPoint].
func (EntryPointCommandInteractionData) Type() ApplicationCommandType {
	return ApplicationCommandTypePrimaryEntryPoint
}

// CommandID returns the ID of the invoked command.
func (d EntryPointCommandInteractionData) CommandID() snowflake.ID {
	return d.id
}

// CommandName returns the name of the invoked command.
func (d EntryPointCommandInteractionData) CommandName() string {
	return d.name
}

// GuildID always returns nil for an [EntryPointCommandInteractionData].
func (d EntryPointCommandInteractionData) GuildID() *snowflake.ID {
	return nil
}

func (EntryPointCommandInteractionData) applicationCommandInteractionData() {}

var _ ApplicationCommandInteractionData = (*UnknownApplicationCommandInteractionData)(nil)

// UnknownApplicationCommandInteractionData is the [ApplicationCommandInteractionData] of an [ApplicationCommandType] not known to disgo.
type UnknownApplicationCommandInteractionData struct {
	// CommandType is the [ApplicationCommandType] of the invoked command.
	CommandType ApplicationCommandType
	commandID   snowflake.ID
	commandName string
	guildID     *snowflake.ID
	// Data is the raw JSON of the interaction data.
	Data jsontext.Value
}

type rawUnknownApplicationCommandInteractionData struct {
	ID      snowflake.ID           `json:"id"`
	Name    string                 `json:"name"`
	Type    ApplicationCommandType `json:"type"`
	GuildID *snowflake.ID          `json:"guild_id,omitzero"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (d *UnknownApplicationCommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var v rawUnknownApplicationCommandInteractionData
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}
	d.CommandType = v.Type
	d.commandID = v.ID
	d.commandName = v.Name
	d.guildID = v.GuildID
	d.Data = data.Clone()
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo]. It writes [UnknownApplicationCommandInteractionData.Data] if set.
func (d UnknownApplicationCommandInteractionData) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(d.Data) > 0 {
		return enc.WriteValue(d.Data)
	}
	return json.MarshalEncode(enc, rawUnknownApplicationCommandInteractionData{
		ID:      d.commandID,
		Name:    d.commandName,
		Type:    d.CommandType,
		GuildID: d.guildID,
	})
}

// Type returns the [ApplicationCommandType] of the invoked command.
func (d UnknownApplicationCommandInteractionData) Type() ApplicationCommandType {
	return d.CommandType
}

// CommandID returns the ID of the invoked command.
func (d UnknownApplicationCommandInteractionData) CommandID() snowflake.ID {
	return d.commandID
}

// CommandName returns the name of the invoked command.
func (d UnknownApplicationCommandInteractionData) CommandName() string {
	return d.commandName
}

// GuildID returns the ID of the [Guild] the command is registered to, if any.
func (d UnknownApplicationCommandInteractionData) GuildID() *snowflake.ID {
	return d.guildID
}

func (UnknownApplicationCommandInteractionData) applicationCommandInteractionData() {}
