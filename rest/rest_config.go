package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

func defaultConfig() config {
	return config{
		DefaultAllowedMentions: discord.AllowedMentions{
			Parse:       []discord.AllowedMentionType{discord.AllowedMentionTypeUsers, discord.AllowedMentionTypeRoles, discord.AllowedMentionTypeEveryone},
			Roles:       []snowflake.ID{},
			Users:       []snowflake.ID{},
			RepliedUser: true,
		},
	}
}

type config struct {
	DefaultAllowedMentions discord.AllowedMentions
}

// ConfigOpt can be used to supply optional parameters to [New].
type ConfigOpt func(config *config)

func (c *config) apply(opts []ConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
}

// WithDefaultAllowedMentions sets the [discord.AllowedMentions] which [Channels], [Interactions] and [Webhooks] apply to created or updated messages that do not set their own.
func WithDefaultAllowedMentions(mentions discord.AllowedMentions) ConfigOpt {
	return func(config *config) {
		config.DefaultAllowedMentions = mentions
	}
}
