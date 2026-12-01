package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericGuild is the base struct for all guild events.
type GenericGuild struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
}

// GuildUpdate is called upon receiving [discord.Guild] updates (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-update
type GuildUpdate struct {
	*GenericGuild
	// Guild is the updated [discord.Guild].
	Guild discord.Guild
	// OldGuild is the cached guild ([discord.CacheGuild]) before the update, if it was cached.
	OldGuild discord.CacheGuild // the old cached guild
}

// GuildAvailable is called when an unavailable [discord.Guild] becomes available (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create
type GuildAvailable struct {
	*GenericGuild
	// Guild is the guild ([discord.CacheGuild]) that became available.
	Guild discord.CacheGuild
}

// GuildUnavailable is called when an available [discord.Guild] becomes unavailable (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-delete
type GuildUnavailable struct {
	*GenericGuild
	// Guild is the cached guild ([discord.CacheGuild]) before it became unavailable, if it was cached.
	Guild discord.CacheGuild // the old cached guild
}

// GuildJoin is called when the bot joins a [discord.Guild] (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create
type GuildJoin struct {
	*GenericGuild
	// Guild is the guild ([discord.CacheGuild]) that was joined.
	Guild discord.CacheGuild
}

// GuildLeave is called when the bot leaves or is removed from a [discord.Guild] (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-delete
type GuildLeave struct {
	*GenericGuild
	// Guild is the cached guild ([discord.CacheGuild]) before it was left, if it was cached.
	Guild discord.CacheGuild // the old cached guild
}

// GuildReady is called when a [discord.Guild] becomes loaded for the first time after the [Ready] event
// (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create
type GuildReady struct {
	*GenericGuild
	// Guild is the guild ([discord.CacheGuild]) that was loaded.
	Guild discord.CacheGuild
}

// GuildsReady is called when all guilds ([discord.Guild]) are loaded after logging in (requires [gateway.IntentGuilds]).
type GuildsReady struct {
	*GenericEvent
}

// GuildBan is called when a [discord.Member]/[discord.User] is banned from the [discord.Guild]
// (requires [gateway.IntentGuildModeration]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-ban-add
type GuildBan struct {
	*GenericGuild
	// User is the [discord.User] who was banned.
	User discord.User
}

// GuildUnban is called when a [discord.Member]/[discord.User] is unbanned from the [discord.Guild]
// (requires [gateway.IntentGuildModeration]).
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-ban-remove
type GuildUnban struct {
	*GenericGuild
	// User is the [discord.User] who was unbanned.
	User discord.User
}

// GuildAuditLogEntryCreate is called when a new [discord.AuditLogEntry] is created (requires [gateway.IntentGuildModeration]).
// This event is only sent to bots with the [discord.PermissionViewAuditLog] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-audit-log-entry-create
type GuildAuditLogEntryCreate struct {
	*GenericGuild
	// AuditLogEntry is the [discord.AuditLogEntry] that was created.
	AuditLogEntry discord.AuditLogEntry
}
