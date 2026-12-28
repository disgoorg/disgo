package events

import (
	"context"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
)

// InteractionResponderFunc is a function that can be used to respond to a [discord.Interaction].
type InteractionResponderFunc func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error

// InteractionCreate indicates that a new interaction ([discord.Interaction]) has been created, e.g. when a user uses an Application Command or
// Message Component.
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type InteractionCreate struct {
	*GenericEvent
	discord.Interaction
	// Ctx is the [context.Context] associated with the interaction event, e.g. from the inbound HTTP webhook request.
	// It is [context.Background] for Gateway interactions.
	Ctx context.Context
	// Respond is the [InteractionResponderFunc] used to respond to the interaction.
	Respond InteractionResponderFunc
}

// Guild returns the [discord.Guild] that the interaction happened in if it happened in a guild.
// If the interaction happened in a DM, it returns nil.
// This only returns cached guilds.
func (e *InteractionCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID() != nil {
		return e.Client().Caches.Guild(*e.GuildID())
	}
	return discord.CacheGuild{}, false
}

// ApplicationCommandInteractionCreate indicates that a new application command interaction ([discord.ApplicationCommandInteraction]) has been created.
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type ApplicationCommandInteractionCreate struct {
	*GenericEvent
	discord.ApplicationCommandInteraction
	// Ctx is the [context.Context] associated with the interaction event, e.g. from the inbound HTTP webhook request.
	// It is [context.Background] for Gateway interactions.
	Ctx context.Context
	// Respond is the [InteractionResponderFunc] used to respond to the interaction.
	Respond InteractionResponderFunc
}

// Guild returns the [discord.Guild] that the interaction happened in if it happened in a guild.
// If the interaction happened in a DM, it returns nil.
// This only returns cached guilds.
func (e *ApplicationCommandInteractionCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID() == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID())
}

// Acknowledge acknowledges the interaction.
//
// This is used strictly for acknowledging the HTTP interaction request from discord. This responds with 202 Accepted.
//
// When using this, your first http request must be [rest.Interactions.CreateInteractionResponse] or [rest.Interactions.CreateInteractionResponseWithCallback].
//
// This does not produce a visible loading state to the user.
// You are expected to send a new http request within 3 seconds to respond to the interaction.
// This allows you to gracefully handle errors with your sent response & access the resulting message.
//
// If you want to create a visible loading state, use [ApplicationCommandInteractionCreate.DeferCreateMessage].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback
func (e *ApplicationCommandInteractionCreate) Acknowledge(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAcknowledge, nil, opts...)
}

// CreateMessage responds to the interaction with a new message ([discord.MessageCreate]).
func (e *ApplicationCommandInteractionCreate) CreateMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeCreateMessage, messageCreate, opts...)
}

// DeferCreateMessage responds to the interaction with a "bot is thinking..." message which should be edited later.
func (e *ApplicationCommandInteractionCreate) DeferCreateMessage(ephemeral bool, opts ...rest.RequestOpt) error {
	var data discord.InteractionResponseData
	if ephemeral {
		data = discord.MessageCreate{Flags: discord.MessageFlagEphemeral}
	}
	return e.Respond(discord.InteractionResponseTypeDeferredCreateMessage, data, opts...)
}

// Modal responds to the interaction with a new modal ([discord.ModalCreate]).
func (e *ApplicationCommandInteractionCreate) Modal(modalCreate discord.ModalCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeModal, modalCreate, opts...)
}

// LaunchActivity responds to the interaction by launching activity associated with the app.
func (e *ApplicationCommandInteractionCreate) LaunchActivity(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeLaunchActivity, nil, opts...)
}

// ComponentInteractionCreate indicates that a new component interaction ([discord.ComponentInteraction]) has been created.
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type ComponentInteractionCreate struct {
	*GenericEvent
	discord.ComponentInteraction
	// Ctx is the [context.Context] associated with the interaction event, e.g. from the inbound HTTP webhook request.
	// It is [context.Background] for Gateway interactions.
	Ctx context.Context
	// Respond is the [InteractionResponderFunc] used to respond to the interaction.
	Respond InteractionResponderFunc
}

// Guild returns the [discord.Guild] that the interaction happened in if it happened in a guild.
// If the interaction happened in a DM, it returns nil.
// This only returns cached guilds.
func (e *ComponentInteractionCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID() == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID())
}

// Acknowledge acknowledges the interaction.
//
// This is used strictly for acknowledging the HTTP interaction request from discord. This responds with 202 Accepted.
//
// When using this, your first http request must be [rest.Interactions.CreateInteractionResponse] or [rest.Interactions.CreateInteractionResponseWithCallback].
//
// This does not produce a visible loading state to the user.
// You are expected to send a new http request within 3 seconds to respond to the interaction.
// This allows you to gracefully handle errors with your sent response & access the resulting message.
//
// If you want to create a visible loading state, use [ComponentInteractionCreate.DeferCreateMessage].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback
func (e *ComponentInteractionCreate) Acknowledge(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAcknowledge, nil, opts...)
}

// CreateMessage responds to the interaction with a new message ([discord.MessageCreate]).
func (e *ComponentInteractionCreate) CreateMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeCreateMessage, messageCreate, opts...)
}

// DeferCreateMessage responds to the interaction with a "bot is thinking..." message which should be edited later.
func (e *ComponentInteractionCreate) DeferCreateMessage(ephemeral bool, opts ...rest.RequestOpt) error {
	var data discord.InteractionResponseData
	if ephemeral {
		data = discord.MessageCreate{Flags: discord.MessageFlagEphemeral}
	}
	return e.Respond(discord.InteractionResponseTypeDeferredCreateMessage, data, opts...)
}

// UpdateMessage responds to the interaction with updating the message ([discord.MessageUpdate]) the component is from.
func (e *ComponentInteractionCreate) UpdateMessage(messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeUpdateMessage, messageUpdate, opts...)
}

// DeferUpdateMessage responds to the interaction with nothing.
func (e *ComponentInteractionCreate) DeferUpdateMessage(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeDeferredUpdateMessage, nil, opts...)
}

// Modal responds to the interaction with a new modal ([discord.ModalCreate]).
func (e *ComponentInteractionCreate) Modal(modalCreate discord.ModalCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeModal, modalCreate, opts...)
}

// LaunchActivity responds to the interaction by launching activity associated with the app.
func (e *ComponentInteractionCreate) LaunchActivity(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeLaunchActivity, nil, opts...)
}

// AutocompleteInteractionCreate indicates that a new autocomplete interaction ([discord.AutocompleteInteraction]) has been created.
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type AutocompleteInteractionCreate struct {
	*GenericEvent
	discord.AutocompleteInteraction
	// Ctx is the [context.Context] associated with the interaction event, e.g. from the inbound HTTP webhook request.
	// It is [context.Background] for Gateway interactions.
	Ctx context.Context
	// Respond is the [InteractionResponderFunc] used to respond to the interaction.
	Respond InteractionResponderFunc
}

// Guild returns the [discord.Guild] that the interaction happened in if it happened in a guild.
// If the interaction happened in a DM, it returns nil.
// This only returns cached guilds.
func (e *AutocompleteInteractionCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID() == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID())
}

// Acknowledge acknowledges the interaction.
//
// This is used strictly for acknowledging the HTTP interaction request from discord. This responds with 202 Accepted.
//
// When using this, your first http request must be [rest.Interactions.CreateInteractionResponse] or [rest.Interactions.CreateInteractionResponseWithCallback].
//
// This does not produce a visible loading state to the user.
// You are expected to send a new http request within 3 seconds to respond to the interaction.
// This allows you to gracefully handle errors with your sent response & access the resulting message.
//
// If you want to create a visible loading state, use DeferCreateMessage.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback
func (e *AutocompleteInteractionCreate) Acknowledge(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAcknowledge, nil, opts...)
}

// AutocompleteResult responds to the interaction with a slice of choices ([discord.AutocompleteChoice]).
func (e *AutocompleteInteractionCreate) AutocompleteResult(choices []discord.AutocompleteChoice, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAutocompleteResult, discord.AutocompleteResult{Choices: choices}, opts...)
}

// ModalSubmitInteractionCreate indicates that a new modal submit interaction ([discord.ModalSubmitInteraction]) has been created.
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type ModalSubmitInteractionCreate struct {
	*GenericEvent
	discord.ModalSubmitInteraction
	// Ctx is the [context.Context] associated with the interaction event, e.g. from the inbound HTTP webhook request.
	// It is [context.Background] for Gateway interactions.
	Ctx context.Context
	// Respond is the [InteractionResponderFunc] used to respond to the interaction.
	Respond InteractionResponderFunc
}

// Guild returns the [discord.Guild] that the interaction happened in if it happened in a guild.
// If the interaction happened in a DM, it returns nil.
// This only returns cached guilds.
func (e *ModalSubmitInteractionCreate) Guild() (discord.CacheGuild, bool) {
	if e.GuildID() == nil {
		return discord.CacheGuild{}, false
	}
	return e.Client().Caches.Guild(*e.GuildID())
}

// Acknowledge acknowledges the interaction.
//
// This is used strictly for acknowledging the HTTP interaction request from discord. This responds with 202 Accepted.
//
// When using this, your first http request must be [rest.Interactions.CreateInteractionResponse] or [rest.Interactions.CreateInteractionResponseWithCallback].
//
// This does not produce a visible loading state to the user.
// You are expected to send a new http request within 3 seconds to respond to the interaction.
// This allows you to gracefully handle errors with your sent response & access the resulting message.
//
// If you want to create a visible loading state, use [ModalSubmitInteractionCreate.DeferCreateMessage].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback
func (e *ModalSubmitInteractionCreate) Acknowledge(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeAcknowledge, nil, opts...)
}

// CreateMessage responds to the interaction with a new message ([discord.MessageCreate]).
func (e *ModalSubmitInteractionCreate) CreateMessage(messageCreate discord.MessageCreate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeCreateMessage, messageCreate, opts...)
}

// DeferCreateMessage responds to the interaction with a "bot is thinking..." message which should be edited later.
func (e *ModalSubmitInteractionCreate) DeferCreateMessage(ephemeral bool, opts ...rest.RequestOpt) error {
	var data discord.InteractionResponseData
	if ephemeral {
		data = discord.MessageCreate{Flags: discord.MessageFlagEphemeral}
	}
	return e.Respond(discord.InteractionResponseTypeDeferredCreateMessage, data, opts...)
}

// UpdateMessage responds to the interaction with updating the message ([discord.MessageUpdate]) the component is from.
func (e *ModalSubmitInteractionCreate) UpdateMessage(messageUpdate discord.MessageUpdate, opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeUpdateMessage, messageUpdate, opts...)
}

// DeferUpdateMessage responds to the interaction with nothing.
func (e *ModalSubmitInteractionCreate) DeferUpdateMessage(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeDeferredUpdateMessage, nil, opts...)
}

// LaunchActivity responds to the interaction by launching activity associated with the app.
func (e *ModalSubmitInteractionCreate) LaunchActivity(opts ...rest.RequestOpt) error {
	return e.Respond(discord.InteractionResponseTypeLaunchActivity, nil, opts...)
}
