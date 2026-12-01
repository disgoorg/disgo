package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ StageInstances = (*stageInstanceImpl)(nil)

// NewStageInstances returns a new [StageInstances] which uses the given [Client] to make requests.
func NewStageInstances(client Client) StageInstances {
	return &stageInstanceImpl{client: client}
}

// StageInstances provides access to Discord's stage instance endpoints.
//
// See: https://discord.com/developers/docs/resources/stage-instance
type StageInstances interface {
	// GetStageInstance gets the [discord.StageInstance] associated with the Stage channel, if it exists.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#get-stage-instance
	GetStageInstance(channelID snowflake.ID, opts ...RequestOpt) (*discord.StageInstance, error)
	// CreateStageInstance creates a new [discord.StageInstance] associated to a Stage channel. Returns that Stage instance.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeStageInstanceCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#create-stage-instance
	CreateStageInstance(stageInstanceCreate discord.StageInstanceCreate, opts ...RequestOpt) (*discord.StageInstance, error)
	// UpdateStageInstance updates fields of an existing [discord.StageInstance]. Returns the updated Stage instance.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeStageInstanceUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#modify-stage-instance
	UpdateStageInstance(channelID snowflake.ID, stageInstanceUpdate discord.StageInstanceUpdate, opts ...RequestOpt) (*discord.StageInstance, error)
	// DeleteStageInstance deletes the [discord.StageInstance]. Returns 204 No Content.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeStageInstanceDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/stage-instance#delete-stage-instance
	DeleteStageInstance(channelID snowflake.ID, opts ...RequestOpt) error
}

type stageInstanceImpl struct {
	client Client
}

func (s *stageInstanceImpl) GetStageInstance(channelID snowflake.ID, opts ...RequestOpt) (stageInstance *discord.StageInstance, err error) {
	err = s.client.Do(GetStageInstance.Compile(nil, channelID), nil, &stageInstance, opts...)
	return
}

func (s *stageInstanceImpl) CreateStageInstance(stageInstanceCreate discord.StageInstanceCreate, opts ...RequestOpt) (stageInstance *discord.StageInstance, err error) {
	err = s.client.Do(CreateStageInstance.Compile(nil), stageInstanceCreate, &stageInstance, opts...)
	return
}

func (s *stageInstanceImpl) UpdateStageInstance(channelID snowflake.ID, stageInstanceUpdate discord.StageInstanceUpdate, opts ...RequestOpt) (stageInstance *discord.StageInstance, err error) {
	err = s.client.Do(UpdateStageInstance.Compile(nil, channelID), stageInstanceUpdate, &stageInstance, opts...)
	return
}

func (s *stageInstanceImpl) DeleteStageInstance(channelID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteStageInstance.Compile(nil, channelID), nil, nil, opts...)
}
