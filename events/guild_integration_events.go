package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericIntegration is called upon receiving [IntegrationCreate] or [IntegrationUpdate]
// (requires [gateway.IntentGuildIntegrations]).
type GenericIntegration struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Integration is the [discord.Integration].
	Integration discord.Integration
}

// Guild returns the [discord.Guild] this integration was created in.
// This will only check cached guilds!
func (e *GenericIntegration) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildID)
}

// IntegrationCreate indicates that a new [discord.Integration] was created in a [discord.Guild]
// (requires [gateway.IntentGuildIntegrations]).
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-create
type IntegrationCreate struct {
	*GenericIntegration
}

// IntegrationUpdate indicates that a [discord.Integration] was updated in a [discord.Guild]
// (requires [gateway.IntentGuildIntegrations]).
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-update
type IntegrationUpdate struct {
	*GenericIntegration
}

// IntegrationDelete indicates that a [discord.Integration] was deleted from a [discord.Guild]
// (requires [gateway.IntentGuildIntegrations]).
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-delete
type IntegrationDelete struct {
	*GenericEvent
	// ID is the [discord.Integration] ID.
	ID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// ApplicationID is the ID of the bot/OAuth2 application ([discord.Application]) for this discord integration.
	ApplicationID *snowflake.ID
}

// GuildIntegrationsUpdate indicates that a [discord.Guild]'s integrations were updated
// (requires [gateway.IntentGuildIntegrations]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-integrations-update
type GuildIntegrationsUpdate struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild] whose integrations were updated.
	GuildID snowflake.ID
}

// GuildApplicationCommandPermissionsUpdate indicates that an application command's permissions
// ([discord.ApplicationCommandPermissions]) were updated in a
// [discord.Guild].
//
// See: https://discord.com/developers/docs/events/gateway-events#application-command-permissions-update
type GuildApplicationCommandPermissionsUpdate struct {
	*GenericEvent
	// Permissions are the updated application command permissions ([discord.ApplicationCommandPermissions]).
	Permissions discord.ApplicationCommandPermissions
}
