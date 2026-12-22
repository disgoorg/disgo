package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"
)

// AccessTokenResponse is the response from the OAuth2 token exchange endpoint.
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant-access-token-response
type AccessTokenResponse struct {
	// AccessToken is the user's access token.
	AccessToken string `json:"access_token"`
	// TokenType is the [TokenType] of the access token.
	TokenType TokenType `json:"token_type"`
	// ExpiresIn is how long until the returned access token expires.
	ExpiresIn time.Duration `json:"expires_in"`
	// RefreshToken is the token which can be used to refresh the access token.
	RefreshToken string `json:"refresh_token"`
	// Scope are the [OAuth2Scope] values the access token is restricted to.
	Scope []OAuth2Scope `json:"scope"`

	// Webhook is the created [IncomingWebhook]. It is only present if the scopes include [OAuth2ScopeWebhookIncoming].
	//
	// See: https://discord.com/developers/docs/topics/oauth2#webhooks
	Webhook *IncomingWebhook `json:"webhook"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (e *AccessTokenResponse) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type accessTokenResponse AccessTokenResponse
	var v struct {
		ExpiresIn int    `json:"expires_in"`
		Scope     string `json:"scope"`
		accessTokenResponse
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	*e = AccessTokenResponse(v.accessTokenResponse)
	e.ExpiresIn = time.Duration(v.ExpiresIn) * time.Second
	e.Scope = SplitScopes(v.Scope)
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (e AccessTokenResponse) MarshalJSONTo(enc *jsontext.Encoder) error {
	type accessTokenResponse AccessTokenResponse
	return json.MarshalEncode(enc, struct {
		ExpiresIn int    `json:"expires_in"`
		Scope     string `json:"scope"`
		accessTokenResponse
	}{
		ExpiresIn:           int(e.ExpiresIn.Seconds()),
		Scope:               JoinScopes(e.Scope),
		accessTokenResponse: accessTokenResponse(e),
	})
}

// GrantType defines what type of OAuth2 token request is being made.
//
// See: https://discord.com/developers/docs/topics/oauth2#authorization-code-grant
type GrantType string

// Discord's supported [GrantType] values.
const (
	// GrantTypeAuthorizationCode is used to exchange an authorization code for an access token.
	GrantTypeAuthorizationCode GrantType = "authorization_code"
	// GrantTypeRefreshToken is used to exchange a refresh token for a new access token.
	GrantTypeRefreshToken GrantType = "refresh_token"
)

// String returns the [GrantType] as a string.
func (t GrantType) String() string {
	return string(t)
}
