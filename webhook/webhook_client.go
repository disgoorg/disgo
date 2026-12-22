package webhook

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

// ErrInvalidWebhookURL is returned by [NewWithURL] when the given webhook URL is not in the expected format.
var ErrInvalidWebhookURL = errors.New("invalid webhook URL")

// New creates a new [Client] with the given ID, Token and [ConfigOpt] options.
func New(id snowflake.ID, token string, opts ...ConfigOpt) *Client {
	cfg := defaultConfig()
	cfg.apply(opts)

	return &Client{
		ID:         id,
		Token:      token,
		Rest:       cfg.Webhooks,
		RestClient: cfg.RestClient,
		logger:     cfg.Logger,
	}
}

// NewWithURL creates a new [Client] by parsing the given webhookURL for the ID and Token.
func NewWithURL(webhookURL string, opts ...ConfigOpt) (*Client, error) {
	u, err := url.Parse(webhookURL)
	if err != nil {
		return nil, fmt.Errorf("invalid webhook URL: %w", err)
	}

	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	if len(parts) != 4 {
		return nil, ErrInvalidWebhookURL
	}

	token := parts[3]
	id, err := snowflake.Parse(parts[2])
	if err != nil {
		return nil, err
	}

	return New(id, token, opts...), nil
}

// Client is a high level client for interacting with a single Discord webhook using its ID and token.
//
// See: https://discord.com/developers/docs/resources/webhook
type Client struct {
	// ID is the ID of the webhook.
	ID snowflake.ID
	// Token is the secure token of the webhook.
	Token string
	// Rest is the [rest.Webhooks] used to make requests.
	Rest rest.Webhooks
	// RestClient is the [rest.Client] used to make requests.
	RestClient rest.Client
	logger     *slog.Logger
}

// URL returns the URL of the webhook.
func (c *Client) URL() string {
	return discord.WebhookURL(c.ID, c.Token)
}

// Close closes the underlying [rest.Client].
func (c *Client) Close(ctx context.Context) {
	c.RestClient.Close(ctx)
}

// GetWebhook returns the [discord.IncomingWebhook]. This call does not require authentication and returns no user in the webhook object.
//
// See: https://discord.com/developers/docs/resources/webhook#get-webhook-with-token
func (c *Client) GetWebhook(opts ...rest.RequestOpt) (*discord.IncomingWebhook, error) {
	webhook, err := c.Rest.GetWebhookWithToken(c.ID, c.Token, opts...)
	if incomingWebhook, ok := webhook.(discord.IncomingWebhook); ok && err == nil {
		return &incomingWebhook, nil
	}
	return nil, err
}

// UpdateWebhook modifies the webhook with the given [discord.WebhookUpdateWithToken] and returns the updated [discord.IncomingWebhook].
// This call does not require authentication, does not accept a channel_id parameter in the body, and does not return a user in the webhook object.
//
// See: https://discord.com/developers/docs/resources/webhook#modify-webhook-with-token
func (c *Client) UpdateWebhook(webhookUpdate discord.WebhookUpdateWithToken, opts ...rest.RequestOpt) (*discord.IncomingWebhook, error) {
	webhook, err := c.Rest.UpdateWebhookWithToken(c.ID, c.Token, webhookUpdate, opts...)
	if incomingWebhook, ok := webhook.(discord.IncomingWebhook); ok && err == nil {
		return &incomingWebhook, nil
	}
	return nil, err
}

// DeleteWebhook deletes the webhook permanently. This call does not require authentication.
//
// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-with-token
func (c *Client) DeleteWebhook(opts ...rest.RequestOpt) error {
	return c.Rest.DeleteWebhookWithToken(c.ID, c.Token, opts...)
}

// GetMessage returns a previously-sent webhook [discord.Message] from the same token.
//
// See: https://discord.com/developers/docs/resources/webhook#get-webhook-message
func (c *Client) GetMessage(messageID snowflake.ID, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.Rest.GetWebhookMessage(c.ID, c.Token, messageID, opts...)
}

// CreateMessage executes the webhook with the given [discord.WebhookMessageCreate] and returns the created [discord.Message].
// Discord returns a message or 204 No Content depending on [rest.CreateWebhookMessageParams.Wait]. If [rest.CreateWebhookMessageParams.ThreadID] is set, the message is sent in that thread.
//
// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
func (c *Client) CreateMessage(messageCreate discord.WebhookMessageCreate, params rest.CreateWebhookMessageParams, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.Rest.CreateWebhookMessage(c.ID, c.Token, messageCreate, params, opts...)
}

// CreateMessageInThread executes the webhook in the given thread and waits for the created [discord.Message].
//
// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
func (c *Client) CreateMessageInThread(messageCreate discord.WebhookMessageCreate, threadID snowflake.ID, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.CreateMessage(messageCreate, rest.CreateWebhookMessageParams{Wait: true, ThreadID: threadID}, opts...)
}

// CreateContent executes the webhook with the given content.
//
// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
func (c *Client) CreateContent(content string, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.CreateMessage(discord.WebhookMessageCreate{Content: content}, rest.CreateWebhookMessageParams{}, opts...)
}

// CreateEmbeds executes the webhook with the given [discord.Embed] values.
//
// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
func (c *Client) CreateEmbeds(embeds []discord.Embed, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.CreateMessage(discord.WebhookMessageCreate{Embeds: embeds}, rest.CreateWebhookMessageParams{}, opts...)
}

// UpdateMessage edits a previously-sent webhook [discord.Message] from the same token with the given [discord.WebhookMessageUpdate] and returns the updated message.
//
// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
func (c *Client) UpdateMessage(messageID snowflake.ID, messageUpdate discord.WebhookMessageUpdate, params rest.UpdateWebhookMessageParams, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.Rest.UpdateWebhookMessage(c.ID, c.Token, messageID, messageUpdate, params, opts...)
}

// UpdateMessageInThread edits a previously-sent webhook [discord.Message] in the given thread and returns the updated message.
//
// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
func (c *Client) UpdateMessageInThread(messageID snowflake.ID, messageUpdate discord.WebhookMessageUpdate, threadID snowflake.ID, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.Rest.UpdateWebhookMessage(c.ID, c.Token, messageID, messageUpdate, rest.UpdateWebhookMessageParams{ThreadID: threadID}, opts...)
}

// UpdateContent edits the content of a previously-sent webhook message.
//
// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
func (c *Client) UpdateContent(messageID snowflake.ID, content string, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.UpdateMessage(messageID, discord.WebhookMessageUpdate{Content: &content}, rest.UpdateWebhookMessageParams{}, opts...)
}

// UpdateEmbeds edits the [discord.Embed] values of a previously-sent webhook message.
//
// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
func (c *Client) UpdateEmbeds(messageID snowflake.ID, embeds []discord.Embed, opts ...rest.RequestOpt) (*discord.Message, error) {
	return c.UpdateMessage(messageID, discord.WebhookMessageUpdate{Embeds: omit.New(embeds)}, rest.UpdateWebhookMessageParams{}, opts...)
}

// DeleteMessage deletes a message that was created by the webhook.
//
// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-message
func (c *Client) DeleteMessage(messageID snowflake.ID, opts ...rest.RequestOpt) error {
	return c.DeleteMessageInThread(messageID, 0, opts...)
}

// DeleteMessageInThread deletes a message that was created by the webhook in the given thread.
//
// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-message
func (c *Client) DeleteMessageInThread(messageID snowflake.ID, threadID snowflake.ID, opts ...rest.RequestOpt) error {
	return c.Rest.DeleteWebhookMessage(c.ID, c.Token, messageID, threadID, opts...)
}
