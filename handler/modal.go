package handler

import (
	"context"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
)

// ModalEvent allows to handle modal interactions by wrapping [events.ModalSubmitInteractionCreate].
type ModalEvent struct {
	*events.ModalSubmitInteractionCreate
	// Pattern is the matched route pattern (e.g. "/foo/{bar}/baz").
	Pattern string
	// Vars contains the path variables parsed from the route pattern.
	Vars map[string]string
	// Ctx is the [context.Context] used for the handler execution and for interaction response and follow-up REST calls.
	Ctx context.Context
}

// GetInteractionResponse returns the initial interaction response.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-original-interaction-response
func (e *ModalEvent) GetInteractionResponse(opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.GetInteractionResponse(e.ApplicationID(), e.Token(), append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// UpdateInteractionResponse edits the initial interaction response.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-original-interaction-response
func (e *ModalEvent) UpdateInteractionResponse(messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.UpdateInteractionResponse(e.ApplicationID(), e.Token(), messageUpdate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// DeleteInteractionResponse deletes the initial interaction response.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-original-interaction-response
func (e *ModalEvent) DeleteInteractionResponse(opts ...rest.RequestOpt) error {
	return e.Client().Rest.DeleteInteractionResponse(e.ApplicationID(), e.Token(), append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// GetFollowupMessage returns a followup message for the interaction.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#get-followup-message
func (e *ModalEvent) GetFollowupMessage(messageID snowflake.ID, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.GetFollowupMessage(e.ApplicationID(), e.Token(), messageID, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// CreateFollowupMessage creates a followup message for the interaction.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#create-followup-message
func (e *ModalEvent) CreateFollowupMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.CreateFollowupMessage(e.ApplicationID(), e.Token(), messageCreate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// UpdateFollowupMessage edits a followup message for the interaction.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#edit-followup-message
func (e *ModalEvent) UpdateFollowupMessage(messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) (*discord.Message, error) {
	return e.Client().Rest.UpdateFollowupMessage(e.ApplicationID(), e.Token(), messageID, messageUpdate, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}

// DeleteFollowupMessage deletes a followup message for the interaction.
// The event's [ModalEvent.Ctx] is used for the request.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#delete-followup-message
func (e *ModalEvent) DeleteFollowupMessage(messageID snowflake.ID, opts ...rest.RequestOpt) error {
	return e.Client().Rest.DeleteFollowupMessage(e.ApplicationID(), e.Token(), messageID, append([]rest.RequestOpt{rest.WithCtx(e.Ctx)}, opts...)...)
}
