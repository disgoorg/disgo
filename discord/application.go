package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// ApplicationEventWebhookStatus is the status indicating whether event webhooks are enabled or disabled for an [Application].
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-event-webhook-status
type ApplicationEventWebhookStatus int

// Constants for [ApplicationEventWebhookStatus].
const (
	// ApplicationEventWebhookStatusDisabled means webhook events are disabled by the developer.
	ApplicationEventWebhookStatusDisabled ApplicationEventWebhookStatus = iota + 1
	// ApplicationEventWebhookStatusEnabled means webhook events are enabled by the developer.
	ApplicationEventWebhookStatusEnabled
	// ApplicationEventWebhookStatusDisabledByDiscord means webhook events are disabled by Discord, usually due to inactivity.
	ApplicationEventWebhookStatusDisabledByDiscord
)

// Application represents a Discord application (or "app"). Applications are containers for developer platform features,
// and can be installed to Discord servers ([Guild]) and/or user accounts ([User]).
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-structure
type Application struct {
	// ID is the ID of the app.
	ID snowflake.ID `json:"id"`
	// Name is the name of the app.
	Name string `json:"name"`
	// Icon is the icon hash of the app.
	Icon *string `json:"icon,omitzero"`
	// Description is the description of the app.
	Description string `json:"description"`
	// RPCOrigins is the list of RPC origin URLs, if RPC is enabled.
	RPCOrigins []string `json:"rpc_origins"`
	// BotPublic is whether anyone can add the app to guilds. When false, only the app owner can add the app to guilds.
	BotPublic bool `json:"bot_public"`
	// BotRequireCodeGrant is whether the app's bot will only join upon completion of the full OAuth2 code grant flow.
	BotRequireCodeGrant bool `json:"bot_require_code_grant"`
	// Bot is the partial [User] for the bot user associated with the app.
	Bot *User `json:"bot,omitzero"`
	// TermsOfServiceURL is the URL of the app's Terms of Service.
	TermsOfServiceURL *string `json:"terms_of_service_url,omitzero"`
	// PrivacyPolicyURL is the URL of the app's Privacy Policy.
	PrivacyPolicyURL *string `json:"privacy_policy_url,omitzero"`
	// CustomInstallURL is the default custom authorization URL for the app, if enabled.
	CustomInstallURL *string `json:"custom_install_url,omitzero"`
	// InstallParams are the [InstallParams] for the app's default in-app authorization link, if enabled.
	InstallParams *InstallParams `json:"install_params"`
	// Tags is the list of tags describing the content and functionality of the app. Max of 5 tags.
	Tags []string `json:"tags"`
	// Owner is the partial [User] for the owner of the app.
	Owner *User `json:"owner,omitzero"`
	// VerifyKey is the hex encoded key for verification in interactions and the GameSDK's GetTicket.
	VerifyKey string `json:"verify_key"`
	// Team is the [Team] the app belongs to, if it belongs to a team.
	Team *Team `json:"team,omitzero"`
	// GuildID is the ID of the [Guild] associated with the app. For example, a developer support server.
	GuildID *snowflake.ID `json:"guild_id,omitzero"`
	// Guild is the partial [Guild] object of the associated guild.
	Guild *Guild `json:"guild,omitzero"`
	// PrimarySkuID is the ID of the "Game [SKU]" that is created, if this app is a game sold on Discord and it exists.
	PrimarySkuID *snowflake.ID `json:"primary_sku_id,omitzero"`
	// Slug is the URL slug that links to the store page, if this app is a game sold on Discord.
	Slug *string `json:"slug,omitzero"`
	// CoverImage is the app's default rich presence invite cover image hash.
	CoverImage *string `json:"cover_image,omitzero"`
	// Flags is the app's public [ApplicationFlags]. Values with bits beyond bit 30 arrive in "flags_new" and override "flags".
	Flags ApplicationFlags `json:"flags,omitzero"`
	// ApproximateGuildCount is the approximate count of guilds ([Guild]) the app has been added to.
	ApproximateGuildCount *int `json:"approximate_guild_count,omitzero"`
	// ApproximateUserInstallCount is the approximate count of users ([User]) that have installed the app
	// (authorized with [OAuth2ScopeApplicationsCommands] as a scope).
	ApproximateUserInstallCount *int `json:"approximate_user_install_count,omitzero"`
	// ApproximateUserAuthorizationCount is the approximate count of users ([User]) that have OAuth2 authorizations for the app.
	ApproximateUserAuthorizationCount *int `json:"approximate_user_authorization_count,omitzero"`
	// RedirectURIs are the redirect URIs for the app.
	RedirectURIs []string `json:"redirect_uris,omitempty"`
	// InteractionsEndpointURL is the interactions endpoint URL for the app.
	InteractionsEndpointURL *string `json:"interactions_endpoint_url,omitzero"`
	// RoleConnectionsVerificationURL is the role connection verification URL for the app.
	RoleConnectionsVerificationURL *string `json:"role_connections_verification_url"`
	// EventWebhooksURL is the event webhooks URL for the app to receive webhook events.
	EventWebhooksURL *string `json:"event_webhooks_url,omitzero"`
	// EventWebhooksStatus is whether webhook events are enabled for the app. See [ApplicationEventWebhookStatus].
	EventWebhooksStatus ApplicationEventWebhookStatus `json:"event_webhooks_status,omitzero"`
	// EventWebhooksTypes is the list of webhook event types the app subscribes to.
	EventWebhooksTypes []string `json:"event_webhooks_types,omitempty"`
	// IntegrationTypesConfig are the default scopes and permissions for each supported installation context.
	// See [ApplicationIntegrationTypesConfig].
	IntegrationTypesConfig ApplicationIntegrationTypesConfig `json:"integration_types_config"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
// It also reads "flags_new" which overrides "flags" if present.
func (a *Application) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type application Application
	v := struct {
		*application
		FlagsNew *string `json:"flags_new"`
	}{
		application: (*application)(a),
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	f, err := parseFlagsNew(v.FlagsNew, a.Flags)
	if err != nil {
		return err
	}
	a.Flags = f
	return nil
}

func parseFlagsNew(flagsNew *string, flags ApplicationFlags) (ApplicationFlags, error) {
	if flagsNew == nil {
		return flags, nil
	}

	parsed, err := strconv.ParseInt(*flagsNew, 10, 64)
	if err != nil {
		return flags, err
	}
	return ApplicationFlags(parsed), nil
}

// IconURL returns the URL of the [Application] icon, or nil if the [Application] has no icon.
func (a Application) IconURL(opts ...CDNOpt) *string {
	if a.Icon == nil {
		return nil
	}
	url := formatAssetURL(ApplicationIcon, opts, a.ID, *a.Icon)
	return &url
}

// CoverImageURL returns the URL of the [Application] cover image, or nil if the [Application] has no cover image.
func (a Application) CoverImageURL(opts ...CDNOpt) *string {
	if a.CoverImage == nil {
		return nil
	}
	url := formatAssetURL(ApplicationCover, opts, a.ID, *a.CoverImage)
	return &url
}

// CreatedAt returns the creation time of the [Application], derived from its ID.
func (a Application) CreatedAt() time.Time {
	return a.ID.Time()
}

// ApplicationUpdate is used to edit properties of the [Application] associated with the requesting bot user.
// Only properties that are passed will be updated.
//
// See: https://discord.com/developers/docs/resources/application#edit-current-application-json-params
type ApplicationUpdate struct {
	// CustomInstallURL is the default custom authorization URL for the app, if enabled.
	CustomInstallURL *string `json:"custom_install_url,omitzero"`
	// Description is the description of the app.
	Description *string `json:"description,omitzero"`
	// RoleConnectionsVerificationURL is the role connection verification URL for the app.
	RoleConnectionsVerificationURL *string `json:"role_connections_verification_url,omitzero"`
	// InstallParams are the [InstallParams] for the app's default in-app authorization link, if enabled.
	InstallParams *InstallParams `json:"install_params,omitzero"`
	// Flags are the app's public [ApplicationFlags].
	// Only limited intent flags ([ApplicationFlagGatewayPresenceLimited], [ApplicationFlagGatewayGuildMemberLimited],
	// and [ApplicationFlagGatewayMessageContentLimited]) can be updated via the API.
	Flags *ApplicationFlags `json:"flags,omitzero"`
	// Icon is the [Icon] for the app.
	Icon omit.Omit[*Icon] `json:"icon,omitzero"`
	// CoverImage is the default rich presence invite cover image [Icon] for the app.
	CoverImage omit.Omit[*Icon] `json:"cover_image,omitzero"`
	// InteractionsEndpointURL is the interactions endpoint URL for the app.
	// To update it via the API, the URL must be valid according to the Receiving an [Interaction] documentation.
	InteractionsEndpointURL *string `json:"interactions_endpoint_url,omitzero"`
	// Tags is the list of tags describing the content and functionality of the app (max of 20 characters per tag). Max of 5 tags.
	Tags []string `json:"tags,omitempty"`
	// IntegrationTypesConfig are the default scopes and permissions for each supported installation context.
	// See [ApplicationIntegrationTypesConfig].
	IntegrationTypesConfig omit.Omit[ApplicationIntegrationTypesConfig] `json:"integration_types_config,omitzero"`
	// EventWebhooksURL is the event webhooks URL for the app to receive webhook events.
	EventWebhooksURL *string `json:"event_webhooks_url,omitzero"`
	// EventWebhooksStatus is whether webhook events are enabled for the app.
	// Use [ApplicationEventWebhookStatusDisabled] to disable and [ApplicationEventWebhookStatusEnabled] to enable them.
	EventWebhooksStatus *ApplicationEventWebhookStatus `json:"event_webhooks_status,omitzero"`
	// EventWebhooksTypes is the list of webhook event types to subscribe to.
	EventWebhooksTypes []string `json:"event_webhooks_types,omitempty"`
}

// PartialApplication is a partial [Application] containing only its ID and flags.
//
// See: https://discord.com/developers/docs/resources/application#application-object
type PartialApplication struct {
	// ID is the ID of the app.
	ID snowflake.ID `json:"id"`
	// Flags is the app's public [ApplicationFlags]. Values with bits beyond bit 30 arrive in "flags_new" and override "flags".
	Flags ApplicationFlags `json:"flags"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
// It also reads "flags_new" which overrides "flags" if present.
func (a *PartialApplication) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type partialApplication PartialApplication
	v := struct {
		*partialApplication
		FlagsNew *string `json:"flags_new"`
	}{
		partialApplication: (*partialApplication)(a),
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	f, err := parseFlagsNew(v.FlagsNew, a.Flags)
	if err != nil {
		return err
	}
	a.Flags = f
	return nil
}

// AuthorizationInformation is info about the current OAuth2 authorization.
//
// See: https://discord.com/developers/docs/topics/oauth2#get-current-authorization-information-response-structure
type AuthorizationInformation struct {
	// Application is the current [Application].
	Application Application `json:"application"`
	// Scopes are the [OAuth2Scope] values the user has authorized the application for.
	Scopes []OAuth2Scope `json:"scopes"`
	// Expires is when the access token expires.
	Expires time.Time `json:"expires"`
	// User is the [User] who has authorized, if the user has authorized with the [OAuth2ScopeIdentify] scope.
	User *User `json:"user"`
}

// InstallParams are the settings for an [Application]'s default in-app authorization link.
//
// See: https://discord.com/developers/docs/resources/application#install-params-object-install-params-structure
type InstallParams struct {
	// Scopes are the [OAuth2Scope] values to add the application to the server ([Guild]) with.
	Scopes []OAuth2Scope `json:"scopes"`
	// Permissions are the [Permissions] to request for the bot [Role].
	Permissions Permissions `json:"permissions"`
}

// OAuth2Scope are the scopes you can request in the OAuth2 flow.
// Some scopes require approval from Discord to use.
//
// See: https://discord.com/developers/docs/topics/oauth2#shared-resources-oauth2-scopes
type OAuth2Scope string

// All [OAuth2Scope] values.
const (
	// OAuth2ScopeActivitiesRead allows your app to fetch data from a user's "Now Playing/Recently Played" list - not currently available for apps.
	OAuth2ScopeActivitiesRead OAuth2Scope = "activities.read"
	// OAuth2ScopeActivitiesWrite allows your app to update a user's activity - not currently available for apps (NOT REQUIRED FOR GAMESDK ACTIVITY MANAGER).
	OAuth2ScopeActivitiesWrite OAuth2Scope = "activities.write"

	// OAuth2ScopeApplicationsBuildsRead allows your app to read build data for a user's applications.
	OAuth2ScopeApplicationsBuildsRead OAuth2Scope = "applications.builds.read"
	// OAuth2ScopeApplicationsBuildsUpload allows your app to upload/update builds for a user's applications - only available to approved partners.
	OAuth2ScopeApplicationsBuildsUpload OAuth2Scope = "applications.builds.upload"

	// OAuth2ScopeApplicationsCommands allows your app to add commands to a [Guild] - included by default with the [OAuth2ScopeBot] scope.
	OAuth2ScopeApplicationsCommands OAuth2Scope = "applications.commands"
	// OAuth2ScopeApplicationsCommandsUpdate allows your app to update its commands using a [TokenTypeBearer] token - client credentials grant only.
	OAuth2ScopeApplicationsCommandsUpdate OAuth2Scope = "applications.commands.update"
	// OAuth2ScopeApplicationsCommandsPermissionsUpdate allows your app to update permissions for its commands in a [Guild] a user has permissions to.
	OAuth2ScopeApplicationsCommandsPermissionsUpdate OAuth2Scope = "applications.commands.permissions.update"
	// OAuth2ScopeApplicationsEntitlements allows your app to read entitlements ([Entitlement]) for a user's applications.
	OAuth2ScopeApplicationsEntitlements OAuth2Scope = "applications.entitlements"
	// OAuth2ScopeApplicationsStoreUpdate allows your app to read and update store data ([SKU] objects, store listings, achievements, etc.) for a user's applications.
	OAuth2ScopeApplicationsStoreUpdate OAuth2Scope = "applications.store.update"

	// OAuth2ScopeRPC is for local rpc server access, this allows you to control a user's local Discord client - only available to approved partners.
	OAuth2ScopeRPC OAuth2Scope = "rpc"
	// OAuth2ScopeRPCNotificationsRead is for local rpc server access, this allows you to receive notifications pushed out to the user - only available to approved partners.
	OAuth2ScopeRPCNotificationsRead OAuth2Scope = "rpc.notifications.read"
	// OAuth2ScopeRPCVoiceWrite is for local rpc server access, this allows you to update a user's voice settings - only available to approved partners.
	OAuth2ScopeRPCVoiceWrite OAuth2Scope = "rpc.voice.write"
	// OAuth2ScopeRPCVoiceRead is for local rpc server access, this allows you to read a user's voice settings and listen for voice events - only available to approved partners.
	OAuth2ScopeRPCVoiceRead OAuth2Scope = "rpc.voice.read"
	// OAuth2ScopeRPCActivitiesWrite is for local rpc server access, this allows you to update a user's activity - only available to approved partners.
	OAuth2ScopeRPCActivitiesWrite OAuth2Scope = "rpc.activities.write"

	// OAuth2ScopeGuilds allows /users/@me/guilds to return basic information about all of a [User]'s guilds.
	OAuth2ScopeGuilds OAuth2Scope = "guilds"
	// OAuth2ScopeGuildsJoin allows /guilds/{guild.id}/members/{user.id} to be used for joining users to a [Guild].
	// In order to add a user to a guild, your bot has to already belong to that guild.
	OAuth2ScopeGuildsJoin OAuth2Scope = "guilds.join"
	// OAuth2ScopeGuildsMembersRead allows /users/@me/guilds/{guild.id}/member to return a user's [Member] information in a [Guild].
	OAuth2ScopeGuildsMembersRead OAuth2Scope = "guilds.members.read"
	// OAuth2ScopeGDMJoin allows your app to join users to a group dm ([GroupDMChannel]).
	OAuth2ScopeGDMJoin OAuth2Scope = "gdm.join"

	// OAuth2ScopeRelationshipsRead allows your app to access a user's Discord Friends list, their pending requests, and blocked users.
	// This scope is part of the Social SDK.
	OAuth2ScopeRelationshipsRead OAuth2Scope = "relationships.read"
	// OAuth2ScopeRoleConnectionsWrite allows your app to update a user's connection and metadata for the app.
	// It cannot be used with the Implicit grant type.
	OAuth2ScopeRoleConnectionsWrite OAuth2Scope = "role_connections.write"
	// OAuth2ScopeIdentify allows /users/@me without email.
	OAuth2ScopeIdentify OAuth2Scope = "identify"
	// OAuth2ScopeIdentifyPremium allows your app to read a user's Nitro subscription type as defined by [OAuth2User.PremiumType] - only available to approved partners.
	OAuth2ScopeIdentifyPremium OAuth2Scope = "identify.premium"
	// OAuth2ScopeEmail enables /users/@me to return an email.
	OAuth2ScopeEmail OAuth2Scope = "email"
	// OAuth2ScopeConnections allows /users/@me/connections to return linked third-party accounts.
	OAuth2ScopeConnections OAuth2Scope = "connections"
	// OAuth2ScopeBot is for oauth2 bots, this puts the bot in the user's selected [Guild] by default.
	OAuth2ScopeBot OAuth2Scope = "bot"
	// OAuth2ScopeMessagesRead is for local rpc server api access, this allows you to read messages from all client channels
	// (otherwise restricted to channels/guilds your app creates).
	OAuth2ScopeMessagesRead OAuth2Scope = "messages.read"
	// OAuth2ScopeWebhookIncoming generates an [IncomingWebhook] that is returned in the oauth token response ([AccessTokenResponse]) for authorization code grants.
	OAuth2ScopeWebhookIncoming OAuth2Scope = "webhook.incoming"
)

// String returns the [OAuth2Scope] as a string.
func (s OAuth2Scope) String() string {
	return string(s)
}

// ScopeSeparator is the separator used to join multiple [OAuth2Scope] values into a single string.
const ScopeSeparator = " "

// JoinScopes joins the given [OAuth2Scope] values into a single string separated by [ScopeSeparator].
func JoinScopes(scopes []OAuth2Scope) string {
	strScopes := make([]string, len(scopes))
	for i, scope := range scopes {
		strScopes[i] = scope.String()
	}
	return strings.Join(strScopes, ScopeSeparator)
}

// SplitScopes splits a string of [OAuth2Scope] values separated by [ScopeSeparator] into a slice of [OAuth2Scope] values.
func SplitScopes(joinedScopes string) []OAuth2Scope {
	var scopes []OAuth2Scope
	for _, scope := range strings.Split(joinedScopes, ScopeSeparator) {
		scopes = append(scopes, OAuth2Scope(scope))
	}
	return scopes
}

// HasScope returns whether scope is contained in scopes.
func HasScope(scope OAuth2Scope, scopes ...OAuth2Scope) bool {
	return slices.Contains(scopes, scope)
}

// TokenType is the type of token used in the Authorization HTTP header, in the format "Authorization: TOKEN_TYPE TOKEN".
//
// See: https://discord.com/developers/docs/reference#authentication
type TokenType string

// All [TokenType] values.
const (
	// TokenTypeBearer is used for OAuth2 bearer tokens.
	TokenTypeBearer TokenType = "Bearer"
	// TokenTypeBot is used for bot tokens.
	TokenTypeBot TokenType = "Bot"
)

// String returns the [TokenType] as a string.
func (t TokenType) String() string {
	return string(t)
}

// Apply returns the given token prefixed with the [TokenType], ready to be used in the Authorization HTTP header.
func (t TokenType) Apply(token string) string {
	return fmt.Sprintf("%s %s", t.String(), token)
}

// ApplicationFlags are the public flags of an [Application].
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-flags
type ApplicationFlags int

// All [ApplicationFlags].
const (
	// ApplicationFlagAutoModerationRuleCreateBadge indicates if an app uses the Auto Moderation API ([AutoModerationRule]).
	ApplicationFlagAutoModerationRuleCreateBadge = 1 << (iota + 6)
	_
	_
	_
	_
	_
	// ApplicationFlagGatewayPresence is the intent required for bots in 100 or more servers to receive presence_update events
	// ([github.com/disgoorg/disgo/gateway.EventTypePresenceUpdate]).
	ApplicationFlagGatewayPresence
	// ApplicationFlagGatewayPresenceLimited is the intent required for bots in under 100 servers to receive presence_update events,
	// found on the Bot page in your app's settings.
	ApplicationFlagGatewayPresenceLimited
	// ApplicationFlagGatewayGuildMembers is the intent required for bots in 100 or more servers to receive member-related events like guild_member_add
	// ([github.com/disgoorg/disgo/gateway.EventTypeGuildMemberAdd]).
	ApplicationFlagGatewayGuildMembers
	// ApplicationFlagGatewayGuildMemberLimited is the intent required for bots in under 100 servers to receive member-related events like guild_member_add,
	// found on the Bot page in your app's settings.
	ApplicationFlagGatewayGuildMemberLimited
	// ApplicationFlagVerificationPendingGuildLimit indicates unusual growth of an app that prevents verification.
	ApplicationFlagVerificationPendingGuildLimit
	// ApplicationFlagEmbedded indicates if an app is embedded within the Discord client (currently unavailable publicly).
	ApplicationFlagEmbedded
	// ApplicationFlagGatewayMessageContent is the intent required for bots in 100 or more servers to receive message content.
	ApplicationFlagGatewayMessageContent
	// ApplicationFlagGatewayMessageContentLimited is the intent required for bots in under 100 servers to receive message content,
	// found on the Bot page in your app's settings.
	ApplicationFlagGatewayMessageContentLimited
	_
	_
	_
	// ApplicationFlagApplicationCommandBadge indicates if an app has registered global application commands ([ApplicationCommand]).
	ApplicationFlagApplicationCommandBadge
)

// Add allows you to add multiple bits together, producing a new bit.
func (f ApplicationFlags) Add(bits ...ApplicationFlags) ApplicationFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f ApplicationFlags) Remove(bits ...ApplicationFlags) ApplicationFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f ApplicationFlags) Has(bits ...ApplicationFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f ApplicationFlags) Missing(bits ...ApplicationFlags) bool {
	return flags.Missing(f, bits...)
}

// Team represents a Discord developer team which can own apps.
//
// See: https://discord.com/developers/docs/topics/teams#data-models-team-object
type Team struct {
	// Icon is the hash of the image of the team's icon.
	Icon *string `json:"icon"`
	// ID is the unique ID of the team.
	ID snowflake.ID `json:"id"`
	// Members are the [TeamMember] entries of the team.
	Members []TeamMember `json:"members"`
	// Name is the name of the team.
	Name string `json:"name"`
	// OwnerID is the [User] ID of the current team owner.
	OwnerID snowflake.ID `json:"owner_user_id"`
}

// IconURL returns the URL of the [Team] icon, or nil if the [Team] has no icon.
func (t Team) IconURL(opts ...CDNOpt) *string {
	if t.Icon == nil {
		return nil
	}
	url := formatAssetURL(TeamIcon, opts, t.ID, *t.Icon)
	return &url
}

// CreatedAt returns the creation time of the [Team], derived from its ID.
func (t Team) CreatedAt() time.Time {
	return t.ID.Time()
}

// TeamMember is a member of a [Team].
//
// See: https://discord.com/developers/docs/topics/teams#data-models-team-member-object
type TeamMember struct {
	// MembershipState is the user's [MembershipState] on the team.
	MembershipState MembershipState `json:"membership_state"`
	// TeamID is the ID of the parent team of which they are a member.
	TeamID snowflake.ID `json:"team_id"`
	// User is the [User] of the team member.
	User User `json:"user"`
	// Role is the [TeamRole] of the team member.
	Role TeamRole `json:"role"`
}

// MembershipState is the membership state of a [TeamMember] on a [Team].
//
// See: https://discord.com/developers/docs/topics/teams#data-models-membership-state-enum
type MembershipState int

// All [MembershipState] values.
const (
	MembershipStateInvited MembershipState = iota + 1
	MembershipStateAccepted
)

// TeamRole is the role of a [TeamMember]. Each role inherits the access of those below it.
// The owner role is not represented as a [TeamRole]; use [Team.OwnerID] to identify the owner of the team.
//
// See: https://discord.com/developers/docs/topics/teams#team-member-roles-team-member-role-types
type TeamRole string

// All [TeamRole] values.
const (
	// TeamRoleAdmin has similar access as owners, except they cannot take destructive actions on the team or team-owned apps.
	TeamRoleAdmin TeamRole = "admin"
	// TeamRoleDeveloper can access information about team-owned apps, like the client secret or public key.
	// They can also take limited actions on team-owned apps, like configuring interaction endpoints or resetting the bot token.
	TeamRoleDeveloper TeamRole = "developer"
	// TeamRoleReadOnly can access information about a team and any team-owned apps.
	TeamRoleReadOnly TeamRole = "read_only"
)

// ApplicationIntegrationType is where an [Application] can be installed, also called its supported installation contexts.
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-integration-types
type ApplicationIntegrationType int

// All [ApplicationIntegrationType] values.
const (
	// ApplicationIntegrationTypeGuildInstall means the app is installable to servers ([Guild]).
	ApplicationIntegrationTypeGuildInstall ApplicationIntegrationType = iota
	// ApplicationIntegrationTypeUserInstall means the app is installable to users ([User]).
	ApplicationIntegrationTypeUserInstall
)

// ApplicationIntegrationTypesConfig are the default scopes and permissions for each supported installation context
// ([ApplicationIntegrationType]).
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-structure
type ApplicationIntegrationTypesConfig map[ApplicationIntegrationType]ApplicationIntegrationTypeConfiguration

// ApplicationIntegrationTypeConfiguration is the configuration of an [ApplicationIntegrationType].
//
// See: https://discord.com/developers/docs/resources/application#application-object-application-integration-type-configuration-object
type ApplicationIntegrationTypeConfiguration struct {
	// OAuth2InstallParams are the [InstallParams] for each installation context's default in-app authorization link.
	OAuth2InstallParams *InstallParams `json:"oauth2_install_params"`
}

// ActivityInstance is a serialized activity instance.
//
// See: https://discord.com/developers/docs/resources/application#get-application-activity-instance-activity-instance-object
type ActivityInstance struct {
	// ApplicationID is the [Application] ID.
	ApplicationID snowflake.ID `json:"application_id"`
	// InstanceID is the activity instance ID.
	InstanceID string `json:"instance_id"`
	// LaunchID is the unique identifier for the launch.
	LaunchID snowflake.ID `json:"launch_id"`
	// Location is the [ActivityLocation] the instance is running in.
	Location ActivityLocation `json:"location"`
	// Users are the IDs of the users ([User]) currently connected to the instance.
	Users []snowflake.ID `json:"users"`
}

// ActivityLocation describes the location in which an activity instance is running.
//
// See: https://discord.com/developers/docs/resources/application#get-application-activity-instance-activity-location-object
type ActivityLocation struct {
	// ID is the unique identifier for the location.
	ID string `json:"id"`
	// Kind is the [ActivityLocationKind] of the location.
	Kind ActivityLocationKind `json:"kind"`
	// ChannelID is the ID of the [Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the ID of the [Guild].
	GuildID *snowflake.ID `json:"guild_id"`
}

// ActivityLocationKind describes the kind of location an activity instance is running in.
//
// See: https://discord.com/developers/docs/resources/application#get-application-activity-instance-activity-location-kind-enum
type ActivityLocationKind string

// All [ActivityLocationKind] values.
const (
	// ActivityLocationKindGC means the location is a [GuildChannel].
	ActivityLocationKindGC ActivityLocationKind = "gc"
	// ActivityLocationKindPC means the location is a private channel, such as a DM ([DMChannel]) or GDM ([GroupDMChannel]).
	ActivityLocationKindPC ActivityLocationKind = "pc"
)
