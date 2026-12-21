package bot

import (
	"log/slog"
	"time"
)

const (
	// DefaultMemberChunkingSendInterval is the default minimum time between two Request Guild Members ([gateway.OpcodeRequestGuildMembers]) sends on one shard.
	// It keeps the requests under the gateway's limit of 120 commands per minute, so they never sleep in the gateway's rate limiter.
	DefaultMemberChunkingSendInterval = 600 * time.Millisecond

	// DefaultAllMembersRequestCooldown is how long Discord makes a bot wait between two requests for all members of the same guild.
	//
	// See: https://discord.com/developers/docs/change-log#introducing-rate-limit-when-requesting-all-guild-members
	DefaultAllMembersRequestCooldown = 30 * time.Second

	// DefaultMemberChunkingNotReadyRetryDelay is how long the queue waits before sending again when the shard is not ready.
	DefaultMemberChunkingNotReadyRetryDelay = time.Second
)

func defaultMemberChunkingManagerConfig() memberChunkingManagerConfig {
	return memberChunkingManagerConfig{
		SendInterval:       DefaultMemberChunkingSendInterval,
		AllMembersCooldown: DefaultAllMembersRequestCooldown,
		NotReadyRetryDelay: DefaultMemberChunkingNotReadyRetryDelay,
	}
}

type memberChunkingManagerConfig struct {
	SendInterval       time.Duration
	AllMembersCooldown time.Duration
	NotReadyRetryDelay time.Duration
}

// MemberChunkingManagerConfigOpt is a functional option for configuring the default [MemberChunkingManager].
type MemberChunkingManagerConfigOpt func(config *memberChunkingManagerConfig)

func (c *memberChunkingManagerConfig) apply(opts []MemberChunkingManagerConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.SendInterval < 0 {
		c.SendInterval = 0
	}
	if c.AllMembersCooldown < 0 {
		c.AllMembersCooldown = 0
	}
	if c.NotReadyRetryDelay <= 0 {
		c.NotReadyRetryDelay = DefaultMemberChunkingNotReadyRetryDelay
	}
}

// WithMemberChunkingSendInterval sets the minimum time between two Request Guild Members sends on one shard.
// 0 sends as fast as the gateway's rate limiter allows.
func WithMemberChunkingSendInterval(interval time.Duration) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.SendInterval = interval
	}
}

// WithAllMembersRequestCooldown sets how long the queue waits between two requests for all members of the same guild.
// 0 disables the wait, and only a [gateway.EventRateLimited] from Discord delays the next request.
func WithAllMembersRequestCooldown(cooldown time.Duration) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.AllMembersCooldown = cooldown
	}
}

// WithMemberChunkingNotReadyRetryDelay sets how long the queue waits before sending again when the shard is not ready.
func WithMemberChunkingNotReadyRetryDelay(delay time.Duration) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.NotReadyRetryDelay = delay
	}
}

func memberChunkingLogger(logger *slog.Logger) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}
	return logger.With(slog.String("name", "bot_member_chunking_manager"))
}
