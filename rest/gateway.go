package rest

import (
	"github.com/disgoorg/disgo/discord"
)

var _ Gateway = (*gatewayImpl)(nil)

// NewGateway returns a new [Gateway] which uses the given [Client] to make requests.
func NewGateway(client Client) Gateway {
	return &gatewayImpl{client: client}
}

// Gateway provides access to Discord's gateway REST endpoints.
//
// See: https://discord.com/developers/docs/events/gateway
type Gateway interface {
	// GetGateway returns a [discord.Gateway] with a valid WSS URL which the app can use when connecting to the Gateway.
	// Apps should cache this value and only call this endpoint to retrieve a new URL when they are unable to properly establish a connection using the cached one.
	// This endpoint does not require authentication.
	//
	// See: https://discord.com/developers/docs/events/gateway#get-gateway
	GetGateway(opts ...RequestOpt) (*discord.Gateway, error)
	// GetGatewayBot returns a [discord.GatewayBot] based on the information in [Gateway.GetGateway], plus additional metadata that can help during the operation of large or sharded bots.
	// Unlike GetGateway, this route should not be cached for extended periods of time as the value is not guaranteed to be the same per-call, and changes as the bot joins/leaves guilds.
	// This endpoint requires authentication using a valid bot token.
	//
	// See: https://discord.com/developers/docs/events/gateway#get-gateway-bot
	GetGatewayBot(opts ...RequestOpt) (*discord.GatewayBot, error)
}

type gatewayImpl struct {
	client Client
}

func (s *gatewayImpl) GetGateway(opts ...RequestOpt) (gateway *discord.Gateway, err error) {
	err = s.client.Do(GetGateway.Compile(nil), nil, &gateway, opts...)
	return
}

func (s *gatewayImpl) GetGatewayBot(opts ...RequestOpt) (gatewayBot *discord.GatewayBot, err error) {
	err = s.client.Do(GetGatewayBot.Compile(nil), nil, &gatewayBot, opts...)
	return
}
