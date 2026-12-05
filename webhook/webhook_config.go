package webhook

import (
	"log/slog"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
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
	Logger                 *slog.Logger
	RestClient             rest.Client
	RestClientConfigOpts   []rest.ClientConfigOpt
	Webhooks               rest.Webhooks
	DefaultAllowedMentions discord.AllowedMentions
}

// ConfigOpt is used to provide optional parameters to the webhook [Client].
type ConfigOpt func(config *config)

func (c *config) apply(opts []ConfigOpt) {
	for _, opt := range opts {
		opt(c)
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	c.Logger = c.Logger.With(slog.String("name", "webhook"))
	if c.RestClient == nil {
		c.RestClient = rest.NewClient("", append([]rest.ClientConfigOpt{rest.WithLogger(c.Logger)}, c.RestClientConfigOpts...)...)
	}
	if c.Webhooks == nil {
		c.Webhooks = rest.NewWebhooks(c.RestClient, c.DefaultAllowedMentions)
	}
}

// WithLogger sets the [slog.Logger] for the webhook [Client].
func WithLogger(logger *slog.Logger) ConfigOpt {
	return func(config *config) {
		config.Logger = logger
	}
}

// WithRestClient sets the [rest.Client] for the webhook [Client].
func WithRestClient(restClient rest.Client) ConfigOpt {
	return func(config *config) {
		config.RestClient = restClient
	}
}

// WithRestClientConfigOpts sets the [rest.ClientConfigOpt] options for the webhook [Client].
func WithRestClientConfigOpts(opts ...rest.ClientConfigOpt) ConfigOpt {
	return func(config *config) {
		config.RestClientConfigOpts = append(config.RestClientConfigOpts, opts...)
	}
}

// WithWebhooks sets the [rest.Webhooks] service for the webhook [Client].
func WithWebhooks(webhooks rest.Webhooks) ConfigOpt {
	return func(config *config) {
		config.Webhooks = webhooks
	}
}

// WithDefaultAllowedMentions sets the default [discord.AllowedMentions] for the webhook [Client].
func WithDefaultAllowedMentions(allowedMentions discord.AllowedMentions) ConfigOpt {
	return func(config *config) {
		config.DefaultAllowedMentions = allowedMentions
	}
}
