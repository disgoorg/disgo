package rest

import (
	"errors"
	"net/url"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// ErrMissingBearerToken is returned when a bearer token is missing for a request which requires it.
var ErrMissingBearerToken = errors.New("missing bearer token")

var _ OAuth2 = (*oAuth2Impl)(nil)

// NewOAuth2 returns a new [OAuth2] which uses the given [Client] to make requests.
func NewOAuth2(client Client) OAuth2 {
	return &oAuth2Impl{client: client}
}

// OAuth2 provides access to Discord's OAuth2 endpoints and endpoints which require an OAuth2 bearer token.
// Methods taking a bearerToken send it as Bearer authorization. Unless stated otherwise, an empty bearerToken returns [ErrMissingBearerToken].
//
// See: https://discord.com/developers/docs/topics/oauth2
type OAuth2 interface {
	// GetBotApplicationInfo returns the bot's [discord.Application].
	//
	// See: https://discord.com/developers/docs/topics/oauth2#get-current-bot-application-information
	GetBotApplicationInfo(opts ...RequestOpt) (*discord.Application, error)

	// GetCurrentAuthorizationInfo returns [discord.AuthorizationInformation] about the current authorization. Requires authentication with a bearer token.
	//
	// See: https://discord.com/developers/docs/topics/oauth2#get-current-authorization-information
	GetCurrentAuthorizationInfo(bearerToken string, opts ...RequestOpt) (*discord.AuthorizationInformation, error)
	// GetCurrentUser returns the [discord.OAuth2User] of the requester's account.
	// For OAuth2, this requires the identify scope ([discord.OAuth2ScopeIdentify]), which will return the object without an email,
	// and optionally the email scope ([discord.OAuth2ScopeEmail]), which returns the object with an email if the user has one.
	// Leave bearerToken empty to use the bot token.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user
	GetCurrentUser(bearerToken string, opts ...RequestOpt) (*discord.OAuth2User, error)
	// GetCurrentMember returns a [discord.Member] for the current user. Requires the guilds.members.read OAuth2 scope ([discord.OAuth2ScopeGuildsMembersRead]).
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-guild-member
	GetCurrentMember(bearerToken string, guildID snowflake.ID, opts ...RequestOpt) (*discord.Member, error)
	// GetCurrentUserGuilds returns a list of [discord.OAuth2Guild] objects the current user is a member of. For OAuth2, requires the [discord.OAuth2ScopeGuilds] scope.
	// Leave bearerToken empty to use the bot token.
	//
	// before gets guilds before this guild ID.
	// after gets guilds after this guild ID.
	// limit is the max number of guilds to return (1-200).
	// shard only returns guilds in this shard (0 to max_concurrency - 1), required for apps using large bot sharding.
	// withCounts is whether to include approximate member and presence counts in the response.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-guilds
	GetCurrentUserGuilds(bearerToken string, before snowflake.ID, after snowflake.ID, limit int, shard int, withCounts bool, opts ...RequestOpt) ([]discord.OAuth2Guild, error)
	// GetCurrentUserGuildsPage returns a [Page] which pages through the guilds the current user is a member of using [OAuth2.GetCurrentUserGuilds], starting at startID.
	// For OAuth2, requires the [discord.OAuth2ScopeGuilds] scope.
	// Leave bearerToken empty to use the bot token.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-guilds
	GetCurrentUserGuildsPage(bearerToken string, startID snowflake.ID, limit int, shard int, withCounts bool, opts ...RequestOpt) Page[discord.OAuth2Guild]
	// GetCurrentUserConnections returns a list of [discord.Connection] objects. Requires the connections OAuth2 scope ([discord.OAuth2ScopeConnections]).
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-connections
	GetCurrentUserConnections(bearerToken string, opts ...RequestOpt) ([]discord.Connection, error)

	// SetGuildCommandPermissions edits command permissions for a specific command for your application in a guild
	// and returns a [discord.ApplicationCommandPermissions]. Fires a [github.com/disgoorg/disgo/gateway.EventTypeApplicationCommandPermissionsUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/interactions/application-commands#edit-application-command-permissions
	SetGuildCommandPermissions(bearerToken string, applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, commandPermissions []discord.ApplicationCommandPermission, opts ...RequestOpt) (*discord.ApplicationCommandPermissions, error)

	// GetCurrentUserApplicationRoleConnection returns the [discord.ApplicationRoleConnection] for the user.
	// Requires an OAuth2 access token with role_connections.write scope ([discord.OAuth2ScopeRoleConnectionsWrite]) for the application specified in the path.
	//
	// See: https://discord.com/developers/docs/resources/user#get-current-user-application-role-connection
	GetCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, opts ...RequestOpt) (*discord.ApplicationRoleConnection, error)
	// UpdateCurrentUserApplicationRoleConnection updates and returns the [discord.ApplicationRoleConnection] for the user.
	// Requires an OAuth2 access token with role_connections.write scope ([discord.OAuth2ScopeRoleConnectionsWrite]) for the application specified in the path.
	//
	// See: https://discord.com/developers/docs/resources/user#update-current-user-application-role-connection
	UpdateCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, connectionUpdate discord.ApplicationRoleConnectionUpdate, opts ...RequestOpt) (*discord.ApplicationRoleConnection, error)
	// DeleteCurrentUserApplicationRoleConnection deletes the [discord.ApplicationRoleConnection] for the user.
	// Requires an OAuth2 access token with role_connections.write scope ([discord.OAuth2ScopeRoleConnectionsWrite]) for the application specified in the path.
	//
	// See: https://discord.com/developers/docs/resources/user#delete-current-user-application-role-connection
	DeleteCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, opts ...RequestOpt) error

	// GetAccessToken exchanges an authorization code for an access token ([discord.AccessTokenResponse]) using the authorization code grant ([discord.GrantTypeAuthorizationCode]).
	//
	// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-access-token-exchange-example
	GetAccessToken(clientID snowflake.ID, clientSecret string, code string, redirectURI string, opts ...RequestOpt) (*discord.AccessTokenResponse, error)
	// RefreshAccessToken exchanges a refresh token for a new access token ([discord.AccessTokenResponse]).
	//
	// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-refresh-token-exchange-example
	RefreshAccessToken(clientID snowflake.ID, clientSecret string, refreshToken string, opts ...RequestOpt) (*discord.AccessTokenResponse, error)
}

type oAuth2Impl struct {
	client Client
}

func withBearerToken(bearerToken string, opts []RequestOpt) []RequestOpt {
	if bearerToken != "" {
		return append([]RequestOpt{WithToken(discord.TokenTypeBearer, bearerToken)}, opts...)
	}
	return opts
}

func (s *oAuth2Impl) GetBotApplicationInfo(opts ...RequestOpt) (application *discord.Application, err error) {
	err = s.client.Do(GetBotApplicationInfo.Compile(nil), nil, &application, opts...)
	return
}

func (s *oAuth2Impl) GetCurrentAuthorizationInfo(bearerToken string, opts ...RequestOpt) (info *discord.AuthorizationInformation, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(GetAuthorizationInfo.Compile(nil), nil, &info, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) GetCurrentUser(bearerToken string, opts ...RequestOpt) (user *discord.OAuth2User, err error) {
	err = s.client.Do(GetCurrentUser.Compile(nil), nil, &user, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) GetCurrentMember(bearerToken string, guildID snowflake.ID, opts ...RequestOpt) (member *discord.Member, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(GetCurrentMember.Compile(nil, guildID), nil, &member, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) GetCurrentUserGuilds(bearerToken string, before snowflake.ID, after snowflake.ID, limit int, shard int, withCounts bool, opts ...RequestOpt) (guilds []discord.OAuth2Guild, err error) {
	queryParams := discord.QueryValues{
		"shard":       shard,
		"with_counts": withCounts,
	}
	if before != 0 {
		queryParams["before"] = before
	}
	if after != 0 {
		queryParams["after"] = after
	}
	if limit != 0 {
		queryParams["limit"] = limit
	}
	err = s.client.Do(GetCurrentUserGuilds.Compile(queryParams), nil, &guilds, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) GetCurrentUserGuildsPage(bearerToken string, startID snowflake.ID, limit int, shard int, withCounts bool, opts ...RequestOpt) Page[discord.OAuth2Guild] {
	return Page[discord.OAuth2Guild]{
		getItemsFunc: func(before snowflake.ID, after snowflake.ID) ([]discord.OAuth2Guild, error) {
			return s.GetCurrentUserGuilds(bearerToken, before, after, limit, shard, withCounts, opts...)
		},
		getIDFunc: func(guild discord.OAuth2Guild) snowflake.ID {
			return guild.ID
		},
		ID: startID,
	}
}

func (s *oAuth2Impl) GetCurrentUserConnections(bearerToken string, opts ...RequestOpt) (connections []discord.Connection, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(GetCurrentUserConnections.Compile(nil), nil, &connections, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) SetGuildCommandPermissions(bearerToken string, applicationID snowflake.ID, guildID snowflake.ID, commandID snowflake.ID, commandPermissions []discord.ApplicationCommandPermission, opts ...RequestOpt) (commandPerms *discord.ApplicationCommandPermissions, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(SetGuildCommandPermissions.Compile(nil, applicationID, guildID, commandID), discord.ApplicationCommandPermissionsSet{Permissions: commandPermissions}, &commandPerms, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) GetCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, opts ...RequestOpt) (connection *discord.ApplicationRoleConnection, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(GetCurrentUserApplicationRoleConnection.Compile(nil, applicationID), nil, &connection, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) UpdateCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, connectionUpdate discord.ApplicationRoleConnectionUpdate, opts ...RequestOpt) (connection *discord.ApplicationRoleConnection, err error) {
	if bearerToken == "" {
		return nil, ErrMissingBearerToken
	}
	err = s.client.Do(UpdateCurrentUserApplicationRoleConnection.Compile(nil, applicationID), connectionUpdate, &connection, withBearerToken(bearerToken, opts)...)
	return
}

func (s *oAuth2Impl) DeleteCurrentUserApplicationRoleConnection(bearerToken string, applicationID snowflake.ID, opts ...RequestOpt) error {
	if bearerToken == "" {
		return ErrMissingBearerToken
	}
	return s.client.Do(DeleteCurrentUserApplicationRoleConnection.Compile(nil, applicationID), nil, nil, withBearerToken(bearerToken, opts)...)
}

func (s *oAuth2Impl) exchangeAccessToken(clientID snowflake.ID, clientSecret string, grantType discord.GrantType, codeOrRefreshToken string, redirectURI string, opts ...RequestOpt) (exchange *discord.AccessTokenResponse, err error) {
	values := url.Values{
		"client_id":     []string{clientID.String()},
		"client_secret": []string{clientSecret},
		"grant_type":    []string{grantType.String()},
	}
	switch grantType {
	case discord.GrantTypeAuthorizationCode:
		values["code"] = []string{codeOrRefreshToken}
		values["redirect_uri"] = []string{redirectURI}

	case discord.GrantTypeRefreshToken:
		values["refresh_token"] = []string{codeOrRefreshToken}
	}
	err = s.client.Do(Token.Compile(nil), values, &exchange, opts...)
	return
}

func (s *oAuth2Impl) GetAccessToken(clientID snowflake.ID, clientSecret string, code string, redirectURI string, opts ...RequestOpt) (exchange *discord.AccessTokenResponse, err error) {
	return s.exchangeAccessToken(clientID, clientSecret, discord.GrantTypeAuthorizationCode, code, redirectURI, opts...)
}

func (s *oAuth2Impl) RefreshAccessToken(clientID snowflake.ID, clientSecret string, refreshToken string, opts ...RequestOpt) (exchange *discord.AccessTokenResponse, err error) {
	return s.exchangeAccessToken(clientID, clientSecret, discord.GrantTypeRefreshToken, refreshToken, "", opts...)
}
