package rest

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/disgoorg/disgo/discord"
)

var (
	// Version is the Discord API version DisGo should use.
	//
	// See: https://discord.com/developers/docs/reference#api-versioning
	Version = 10

	// API is the base path of the Discord API.
	//
	// See: https://discord.com/developers/docs/reference
	API = "https://discord.com/api/"
)

// MajorParameters is a list of url parameters which decide in which bucket a route belongs.
// Discord calls these top-level resources, per-route rate limits are calculated independently for each of them.
//
// See: https://discord.com/developers/docs/topics/rate-limits
const MajorParameters = "guild.id:channel.id:webhook.id:interaction.token"

// Misc endpoints.
var (
	// GetGateway is the "Get Gateway" endpoint.
	//
	// See: https://discord.com/developers/docs/events/gateway#get-gateway
	GetGateway = NewNoBotAuthEndpoint(http.MethodGet, "/gateway")
	// GetGatewayBot is the "Get Gateway Bot" endpoint.
	//
	// See: https://discord.com/developers/docs/events/gateway#get-gateway-bot
	GetGatewayBot = NewEndpoint(http.MethodGet, "/gateway/bot")
	// GetVoiceRegions is the "List Voice Regions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/voice#list-voice-regions
	GetVoiceRegions = NewNoBotAuthEndpoint(http.MethodGet, "/voice/regions")
)

// OAuth2 endpoints.
var (
	// GetBotApplicationInfo is the "Get Current Bot Application Information" endpoint.
	//
	// See: https://discord.com/developers/docs/topics/oauth2#get-current-bot-application-information
	GetBotApplicationInfo = NewEndpoint(http.MethodGet, "/oauth2/applications/@me")
	// GetAuthorizationInfo is the "Get Current Authorization Information" endpoint.
	//
	// See: https://discord.com/developers/docs/topics/oauth2#get-current-authorization-information
	GetAuthorizationInfo = NewNoBotAuthEndpoint(http.MethodGet, "/oauth2/@me")
	// Token is the OAuth2 token endpoint, used to exchange an authorization code or refresh token for an access token ([discord.AccessTokenResponse]).
	//
	// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant
	Token = NewEndpoint(http.MethodPost, "/oauth2/token")
)

// Users endpoints.
var (
	// GetUser is the "Get User" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-user
	GetUser = NewEndpoint(http.MethodGet, "/users/{user.id}")
	// GetCurrentUser is the "Get Current User" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user
	GetCurrentUser = NewEndpoint(http.MethodGet, "/users/@me")
	// UpdateCurrentUser is the "Modify Current User" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#modify-current-user
	UpdateCurrentUser = NewEndpoint(http.MethodPatch, "/users/@me")
	// GetCurrentUserGuilds is the "Get Current User Guilds" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-guilds
	GetCurrentUserGuilds = NewEndpoint(http.MethodGet, "/users/@me/guilds")
	// GetCurrentMember is the "Get Current User Guild Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-guild-member
	GetCurrentMember = NewNoBotAuthEndpoint(http.MethodGet, "/users/@me/guilds/{guild.id}/member")
	// GetCurrentUserConnections is the "Get Current User Connections" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-connections
	GetCurrentUserConnections = NewNoBotAuthEndpoint(http.MethodGet, "/users/@me/connections")
	// GetCurrentUserApplicationRoleConnection is the "Get Current User Application Role Connection" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-application-role-connection
	GetCurrentUserApplicationRoleConnection = NewNoBotAuthEndpoint(http.MethodGet, "/users/@me/applications/{application.id}/role-connection")
	// UpdateCurrentUserApplicationRoleConnection is the "Update Current User Application Role Connection" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#update-current-user-application-role-connection
	UpdateCurrentUserApplicationRoleConnection = NewNoBotAuthEndpoint(http.MethodPut, "/users/@me/applications/{application.id}/role-connection")
	// DeleteCurrentUserApplicationRoleConnection is the "Delete Current User Application Role Connection" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#delete-current-user-application-role-connection
	DeleteCurrentUserApplicationRoleConnection = NewNoBotAuthEndpoint(http.MethodDelete, "/users/@me/applications/{application.id}/role-connection")
	// LeaveGuild is the "Leave Guild" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#leave-guild
	LeaveGuild = NewEndpoint(http.MethodDelete, "/users/@me/guilds/{guild.id}")
	// CreateDMChannel is the "Create DM" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/user#create-dm
	CreateDMChannel = NewEndpoint(http.MethodPost, "/users/@me/channels")
)

// Guilds endpoints.
var (
	// GetGuild is the "Get Guild" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild
	GetGuild = NewEndpoint(http.MethodGet, "/guilds/{guild.id}")
	// GetGuildPreview is the "Get Guild Preview" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-preview
	GetGuildPreview = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/preview")
	// UpdateGuild is the "Modify Guild" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild
	UpdateGuild = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}")
	// GetGuildVanityURL is the "Get Guild Vanity URL" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-vanity-url
	GetGuildVanityURL = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/vanity-url")

	// GetGuildMemberPermissions is the "Get Guild Member Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-member-permissions
	GetGuildMemberPermissions = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/permissions/member/{user.id}")
	// GetGuildRolePermissions is the "Get Guild Role Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role-permissions
	GetGuildRolePermissions = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/permissions/role/{role.id}")

	// CreateGuildChannel is the "Create Guild Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
	CreateGuildChannel = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/channels")
	// GetGuildChannels is the "Get Guild Channels" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-channels
	GetGuildChannels = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/channels")
	// UpdateChannelPositions is the "Modify Guild Channel Positions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-channel-positions
	UpdateChannelPositions = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/channels")

	// GetBans is the "Get Guild Bans" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-bans
	GetBans = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/bans")
	// GetBan is the "Get Guild Ban" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-ban
	GetBan = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/bans/{user.id}")
	// AddBan is the "Create Guild Ban" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-ban
	AddBan = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/bans/{user.id}")
	// DeleteBan is the "Remove Guild Ban" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-ban
	DeleteBan = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/bans/{user.id}")
	// BulkBan is the "Bulk Guild Ban" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#bulk-guild-ban
	BulkBan = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/bulk-ban")

	// GetMember is the "Get Guild Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-member
	GetMember = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/members/{user.id}")
	// GetMembers is the "List Guild Members" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#list-guild-members
	GetMembers = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/members")
	// SearchMembers is the "Search Guild Members" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#search-guild-members
	SearchMembers = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/members/search")
	// AddMember is the "Add Guild Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#add-guild-member
	AddMember = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/members/{user.id}")
	// UpdateMember is the "Modify Guild Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-member
	UpdateMember = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/members/{user.id}")
	// RemoveMember is the "Remove Guild Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-member
	RemoveMember = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/members/{user.id}")
	// AddMemberRole is the "Add Guild Member Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#add-guild-member-role
	AddMemberRole = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/members/{user.id}/roles/{role.id}")
	// RemoveMemberRole is the "Remove Guild Member Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-member-role
	RemoveMemberRole = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/members/{user.id}/roles/{role.id}")

	// UpdateCurrentMember is the "Modify Current Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-current-member
	UpdateCurrentMember = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/members/@me")

	// GetGuildPruneCount is the "Get Guild Prune Count" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-prune-count
	GetGuildPruneCount = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/prune")
	// BeginGuildPrune is the "Begin Guild Prune" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#begin-guild-prune
	BeginGuildPrune = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/prune")

	// GetGuildWebhooks is the "Get Guild Webhooks" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-guild-webhooks
	GetGuildWebhooks = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/webhooks")

	// GetAuditLogs is the "Get Guild Audit Log" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/audit-log#get-guild-audit-log
	GetAuditLogs = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/audit-logs")

	// GetGuildVoiceRegions is the "Get Guild Voice Regions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-voice-regions
	GetGuildVoiceRegions = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/regions")

	// GetGuildWelcomeScreen is the "Get Guild Welcome Screen" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-welcome-screen
	GetGuildWelcomeScreen = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/welcome-screen")
	// UpdateGuildWelcomeScreen is the "Modify Guild Welcome Screen" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-welcome-screen
	UpdateGuildWelcomeScreen = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/welcome-screen")

	// GetGuildOnboarding is the "Get Guild Onboarding" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-onboarding
	GetGuildOnboarding = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/onboarding")
	// UpdateGuildOnboarding is the "Modify Guild Onboarding" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-onboarding
	UpdateGuildOnboarding = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/onboarding")

	// UpdateGuildIncidentActions is the "Modify Guild Incident Actions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-incident-actions
	UpdateGuildIncidentActions = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/incident-actions")

	// GetCurrentUserVoiceState is the "Get Current User Voice State" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/voice#get-current-user-voice-state
	GetCurrentUserVoiceState = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/voice-states/@me")
	// GetUserVoiceState is the "Get User Voice State" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/voice#get-user-voice-state
	GetUserVoiceState = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/voice-states/{user.id}")
	// UpdateCurrentUserVoiceState is the "Modify Current User Voice State" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/voice#modify-current-user-voice-state
	UpdateCurrentUserVoiceState = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/voice-states/@me")
	// UpdateUserVoiceState is the "Modify User Voice State" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/voice#modify-user-voice-state
	UpdateUserVoiceState = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/voice-states/{user.id}")
)

// AutoModeration endpoints.
var (
	// GetAutoModerationRules is the "List Auto Moderation Rules for Guild" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#list-auto-moderation-rules-for-guild
	GetAutoModerationRules = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/auto-moderation/rules")
	// GetAutoModerationRule is the "Get Auto Moderation Rule" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#get-auto-moderation-rule
	GetAutoModerationRule = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/auto-moderation/rules/{auto_moderation_rule.id}")
	// CreateAutoModerationRule is the "Create Auto Moderation Rule" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#create-auto-moderation-rule
	CreateAutoModerationRule = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/auto-moderation/rules")
	// UpdateAutoModerationRule is the "Modify Auto Moderation Rule" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#modify-auto-moderation-rule
	UpdateAutoModerationRule = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/auto-moderation/rules/{auto_moderation_rule.id}")
	// DeleteAutoModerationRule is the "Delete Auto Moderation Rule" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/auto-moderation#delete-auto-moderation-rule
	DeleteAutoModerationRule = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/auto-moderation/rules/{auto_moderation_rule.id}")
)

// GuildIntegrations endpoints.
var (
	// GetIntegrations is the "Get Guild Integrations" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-integrations
	GetIntegrations = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/integrations")
	// CreateIntegration is the endpoint to create a guild integration. This endpoint is not documented by Discord.
	CreateIntegration = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/integrations")
	// UpdateIntegration is the endpoint to update a guild integration. This endpoint is not documented by Discord.
	UpdateIntegration = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/integrations/{integration.id}")
	// DeleteIntegration is the "Delete Guild Integration" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#delete-guild-integration
	DeleteIntegration = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/integrations/{integration.id}")
	// SyncIntegration is the endpoint to sync a guild integration. This endpoint is not documented by Discord.
	SyncIntegration = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/integrations/{integration.id}/sync")
)

// GuildTemplates endpoints.
var (
	// GetGuildTemplate is the "Get Guild Template" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#get-guild-template
	GetGuildTemplate = NewEndpoint(http.MethodGet, "/guilds/templates/{template.code}")
	// GetGuildTemplates is the "Get Guild Templates" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#get-guild-templates
	GetGuildTemplates = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/templates")
	// CreateGuildTemplate is the "Create Guild Template" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#create-guild-template
	CreateGuildTemplate = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/templates")
	// SyncGuildTemplate is the "Sync Guild Template" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#sync-guild-template
	SyncGuildTemplate = NewEndpoint(http.MethodPut, "/guilds/{guild.id}/templates/{template.code}")
	// UpdateGuildTemplate is the "Modify Guild Template" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#modify-guild-template
	UpdateGuildTemplate = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/templates/{template.code}")
	// DeleteGuildTemplate is the "Delete Guild Template" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-template#delete-guild-template
	DeleteGuildTemplate = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/templates/{template.code}")
	// CreateGuildFromTemplate is the endpoint to create a guild from a [discord.GuildTemplate]. This endpoint is not documented by Discord anymore.
	CreateGuildFromTemplate = NewEndpoint(http.MethodPost, "/guilds/templates/{template.code}")
)

// GuildScheduledEvents endpoints.
var (
	// GetGuildScheduledEvents is the "List Scheduled Events for Guild" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#list-scheduled-events-for-guild
	GetGuildScheduledEvents = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/scheduled-events")
	// GetGuildScheduledEvent is the "Get Guild Scheduled Event" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#get-guild-scheduled-event
	GetGuildScheduledEvent = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/scheduled-events/{guild_scheduled_event.id}")
	// CreateGuildScheduledEvent is the "Create Guild Scheduled Event" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#create-guild-scheduled-event
	CreateGuildScheduledEvent = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/scheduled-events")
	// UpdateGuildScheduledEvent is the "Modify Guild Scheduled Event" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#modify-guild-scheduled-event
	UpdateGuildScheduledEvent = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/scheduled-events/{guild_scheduled_event.id}")
	// DeleteGuildScheduledEvent is the "Delete Guild Scheduled Event" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#delete-guild-scheduled-event
	DeleteGuildScheduledEvent = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/scheduled-events/{guild_scheduled_event.id}")

	// GetGuildScheduledEventUsers is the "Get Guild Scheduled Event Users" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#get-guild-scheduled-event-users
	GetGuildScheduledEventUsers = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/scheduled-events/{guild_scheduled_event.id}/users")
)

// Sounds endpoints.
var (
	// GetSoundboardDefaultSounds is the "List Default Soundboard Sounds" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#list-default-soundboard-sounds
	GetSoundboardDefaultSounds = NewEndpoint(http.MethodGet, "/soundboard-default-sounds")
	// GetGuildSoundboardSounds is the "List Guild Soundboard Sounds" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#list-guild-soundboard-sounds
	GetGuildSoundboardSounds = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/soundboard-sounds")
	// CreateGuildSoundboardSound is the "Create Guild Soundboard Sound" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#create-guild-soundboard-sound
	CreateGuildSoundboardSound = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/soundboard-sounds")
	// GetGuildSoundboardSound is the "Get Guild Soundboard Sound" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#get-guild-soundboard-sound
	GetGuildSoundboardSound = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/soundboard-sounds/{sound.id}")
	// UpdateGuildSoundboardSound is the "Modify Guild Soundboard Sound" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#modify-guild-soundboard-sound
	UpdateGuildSoundboardSound = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/soundboard-sounds/{sound.id}")
	// DeleteGuildSoundboardSound is the "Delete Guild Soundboard Sound" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#delete-guild-soundboard-sound
	DeleteGuildSoundboardSound = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/soundboard-sounds/{sound.id}")
)

// StageInstance endpoints.
var (
	// GetStageInstance is the "Get Stage Instance" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#get-stage-instance
	GetStageInstance = NewEndpoint(http.MethodGet, "/stage-instances/{channel.id}")
	// CreateStageInstance is the "Create Stage Instance" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#create-stage-instance
	CreateStageInstance = NewEndpoint(http.MethodPost, "/stage-instances")
	// UpdateStageInstance is the "Modify Stage Instance" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#modify-stage-instance
	UpdateStageInstance = NewEndpoint(http.MethodPatch, "/stage-instances/{channel.id}")
	// DeleteStageInstance is the "Delete Stage Instance" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#delete-stage-instance
	DeleteStageInstance = NewEndpoint(http.MethodDelete, "/stage-instances/{channel.id}")
)

// Roles endpoints.
var (
	// GetRoles is the "Get Guild Roles" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-roles
	GetRoles = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/roles")
	// GetRole is the "Get Guild Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role
	GetRole = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/roles/{role.id}")
	// CreateRole is the "Create Guild Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-role
	CreateRole = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/roles")
	// UpdateRole is the "Modify Guild Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-role
	UpdateRole = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/roles/{role.id}")
	// UpdateRolePositions is the "Modify Guild Role Positions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-role-positions
	UpdateRolePositions = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/roles")
	// DeleteRole is the "Delete Guild Role" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#delete-guild-role
	DeleteRole = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/roles/{role.id}")
	// GetRoleMemberCounts is the "Get Guild Role Member Counts" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role-member-counts
	GetRoleMemberCounts = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/roles/member-counts")
)

// Channels endpoints.
var (
	// GetChannel is the "Get Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel
	GetChannel = NewEndpoint(http.MethodGet, "/channels/{channel.id}")
	// UpdateChannel is the "Modify Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#modify-channel
	UpdateChannel = NewEndpoint(http.MethodPatch, "/channels/{channel.id}")
	// DeleteChannel is the "Delete/Close Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#deleteclose-channel
	DeleteChannel = NewEndpoint(http.MethodDelete, "/channels/{channel.id}")

	// GetChannelWebhooks is the "Get Channel Webhooks" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-channel-webhooks
	GetChannelWebhooks = NewEndpoint(http.MethodGet, "/channels/{channel.id}/webhooks")
	// CreateWebhook is the "Create Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#create-webhook
	CreateWebhook = NewEndpoint(http.MethodPost, "/channels/{channel.id}/webhooks")

	// UpdatePermissionOverwrite is the "Edit Channel Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
	UpdatePermissionOverwrite = NewEndpoint(http.MethodPut, "/channels/{channel.id}/permissions/{overwrite.id}")
	// DeletePermissionOverwrite is the "Delete Channel Permission" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#delete-channel-permission
	DeletePermissionOverwrite = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/permissions/{overwrite.id}")

	// GetChannelMemberPermissions is the "Get Channel Member Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-member-permissions
	GetChannelMemberPermissions = NewEndpoint(http.MethodGet, "/channels/{channel.id}/permissions/member/{user.id}")
	// GetChannelRolePermissions is the "Get Channel Role Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-role-permissions
	GetChannelRolePermissions = NewEndpoint(http.MethodGet, "/channels/{channel.id}/permissions/role/{role.id}")

	// SendTyping is the "Trigger Typing Indicator" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#trigger-typing-indicator
	SendTyping = NewEndpoint(http.MethodPost, "/channels/{channel.id}/typing")
	// FollowChannel is the "Follow Announcement Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#follow-announcement-channel
	FollowChannel = NewEndpoint(http.MethodPost, "/channels/{channel.id}/followers")

	// GetPollAnswerVotes is the "Get Answer Voters" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/poll#get-answer-voters
	GetPollAnswerVotes = NewEndpoint(http.MethodGet, "/channels/{channel.id}/polls/{message.id}/answers/{answer.id}")
	// ExpirePoll is the "End Poll" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/poll#end-poll
	ExpirePoll = NewEndpoint(http.MethodPost, "/channels/{channel.id}/polls/{message.id}/expire")

	// SendSoundboardSound is the "Send Soundboard Sound" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/soundboard#send-soundboard-sound
	SendSoundboardSound = NewEndpoint(http.MethodPost, "/channels/{channel.id}/send-soundboard-sound")

	// SetVoiceChannelStatus is the "Set Voice Channel Status" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#set-voice-channel-status
	SetVoiceChannelStatus = NewEndpoint(http.MethodPut, "/channels/{channel.id}/voice-status")
)

// Threads endpoints.
var (
	// CreateThreadWithMessage is the "Start Thread from Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#start-thread-from-message
	CreateThreadWithMessage = NewEndpoint(http.MethodPost, "/channels/{channel.id}/messages/{message.id}/threads")
	// CreateThread is the "Start Thread without Message" and "Start Thread in Forum or Media Channel" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
	// See: https://discord.com/developers/docs/resources/channel#start-thread-in-forum-or-media-channel
	CreateThread = NewEndpoint(http.MethodPost, "/channels/{channel.id}/threads")
	// JoinThread is the "Join Thread" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#join-thread
	JoinThread = NewEndpoint(http.MethodPut, "/channels/{channel.id}/thread-members/@me")
	// LeaveThread is the "Leave Thread" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#leave-thread
	LeaveThread = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/thread-members/@me")
	// AddThreadMember is the "Add Thread Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#add-thread-member
	AddThreadMember = NewEndpoint(http.MethodPut, "/channels/{channel.id}/thread-members/{user.id}")
	// RemoveThreadMember is the "Remove Thread Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#remove-thread-member
	RemoveThreadMember = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/thread-members/{user.id}")
	// GetThreadMember is the "Get Thread Member" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-thread-member
	GetThreadMember = NewEndpoint(http.MethodGet, "/channels/{channel.id}/thread-members/{user.id}")
	// GetThreadMembers is the "List Thread Members" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-thread-members
	GetThreadMembers = NewEndpoint(http.MethodGet, "/channels/{channel.id}/thread-members")

	// GetPublicArchivedThreads is the "List Public Archived Threads" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-public-archived-threads
	GetPublicArchivedThreads = NewEndpoint(http.MethodGet, "/channels/{channel.id}/threads/archived/public")
	// GetPrivateArchivedThreads is the "List Private Archived Threads" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-private-archived-threads
	GetPrivateArchivedThreads = NewEndpoint(http.MethodGet, "/channels/{channel.id}/threads/archived/private")
	// GetJoinedPrivateArchivedThreads is the "List Joined Private Archived Threads" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-joined-private-archived-threads
	GetJoinedPrivateArchivedThreads = NewEndpoint(http.MethodGet, "/channels/{channel.id}/users/@me/threads/archived/private")
	// GetActiveGuildThreads is the "List Active Guild Threads" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#list-active-guild-threads
	GetActiveGuildThreads = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/threads/active")
)

// Messages endpoints.
var (
	// GetMessages is the "Get Channel Messages" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-messages
	GetMessages = NewEndpoint(http.MethodGet, "/channels/{channel.id}/messages")
	// GetMessage is the "Get Channel Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-message
	GetMessage = NewEndpoint(http.MethodGet, "/channels/{channel.id}/messages/{message.id}")
	// CreateMessage is the "Create Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#create-message
	CreateMessage = NewEndpoint(http.MethodPost, "/channels/{channel.id}/messages")
	// UpdateMessage is the "Edit Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#edit-message
	UpdateMessage = NewEndpoint(http.MethodPatch, "/channels/{channel.id}/messages/{message.id}")
	// DeleteMessage is the "Delete Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-message
	DeleteMessage = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/{message.id}")
	// BulkDeleteMessages is the "Bulk Delete Messages" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#bulk-delete-messages
	BulkDeleteMessages = NewEndpoint(http.MethodPost, "/channels/{channel.id}/messages/bulk-delete")
	// SearchGuildMessages is the "Search Guild Messages" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#search-guild-messages
	SearchGuildMessages = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/messages/search")

	// GetChannelPins is the "Get Channel Pins" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-pins
	GetChannelPins = NewEndpoint(http.MethodGet, "/channels/{channel.id}/messages/pins")
	// PinMessage is the "Pin Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#pin-message
	PinMessage = NewEndpoint(http.MethodPut, "/channels/{channel.id}/messages/pins/{message.id}")
	// UnpinMessage is the "Unpin Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#unpin-message
	UnpinMessage = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/pins/{message.id}")

	// CrosspostMessage is the "Crosspost Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#crosspost-message
	CrosspostMessage = NewEndpoint(http.MethodPost, "/channels/{channel.id}/messages/{message.id}/crosspost")

	// GetReactions is the "Get Reactions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#get-reactions
	GetReactions = NewEndpoint(http.MethodGet, "/channels/{channel.id}/messages/{message.id}/reactions/{emoji}")
	// AddReaction is the "Create Reaction" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#create-reaction
	AddReaction = NewEndpoint(http.MethodPut, "/channels/{channel.id}/messages/{message.id}/reactions/{emoji}/@me")
	// RemoveOwnReaction is the "Delete Own Reaction" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-own-reaction
	RemoveOwnReaction = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/{message.id}/reactions/{emoji}/@me")
	// RemoveUserReaction is the "Delete User Reaction" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-user-reaction
	RemoveUserReaction = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/{message.id}/reactions/{emoji}/{user.id}")
	// RemoveAllReactions is the "Delete All Reactions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-all-reactions
	RemoveAllReactions = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/{message.id}/reactions")
	// RemoveAllReactionsForEmoji is the "Delete All Reactions for Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-all-reactions-for-emoji
	RemoveAllReactionsForEmoji = NewEndpoint(http.MethodDelete, "/channels/{channel.id}/messages/{message.id}/reactions/{emoji}")
)

// Emojis endpoints.
var (
	// GetEmojis is the "List Guild Emojis" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#list-guild-emojis
	GetEmojis = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/emojis")
	// GetEmoji is the "Get Guild Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#get-guild-emoji
	GetEmoji = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/emojis/{emoji.id}")
	// CreateEmoji is the "Create Guild Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#create-guild-emoji
	CreateEmoji = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/emojis")
	// UpdateEmoji is the "Modify Guild Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#modify-guild-emoji
	UpdateEmoji = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/emojis/{emote.id}")
	// DeleteEmoji is the "Delete Guild Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#delete-guild-emoji
	DeleteEmoji = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/emojis/{emote.id}")
)

// Stickers endpoints.
var (
	// GetNitroStickerPacks is the "List Sticker Packs" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#list-sticker-packs
	GetNitroStickerPacks = NewEndpoint(http.MethodGet, "/sticker-packs")
	// GetNitroStickerPack is the "Get Sticker Pack" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#get-sticker-pack
	GetNitroStickerPack = NewEndpoint(http.MethodGet, "/sticker-packs/{pack.id}")
	// GetSticker is the "Get Sticker" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#get-sticker
	GetSticker = NewEndpoint(http.MethodGet, "/stickers/{sticker.id}")
	// GetGuildStickers is the "List Guild Stickers" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#list-guild-stickers
	GetGuildStickers = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/stickers")
	// CreateGuildSticker is the "Create Guild Sticker" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#create-guild-sticker
	CreateGuildSticker = NewEndpoint(http.MethodPost, "/guilds/{guild.id}/stickers")
	// UpdateGuildSticker is the "Modify Guild Sticker" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#modify-guild-sticker
	UpdateGuildSticker = NewEndpoint(http.MethodPatch, "/guilds/{guild.id}/stickers/{sticker.id}")
	// DeleteGuildSticker is the "Delete Guild Sticker" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sticker#delete-guild-sticker
	DeleteGuildSticker = NewEndpoint(http.MethodDelete, "/guilds/{guild.id}/stickers/{sticker.id}")
)

// Webhooks endpoints.
var (
	// GetWebhook is the "Get Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook
	GetWebhook = NewEndpoint(http.MethodGet, "/webhooks/{webhook.id}")
	// UpdateWebhook is the "Modify Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#modify-webhook
	UpdateWebhook = NewEndpoint(http.MethodPatch, "/webhooks/{webhook.id}")
	// DeleteWebhook is the "Delete Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook
	DeleteWebhook = NewEndpoint(http.MethodDelete, "/webhooks/{webhook.id}")

	// GetWebhookWithToken is the "Get Webhook with Token" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook-with-token
	GetWebhookWithToken = NewNoBotAuthEndpoint(http.MethodGet, "/webhooks/{webhook.id}/{webhook.token}")
	// UpdateWebhookWithToken is the "Modify Webhook with Token" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#modify-webhook-with-token
	UpdateWebhookWithToken = NewNoBotAuthEndpoint(http.MethodPatch, "/webhooks/{webhook.id}/{webhook.token}")
	// DeleteWebhookWithToken is the "Delete Webhook with Token" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-with-token
	DeleteWebhookWithToken = NewNoBotAuthEndpoint(http.MethodDelete, "/webhooks/{webhook.id}/{webhook.token}")

	// GetWebhookMessage is the "Get Webhook Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook-message
	GetWebhookMessage = NewNoBotAuthEndpoint(http.MethodGet, "/webhooks/{webhook.id}/{webhook.token}/messages/{message.id}")
	// CreateWebhookMessage is the "Execute Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
	CreateWebhookMessage = NewNoBotAuthEndpoint(http.MethodPost, "/webhooks/{webhook.id}/{webhook.token}")
	// CreateWebhookMessageSlack is the "Execute Slack-Compatible Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-slack-compatible-webhook
	CreateWebhookMessageSlack = NewNoBotAuthEndpoint(http.MethodPost, "/webhooks/{webhook.id}/{webhook.token}/slack")
	// CreateWebhookMessageGitHub is the "Execute GitHub-Compatible Webhook" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-github-compatible-webhook
	CreateWebhookMessageGitHub = NewNoBotAuthEndpoint(http.MethodPost, "/webhooks/{webhook.id}/{webhook.token}/github")
	// UpdateWebhookMessage is the "Edit Webhook Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
	UpdateWebhookMessage = NewNoBotAuthEndpoint(http.MethodPatch, "/webhooks/{webhook.id}/{webhook.token}/messages/{message.id}")
	// DeleteWebhookMessage is the "Delete Webhook Message" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-message
	DeleteWebhookMessage = NewNoBotAuthEndpoint(http.MethodDelete, "/webhooks/{webhook.id}/{webhook.token}/messages/{message.id}")
)

// Invites endpoints.
var (
	// GetInvite is the "Get Invite" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-invite
	GetInvite = NewEndpoint(http.MethodGet, "/invites/{code}")
	// CreateInvite is the "Create Channel Invite" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#create-channel-invite
	CreateInvite = NewEndpoint(http.MethodPost, "/channels/{channel.id}/invites")
	// DeleteInvite is the "Delete Invite" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#delete-invite
	DeleteInvite = NewEndpoint(http.MethodDelete, "/invites/{code}")
	// GetInviteTargetUsers is the "Get Target Users" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-target-users
	GetInviteTargetUsers = NewEndpoint(http.MethodGet, "/invites/{code}/target-users")
	// SetInviteTargetUsers is the "Update Target Users" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#update-target-users
	SetInviteTargetUsers = NewEndpoint(http.MethodPut, "/invites/{code}/target-users")
	// AddInviteTargetUser is the "Add Target User" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#add-target-user
	AddInviteTargetUser = NewEndpoint(http.MethodPut, "/invites/{code}/target-users/{user.id}")
	// RemoveInviteTargetUser is the "Remove Target User" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#remove-target-user
	RemoveInviteTargetUser = NewEndpoint(http.MethodDelete, "/invites/{code}/target-users/{user.id}")
	// BulkAddInviteTargetUsers is the "Bulk-Add Target Users" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#bulk-add-target-users
	BulkAddInviteTargetUsers = NewEndpoint(http.MethodPost, "/invites/{code}/target-users/bulk-add")
	// BulkDeleteInviteTargetUsers is the "Bulk-Delete Target Users" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#bulk-delete-target-users
	BulkDeleteInviteTargetUsers = NewEndpoint(http.MethodPost, "/invites/{code}/target-users/bulk-delete")
	// GetInviteTargetUsersJobStatus is the "Get Target Users Job Status" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-target-users-job-status
	GetInviteTargetUsersJobStatus = NewEndpoint(http.MethodGet, "/invites/{code}/target-users/job-status")

	// GetGuildInvites is the "Get Guild Invites" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-invites
	GetGuildInvites = NewEndpoint(http.MethodGet, "/guilds/{guild.id}/invites")
	// GetChannelInvites is the "Get Channel Invites" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-invites
	GetChannelInvites = NewEndpoint(http.MethodGet, "/channels/{channel.id}/invites")
)

// Applications endpoints.
var (
	// GetCurrentApplication is the "Get Current Application" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/application#get-current-application
	GetCurrentApplication = NewEndpoint(http.MethodGet, "/applications/@me")
	// UpdateCurrentApplication is the "Edit Current Application" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/application#edit-current-application
	UpdateCurrentApplication = NewEndpoint(http.MethodPatch, "/applications/@me")

	// GetGlobalCommands is the "Get Global Application Commands" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-global-application-commands
	GetGlobalCommands = NewEndpoint(http.MethodGet, "/applications/{application.id}/commands")
	// GetGlobalCommand is the "Get Global Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-global-application-command
	GetGlobalCommand = NewEndpoint(http.MethodGet, "/applications/{application.id}/commands/{command.id}")
	// CreateGlobalCommand is the "Create Global Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#create-global-application-command
	CreateGlobalCommand = NewEndpoint(http.MethodPost, "/applications/{application.id}/commands")
	// SetGlobalCommands is the "Bulk Overwrite Global Application Commands" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#bulk-overwrite-global-application-commands
	SetGlobalCommands = NewEndpoint(http.MethodPut, "/applications/{application.id}/commands")
	// UpdateGlobalCommand is the "Edit Global Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-global-application-command
	UpdateGlobalCommand = NewEndpoint(http.MethodPatch, "/applications/{application.id}/commands/{command.id}")
	// DeleteGlobalCommand is the "Delete Global Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#delete-global-application-command
	DeleteGlobalCommand = NewEndpoint(http.MethodDelete, "/applications/{application.id}/commands/{command.id}")

	// GetGuildCommands is the "Get Guild Application Commands" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-commands
	GetGuildCommands = NewEndpoint(http.MethodGet, "/applications/{application.id}/guilds/{guild.id}/commands")
	// GetGuildCommand is the "Get Guild Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-command
	GetGuildCommand = NewEndpoint(http.MethodGet, "/applications/{application.id}/guilds/{guild.id}/commands/{command.id}")
	// CreateGuildCommand is the "Create Guild Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#create-guild-application-command
	CreateGuildCommand = NewEndpoint(http.MethodPost, "/applications/{application.id}/guilds/{guild.id}/commands")
	// SetGuildCommands is the "Bulk Overwrite Guild Application Commands" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#bulk-overwrite-guild-application-commands
	SetGuildCommands = NewEndpoint(http.MethodPut, "/applications/{application.id}/guilds/{guild.id}/commands")
	// UpdateGuildCommand is the "Edit Guild Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-guild-application-command
	UpdateGuildCommand = NewEndpoint(http.MethodPatch, "/applications/{application.id}/guilds/{guild.id}/commands/{command.id}")
	// DeleteGuildCommand is the "Delete Guild Application Command" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#delete-guild-application-command
	DeleteGuildCommand = NewEndpoint(http.MethodDelete, "/applications/{application.id}/guilds/{guild.id}/commands/{command.id}")

	// GetGuildCommandsPermissions is the "Get Guild Application Command Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-guild-application-command-permissions
	GetGuildCommandsPermissions = NewEndpoint(http.MethodGet, "/applications/{application.id}/guilds/{guild.id}/commands/permissions")
	// GetGuildCommandPermissions is the "Get Application Command Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#get-application-command-permissions
	GetGuildCommandPermissions = NewEndpoint(http.MethodGet, "/applications/{application.id}/guilds/{guild.id}/commands/{command.id}/permissions")
	// SetGuildCommandPermissions is the "Edit Application Command Permissions" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-application-command-permissions
	SetGuildCommandPermissions = NewNoBotAuthEndpoint(http.MethodPut, "/applications/{application.id}/guilds/{guild.id}/commands/{command.id}/permissions")

	// GetInteractionResponse is the "Get Original Interaction Response" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-original-interaction-response
	GetInteractionResponse = NewNoBotAuthEndpoint(http.MethodGet, "/webhooks/{application.id}/{interaction.token}/messages/@original")
	// CreateInteractionResponse is the "Create Interaction Response" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-interaction-response
	CreateInteractionResponse = NewNoBotAuthEndpoint(http.MethodPost, "/interactions/{interaction.id}/{interaction.token}/callback")
	// UpdateInteractionResponse is the "Edit Original Interaction Response" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-original-interaction-response
	UpdateInteractionResponse = NewNoBotAuthEndpoint(http.MethodPatch, "/webhooks/{application.id}/{interaction.token}/messages/@original")
	// DeleteInteractionResponse is the "Delete Original Interaction Response" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-original-interaction-response
	DeleteInteractionResponse = NewNoBotAuthEndpoint(http.MethodDelete, "/webhooks/{application.id}/{interaction.token}/messages/@original")

	// GetFollowupMessage is the "Get Followup Message" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-followup-message
	GetFollowupMessage = NewNoBotAuthEndpoint(http.MethodGet, "/webhooks/{application.id}/{interaction.token}/messages/{message.id}")
	// CreateFollowupMessage is the "Create Followup Message" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-followup-message
	CreateFollowupMessage = NewNoBotAuthEndpoint(http.MethodPost, "/webhooks/{application.id}/{interaction.token}")
	// UpdateFollowupMessage is the "Edit Followup Message" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-followup-message
	UpdateFollowupMessage = NewNoBotAuthEndpoint(http.MethodPatch, "/webhooks/{application.id}/{interaction.token}/messages/{message.id}")
	// DeleteFollowupMessage is the "Delete Followup Message" endpoint.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-followup-message
	DeleteFollowupMessage = NewNoBotAuthEndpoint(http.MethodDelete, "/webhooks/{application.id}/{interaction.token}/messages/{message.id}")

	// GetApplicationRoleConnectionMetadata is the "Get Application Role Connection Metadata Records" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#get-application-role-connection-metadata-records
	GetApplicationRoleConnectionMetadata = NewEndpoint(http.MethodGet, "/applications/{application.id}/role-connections/metadata")
	// UpdateApplicationRoleConnectionMetadata is the "Update Application Role Connection Metadata Records" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#update-application-role-connection-metadata-records
	UpdateApplicationRoleConnectionMetadata = NewEndpoint(http.MethodPut, "/applications/{application.id}/role-connections/metadata")

	// GetEntitlements is the "List Entitlements" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#list-entitlements
	GetEntitlements = NewEndpoint(http.MethodGet, "/applications/{application.id}/entitlements")
	// GetEntitlement is the "Get Entitlement" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#get-entitlement
	GetEntitlement = NewEndpoint(http.MethodGet, "/applications/{application.id}/entitlements/{entitlement.id}")
	// CreateTestEntitlement is the "Create Test Entitlement" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#create-test-entitlement
	CreateTestEntitlement = NewEndpoint(http.MethodPost, "/applications/{application.id}/entitlements")
	// DeleteTestEntitlement is the "Delete Test Entitlement" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#delete-test-entitlement
	DeleteTestEntitlement = NewEndpoint(http.MethodDelete, "/applications/{application.id}/entitlements/{entitlement.id}")
	// ConsumeEntitlement is the "Consume an Entitlement" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/entitlement#consume-an-entitlement
	ConsumeEntitlement = NewEndpoint(http.MethodPost, "/applications/{application.id}/entitlements/{entitlement.id}/consume")

	// GetApplicationEmojis is the "List Application Emojis" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#list-application-emojis
	GetApplicationEmojis = NewEndpoint(http.MethodGet, "/applications/{application.id}/emojis")
	// GetApplicationEmoji is the "Get Application Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#get-application-emoji
	GetApplicationEmoji = NewEndpoint(http.MethodGet, "/applications/{application.id}/emojis/{emoji.id}")
	// CreateApplicationEmoji is the "Create Application Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#create-application-emoji
	CreateApplicationEmoji = NewEndpoint(http.MethodPost, "/applications/{application.id}/emojis")
	// UpdateApplicationEmoji is the "Modify Application Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#modify-application-emoji
	UpdateApplicationEmoji = NewEndpoint(http.MethodPatch, "/applications/{application.id}/emojis/{emoji.id}")
	// DeleteApplicationEmoji is the "Delete Application Emoji" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/emoji#delete-application-emoji
	DeleteApplicationEmoji = NewEndpoint(http.MethodDelete, "/applications/{application.id}/emojis/{emoji.id}")

	// GetActivityInstance is the "Get Application Activity Instance" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/application#get-application-activity-instance
	GetActivityInstance = NewEndpoint(http.MethodGet, "/applications/{application.id}/activity-instances/{instance.id}")
)

// SKUs endpoints.
var (
	// GetSKUs is the "List SKUs" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/sku#list-skus
	GetSKUs = NewEndpoint(http.MethodGet, "/applications/{application.id}/skus")

	// GetSKUSubscriptions is the "List SKU Subscriptions" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/subscription#list-sku-subscriptions
	GetSKUSubscriptions = NewEndpoint(http.MethodGet, "/skus/{sku.id}/subscriptions")
	// GetSKUSubscription is the "Get SKU Subscription" endpoint.
	//
	// See: https://discord.com/developers/docs/resources/subscription#get-sku-subscription
	GetSKUSubscription = NewEndpoint(http.MethodGet, "/skus/{sku.id}/subscriptions/{subscription.id}")
)

// NewEndpoint returns a new [Endpoint] which requires bot auth with the given http method & route.
func NewEndpoint(method string, route string) *Endpoint {
	return &Endpoint{
		Method:  method,
		Route:   route,
		BotAuth: true,
	}
}

// NewNoBotAuthEndpoint returns a new [Endpoint] which does not require bot auth with the given http method & route.
func NewNoBotAuthEndpoint(method string, route string) *Endpoint {
	return &Endpoint{
		Method:  method,
		Route:   route,
		BotAuth: false,
	}
}

// Endpoint represents a Discord Rest API endpoint.
type Endpoint struct {
	// Method is the HTTP method of the endpoint.
	Method string
	// Route is the route of the endpoint with placeholders for url params, e.g. /users/{user.id}.
	Route string
	// BotAuth is whether the endpoint uses the bot token from the [Client] for authorization.
	BotAuth bool
}

// CompiledEndpoint represents a Discord Rest API endpoint with applied url params & query values.
type CompiledEndpoint struct {
	// Endpoint is the [Endpoint] this [CompiledEndpoint] was compiled from.
	Endpoint *Endpoint

	// URL is the path of the endpoint with applied url params & query values, relative to the configured [API] url.
	URL string
	// MajorParams are the major url params (see [MajorParameters]) and their values, joined by ':'. Used to determine the rate limit bucket.
	MajorParams string
}

// Compile compiles an [Endpoint] to a [CompiledEndpoint] with the given url params & query values.
func (e *Endpoint) Compile(values discord.QueryValues, params ...any) *CompiledEndpoint {
	var majorParams []string
	path := e.Route
	for _, param := range params {
		start := strings.Index(path, "{")
		end := strings.Index(path, "}")
		if start == -1 || end == -1 {
			break
		}
		paramName := path[start+1 : end]
		paramValue := fmt.Sprint(param)
		if strings.Contains(MajorParameters, paramName) {
			majorParams = append(majorParams, paramName+"="+paramValue)
		}
		path = path[:start] + paramValue + path[end+1:]
	}

	query := values.Encode()
	if query != "" {
		query = "?" + query
	}

	return &CompiledEndpoint{
		Endpoint:    e,
		URL:         path + query,
		MajorParams: strings.Join(majorParams, ":"),
	}
}
