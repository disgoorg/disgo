package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Webhooks = (*webhookImpl)(nil)

// NewWebhooks returns a new [Webhooks] which uses the given [Client] to make requests.
// defaultAllowedMentions are applied to created or updated messages which do not set their own [discord.AllowedMentions].
func NewWebhooks(client Client, defaultAllowedMentions discord.AllowedMentions) Webhooks {
	return &webhookImpl{client: client, defaultAllowedMentions: defaultAllowedMentions}
}

// Webhooks provides access to Discord's webhook endpoints.
//
// See: https://discord.com/developers/docs/resources/webhook
type Webhooks interface {
	// GetWebhook returns the [discord.Webhook] for the given id.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook
	GetWebhook(webhookID snowflake.ID, opts ...RequestOpt) (discord.Webhook, error)
	// UpdateWebhook modifies a webhook. Requires the [discord.PermissionManageWebhooks] permission. Returns the updated [discord.Webhook] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeWebhooksUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/webhook#modify-webhook
	UpdateWebhook(webhookID snowflake.ID, webhookUpdate discord.WebhookUpdate, opts ...RequestOpt) (discord.Webhook, error)
	// DeleteWebhook deletes a webhook permanently. Requires the [discord.PermissionManageWebhooks] permission. Returns a 204 No Content response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeWebhooksUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook
	DeleteWebhook(webhookID snowflake.ID, opts ...RequestOpt) error

	// GetWebhookWithToken is the same as [Webhooks.GetWebhook], except this call does not require authentication and returns no [discord.User] in the [discord.Webhook].
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook-with-token
	GetWebhookWithToken(webhookID snowflake.ID, webhookToken string, opts ...RequestOpt) (discord.Webhook, error)
	// UpdateWebhookWithToken is the same as [Webhooks.UpdateWebhook], except this call does not require authentication,
	// does not accept a channel_id parameter in the body, and does not return a [discord.User] in the [discord.Webhook].
	//
	// See: https://discord.com/developers/docs/resources/webhook#modify-webhook-with-token
	UpdateWebhookWithToken(webhookID snowflake.ID, webhookToken string, webhookUpdate discord.WebhookUpdateWithToken, opts ...RequestOpt) (discord.Webhook, error)
	// DeleteWebhookWithToken is the same as [Webhooks.DeleteWebhook], except this call does not require authentication.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-with-token
	DeleteWebhookWithToken(webhookID snowflake.ID, webhookToken string, opts ...RequestOpt) error

	// GetWebhookMessage returns a previously-sent webhook message from the same token. Returns a [discord.Message] on success.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-webhook-message
	GetWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, opts ...RequestOpt) (*discord.Message, error)
	// CreateWebhookMessage executes the webhook. Returns a [discord.Message] or 204 No Content depending on the wait query parameter.
	// The returned message is nil unless params.Wait ([CreateWebhookMessageParams.Wait]) is true.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-webhook
	CreateWebhookMessage(webhookID snowflake.ID, webhookToken string, messageCreate discord.WebhookMessageCreate, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error)
	// CreateWebhookMessageSlack executes the webhook with a Slack compatible [discord.Payload].
	// Discord does not support Slack's channel, icon_emoji, mrkdwn, or mrkdwn_in properties.
	// The returned [discord.Message] is nil unless params.Wait ([CreateWebhookMessageParams.Wait]) is true.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-slack-compatible-webhook
	CreateWebhookMessageSlack(webhookID snowflake.ID, webhookToken string, messageCreate discord.Payload, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error)
	// CreateWebhookMessageGitHub executes the webhook with a GitHub compatible [discord.Payload].
	// The returned [discord.Message] is nil unless params.Wait ([CreateWebhookMessageParams.Wait]) is true.
	//
	// See: https://discord.com/developers/docs/resources/webhook#execute-github-compatible-webhook
	CreateWebhookMessageGitHub(webhookID snowflake.ID, webhookToken string, messageCreate discord.Payload, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error)
	// UpdateWebhookMessage edits a previously-sent webhook message from the same token. Returns a [discord.Message] on success.
	//
	// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message
	UpdateWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, messageUpdate discord.WebhookMessageUpdate, params UpdateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error)
	// DeleteWebhookMessage deletes a message that was created by the webhook. Returns a 204 No Content response on success.
	//
	// threadID is the id of the thread the message is in, a zero value omits the param.
	//
	// See: https://discord.com/developers/docs/resources/webhook#delete-webhook-message
	DeleteWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, threadID snowflake.ID, opts ...RequestOpt) error
}

// CreateWebhookMessageParams holds query parameters for [Webhooks.CreateWebhookMessage], [Webhooks.CreateWebhookMessageSlack] and [Webhooks.CreateWebhookMessageGitHub].
//
// See: https://discord.com/developers/docs/resources/webhook#execute-webhook-query-string-params
type CreateWebhookMessageParams struct {
	// Wait waits for server confirmation of message send before response, and returns the created message body.
	// When false a message that is not saved does not return an error.
	Wait bool
	// ThreadID sends the message to the specified thread within a webhook's channel. The thread will automatically be unarchived.
	ThreadID snowflake.ID
	// WithComponents is whether to respect the components field of the request.
	// When enabled, allows application-owned webhooks to use all components and non-owned webhooks to use non-interactive components.
	WithComponents bool
}

// ToQueryValues implements [QueryParams].
func (p CreateWebhookMessageParams) ToQueryValues() discord.QueryValues {
	queryValues := discord.QueryValues{}
	if p.Wait {
		queryValues["wait"] = true
	}
	if p.ThreadID != 0 {
		queryValues["thread_id"] = p.ThreadID
	}
	if p.WithComponents {
		queryValues["with_components"] = true
	}
	return queryValues
}

// UpdateWebhookMessageParams holds query parameters for [Webhooks.UpdateWebhookMessage].
//
// See: https://discord.com/developers/docs/resources/webhook#edit-webhook-message-query-string-params
type UpdateWebhookMessageParams struct {
	// ThreadID is the id of the thread the message is in.
	ThreadID snowflake.ID
	// WithComponents is whether to respect the components field of the request.
	// When enabled, allows application-owned webhooks to use all components and non-owned webhooks to use non-interactive components.
	WithComponents bool
}

// ToQueryValues implements [QueryParams].
func (p UpdateWebhookMessageParams) ToQueryValues() discord.QueryValues {
	queryValues := discord.QueryValues{}
	if p.ThreadID != 0 {
		queryValues["thread_id"] = p.ThreadID
	}
	if p.WithComponents {
		queryValues["with_components"] = true
	}
	return queryValues
}

type webhookImpl struct {
	client                 Client
	defaultAllowedMentions discord.AllowedMentions
}

func (s *webhookImpl) GetWebhook(webhookID snowflake.ID, opts ...RequestOpt) (webhook discord.Webhook, err error) {
	var unmarshalWebhook discord.UnmarshalWebhook
	err = s.client.Do(GetWebhook.Compile(nil, webhookID), nil, &unmarshalWebhook, opts...)
	if err == nil {
		webhook = unmarshalWebhook.Webhook
	}
	return
}

func (s *webhookImpl) UpdateWebhook(webhookID snowflake.ID, webhookUpdate discord.WebhookUpdate, opts ...RequestOpt) (webhook discord.Webhook, err error) {
	var unmarshalWebhook discord.UnmarshalWebhook
	err = s.client.Do(UpdateWebhook.Compile(nil, webhookID), webhookUpdate, &unmarshalWebhook, opts...)
	if err == nil {
		webhook = unmarshalWebhook.Webhook
	}
	return
}

func (s *webhookImpl) DeleteWebhook(webhookID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteWebhook.Compile(nil, webhookID), nil, nil, opts...)
}

func (s *webhookImpl) GetWebhookWithToken(webhookID snowflake.ID, webhookToken string, opts ...RequestOpt) (webhook discord.Webhook, err error) {
	var unmarshalWebhook discord.UnmarshalWebhook
	err = s.client.Do(GetWebhookWithToken.Compile(nil, webhookID, webhookToken), nil, &unmarshalWebhook, opts...)
	if err == nil {
		webhook = unmarshalWebhook.Webhook
	}
	return
}

func (s *webhookImpl) UpdateWebhookWithToken(webhookID snowflake.ID, webhookToken string, webhookUpdate discord.WebhookUpdateWithToken, opts ...RequestOpt) (webhook discord.Webhook, err error) {
	var unmarshalWebhook discord.UnmarshalWebhook
	err = s.client.Do(UpdateWebhookWithToken.Compile(nil, webhookID, webhookToken), webhookUpdate, &unmarshalWebhook, opts...)
	if err == nil {
		webhook = unmarshalWebhook.Webhook
	}
	return
}

func (s *webhookImpl) DeleteWebhookWithToken(webhookID snowflake.ID, webhookToken string, opts ...RequestOpt) error {
	return s.client.Do(DeleteWebhookWithToken.Compile(nil, webhookID, webhookToken), nil, nil, opts...)
}

func (s *webhookImpl) GetWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(GetWebhookMessage.Compile(nil, webhookID, webhookToken, messageID), nil, &message, opts...)
	return
}

func (s *webhookImpl) createWebhookMessage(webhookID snowflake.ID, webhookToken string, messageCreate discord.Payload, params CreateWebhookMessageParams, endpoint *Endpoint, opts []RequestOpt) (message *discord.Message, err error) {
	compiledEndpoint := endpoint.Compile(params.ToQueryValues(), webhookID, webhookToken)

	body, err := messageCreate.ToBody()
	if err != nil {
		return
	}

	if params.Wait {
		err = s.client.Do(compiledEndpoint, body, &message, opts...)
	} else {
		err = s.client.Do(compiledEndpoint, body, nil, opts...)
	}
	return
}

func (s *webhookImpl) CreateWebhookMessage(webhookID snowflake.ID, webhookToken string, messageCreate discord.WebhookMessageCreate, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error) {
	if messageCreate.AllowedMentions == nil {
		messageCreate.AllowedMentions = &s.defaultAllowedMentions
	}

	return s.createWebhookMessage(webhookID, webhookToken, messageCreate, params, CreateWebhookMessage, opts)
}

func (s *webhookImpl) CreateWebhookMessageSlack(webhookID snowflake.ID, webhookToken string, messageCreate discord.Payload, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error) {
	return s.createWebhookMessage(webhookID, webhookToken, messageCreate, params, CreateWebhookMessageSlack, opts)
}

func (s *webhookImpl) CreateWebhookMessageGitHub(webhookID snowflake.ID, webhookToken string, messageCreate discord.Payload, params CreateWebhookMessageParams, opts ...RequestOpt) (*discord.Message, error) {
	return s.createWebhookMessage(webhookID, webhookToken, messageCreate, params, CreateWebhookMessageGitHub, opts)
}

func (s *webhookImpl) UpdateWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, messageUpdate discord.WebhookMessageUpdate, params UpdateWebhookMessageParams, opts ...RequestOpt) (message *discord.Message, err error) {
	if messageUpdate.AllowedMentions == nil && (!messageUpdate.Content.IsZero() || (messageUpdate.Flags != nil && messageUpdate.Flags.Has(discord.MessageFlagIsComponentsV2))) {
		messageUpdate.AllowedMentions = &s.defaultAllowedMentions
	}

	body, err := messageUpdate.ToBody()
	if err != nil {
		return
	}

	err = s.client.Do(UpdateWebhookMessage.Compile(params.ToQueryValues(), webhookID, webhookToken, messageID), body, &message, opts...)
	return
}

func (s *webhookImpl) DeleteWebhookMessage(webhookID snowflake.ID, webhookToken string, messageID snowflake.ID, threadID snowflake.ID, opts ...RequestOpt) error {
	params := discord.QueryValues{}
	if threadID != 0 {
		params["thread_id"] = threadID
	}
	return s.client.Do(DeleteWebhookMessage.Compile(params, webhookID, webhookToken, messageID), nil, nil, opts...)
}
