package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// WebhooksUpdate indicates that a guild channel's webhook ([discord.Webhook]) was created, updated, or deleted
// (requires [gateway.IntentGuildWebhooks]).
//
// See: https://discord.com/developers/docs/events/gateway-events#webhooks-update
type WebhooksUpdate struct {
	*GenericEvent
	// GuildId is the ID of the [discord.Guild].
	GuildId snowflake.ID
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID
}

// Guild returns the [discord.Guild] the webhook was updated in.
// This will only return cached guilds!
func (e *WebhooksUpdate) Guild() (discord.CacheGuild, bool) {
	return e.Client().Caches.Guild(e.GuildId)
}

// Channel returns the [discord.GuildMessageChannel] the webhook was updated in.
// This will only return cached channels!
func (e *WebhooksUpdate) Channel() (discord.GuildMessageChannel, bool) {
	return e.Client().Caches.GuildMessageChannel(e.ChannelID)
}
