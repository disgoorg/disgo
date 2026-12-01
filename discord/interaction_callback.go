package discord

import "github.com/disgoorg/snowflake/v2"

// InteractionCallbackResponse is the response returned when creating an [InteractionResponse] with with_response set to true.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback-interaction-callback-response-object
type InteractionCallbackResponse struct {
	// Interaction is the [InteractionCallback] associated with the interaction response.
	Interaction InteractionCallback `json:"interaction"`
	// Resource is the [InteractionCallbackResource] that was created by the interaction response.
	Resource *InteractionCallbackResource `json:"resource"`
}

// InteractionCallback is the interaction associated with an [InteractionCallbackResponse].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback-interaction-callback-object
type InteractionCallback struct {
	// ID is the ID of the interaction.
	ID snowflake.ID `json:"id"`
	// Type is the [InteractionType].
	Type InteractionType `json:"type"`
	// ActivityInstanceID is the instance ID of the Activity if one was launched or joined.
	ActivityInstanceID string `json:"activity_instance_id"`
	// ResponseMessageID is the ID of the [Message] that was created by the interaction.
	ResponseMessageID snowflake.ID `json:"response_message_id"`
	// ResponseMessageLoading is whether the message is in a loading state.
	ResponseMessageLoading bool `json:"response_message_loading"`
	// ResponseMessageEphemeral is whether the response message is ephemeral.
	ResponseMessageEphemeral bool `json:"response_message_ephemeral"`
}

// InteractionCallbackResource is the resource that was created by an [InteractionResponse].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback-interaction-callback-resource-object
type InteractionCallbackResource struct {
	// Type is the interaction callback type as an [InteractionResponseType].
	Type InteractionResponseType `json:"type"`
	// ActivityInstance represents the Activity launched by this interaction.
	// It is only present if Type is [InteractionResponseTypeLaunchActivity].
	ActivityInstance *InteractionCallbackActivityInstance `json:"activity_instance"`
	// Message is the [Message] created by the interaction.
	// It is only present if Type is [InteractionResponseTypeCreateMessage] or [InteractionResponseTypeUpdateMessage].
	Message *Message `json:"message"`
}

// InteractionCallbackActivityInstance represents the Activity launched by an interaction.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-callback-interaction-callback-activity-instance-resource
type InteractionCallbackActivityInstance struct {
	// ID is the instance ID of the Activity if one was launched or joined.
	ID string `json:"id"`
}
