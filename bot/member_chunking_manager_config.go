package bot

import (
	"log/slog"
	"time"
)

// DefaultAllMembersRequestCooldown is how long Discord makes a bot wait between two requests for all members of the same guild.
//
// See: https://discord.com/developers/docs/change-log#introducing-rate-limit-when-requesting-all-guild-members
const DefaultAllMembersRequestCooldown = 30 * time.Second

func defaultMemberChunkingManagerConfig() memberChunkingManagerConfig {
	return memberChunkingManagerConfig{
		MemberChunkingFilter: MemberChunkingFilterDefault,
		Presences:            true,
		AllMembersCooldown:   DefaultAllMembersRequestCooldown,
	}
}

type memberChunkingManagerConfig struct {
	Logger               *slog.Logger
	MemberChunkingFilter MemberChunkingFilter
	Presences            bool
	AllMembersCooldown   time.Duration
}

// MemberChunkingManagerConfigOpt is a functional option for configuring the default [MemberChunkingManager].
type MemberChunkingManagerConfigOpt func(config *memberChunkingManagerConfig)

func (c *memberChunkingManagerConfig) apply(opts []MemberChunkingManagerConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "bot_member_chunking_manager"))
	if c.MemberChunkingFilter == nil {
		c.MemberChunkingFilter = MemberChunkingFilterDefault
	}
	if c.AllMembersCooldown < 0 {
		c.AllMembersCooldown = 0
	}
}

// WithMemberChunkingManagerLogger overrides the default [slog.Logger] of the [MemberChunkingManager].
func WithMemberChunkingManagerLogger(logger *slog.Logger) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.Logger = logger
	}
}

// WithMemberChunkingManagerFilter sets the [MemberChunkingFilter] which decides for which guilds all members are requested on a [gateway.EventGuildCreate].
// Defaults to [MemberChunkingFilterDefault].
func WithMemberChunkingManagerFilter(filter MemberChunkingFilter) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.MemberChunkingFilter = filter
	}
}

// WithMemberChunkingManagerPresences sets whether the members' presences are requested as well when all members of a guild are requested on a [gateway.EventGuildCreate].
// They are only requested if the shard has the [gateway.IntentGuildPresences]. Defaults to true.
// It does not affect the Request methods of the [MemberChunkingManager], which have their own presences parameter.
func WithMemberChunkingManagerPresences(presences bool) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.Presences = presences
	}
}

// WithAllMembersRequestCooldown sets how long the queue waits between two requests for all members of the same guild.
// One second is added to it to make up for differences in network latency.
// 0 disables the wait, and only a [gateway.EventRateLimited] from Discord delays the next request.
func WithAllMembersRequestCooldown(cooldown time.Duration) MemberChunkingManagerConfigOpt {
	return func(config *memberChunkingManagerConfig) {
		config.AllMembersCooldown = cooldown
	}
}
