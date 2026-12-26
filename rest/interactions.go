package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Interactions = (*interactionImpl)(nil)

// NewInteractions returns a new [Interactions] which uses the given [Client] to make requests.
// defaultAllowedMentions are applied to created or updated messages which do not set their own [discord.AllowedMentions].
func NewInteractions(client Client, defaultAllowedMentions discord.AllowedMentions) Interactions {
	return &interactionImpl{client: client, defaultAllowedMentions: defaultAllowedMentions}
}

// Interactions provides access to Discord's interaction response and followup message endpoints.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding
type Interactions interface {
	// GetInteractionResponse returns the initial [discord.Interaction] response. Functions the same as [Webhooks.GetWebhookMessage].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-original-interaction-response
	GetInteractionResponse(applicationID snowflake.ID, interactionToken string, opts ...RequestOpt) (*discord.Message, error)
	// CreateInteractionResponse creates a [discord.InteractionResponse] to a [discord.Interaction] without returning the interaction callback response.
	// If you need the interaction callback response, use [Interactions.CreateInteractionResponseWithCallback].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-interaction-response
	CreateInteractionResponse(interactionID snowflake.ID, interactionToken string, interactionResponse discord.InteractionResponse, opts ...RequestOpt) error
	// CreateInteractionResponseWithCallback creates a [discord.InteractionResponse] to a [discord.Interaction] with with_response set to true,
	// which returns the [discord.InteractionCallbackResponse].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-interaction-response
	CreateInteractionResponseWithCallback(interactionID snowflake.ID, interactionToken string, interactionResponse discord.InteractionResponse, opts ...RequestOpt) (*discord.InteractionCallbackResponse, error)
	// UpdateInteractionResponse edits the initial [discord.Interaction] response. Functions the same as [Webhooks.UpdateWebhookMessage].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-original-interaction-response
	UpdateInteractionResponse(applicationID snowflake.ID, interactionToken string, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (*discord.Message, error)
	// DeleteInteractionResponse deletes the initial [discord.Interaction] response. Returns 204 No Content on success.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-original-interaction-response
	DeleteInteractionResponse(applicationID snowflake.ID, interactionToken string, opts ...RequestOpt) error

	// GetFollowupMessage returns a followup [discord.Message] for a [discord.Interaction]. Functions the same as [Webhooks.GetWebhookMessage].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-followup-message
	GetFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, opts ...RequestOpt) (*discord.Message, error)
	// CreateFollowupMessage creates a followup [discord.Message] for a [discord.Interaction]. Functions the same as [Webhooks.CreateWebhookMessage], but wait is always true.
	// The thread_id, avatar_url, and username parameters are not supported when using this endpoint for interaction followups.
	// You can use the EPHEMERAL message flag ([discord.MessageFlagEphemeral]) to send a message that only the user can see.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-followup-message
	CreateFollowupMessage(applicationID snowflake.ID, interactionToken string, messageCreate discord.MessageCreate, opts ...RequestOpt) (*discord.Message, error)
	// UpdateFollowupMessage edits a followup [discord.Message] for a [discord.Interaction]. Functions the same as [Webhooks.UpdateWebhookMessage].
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-followup-message
	UpdateFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (*discord.Message, error)
	// DeleteFollowupMessage deletes a followup [discord.Message] for a [discord.Interaction]. Returns 204 No Content on success.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-followup-message
	DeleteFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, opts ...RequestOpt) error
}

type interactionImpl struct {
	client                 Client
	defaultAllowedMentions discord.AllowedMentions
}

func (s *interactionImpl) GetInteractionResponse(interactionID snowflake.ID, interactionToken string, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(GetInteractionResponse.Compile(nil, interactionID, interactionToken), nil, &message, opts...)
	return
}

// CreateInteractionResponse responds to the [discord.Interaction] without returning the callback.
// If you need the callback, use [Interactions.CreateInteractionResponseWithCallback].
func (s *interactionImpl) CreateInteractionResponse(interactionID snowflake.ID, interactionToken string, interactionResponse discord.InteractionResponse, opts ...RequestOpt) error {
	s.applyDefaultAllowedMentions(&interactionResponse)

	body, err := interactionResponse.ToBody()
	if err != nil {
		return err
	}

	return s.client.Do(CreateInteractionResponse.Compile(nil, interactionID, interactionToken), body, nil, opts...)
}

func (s *interactionImpl) CreateInteractionResponseWithCallback(interactionID snowflake.ID, interactionToken string, interactionResponse discord.InteractionResponse, opts ...RequestOpt) (callback *discord.InteractionCallbackResponse, err error) {
	s.applyDefaultAllowedMentions(&interactionResponse)

	body, err := interactionResponse.ToBody()
	if err != nil {
		return nil, err
	}
	values := discord.QueryValues{
		"with_response": true,
	}
	err = s.client.Do(CreateInteractionResponse.Compile(values, interactionID, interactionToken), body, &callback, opts...)
	return
}

func (s *interactionImpl) UpdateInteractionResponse(applicationID snowflake.ID, interactionToken string, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (message *discord.Message, err error) {
	if shouldApplyUpdateAllowedMentions(messageUpdate) {
		messageUpdate.AllowedMentions = &s.defaultAllowedMentions
	}

	body, err := messageUpdate.ToBody()
	if err != nil {
		return
	}

	err = s.client.Do(UpdateInteractionResponse.Compile(nil, applicationID, interactionToken), body, &message, opts...)
	return
}

func (s *interactionImpl) DeleteInteractionResponse(applicationID snowflake.ID, interactionToken string, opts ...RequestOpt) error {
	return s.client.Do(DeleteInteractionResponse.Compile(nil, applicationID, interactionToken), nil, nil, opts...)
}

func (s *interactionImpl) GetFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(GetFollowupMessage.Compile(nil, applicationID, interactionToken, messageID), nil, &message, opts...)
	return
}

func (s *interactionImpl) CreateFollowupMessage(applicationID snowflake.ID, interactionToken string, messageCreate discord.MessageCreate, opts ...RequestOpt) (message *discord.Message, err error) {
	if messageCreate.AllowedMentions == nil {
		messageCreate.AllowedMentions = &s.defaultAllowedMentions
	}

	body, err := messageCreate.ToBody()
	if err != nil {
		return
	}

	err = s.client.Do(CreateFollowupMessage.Compile(nil, applicationID, interactionToken), body, &message, opts...)
	return
}

func (s *interactionImpl) UpdateFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (message *discord.Message, err error) {
	if shouldApplyUpdateAllowedMentions(messageUpdate) {
		messageUpdate.AllowedMentions = &s.defaultAllowedMentions
	}

	body, err := messageUpdate.ToBody()
	if err != nil {
		return
	}

	err = s.client.Do(UpdateFollowupMessage.Compile(nil, applicationID, interactionToken, messageID), body, &message, opts...)
	return
}

func (s *interactionImpl) DeleteFollowupMessage(applicationID snowflake.ID, interactionToken string, messageID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteFollowupMessage.Compile(nil, applicationID, interactionToken, messageID), nil, nil, opts...)
}

// applyDefaultAllowedMentions injects the default [discord.AllowedMentions] into the response Data when it's a
// [discord.MessageCreate] / [discord.MessageUpdate] (passed by value or pointer) without one set. The handler & events
// packages forward these as values through Respond, while direct rest callers may pass a pointer — both
// shapes are handled. For MessageUpdate the default is only applied when there is content to mention
// against (non-nil Content or the [discord.MessageFlagIsComponentsV2] flag set), matching UpdateInteractionResponse's behavior.
func (s *interactionImpl) applyDefaultAllowedMentions(response *discord.InteractionResponse) {
	switch d := response.Data.(type) {
	case discord.MessageCreate:
		if d.AllowedMentions == nil {
			d.AllowedMentions = &s.defaultAllowedMentions
			response.Data = d
		}
	case *discord.MessageCreate:
		if d != nil && d.AllowedMentions == nil {
			d.AllowedMentions = &s.defaultAllowedMentions
		}
	case discord.MessageUpdate:
		if shouldApplyUpdateAllowedMentions(d) {
			d.AllowedMentions = &s.defaultAllowedMentions
			response.Data = d
		}
	case *discord.MessageUpdate:
		if d != nil && shouldApplyUpdateAllowedMentions(*d) {
			d.AllowedMentions = &s.defaultAllowedMentions
		}
	}
}

func shouldApplyUpdateAllowedMentions(m discord.MessageUpdate) bool {
	return m.AllowedMentions == nil && (!m.Content.IsZero() || (m.Flags != nil && m.Flags.Has(discord.MessageFlagIsComponentsV2)))
}
