package discord

import (
	"errors"
)

var (
	// ErrNoGatewayOrShardManager is returned when an operation requires a gateway or shard manager but neither is configured.
	ErrNoGatewayOrShardManager = errors.New("no gateway or shard manager configured")
	// ErrNoGuildMembersIntent is returned when an operation requires the GUILD_MEMBERS gateway intent ([github.com/disgoorg/disgo/gateway.IntentGuildMembers]) but it is not enabled.
	ErrNoGuildMembersIntent = errors.New("this operation requires the GUILD_MEMBERS intent")
	// ErrNoGuildPresencesIntent is returned when an operation requires the GUILD_PRESENCES gateway intent ([github.com/disgoorg/disgo/gateway.IntentGuildPresences]) but it is not enabled.
	ErrNoGuildPresencesIntent = errors.New("this operation requires the GUILD_PRESENCES intent")
	// ErrNoShardManager is returned when an operation requires a shard manager but none is configured.
	ErrNoShardManager = errors.New("no shard manager configured")
	// ErrNoGateway is returned when an operation requires a gateway but none is configured.
	ErrNoGateway = errors.New("no gateway configured")
	// ErrGatewayAlreadyConnected is returned when trying to open a gateway that is already connected.
	ErrGatewayAlreadyConnected = errors.New("gateway is already connected")
	// ErrGatewayPayload is returned when a gateway payload could not be decoded.
	ErrGatewayPayload = errors.New("failed to decode a gateway payload")
	// ErrShardNotConnected is returned when an operation requires a connected shard but the shard is not connected.
	ErrShardNotConnected = errors.New("shard is not connected")
	// ErrShardNotReady is returned when an operation requires a ready shard but the shard is not ready.
	ErrShardNotReady = errors.New("shard is not ready")
	// ErrShardNotFound is returned when the requested shard could not be found in the shard manager.
	ErrShardNotFound = errors.New("shard not found in shard manager")
	// ErrNoHTTPServer is returned when an operation requires an HTTP server but none is configured.
	ErrNoHTTPServer = errors.New("no http server configured")

	// ErrInvalidBotToken is returned when the provided bot token is not in a valid format.
	ErrInvalidBotToken = errors.New("token is not in a valid format")
	// ErrNoBotToken is returned when no bot token was provided.
	ErrNoBotToken = errors.New("please specify the token")

	// ErrInteractionAlreadyReplied is returned when trying to respond to an interaction that was already responded to.
	ErrInteractionAlreadyReplied = errors.New("you already replied to this interaction")
	// ErrInteractionExpired is returned when trying to respond to an interaction that has expired.
	ErrInteractionExpired = errors.New("this interaction has expired")

	// ErrCheckFailed is returned by the [github.com/disgoorg/disgo/rest.Client] when one of the request checks returned false.
	ErrCheckFailed = errors.New("check failed")
)
