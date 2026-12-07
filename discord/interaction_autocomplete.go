package discord

import (
	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

var _ Interaction = (*AutocompleteInteraction)(nil)

// AutocompleteInteraction is an [Interaction] of type [InteractionTypeAutocomplete], sent when a user is typing into an [ApplicationCommandOption] with autocomplete enabled.
//
// See: https://discord.com/developers/docs/interactions/application-commands#autocomplete
type AutocompleteInteraction struct {
	baseInteraction
	// Data is the interaction data payload as [AutocompleteInteractionData].
	Data AutocompleteInteractionData `json:"data"`
}

// UnmarshalJSON unmarshals the [AutocompleteInteraction].
func (i *AutocompleteInteraction) UnmarshalJSON(data []byte) error {
	var interaction struct {
		rawInteraction
		Data AutocompleteInteractionData `json:"data"`
	}
	if err := json.Unmarshal(data, &interaction); err != nil {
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

	i.Data = interaction.Data
	return nil
}

// MarshalJSON marshals the [AutocompleteInteraction].
func (i AutocompleteInteraction) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		rawInteraction
		Data AutocompleteInteractionData `json:"data"`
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

// Type returns [InteractionTypeAutocomplete].
func (AutocompleteInteraction) Type() InteractionType {
	return InteractionTypeAutocomplete
}

func (AutocompleteInteraction) interaction() {}

type rawAutocompleteInteractionData struct {
	ID      snowflake.ID                 `json:"id"`
	Name    string                       `json:"name"`
	GuildID *snowflake.ID                `json:"guild_id"`
	Options []internalAutocompleteOption `json:"options"`
}

func (d *rawAutocompleteInteractionData) UnmarshalJSON(data []byte) error {
	type alias rawAutocompleteInteractionData
	var v struct {
		Options []UnmarshalAutocompleteOption `json:"options"`
		alias
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*d = rawAutocompleteInteractionData(v.alias)
	if len(v.Options) > 0 {
		d.Options = make([]internalAutocompleteOption, len(v.Options))
		for i := range v.Options {
			d.Options[i] = v.Options[i].internalAutocompleteOption
		}
	}

	return nil
}

// AutocompleteInteractionData is the data of an [AutocompleteInteraction].
// The options can be partial when in response to an autocomplete interaction.
// disgo flattens sub command groups and sub commands into [AutocompleteInteractionData.SubCommandGroupName] and [AutocompleteInteractionData.SubCommandName], and the remaining options into [AutocompleteInteractionData.Options].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-application-command-data-structure
type AutocompleteInteractionData struct {
	// CommandID is the ID of the invoked command.
	CommandID snowflake.ID
	// CommandName is the name of the invoked command.
	CommandName string
	// SubCommandName is the name of the invoked sub command, if any.
	SubCommandName *string
	// SubCommandGroupName is the name of the invoked sub command group, if any.
	SubCommandGroupName *string
	// GuildID is the ID of the [Guild] the command is registered to, if any.
	GuildID *snowflake.ID
	// Options are the params and values from the user as [AutocompleteOption] values, keyed by option name.
	Options map[string]AutocompleteOption
}

// UnmarshalJSON unmarshals the [AutocompleteInteractionData] and flattens its sub command group, sub command and options.
func (d *AutocompleteInteractionData) UnmarshalJSON(data []byte) error {
	var iData rawAutocompleteInteractionData

	if err := json.Unmarshal(data, &iData); err != nil {
		return err
	}
	d.CommandID = iData.ID
	d.CommandName = iData.Name
	d.GuildID = iData.GuildID

	d.Options = make(map[string]AutocompleteOption)
	if len(iData.Options) > 0 {
		flattenedOptions := iData.Options

		unmarshalOption := flattenedOptions[0]
		if option, ok := unmarshalOption.(AutocompleteOptionSubCommandGroup); ok {
			d.SubCommandGroupName = &option.Name
			flattenedOptions = make([]internalAutocompleteOption, len(option.Options))
			for ii := range option.Options {
				flattenedOptions[ii] = option.Options[ii]
			}
			unmarshalOption = option.Options[0]
		}
		if option, ok := unmarshalOption.(AutocompleteOptionSubCommand); ok {
			d.SubCommandName = &option.Name

			flattenedOptions = make([]internalAutocompleteOption, len(option.Options))
			for i := range option.Options {
				flattenedOptions[i] = option.Options[i]
			}
		}

		for _, option := range flattenedOptions {
			d.Options[option.name()] = option.(AutocompleteOption)
		}
	}
	return nil
}

// MarshalJSON marshals the [AutocompleteInteractionData], nesting the options into its sub command and sub command group again.
func (d AutocompleteInteractionData) MarshalJSON() ([]byte, error) {
	options := make([]internalAutocompleteOption, 0, len(d.Options))
	for _, option := range d.Options {
		options = append(options, option)
	}

	if d.SubCommandName != nil {
		subCmd := AutocompleteOptionSubCommand{
			Name:    *d.SubCommandName,
			Options: make([]AutocompleteOption, 0, len(options)),
			Type:    ApplicationCommandOptionTypeSubCommand,
		}
		for _, option := range options {
			subCmd.Options = append(subCmd.Options, option.(AutocompleteOption))
		}
		options = []internalAutocompleteOption{subCmd}
	}

	if d.SubCommandGroupName != nil {
		groupCmd := AutocompleteOptionSubCommandGroup{
			Name:    *d.SubCommandGroupName,
			Options: make([]AutocompleteOptionSubCommand, 0, len(options)),
			Type:    ApplicationCommandOptionTypeSubCommandGroup,
		}
		for _, option := range options {
			groupCmd.Options = append(groupCmd.Options, option.(AutocompleteOptionSubCommand))
		}
		options = []internalAutocompleteOption{groupCmd}
	}

	return json.Marshal(rawAutocompleteInteractionData{
		ID:      d.CommandID,
		Name:    d.CommandName,
		GuildID: d.GuildID,
		Options: options,
	})
}

// CommandPath returns the full path of the invoked command in the format /<command>/<sub command group>/<sub command>.
func (d AutocompleteInteractionData) CommandPath() string {
	path := "/" + d.CommandName
	if d.SubCommandGroupName != nil {
		path += "/" + *d.SubCommandGroupName
	}
	if d.SubCommandName != nil {
		path += "/" + *d.SubCommandName
	}
	return path
}

// Focused returns the currently focused [AutocompleteOption] for autocomplete.
func (d AutocompleteInteractionData) Focused() AutocompleteOption {
	option, _ := d.Find(func(option AutocompleteOption) bool {
		return option.Focused
	})
	return option
}

// Option returns the [AutocompleteOption] with the given name and whether it was found.
func (d AutocompleteInteractionData) Option(name string) (AutocompleteOption, bool) {
	option, ok := d.Options[name]
	return option, ok
}

// OptString returns the string value of the option with the given name and whether it was found.
func (d AutocompleteInteractionData) OptString(name string) (string, bool) {
	if option, ok := d.Option(name); ok {
		var v string
		if err := json.Unmarshal(option.Value, &v); err == nil {
			return v, true
		}
	}
	return "", false
}

// String returns the string value of the option with the given name, or an empty string if not found.
func (d AutocompleteInteractionData) String(name string) string {
	if option, ok := d.OptString(name); ok {
		return option
	}
	return ""
}

// OptInt returns the int value of the option with the given name and whether it was found.
func (d AutocompleteInteractionData) OptInt(name string) (int, bool) {
	if option, ok := d.Option(name); ok {
		return option.Int(), true
	}
	return 0, false
}

// Int returns the int value of the option with the given name, or 0 if not found.
func (d AutocompleteInteractionData) Int(name string) int {
	if option, ok := d.OptInt(name); ok {
		return option
	}
	return 0
}

// OptBool returns the bool value of the option with the given name and whether it was found.
func (d AutocompleteInteractionData) OptBool(name string) (bool, bool) {
	if option, ok := d.Option(name); ok {
		return option.Bool(), true
	}
	return false, false
}

// Bool returns the bool value of the option with the given name, or false if not found.
func (d AutocompleteInteractionData) Bool(name string) bool {
	if option, ok := d.OptBool(name); ok {
		return option
	}
	return false
}

// OptSnowflake returns the [snowflake.ID] value of the option with the given name and whether it was found.
func (d AutocompleteInteractionData) OptSnowflake(name string) (snowflake.ID, bool) {
	if option, ok := d.Option(name); ok {
		return option.Snowflake(), true
	}
	return 0, false
}

// Snowflake returns the [snowflake.ID] value of the option with the given name, or 0 if not found.
func (d AutocompleteInteractionData) Snowflake(name string) snowflake.ID {
	if id, ok := d.OptSnowflake(name); ok {
		return id
	}
	return 0
}

// OptFloat returns the float64 value of the option with the given name and whether it was found.
func (d AutocompleteInteractionData) OptFloat(name string) (float64, bool) {
	if option, ok := d.Option(name); ok {
		return option.Float(), true
	}
	return 0, false
}

// Float returns the float64 value of the option with the given name, or 0 if not found.
func (d AutocompleteInteractionData) Float(name string) float64 {
	if float, ok := d.OptFloat(name); ok {
		return float
	}
	return 0
}

// All returns all options as a slice of [AutocompleteOption] in no particular order.
func (d AutocompleteInteractionData) All() []AutocompleteOption {
	options := make([]AutocompleteOption, len(d.Options))
	i := 0
	for _, option := range d.Options {
		options[i] = option
		i++
	}
	return options
}

// GetByType returns all options with the given [ApplicationCommandOptionType].
func (d AutocompleteInteractionData) GetByType(optionType ApplicationCommandOptionType) []AutocompleteOption {
	return d.FindAll(func(option AutocompleteOption) bool {
		return option.Type == optionType
	})
}

// Find returns the first option for which optionFindFunc returns true and whether one was found.
func (d AutocompleteInteractionData) Find(optionFindFunc func(option AutocompleteOption) bool) (AutocompleteOption, bool) {
	for _, option := range d.Options {
		if optionFindFunc(option) {
			return option, true
		}
	}
	return AutocompleteOption{}, false
}

// FindAll returns all options for which optionFindFunc returns true.
func (d AutocompleteInteractionData) FindAll(optionFindFunc func(option AutocompleteOption) bool) []AutocompleteOption {
	var options []AutocompleteOption
	for _, option := range d.Options {
		if optionFindFunc(option) {
			options = append(options, option)
		}
	}
	return options
}
