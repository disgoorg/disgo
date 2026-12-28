package handler

import (
	"context"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
)

// InteractionEvent allows to handle all types of interactions by wrapping [events.InteractionCreate].
type InteractionEvent struct {
	*events.InteractionCreate
	// Pattern is the matched route pattern (e.g. "/foo/{bar}/baz"), or empty if no route matched.
	Pattern string
	// Vars contains the path variables parsed from the route pattern.
	Vars map[string]string
	// Ctx is the [context.Context] used for the handler execution and for interaction response and follow-up REST calls.
	Ctx context.Context
}

// CreateMessage responds to the interaction with a new message ([discord.MessageCreate]).
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) CreateMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeCreateMessage, messageCreate, opts...)
}

// DeferCreateMessage acknowledges the interaction to edit a response later; the user sees a loading state.
// If ephemeral is true, the response will be ephemeral.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) DeferCreateMessage(ephemeral bool, opts ...rest.RequestOpt) error {
	var data discord.InteractionResponseData
	if ephemeral {
		data = discord.MessageCreate{Flags: discord.MessageFlagEphemeral}
	}
	return e.Respond(discord.InteractionResponseTypeDeferredCreateMessage, data, opts...)
}

// UpdateMessage responds to a component interaction with a [discord.MessageUpdate] by editing the message the component was attached to.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) UpdateMessage(messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeUpdateMessage, messageUpdate, opts...)
}

// DeferUpdateMessage acknowledges a component interaction to edit the original message later; the user does not see a loading state.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) DeferUpdateMessage(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeDeferredUpdateMessage, nil, opts...)
}

// LaunchActivity responds to the interaction by launching the Activity associated with the app.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) LaunchActivity(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeLaunchActivity, nil, opts...)
}

// Modal responds to the interaction with a popup modal ([discord.ModalCreate]).
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) Modal(modalCreate discord.ModalCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeModal, modalCreate, opts...)
}

// AutocompleteResult responds to an autocomplete interaction with suggested choices ([discord.AutocompleteChoice]).
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
func (e *InteractionEvent) AutocompleteResult(choices []discord.AutocompleteChoice, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAutocompleteResult, discord.AutocompleteResult{Choices: choices}, opts...)
}

// GetInteractionResponse returns the initial interaction response.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-original-interaction-response
func (e *InteractionEvent) GetInteractionResponse(opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.GetInteractionResponse(e.ApplicationID(), e.Token(), append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// UpdateInteractionResponse edits the initial interaction response.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-original-interaction-response
func (e *InteractionEvent) UpdateInteractionResponse(messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.UpdateInteractionResponse(e.ApplicationID(), e.Token(), messageUpdate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// DeleteInteractionResponse deletes the initial interaction response.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-original-interaction-response
func (e *InteractionEvent) DeleteInteractionResponse(opts ...rest.RequestOpt) error {
	return e.Client().Rest.DeleteInteractionResponse(e.ApplicationID(), e.Token(), append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// GetFollowupMessage returns a followup message for the interaction.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-followup-message
func (e *InteractionEvent) GetFollowupMessage(messageID snowflake.ID, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.GetFollowupMessage(e.ApplicationID(), e.Token(), messageID, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// CreateFollowupMessage creates a followup message for the interaction.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-followup-message
func (e *InteractionEvent) CreateFollowupMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.CreateFollowupMessage(e.ApplicationID(), e.Token(), messageCreate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// UpdateFollowupMessage edits a followup message for the interaction.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-followup-message
func (e *InteractionEvent) UpdateFollowupMessage(messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.UpdateFollowupMessage(e.ApplicationID(), e.Token(), messageID, messageUpdate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// DeleteFollowupMessage deletes a followup message for the interaction.
// The event's [InteractionEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-followup-message
func (e *InteractionEvent) DeleteFollowupMessage(messageID snowflake.ID, opts ...rest.RequestOpt) error {
	return e.Client().Rest.DeleteFollowupMessage(e.ApplicationID(), e.Token(), messageID, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}
