package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ GuildTemplates = (*guildTemplateImpl)(nil)

// NewGuildTemplates returns a new [GuildTemplates] which uses the given [Client] to make requests.
func NewGuildTemplates(client Client) GuildTemplates {
	return &guildTemplateImpl{client: client}
}

// GuildTemplates provides access to Discord's guild template endpoints.
//
// See: https://discord.com/developers/docs/resources/guild-template
type GuildTemplates interface {
	// GetGuildTemplate returns a [discord.GuildTemplate] for the given code.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#get-guild-template
	GetGuildTemplate(templateCode string, opts ...RequestOpt) (*discord.GuildTemplate, error)
	// GetGuildTemplates returns an array of [discord.GuildTemplate] objects. Requires the [discord.PermissionManageGuild] permission.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#get-guild-templates
	GetGuildTemplates(guildID snowflake.ID, opts ...RequestOpt) ([]discord.GuildTemplate, error)
	// CreateGuildTemplate creates a template for the guild. Requires the [discord.PermissionManageGuild] permission.
	// Returns the created [discord.GuildTemplate] on success.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#create-guild-template
	CreateGuildTemplate(guildID snowflake.ID, guildTemplateCreate discord.GuildTemplateCreate, opts ...RequestOpt) (*discord.GuildTemplate, error)
	// CreateGuildFromTemplate creates a new guild based on the template with the given code and returns the created [discord.Guild].
	// This endpoint is not documented by Discord anymore.
	CreateGuildFromTemplate(templateCode string, createGuildFromTemplate discord.GuildFromTemplateCreate, opts ...RequestOpt) (*discord.Guild, error)
	// SyncGuildTemplate syncs the template to the guild's current state. Requires the [discord.PermissionManageGuild] permission.
	// Returns the [discord.GuildTemplate] on success.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#sync-guild-template
	SyncGuildTemplate(guildID snowflake.ID, templateCode string, opts ...RequestOpt) (*discord.GuildTemplate, error)
	// UpdateGuildTemplate modifies the template's metadata. Requires the [discord.PermissionManageGuild] permission.
	// Returns the [discord.GuildTemplate] on success.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#modify-guild-template
	UpdateGuildTemplate(guildID snowflake.ID, templateCode string, guildTemplateUpdate discord.GuildTemplateUpdate, opts ...RequestOpt) (*discord.GuildTemplate, error)
	// DeleteGuildTemplate deletes the template. Requires the [discord.PermissionManageGuild] permission.
	// Returns the deleted [discord.GuildTemplate] on success.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#delete-guild-template
	DeleteGuildTemplate(guildID snowflake.ID, templateCode string, opts ...RequestOpt) (*discord.GuildTemplate, error)
}

type guildTemplateImpl struct {
	client Client
}

func (s *guildTemplateImpl) GetGuildTemplate(templateCode string, opts ...RequestOpt) (guildTemplate *discord.GuildTemplate, err error) {
	err = s.client.Do(GetGuildTemplate.Compile(nil, templateCode), nil, &guildTemplate, opts...)
	return
}

func (s *guildTemplateImpl) GetGuildTemplates(guildID snowflake.ID, opts ...RequestOpt) (guildTemplates []discord.GuildTemplate, err error) {
	err = s.client.Do(GetGuildTemplates.Compile(nil, guildID), nil, &guildTemplates, opts...)
	return
}

func (s *guildTemplateImpl) CreateGuildTemplate(guildID snowflake.ID, guildTemplateCreate discord.GuildTemplateCreate, opts ...RequestOpt) (guildTemplate *discord.GuildTemplate, err error) {
	err = s.client.Do(CreateGuildTemplate.Compile(nil, guildID), guildTemplateCreate, &guildTemplate, opts...)
	return
}

func (s *guildTemplateImpl) CreateGuildFromTemplate(templateCode string, createGuildFromTemplate discord.GuildFromTemplateCreate, opts ...RequestOpt) (guild *discord.Guild, err error) {
	err = s.client.Do(CreateGuildFromTemplate.Compile(nil, templateCode), createGuildFromTemplate, &guild, opts...)
	return
}

func (s *guildTemplateImpl) SyncGuildTemplate(guildID snowflake.ID, templateCode string, opts ...RequestOpt) (guildTemplate *discord.GuildTemplate, err error) {
	err = s.client.Do(SyncGuildTemplate.Compile(nil, guildID, templateCode), nil, &guildTemplate, opts...)
	return
}

func (s *guildTemplateImpl) UpdateGuildTemplate(guildID snowflake.ID, templateCode string, guildTemplateUpdate discord.GuildTemplateUpdate, opts ...RequestOpt) (guildTemplate *discord.GuildTemplate, err error) {
	err = s.client.Do(UpdateGuildTemplate.Compile(nil, guildID, templateCode), guildTemplateUpdate, &guildTemplate, opts...)
	return
}

func (s *guildTemplateImpl) DeleteGuildTemplate(guildID snowflake.ID, templateCode string, opts ...RequestOpt) (guildTemplate *discord.GuildTemplate, err error) {
	err = s.client.Do(DeleteGuildTemplate.Compile(nil, guildID, templateCode), nil, &guildTemplate, opts...)
	return
}
