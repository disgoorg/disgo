package oauth2

import (
	"errors"
	"fmt"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

var (
	// ErrStateNotFound is returned when the state is not found in the [StateController].
	ErrStateNotFound = errors.New("state could not be found")

	// ErrSessionExpired is returned when the [Session] has expired.
	ErrSessionExpired = errors.New("access token expired. refresh the session")

	// ErrMissingOAuth2Scope is returned when a specific [discord.OAuth2Scope] is missing.
	ErrMissingOAuth2Scope = func(scope discord.OAuth2Scope) error {
		return fmt.Errorf("missing '%s' scope", scope)
	}
)

// Session represents a Discord OAuth2 access token response stored by disgo.
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-access-token-response
type Session struct {
	// AccessToken is the user's access token, which allows making requests to the API on their behalf.
	AccessToken string `json:"access_token"`

	// RefreshToken is the user's refresh token, which allows refreshing the [Session.AccessToken].
	RefreshToken string `json:"refresh_token"`

	// Scopes are the [discord.OAuth2Scope] values the user has authorized.
	Scopes []discord.OAuth2Scope `json:"scopes"`

	// TokenType is the [discord.TokenType] of the [Session.AccessToken].
	TokenType discord.TokenType `json:"token_type"`

	// Expiration is the [time.Time] when the [Session.AccessToken] expires and needs to be refreshed. It is calculated by disgo from expires_in.
	Expiration time.Time `json:"expiration"`
}

// Expired returns whether the [Session.AccessToken] of the [Session] has expired.
func (s Session) Expired() bool {
	return s.Expiration.Before(time.Now())
}

// AuthorizationURLParams are the parameters used to generate an OAuth2 authorization URL.
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant
type AuthorizationURLParams struct {
	// RedirectURI is the URI the user is redirected to after authorization.
	RedirectURI string
	// Permissions are the [discord.Permissions] you're requesting (for the [discord.OAuth2ScopeBot] scope).
	Permissions discord.Permissions
	// GuildID pre-fills the dropdown picker with a [discord.Guild] for the user.
	GuildID snowflake.ID
	// DisableGuildSelect disallows the user from changing the guild dropdown.
	DisableGuildSelect bool
	// IntegrationType is the installation context ([discord.ApplicationIntegrationType]) for the authorization.
	IntegrationType discord.ApplicationIntegrationType
	// Scopes are the [discord.OAuth2Scope] values to request.
	Scopes []discord.OAuth2Scope
}

// New returns a new OAuth2 [Client] with the given ID, Secret and [ConfigOpt] options.
func New(id snowflake.ID, secret string, opts ...ConfigOpt) *Client {
	cfg := defaultConfig()
	cfg.apply(opts)

	return &Client{
		ID:              id,
		Secret:          secret,
		Rest:            cfg.OAuth2,
		StateController: cfg.StateController,
	}
}

// Client is a high level OAuth2 client used to authorize users and make requests on their behalf.
//
// See: https://discord.com/developers/docs/topics/oauth2
type Client struct {
	// ID is the client ID of the [discord.Application].
	ID snowflake.ID
	// Secret is the client secret of the application.
	Secret string
	// Rest is the [rest.OAuth2] used to make requests.
	Rest rest.OAuth2
	// StateController is the [StateController] used to generate and validate states.
	StateController StateController
}

// GenerateAuthorizationURL generates an OAuth2 authorization URL with a new state for the given [AuthorizationURLParams].
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant
func (c *Client) GenerateAuthorizationURL(params AuthorizationURLParams) string {
	authURL, _ := c.GenerateAuthorizationURLState(params)
	return authURL
}

// GenerateAuthorizationURLState generates an OAuth2 authorization URL for the given [AuthorizationURLParams] and returns it together with the generated state.
//
// See: https://discord.com/developers/docs/topics/oauth2#state-and-security
func (c *Client) GenerateAuthorizationURLState(params AuthorizationURLParams) (string, string) {
	state := c.StateController.NewState(params.RedirectURI)
	values := discord.QueryValues{
		"client_id":     c.ID,
		"redirect_uri":  params.RedirectURI,
		"response_type": "code",
		"scope":         discord.JoinScopes(params.Scopes),
		"state":         state,
	}

	if params.Permissions != discord.PermissionsNone {
		// Permissions.String() renders display names, so the raw bitfield must be passed explicitly.
		values["permissions"] = uint64(params.Permissions)
	}
	if params.GuildID != 0 {
		values["guild_id"] = params.GuildID
	}
	if params.DisableGuildSelect {
		values["disable_guild_select"] = true
	}
	if params.IntegrationType != 0 {
		values["integration_type"] = params.IntegrationType
	}
	return discord.AuthorizeURL(values), state
}

// StartSession validates the state and exchanges the authorization code for an access token.
// It returns the new [Session] and the [discord.IncomingWebhook] if the [discord.OAuth2ScopeWebhookIncoming] scope was authorized.
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-access-token-exchange-example
func (c *Client) StartSession(code string, state string, opts ...rest.RequestOpt) (Session, *discord.IncomingWebhook, error) {
	redirectURI := c.StateController.UseState(state)
	if redirectURI == "" {
		return Session{}, nil, ErrStateNotFound
	}
	accessToken, err := c.Rest.GetAccessToken(c.ID, c.Secret, code, redirectURI, opts...)
	if err != nil {
		return Session{}, nil, err
	}

	return newSession(*accessToken), accessToken.Webhook, nil
}

// RefreshSession refreshes the given [Session] using its [Session.RefreshToken].
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-refresh-token-exchange-example
func (c *Client) RefreshSession(session Session, opts ...rest.RequestOpt) (Session, error) {
	accessToken, err := c.Rest.RefreshAccessToken(c.ID, c.Secret, session.RefreshToken, opts...)
	if err != nil {
		return Session{}, err
	}
	return newSession(*accessToken), nil
}

// VerifySession refreshes the given [Session] if it has expired and returns it.
func (c *Client) VerifySession(session Session, opts ...rest.RequestOpt) (Session, error) {
	if session.Expired() {
		return c.RefreshSession(session, opts...)
	}
	return session, nil
}

// GetUser returns the [discord.OAuth2User] of the [Session]. Requires the [discord.OAuth2ScopeIdentify] scope.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user
func (c *Client) GetUser(session Session, opts ...rest.RequestOpt) (*discord.OAuth2User, error) {
	if err := checkSession(session, discord.OAuth2ScopeIdentify); err != nil {
		return nil, err
	}
	return c.Rest.GetCurrentUser(session.AccessToken, opts...)
}

// GetMember returns the [discord.Member] of the [Session]'s user in the given guild. Requires the [discord.OAuth2ScopeGuildsMembersRead] scope.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user-guild-member
func (c *Client) GetMember(session Session, guildID snowflake.ID, opts ...rest.RequestOpt) (*discord.Member, error) {
	if err := checkSession(session, discord.OAuth2ScopeGuildsMembersRead); err != nil {
		return nil, err
	}
	return c.Rest.GetCurrentMember(session.AccessToken, guildID, opts...)
}

// GetGuilds returns the partial guilds ([discord.OAuth2Guild]) the [Session]'s user is a member of. Requires the [discord.OAuth2ScopeGuilds] scope.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user-guilds
func (c *Client) GetGuilds(session Session, opts ...rest.RequestOpt) ([]discord.OAuth2Guild, error) {
	if err := checkSession(session, discord.OAuth2ScopeGuilds); err != nil {
		return nil, err
	}
	return c.Rest.GetCurrentUserGuilds(session.AccessToken, 0, 0, 0, 0, false, opts...)
}

// GetConnections returns the [discord.Connection] values of the [Session]'s user. Requires the [discord.OAuth2ScopeConnections] scope.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user-connections
func (c *Client) GetConnections(session Session, opts ...rest.RequestOpt) ([]discord.Connection, error) {
	if err := checkSession(session, discord.OAuth2ScopeConnections); err != nil {
		return nil, err
	}
	return c.Rest.GetCurrentUserConnections(session.AccessToken, opts...)
}

// GetApplicationRoleConnection returns the [discord.ApplicationRoleConnection] for the [Session]'s user. Requires the [discord.OAuth2ScopeRoleConnectionsWrite] scope.
//
// See: https://discord.com/developers/docs/resources/user#get-current-user-application-role-connection
func (c *Client) GetApplicationRoleConnection(session Session, applicationID snowflake.ID, opts ...rest.RequestOpt) (*discord.ApplicationRoleConnection, error) {
	if err := checkSession(session, discord.OAuth2ScopeRoleConnectionsWrite); err != nil {
		return nil, err
	}
	return c.Rest.GetCurrentUserApplicationRoleConnection(session.AccessToken, applicationID, opts...)
}

// UpdateApplicationRoleConnection updates and returns the [discord.ApplicationRoleConnection] for the [Session]'s user. Requires the [discord.OAuth2ScopeRoleConnectionsWrite] scope.
//
// See: https://discord.com/developers/docs/resources/user#update-current-user-application-role-connection
func (c *Client) UpdateApplicationRoleConnection(session Session, applicationID snowflake.ID, update discord.ApplicationRoleConnectionUpdate, opts ...rest.RequestOpt) (*discord.ApplicationRoleConnection, error) {
	if err := checkSession(session, discord.OAuth2ScopeRoleConnectionsWrite); err != nil {
		return nil, err
	}
	return c.Rest.UpdateCurrentUserApplicationRoleConnection(session.AccessToken, applicationID, update, opts...)
}

// DeleteApplicationRoleConnection deletes the [discord.ApplicationRoleConnection] for the [Session]'s user. Requires the [discord.OAuth2ScopeRoleConnectionsWrite] scope.
//
// See: https://discord.com/developers/docs/resources/user#delete-current-user-application-role-connection
func (c *Client) DeleteApplicationRoleConnection(session Session, applicationID snowflake.ID, opts ...rest.RequestOpt) error {
	if err := checkSession(session, discord.OAuth2ScopeRoleConnectionsWrite); err != nil {
		return err
	}
	return c.Rest.DeleteCurrentUserApplicationRoleConnection(session.AccessToken, applicationID, opts...)
}

func checkSession(session Session, scope discord.OAuth2Scope) error {
	if session.Expired() {
		return ErrSessionExpired
	}
	if !discord.HasScope(scope, session.Scopes...) {
		return ErrMissingOAuth2Scope(scope)
	}
	return nil
}

func newSession(accessToken discord.AccessTokenResponse) Session {
	return Session{
		AccessToken:  accessToken.AccessToken,
		RefreshToken: accessToken.RefreshToken,
		Scopes:       accessToken.Scope,
		TokenType:    accessToken.TokenType,
		Expiration:   time.Now().Add(accessToken.ExpiresIn),
	}
}
