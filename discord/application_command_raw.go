package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/snowflake/v2"
)

type rawSlashCommand struct {
	ID                       snowflake.ID                 `json:"id"`
	Type                     ApplicationCommandType       `json:"type"`
	ApplicationID            snowflake.ID                 `json:"application_id"`
	GuildID                  *snowflake.ID                `json:"guild_id,omitzero"`
	Name                     string                       `json:"name"`
	NameLocalizations        map[Locale]string            `json:"name_localizations,omitempty"`
	NameLocalized            string                       `json:"name_localized,omitzero"`
	Description              string                       `json:"description,omitzero"`
	DescriptionLocalizations map[Locale]string            `json:"description_localizations,omitempty"`
	DescriptionLocalized     string                       `json:"description_localized,omitzero"`
	Options                  []ApplicationCommandOption   `json:"options,omitempty"`
	DefaultMemberPermissions Permissions                  `json:"default_member_permissions"`
	DMPermission             bool                         `json:"dm_permission"`
	NSFW                     bool                         `json:"nsfw"`
	IntegrationTypes         []ApplicationIntegrationType `json:"integration_types"`
	Contexts                 []InteractionContextType     `json:"contexts"`
	Version                  snowflake.ID                 `json:"version"`
}

func (c *rawSlashCommand) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type alias rawSlashCommand
	*c = rawSlashCommand{}
	return json.UnmarshalDecode(dec, (*alias)(c), UnmarshalOptions)
}

type rawContextCommand struct {
	ID                       snowflake.ID                 `json:"id"`
	Type                     ApplicationCommandType       `json:"type"`
	ApplicationID            snowflake.ID                 `json:"application_id"`
	GuildID                  *snowflake.ID                `json:"guild_id,omitzero"`
	Name                     string                       `json:"name"`
	NameLocalizations        map[Locale]string            `json:"name_localizations,omitempty"`
	NameLocalized            string                       `json:"name_localized,omitzero"`
	DefaultMemberPermissions Permissions                  `json:"default_member_permissions"`
	DMPermission             bool                         `json:"dm_permission"`
	NSFW                     bool                         `json:"nsfw"`
	IntegrationTypes         []ApplicationIntegrationType `json:"integration_types"`
	Contexts                 []InteractionContextType     `json:"contexts"`
	Version                  snowflake.ID                 `json:"version"`
}

type rawEntryPointCommand struct {
	ID                       snowflake.ID                 `json:"id"`
	Type                     ApplicationCommandType       `json:"type"`
	ApplicationID            snowflake.ID                 `json:"application_id"`
	GuildID                  *snowflake.ID                `json:"guild_id,omitzero"`
	Name                     string                       `json:"name"`
	NameLocalizations        map[Locale]string            `json:"name_localizations,omitempty"`
	NameLocalized            string                       `json:"name_localized,omitzero"`
	DefaultMemberPermissions Permissions                  `json:"default_member_permissions"`
	DMPermission             bool                         `json:"dm_permission"`
	NSFW                     bool                         `json:"nsfw"`
	IntegrationTypes         []ApplicationIntegrationType `json:"integration_types"`
	Contexts                 []InteractionContextType     `json:"contexts"`
	Version                  snowflake.ID                 `json:"version"`
	Handler                  EntryPointCommandHandlerType `json:"handler"`
}
