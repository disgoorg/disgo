package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericStageInstance is called upon receiving [StageInstanceCreate], [StageInstanceUpdate] or [StageInstanceDelete]
// (requires [gateway.IntentGuilds]).
type GenericStageInstance struct {
	*GenericEvent
	// StageInstanceID is the ID of the [discord.StageInstance].
	StageInstanceID snowflake.ID
	// StageInstance is the [discord.StageInstance].
	StageInstance discord.StageInstance
}

// StageInstanceCreate indicates that a [discord.StageInstance] got created (i.e. the Stage is now "live")
// (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-create
type StageInstanceCreate struct {
	*GenericStageInstance
}

// StageInstanceUpdate indicates that a [discord.StageInstance] got updated (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-update
type StageInstanceUpdate struct {
	*GenericStageInstance
	// OldStageInstance is the cached [discord.StageInstance] before the update, if it was cached.
	OldStageInstance discord.StageInstance
}

// StageInstanceDelete indicates that a [discord.StageInstance] got deleted (i.e. the Stage has been closed)
// (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-delete
type StageInstanceDelete struct {
	*GenericStageInstance
}
