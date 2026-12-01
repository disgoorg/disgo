package discord

// Gateway is the response of Get Gateway, containing a valid WSS URL which the app can use when connecting to the Gateway.
//
// See: https://discord.com/developers/docs/events/gateway#get-gateway
type Gateway struct {
	// URL is the WSS URL that can be used for connecting to the Gateway.
	URL string `json:"url"`
}

// GatewayBot is the response of Get Gateway Bot, containing the information of [Gateway] plus additional
// metadata that can help during the operation of large or sharded bots.
//
// See: https://discord.com/developers/docs/events/gateway#get-gateway-bot
type GatewayBot struct {
	// URL is the WSS URL that can be used for connecting to the Gateway.
	URL string `json:"url"`
	// Shards is the recommended number of shards to use when connecting.
	Shards int `json:"shards"`
	// SessionStartLimit is information on the current [SessionStartLimit].
	SessionStartLimit SessionStartLimit `json:"session_start_limit"`
}

// SessionStartLimit contains information on the current session start limit.
//
// See: https://discord.com/developers/docs/events/gateway#session-start-limit-object
type SessionStartLimit struct {
	// Total is the total number of session starts the current user is allowed.
	Total int `json:"total"`
	// Remaining is the remaining number of session starts the current user is allowed.
	Remaining int `json:"remaining"`
	// ResetAfter is the number of milliseconds after which the limit resets.
	ResetAfter int `json:"reset_after"`
	// MaxConcurrency is the number of identify requests allowed per 5 seconds.
	MaxConcurrency int `json:"max_concurrency"`
}
