package rest

import (
	"context"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/slicehelper"
)

var _ Guilds = (*guildImpl)(nil)

// NewGuilds returns a new [Guilds] which uses the given [Client] to make requests.
func NewGuilds(client Client) Guilds {
	return &guildImpl{client: client}
}

// Guilds provides access to Discord's guild endpoints.
//
// See: https://discord.com/developers/docs/resources/guild
type Guilds interface {
	// GetGuild returns the [discord.RestGuild] for the given id.
	//
	// withCounts is whether to also return approximate_member_count and approximate_presence_count for the guild.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild
	GetGuild(guildID snowflake.ID, withCounts bool, opts ...RequestOpt) (*discord.RestGuild, error)
	// GetGuildPreview returns the [discord.GuildPreview] for the given id. If the user is not in the guild, then the guild must be discoverable.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-preview
	GetGuildPreview(guildID snowflake.ID, opts ...RequestOpt) (*discord.GuildPreview, error)
	// UpdateGuild modifies a guild's settings. Requires the [discord.PermissionManageGuild] permission. Returns the updated [discord.RestGuild] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild
	UpdateGuild(guildID snowflake.ID, guildUpdate discord.GuildUpdate, opts ...RequestOpt) (*discord.RestGuild, error)

	// GetGuildVanityURL returns a [discord.PartialInvite] for guilds with that feature enabled. Requires the [discord.PermissionManageGuild] permission.
	// code will be null if a vanity url for the guild is not set.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-vanity-url
	GetGuildVanityURL(guildID snowflake.ID, opts ...RequestOpt) (*discord.PartialInvite, error)

	// CreateGuildChannel creates a new [discord.GuildChannel] for the guild. Requires the [discord.PermissionManageChannels] permission.
	// If setting [discord.PermissionOverwrites], only permissions your bot has in the guild can be allowed/denied.
	// Setting [discord.PermissionManageRoles] permission in channels is only possible for guild administrators.
	// Returns the new channel object on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeChannelCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-channel
	CreateGuildChannel(guildID snowflake.ID, guildChannelCreate discord.GuildChannelCreate, opts ...RequestOpt) (discord.GuildChannel, error)
	// GetGuildChannels returns a list of [discord.GuildChannel] objects. Does not include threads.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-channels
	GetGuildChannels(guildID snowflake.ID, opts ...RequestOpt) ([]discord.GuildChannel, error)
	// UpdateChannelPositions modifies the positions of a set of [discord.GuildChannel] objects for the guild. Requires [discord.PermissionManageChannels] permission.
	// Returns a 204 empty response on success. Fires multiple [github.com/disgoorg/disgo/gateway.EventTypeChannelUpdate] Gateway events.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-channel-positions
	UpdateChannelPositions(guildID snowflake.ID, guildChannelPositionUpdates []discord.GuildChannelPositionUpdate, opts ...RequestOpt) error

	// GetRoles returns a list of [discord.Role] objects for the guild.
	// The [discord.Role.GuildID] of the returned roles is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-roles
	GetRoles(guildID snowflake.ID, opts ...RequestOpt) ([]discord.Role, error)
	// GetRole returns a [discord.Role] for the specified role.
	// The [discord.Role.GuildID] of the returned role is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role
	GetRole(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) (*discord.Role, error)
	// CreateRole creates a new role for the guild. Requires the [discord.PermissionManageRoles] permission. Returns the new [discord.Role] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildRoleCreate] Gateway event.
	// The [discord.Role.GuildID] of the returned role is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-role
	CreateRole(guildID snowflake.ID, createRole discord.RoleCreate, opts ...RequestOpt) (*discord.Role, error)
	// UpdateRole modifies a guild role. Requires the [discord.PermissionManageRoles] permission. Returns the updated [discord.Role] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildRoleUpdate] Gateway event.
	// The [discord.Role.GuildID] of the returned role is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-role
	UpdateRole(guildID snowflake.ID, roleID snowflake.ID, roleUpdate discord.RoleUpdate, opts ...RequestOpt) (*discord.Role, error)
	// UpdateRolePositions modifies the positions of a set of [discord.Role] objects for the guild. Requires the [discord.PermissionManageRoles] permission.
	// Returns a list of all of the guild's role objects on success. Fires multiple [github.com/disgoorg/disgo/gateway.EventTypeGuildRoleUpdate] Gateway events.
	// The [discord.Role.GuildID] of the returned roles is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-role-positions
	UpdateRolePositions(guildID snowflake.ID, rolePositionUpdates []discord.RolePositionUpdate, opts ...RequestOpt) ([]discord.Role, error)
	// DeleteRole deletes a guild role. Requires the [discord.PermissionManageRoles] permission. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildRoleDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#delete-guild-role
	DeleteRole(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error
	// GetRoleMemberCounts returns a map of role IDs to the number of members with the role. Does not include the @everyone role.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role-member-counts
	GetRoleMemberCounts(guildID snowflake.ID, opts ...RequestOpt) (map[snowflake.ID]int, error)

	// GetGuildMemberPermissions returns the member's computed guild [discord.Permissions], combining their roles with @everyone.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-member-permissions
	GetGuildMemberPermissions(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (discord.Permissions, error)
	// GetGuildRolePermissions returns the combined guild [discord.Permissions] of the specified role and @everyone.
	// This calculation does not include other roles or member-specific restrictions.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-role-permissions
	GetGuildRolePermissions(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) (discord.Permissions, error)

	// GetBans returns a list of [discord.Ban] objects for the users banned from this guild. Requires the [discord.PermissionBanMembers] or [discord.PermissionViewAuditLog] permission.
	//
	// before considers only users before the given user id.
	// after considers only users after the given user id.
	// limit is the number of users to return (up to maximum 1000).
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-bans
	GetBans(guildID snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) ([]discord.Ban, error)
	// GetBansPage returns a [Page] which pages through the bans of a guild using [Guilds.GetBans], starting at startID.
	// limit is the number of users to return per page (up to maximum 1000).
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-bans
	GetBansPage(guildID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Ban]
	// GetBan returns a [discord.Ban] for the given user or a 404 not found if the ban cannot be found.
	// Requires the [discord.PermissionBanMembers] or [discord.PermissionViewAuditLog] permission.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-ban
	GetBan(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (*discord.Ban, error)
	// AddBan creates a guild ban, and optionally deletes previous messages sent by the banned user. Requires the [discord.PermissionBanMembers] permission.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildBanAdd] Gateway event.
	//
	// deleteMessageDuration is the duration to delete messages for, between 0 and 604800 seconds (7 days). It is sent in whole seconds.
	//
	// See: https://discord.com/developers/docs/resources/guild#create-guild-ban
	AddBan(guildID snowflake.ID, userID snowflake.ID, deleteMessageDuration time.Duration, opts ...RequestOpt) error
	// DeleteBan removes the ban for a user. Requires the [discord.PermissionBanMembers] permissions. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildBanRemove] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-ban
	DeleteBan(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error
	// BulkBan bans up to 200 users from a guild, and optionally deletes previous messages sent by the banned users.
	// Requires both the [discord.PermissionBanMembers] and [discord.PermissionManageGuild] permissions. Returns a 200 response on success,
	// including the fields banned_users ([discord.BulkBanResult.BannedUsers]) with the IDs of the banned users and failed_users with IDs that could not be banned or were already banned.
	//
	// See: https://discord.com/developers/docs/resources/guild#bulk-guild-ban
	BulkBan(guildID snowflake.ID, ban discord.BulkBan, opts ...RequestOpt) (*discord.BulkBanResult, error)

	// GetIntegrations returns a list of [discord.Integration] objects for the guild. Requires the [discord.PermissionManageGuild] permission.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-integrations
	GetIntegrations(guildID snowflake.ID, opts ...RequestOpt) ([]discord.Integration, error)
	// DeleteIntegration deletes the attached integration object for the guild.
	// Deletes any associated webhooks and kicks the associated bot if there is one. Requires the [discord.PermissionManageGuild] permission.
	// Returns a 204 empty response on success. Fires [github.com/disgoorg/disgo/gateway.EventTypeGuildIntegrationsUpdate] and [github.com/disgoorg/disgo/gateway.EventTypeIntegrationDelete] Gateway events.
	//
	// See: https://discord.com/developers/docs/resources/guild#delete-guild-integration
	DeleteIntegration(guildID snowflake.ID, integrationID snowflake.ID, opts ...RequestOpt) error

	// GetGuildPruneCount returns a [discord.GuildPruneResult] with one pruned key indicating the number of members that would be removed in a prune operation.
	// Requires the [discord.PermissionManageGuild] and [discord.PermissionKickMembers] permissions, unless the guild has the [discord.GuildFeaturePruneRequiresAdmin] guild feature,
	// in which case it requires the [discord.PermissionAdministrator] permission.
	//
	// days is the number of days to count prune for (1-30).
	// includeRoles are the roles to include.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-prune-count
	GetGuildPruneCount(guildID snowflake.ID, days int, includeRoles []snowflake.ID, opts ...RequestOpt) (*discord.GuildPruneResult, error)
	// BeginGuildPrune begins a prune operation. Requires the [discord.PermissionManageGuild] and [discord.PermissionKickMembers] permissions,
	// unless the guild has the [discord.GuildFeaturePruneRequiresAdmin] guild feature, in which case it requires the [discord.PermissionAdministrator] permission.
	// Returns a [discord.GuildPruneResult] with one pruned key indicating the number of members that were removed in the prune operation.
	//
	// See: https://discord.com/developers/docs/resources/guild#begin-guild-prune
	BeginGuildPrune(guildID snowflake.ID, guildPrune discord.GuildPrune, opts ...RequestOpt) (*discord.GuildPruneResult, error)

	// GetAllWebhooks returns a list of guild [discord.Webhook] objects. Requires the [discord.PermissionManageWebhooks] permission.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-guild-webhooks
	GetAllWebhooks(guildID snowflake.ID, opts ...RequestOpt) ([]discord.Webhook, error)

	// GetGuildVoiceRegions returns a list of [discord.VoiceRegion] objects for the guild.
	// Unlike the similar /voice route, this returns VIP servers when the guild is VIP-enabled.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-voice-regions
	GetGuildVoiceRegions(guildID snowflake.ID, opts ...RequestOpt) ([]discord.VoiceRegion, error)

	// GetAuditLog returns a [discord.AuditLog] for the guild. Requires the [discord.PermissionViewAuditLog] permission.
	//
	// userID filters entries from a specific user ID.
	// actionType filters entries for a specific [discord.AuditLogEvent].
	// before filters entries with ID less than a specific audit log entry ID.
	// after filters entries with ID greater than a specific audit log entry ID.
	// limit is the maximum number of entries (between 1-100) to return, defaults to 50.
	//
	// See: https://discord.com/developers/docs/resources/audit-log#get-guild-audit-log
	GetAuditLog(guildID snowflake.ID, userID snowflake.ID, actionType discord.AuditLogEvent, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) (*discord.AuditLog, error)
	// GetAuditLogPage returns an [AuditLogPage] which pages through the audit log of a guild using [Guilds.GetAuditLog], starting at startID.
	// limit is the maximum number of entries (between 1-100) to return per page.
	//
	// See: https://discord.com/developers/docs/resources/audit-log#get-guild-audit-log
	GetAuditLogPage(guildID snowflake.ID, userID snowflake.ID, actionType discord.AuditLogEvent, startID snowflake.ID, limit int, opts ...RequestOpt) AuditLogPage

	// GetGuildWelcomeScreen returns the [discord.GuildWelcomeScreen] for the guild.
	// If the welcome screen is not enabled, the [discord.PermissionManageGuild] permission is required.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-welcome-screen
	GetGuildWelcomeScreen(guildID snowflake.ID, opts ...RequestOpt) (*discord.GuildWelcomeScreen, error)
	// UpdateGuildWelcomeScreen modifies the guild's Welcome Screen. Requires the [discord.PermissionManageGuild] permission.
	// Returns the updated [discord.GuildWelcomeScreen]. May fire a [github.com/disgoorg/disgo/gateway.EventTypeGuildUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-welcome-screen
	UpdateGuildWelcomeScreen(guildID snowflake.ID, screenUpdate discord.GuildWelcomeScreenUpdate, opts ...RequestOpt) (*discord.GuildWelcomeScreen, error)

	// GetGuildOnboarding returns the [discord.GuildOnboarding] for the guild.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-onboarding
	GetGuildOnboarding(guildID snowflake.ID, opts ...RequestOpt) (*discord.GuildOnboarding, error)
	// UpdateGuildOnboarding modifies the onboarding configuration of the guild. Returns a 200 with the [discord.GuildOnboarding] for the guild.
	// Requires the [discord.PermissionManageGuild] and [discord.PermissionManageRoles] permissions.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-onboarding
	UpdateGuildOnboarding(guildID snowflake.ID, onboardingUpdate discord.GuildOnboardingUpdate, opts ...RequestOpt) (*discord.GuildOnboarding, error)

	// UpdateGuildIncidentActions modifies the incident actions of the guild. Returns a 200 with the [discord.GuildIncidentsData] for the guild.
	// Requires the [discord.PermissionManageGuild] permission.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-incident-actions
	UpdateGuildIncidentActions(guildID snowflake.ID, actionsUpdate discord.GuildIncidentActionsUpdate, opts ...RequestOpt) (*discord.GuildIncidentsData, error)

	// SearchGuildMessages returns a list of [discord.Message] objects without the reactions key that match a [discord.GuildMessagesSearch] query in the guild.
	// Requires the [discord.PermissionReadMessageHistory] permission.
	// This endpoint is restricted according to whether the MESSAGE_CONTENT Privileged Intent ([github.com/disgoorg/disgo/gateway.IntentMessageContent]) is enabled for your application.
	//
	// If the guild is not yet indexed, Discord returns a 202 accepted response without search results.
	// In that case disgo waits for [discord.GuildMessageSearchIndexing.RetryAfter] (or one second if it is 0) and retries the request until it succeeds or ctx is done.
	//
	// Due to speed optimizations, search may return slightly fewer results than the limit specified when messages have not been accessed for a long time.
	// Clients should not rely on the length of the [discord.GuildMessagesSearchResult.Messages] slice to paginate results.
	// Additionally, when messages are actively being created or deleted, the [discord.GuildMessagesSearchResult.TotalResults] field may not be accurate.
	//
	// See: https://discord.com/developers/docs/resources/message#search-guild-messages
	SearchGuildMessages(ctx context.Context, guildID snowflake.ID, query discord.GuildMessagesSearch, opts ...RequestOpt) (*discord.GuildMessagesSearchResult, error)
}

type guildImpl struct {
	client Client
}

func (s *guildImpl) GetGuild(guildID snowflake.ID, withCounts bool, opts ...RequestOpt) (guild *discord.RestGuild, err error) {
	values := discord.QueryValues{
		"with_counts": withCounts,
	}
	err = s.client.Do(GetGuild.Compile(values, guildID), nil, &guild, opts...)
	return
}

func (s *guildImpl) GetGuildPreview(guildID snowflake.ID, opts ...RequestOpt) (guildPreview *discord.GuildPreview, err error) {
	err = s.client.Do(GetGuildPreview.Compile(nil, guildID), nil, &guildPreview, opts...)
	return
}

func (s *guildImpl) UpdateGuild(guildID snowflake.ID, guildUpdate discord.GuildUpdate, opts ...RequestOpt) (guild *discord.RestGuild, err error) {
	err = s.client.Do(UpdateGuild.Compile(nil, guildID), guildUpdate, &guild, opts...)
	return
}

func (s *guildImpl) GetGuildVanityURL(guildID snowflake.ID, opts ...RequestOpt) (partialInvite *discord.PartialInvite, err error) {
	err = s.client.Do(GetGuildVanityURL.Compile(nil, guildID), nil, &partialInvite, opts...)
	return
}

func (s *guildImpl) CreateGuildChannel(guildID snowflake.ID, guildChannelCreate discord.GuildChannelCreate, opts ...RequestOpt) (guildChannel discord.GuildChannel, err error) {
	var ch discord.UnmarshalChannel
	err = s.client.Do(CreateGuildChannel.Compile(nil, guildID), guildChannelCreate, &ch, opts...)
	if err == nil {
		guildChannel = ch.Channel.(discord.GuildChannel)
	}
	return
}

func (s *guildImpl) GetGuildChannels(guildID snowflake.ID, opts ...RequestOpt) (channels []discord.GuildChannel, err error) {
	var chs []discord.UnmarshalChannel
	err = s.client.Do(GetGuildChannels.Compile(nil, guildID), nil, &chs, opts...)
	if err == nil {
		channels = make([]discord.GuildChannel, len(chs))
		for i := range chs {
			channels[i] = chs[i].Channel.(discord.GuildChannel)
		}
	}
	return
}

func (s *guildImpl) UpdateChannelPositions(guildID snowflake.ID, guildChannelPositionUpdates []discord.GuildChannelPositionUpdate, opts ...RequestOpt) error {
	return s.client.Do(UpdateChannelPositions.Compile(nil, guildID), guildChannelPositionUpdates, nil, opts...)
}

func (s *guildImpl) GetRoles(guildID snowflake.ID, opts ...RequestOpt) (roles []discord.Role, err error) {
	err = s.client.Do(GetRoles.Compile(nil, guildID), nil, &roles, opts...)
	if err == nil {
		for i := range roles {
			roles[i].GuildID = guildID
		}
	}
	return
}

func (s *guildImpl) GetRole(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) (role *discord.Role, err error) {
	err = s.client.Do(GetRole.Compile(nil, guildID, roleID), nil, &role, opts...)
	if err == nil {
		role.GuildID = guildID
	}
	return
}

func (s *guildImpl) CreateRole(guildID snowflake.ID, createRole discord.RoleCreate, opts ...RequestOpt) (role *discord.Role, err error) {
	err = s.client.Do(CreateRole.Compile(nil, guildID), createRole, &role, opts...)
	if err == nil {
		role.GuildID = guildID
	}
	return
}

func (s *guildImpl) UpdateRole(guildID snowflake.ID, roleID snowflake.ID, roleUpdate discord.RoleUpdate, opts ...RequestOpt) (role *discord.Role, err error) {
	err = s.client.Do(UpdateRole.Compile(nil, guildID, roleID), roleUpdate, &role, opts...)
	if err == nil {
		role.GuildID = guildID
	}
	return
}

func (s *guildImpl) UpdateRolePositions(guildID snowflake.ID, rolePositionUpdates []discord.RolePositionUpdate, opts ...RequestOpt) (roles []discord.Role, err error) {
	err = s.client.Do(UpdateRolePositions.Compile(nil, guildID), rolePositionUpdates, &roles, opts...)
	if err == nil {
		for i := range roles {
			roles[i].GuildID = guildID
		}
	}
	return
}

func (s *guildImpl) DeleteRole(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteRole.Compile(nil, guildID, roleID), nil, nil, opts...)
}

func (s *guildImpl) GetRoleMemberCounts(guildID snowflake.ID, opts ...RequestOpt) (memberCounts map[snowflake.ID]int, err error) {
	err = s.client.Do(GetRoleMemberCounts.Compile(nil, guildID), nil, &memberCounts, opts...)
	return
}

func (s *guildImpl) GetGuildMemberPermissions(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (permissions discord.Permissions, err error) {
	var rs permissionsResponse
	err = s.client.Do(GetGuildMemberPermissions.Compile(nil, guildID, userID), nil, &rs, opts...)
	if err == nil {
		permissions = rs.Permissions
	}
	return
}

func (s *guildImpl) GetGuildRolePermissions(guildID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) (permissions discord.Permissions, err error) {
	var rs permissionsResponse
	err = s.client.Do(GetGuildRolePermissions.Compile(nil, guildID, roleID), nil, &rs, opts...)
	if err == nil {
		permissions = rs.Permissions
	}
	return
}

func (s *guildImpl) GetBans(guildID snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) (bans []discord.Ban, err error) {
	values := discord.QueryValues{}
	if before != 0 {
		values["before"] = before
	}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(GetBans.Compile(values, guildID), nil, &bans, opts...)
	return
}

func (s *guildImpl) GetBansPage(guildID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Ban] {
	return Page[discord.Ban]{
		getItemsFunc: func(before snowflake.ID, after snowflake.ID) (bans []discord.Ban, err error) {
			return s.GetBans(guildID, before, after, limit, opts...)
		},
		getIDFunc: func(ban discord.Ban) snowflake.ID {
			return ban.User.ID
		},
		ID: startID,
	}
}

func (s *guildImpl) GetBan(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (ban *discord.Ban, err error) {
	err = s.client.Do(GetBan.Compile(nil, guildID, userID), nil, &ban, opts...)
	return
}

func (s *guildImpl) AddBan(guildID snowflake.ID, userID snowflake.ID, deleteMessageDuration time.Duration, opts ...RequestOpt) error {
	return s.client.Do(AddBan.Compile(nil, guildID, userID), discord.AddBan{DeleteMessageSeconds: int(deleteMessageDuration.Seconds())}, nil, opts...)
}

func (s *guildImpl) DeleteBan(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteBan.Compile(nil, guildID, userID), nil, nil, opts...)
}

func (s *guildImpl) BulkBan(guildID snowflake.ID, ban discord.BulkBan, opts ...RequestOpt) (result *discord.BulkBanResult, err error) {
	err = s.client.Do(BulkBan.Compile(nil, guildID), ban, &result, opts...)
	return
}

func (s *guildImpl) GetIntegrations(guildID snowflake.ID, opts ...RequestOpt) (integrations []discord.Integration, err error) {
	err = s.client.Do(GetIntegrations.Compile(nil, guildID), nil, &integrations, opts...)
	return
}

func (s *guildImpl) DeleteIntegration(guildID snowflake.ID, integrationID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteIntegration.Compile(nil, guildID, integrationID), nil, nil, opts...)
}

func (s *guildImpl) GetGuildPruneCount(guildID snowflake.ID, days int, includeRoles []snowflake.ID, opts ...RequestOpt) (result *discord.GuildPruneResult, err error) {
	values := discord.QueryValues{
		"days": days,
	}
	if len(includeRoles) > 0 {
		values["include_roles"] = slicehelper.JoinSnowflakes(includeRoles)
	}
	err = s.client.Do(GetGuildPruneCount.Compile(values, guildID), nil, &result, opts...)
	return
}

func (s *guildImpl) BeginGuildPrune(guildID snowflake.ID, guildPrune discord.GuildPrune, opts ...RequestOpt) (result *discord.GuildPruneResult, err error) {
	err = s.client.Do(BeginGuildPrune.Compile(nil, guildID), guildPrune, &result, opts...)
	return
}

func (s *guildImpl) GetAllWebhooks(guildID snowflake.ID, opts ...RequestOpt) (webhooks []discord.Webhook, err error) {
	var whs []discord.UnmarshalWebhook
	err = s.client.Do(GetGuildWebhooks.Compile(nil, guildID), nil, &whs, opts...)
	if err == nil {
		webhooks = make([]discord.Webhook, len(whs))
		for i := range whs {
			webhooks[i] = whs[i].Webhook
		}
	}
	return
}

func (s *guildImpl) GetGuildVoiceRegions(guildID snowflake.ID, opts ...RequestOpt) (regions []discord.VoiceRegion, err error) {
	err = s.client.Do(GetGuildVoiceRegions.Compile(nil, guildID), nil, &regions, opts...)
	return
}

func (s *guildImpl) GetAuditLog(guildID snowflake.ID, userID snowflake.ID, actionType discord.AuditLogEvent, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) (auditLog *discord.AuditLog, err error) {
	values := discord.QueryValues{}
	if userID != 0 {
		values["user_id"] = userID
	}
	if actionType != 0 {
		values["action_type"] = actionType
	}
	if before != 0 {
		values["before"] = before
	}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(GetAuditLogs.Compile(values, guildID), nil, &auditLog, opts...)
	return
}

func (s *guildImpl) GetAuditLogPage(guildID snowflake.ID, userID snowflake.ID, actionType discord.AuditLogEvent, startID snowflake.ID, limit int, opts ...RequestOpt) AuditLogPage {
	return AuditLogPage{
		getItems: func(before snowflake.ID, after snowflake.ID) (discord.AuditLog, error) {
			log, err := s.GetAuditLog(guildID, userID, actionType, before, after, limit, opts...)
			var finalLog discord.AuditLog
			if log != nil {
				finalLog = *log
			}
			return finalLog, err
		},
		ID: startID,
	}
}

func (s *guildImpl) GetGuildWelcomeScreen(guildID snowflake.ID, opts ...RequestOpt) (welcomeScreen *discord.GuildWelcomeScreen, err error) {
	err = s.client.Do(GetGuildWelcomeScreen.Compile(nil, guildID), nil, &welcomeScreen, opts...)
	return
}

func (s *guildImpl) UpdateGuildWelcomeScreen(guildID snowflake.ID, screenUpdate discord.GuildWelcomeScreenUpdate, opts ...RequestOpt) (welcomeScreen *discord.GuildWelcomeScreen, err error) {
	err = s.client.Do(UpdateGuildWelcomeScreen.Compile(nil, guildID), screenUpdate, &welcomeScreen, opts...)
	return
}

func (s *guildImpl) GetGuildOnboarding(guildID snowflake.ID, opts ...RequestOpt) (onboarding *discord.GuildOnboarding, err error) {
	err = s.client.Do(GetGuildOnboarding.Compile(nil, guildID), nil, &onboarding, opts...)
	return
}

func (s *guildImpl) UpdateGuildOnboarding(guildID snowflake.ID, onboardingUpdate discord.GuildOnboardingUpdate, opts ...RequestOpt) (guildOnboarding *discord.GuildOnboarding, err error) {
	err = s.client.Do(UpdateGuildOnboarding.Compile(nil, guildID), onboardingUpdate, &guildOnboarding, opts...)
	return
}

func (s *guildImpl) UpdateGuildIncidentActions(guildID snowflake.ID, actionsUpdate discord.GuildIncidentActionsUpdate, opts ...RequestOpt) (incidentsData *discord.GuildIncidentsData, err error) {
	err = s.client.Do(UpdateGuildIncidentActions.Compile(nil, guildID), actionsUpdate, &incidentsData, opts...)
	return
}

// SearchGuildMessages implements [Guilds.SearchGuildMessages].
// It retries the request while Discord responds with [JSONErrorCodeIndexNotYetAvailable].
func (s *guildImpl) SearchGuildMessages(ctx context.Context, guildID snowflake.ID, query discord.GuildMessagesSearch, opts ...RequestOpt) (*discord.GuildMessagesSearchResult, error) {
	opts = append([]RequestOpt{WithCtx(ctx)}, opts...)
	for {
		var result discord.GuildMessagesSearchResult
		if err := s.client.Do(SearchGuildMessages.Compile(query.ToQueryValues(), guildID), nil, &result, opts...); err != nil {
			return nil, err
		}
		if result.Code != int(JSONErrorCodeIndexNotYetAvailable) {
			return &result, nil
		}
		retryAfter := time.Duration(result.RetryAfter) * time.Second
		if retryAfter <= 0 {
			retryAfter = time.Second
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryAfter):
		}
	}
}

type permissionsResponse struct {
	Permissions discord.Permissions `json:"permissions"`
}
