package gateway

import (
	"log/slog"
	"runtime"

	"github.com/gorilla/websocket"

	"github.com/disgoorg/disgo/internal/libinfo"
)

func defaultConfig() config {
	return config{
		LargeThreshold:  50,
		Intents:         IntentsDefault,
		Compression:     CompressionZstdStream,
		ShardID:         0,
		ShardCount:      1,
		AutoReconnect:   true,
		EnableResumeURL: true,
	}
}

type config struct {
	// Logger is the [slog.Logger] of the [Gateway]. Defaults to [slog.Default]().
	Logger *slog.Logger
	// Dialer is the [websocket.Dialer] of the [Gateway]. Defaults to [websocket.DefaultDialer].
	Dialer *websocket.Dialer
	// LargeThreshold is the total number of members where the gateway will stop sending offline members in the guild
	// member list (50-250). Defaults to 50.
	// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-structure
	LargeThreshold int
	// Intents is the [Intents] for the [Gateway]. Defaults to [IntentsNone].
	Intents Intents
	// Compression is the compression type to use for the gateway. Defaults to [CompressionZstdStream].
	Compression CompressionType
	// URL is the URL of the [Gateway]. Defaults to [URL].
	URL string
	// ShardID is the shardID of the [Gateway]. Defaults to 0.
	ShardID int
	// ShardCount is the shardCount of the [Gateway]. Defaults to 1.
	ShardCount int
	// SessionID is the session ID used to resume on the first connection. Defaults to empty (no resume).
	SessionID string
	// ResumeURL is the resume URL used to resume on the first connection. Defaults to empty (no resume).
	ResumeURL string
	// LastSequenceReceived is the sequence used to resume on the first connection. Defaults to 0 (no resume).
	LastSequenceReceived int
	// AutoReconnect is whether the [Gateway] should automatically reconnect or call the [CloseHandlerFunc]. Defaults to true.
	AutoReconnect bool
	// EnableRawEvents is whether the [Gateway] should emit [EventRaw]. Defaults to false.
	EnableRawEvents bool
	// EnableResumeURL is whether the [Gateway] should enable the resumeURL. Defaults to true.
	EnableResumeURL bool
	// RateLimiterFunc returns a new [RateLimiter] for the [Gateway] and is called for every new connection.
	// Defaults to [NewRateLimiter] with the RateLimiterConfigOpts.
	RateLimiterFunc func() RateLimiter
	// RateLimiterConfigOpts are the [RateLimiterConfigOpt] options of the [Gateway]. Defaults to nil.
	RateLimiterConfigOpts []RateLimiterConfigOpt
	// IdentifyRateLimiter is the [IdentifyRateLimiter] that limits the identifies of the [Gateway]. Defaults to [NewNoopIdentifyRateLimiter]().
	IdentifyRateLimiter IdentifyRateLimiter
	// Presence is the presence ([MessageDataPresenceUpdate]) it should send on login. Defaults to nil.
	Presence *MessageDataPresenceUpdate
	// OS is the OS it should send on login. Defaults to [runtime.GOOS].
	OS string
	// Browser is the Browser it should send on login. Defaults to "disgo".
	Browser string
	// Device is the Device it should send on login. Defaults to "disgo".
	Device string
	// Capabilities are the [GatewayCapabilities] it should send on login. Defaults to none.
	Capabilities GatewayCapabilities
	// CloseHandler is the [CloseHandlerFunc] called when the [Gateway] is closed. Defaults to nil.
	CloseHandler CloseHandlerFunc
}

// ConfigOpt is a function that takes a config and is used to configure the [Gateway].
type ConfigOpt func(config *config)

func (c *config) apply(opts []ConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "gateway"), slog.Int("shard_id", c.ShardID), slog.Int("shard_count", c.ShardCount))
	if c.URL == "" {
		c.URL = URL
	}
	if c.OS == "" {
		c.OS = runtime.GOOS
	}
	if c.Browser == "" {
		c.Browser = libinfo.Name
	}
	if c.Device == "" {
		c.Device = libinfo.Name
	}
	if c.Dialer == nil {
		c.Dialer = websocket.DefaultDialer
	}
	if c.RateLimiterFunc == nil {
		rateLimiterOpts := c.RateLimiterConfigOpts
		c.RateLimiterFunc = func() RateLimiter {
			return NewRateLimiter(rateLimiterOpts...)
		}
	}
	if c.IdentifyRateLimiter == nil {
		c.IdentifyRateLimiter = NewNoopIdentifyRateLimiter()
	}
}

// WithDefault returns a [ConfigOpt] that sets the default values for the [Gateway].
func WithDefault() ConfigOpt {
	return func(config *config) {}
}

// WithLogger sets the [slog.Logger] for the [Gateway].
func WithLogger(logger *slog.Logger) ConfigOpt {
	return func(config *config) {
		config.Logger = logger
	}
}

// WithDialer sets the [websocket.Dialer] for the [Gateway].
func WithDialer(dialer *websocket.Dialer) ConfigOpt {
	return func(config *config) {
		config.Dialer = dialer
	}
}

// WithLargeThreshold sets the large_threshold sent when identifying: a value between 50 and 250, the total number of
// members where the gateway will stop sending offline members in the guild member list.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-structure
func WithLargeThreshold(largeThreshold int) ConfigOpt {
	return func(config *config) {
		config.LargeThreshold = largeThreshold
	}
}

// WithIntents adds the given [Intents] to the [Intents] of the [Gateway].
//
// See: https://discord.com/developers/docs/events/gateway#gateway-intents
func WithIntents(intents ...Intents) ConfigOpt {
	return func(config *config) {
		config.Intents = config.Intents.Add(intents...)
	}
}

// WithCompression sets the compression mechanism ([CompressionType]) to use.
//
// See: https://discord.com/developers/docs/events/gateway#encoding-and-compression
func WithCompression(compression CompressionType) ConfigOpt {
	return func(config *config) {
		config.Compression = compression
	}
}

// WithURL sets the Gateway URL for the [Gateway].
func WithURL(url string) ConfigOpt {
	return func(config *config) {
		config.URL = url
	}
}

// WithResumeURL sets the Gateway Resume URL for the [Gateway].
func WithResumeURL(url string) ConfigOpt {
	return func(config *config) {
		config.ResumeURL = url
	}
}

// WithShardID sets the shard ID for the [Gateway].
//
// See: https://discord.com/developers/docs/events/gateway#sharding
func WithShardID(shardID int) ConfigOpt {
	return func(config *config) {
		config.ShardID = shardID
	}
}

// WithShardCount sets the shard count for the [Gateway].
//
// See: https://discord.com/developers/docs/events/gateway#sharding
func WithShardCount(shardCount int) ConfigOpt {
	return func(config *config) {
		config.ShardCount = shardCount
	}
}

// WithSessionID sets the Session ID for the [Gateway].
// If sessionID and lastSequence is present while connecting, the [Gateway] will try to resume the session.
func WithSessionID(sessionID string) ConfigOpt {
	return func(config *config) {
		config.SessionID = sessionID
	}
}

// WithSequence sets the last sequence received for the [Gateway].
// If sessionID and lastSequence is present while connecting, the [Gateway] will try to resume the session.
func WithSequence(sequence int) ConfigOpt {
	return func(config *config) {
		config.LastSequenceReceived = sequence
	}
}

// WithAutoReconnect sets whether the [Gateway] should automatically reconnect to Discord.
func WithAutoReconnect(autoReconnect bool) ConfigOpt {
	return func(config *config) {
		config.AutoReconnect = autoReconnect
	}
}

// WithEnableRawEvents enables/disables the [EventTypeRaw] event.
func WithEnableRawEvents(enableRawEventEvents bool) ConfigOpt {
	return func(config *config) {
		config.EnableRawEvents = enableRawEventEvents
	}
}

// WithEnableResumeURL enables/disables usage of resume URLs sent by Discord.
func WithEnableResumeURL(enableResumeURL bool) ConfigOpt {
	return func(config *config) {
		config.EnableResumeURL = enableResumeURL
	}
}

// WithRateLimiterFunc sets a function that returns a new [RateLimiter] for the [Gateway].
// It is called for every new connection, as each connection gets a fresh command budget.
// The [RateLimiterConfigOpt] options are only applied to the default [RateLimiter].
func WithRateLimiterFunc(rateLimiterFunc func() RateLimiter) ConfigOpt {
	return func(config *config) {
		config.RateLimiterFunc = rateLimiterFunc
	}
}

// WithRateLimiterConfigOpts lets you configure the default [RateLimiter].
func WithRateLimiterConfigOpts(opts ...RateLimiterConfigOpt) ConfigOpt {
	return func(config *config) {
		config.RateLimiterConfigOpts = append(config.RateLimiterConfigOpts, opts...)
	}
}

// WithDefaultRateLimiterConfigOpts lets you configure the default [RateLimiter] and prepend the options to the existing ones.
func WithDefaultRateLimiterConfigOpts(opts ...RateLimiterConfigOpt) ConfigOpt {
	return func(config *config) {
		config.RateLimiterConfigOpts = append(opts, config.RateLimiterConfigOpts...)
	}
}

// WithIdentifyRateLimiter sets the [IdentifyRateLimiter] for the [Gateway].
func WithIdentifyRateLimiter(identifyRateLimiter IdentifyRateLimiter) ConfigOpt {
	return func(config *config) {
		config.IdentifyRateLimiter = identifyRateLimiter
	}
}

// WithPresenceOpts sets the initial presence the bot should display, which is sent when identifying.
// The presence is built by applying the given [PresenceOpt] options to a [MessageDataPresenceUpdate].
func WithPresenceOpts(opts ...PresenceOpt) ConfigOpt {
	return func(config *config) {
		presenceUpdate := &MessageDataPresenceUpdate{}
		for _, opt := range opts {
			opt(presenceUpdate)
		}
		config.Presence = presenceUpdate
	}
}

// WithOS sets the os connection property (your operating system) sent when identifying.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-connection-properties
func WithOS(os string) ConfigOpt {
	return func(config *config) {
		config.OS = os
	}
}

// WithBrowser sets the browser connection property (your library name) sent when identifying.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-connection-properties
func WithBrowser(browser string) ConfigOpt {
	return func(config *config) {
		config.Browser = browser
	}
}

// WithDevice sets the device connection property (your library name) sent when identifying.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-connection-properties
func WithDevice(device string) ConfigOpt {
	return func(config *config) {
		config.Device = device
	}
}

// WithCloseHandler sets the [CloseHandlerFunc] for the [Gateway].
// The CloseHandlerFunc is called when the Gateway connection is closed and auto-reconnect is disabled or the close code can't be handled by the [Gateway] itself.
// If you are using the sharding package you should use [github.com/disgoorg/disgo/sharding.WithCloseHandler] instead.
func WithCloseHandler(closeHandler CloseHandlerFunc) ConfigOpt {
	return func(config *config) {
		config.CloseHandler = closeHandler
	}
}

// WithCapabilities adds the given [GatewayCapabilities] to the capabilities sent when identifying.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-gateway-capabilities
func WithCapabilities(capabilities ...GatewayCapabilities) ConfigOpt {
	return func(config *config) {
		config.Capabilities = config.Capabilities.Add(capabilities...)
	}
}
