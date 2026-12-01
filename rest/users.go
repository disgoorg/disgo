package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Users = (*userImpl)(nil)

// NewUsers returns a new [Users] which uses the given [Client] to make requests.
func NewUsers(client Client) Users {
	return &userImpl{client: client}
}

// Users provides access to Discord's user endpoints.
//
// See: https://discord.com/developers/docs/resources/user
type Users interface {
	// GetUser returns a [discord.User] for a given user ID.
	//
	// See: https://discord.com/developers/docs/resources/user#get-user
	GetUser(userID snowflake.ID, opts ...RequestOpt) (*discord.User, error)
	// UpdateCurrentUser modifies the requester's user account settings. Returns a [discord.OAuth2User] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeUserUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/user#modify-current-user
	UpdateCurrentUser(userUpdate discord.UserUpdate, opts ...RequestOpt) (*discord.OAuth2User, error)
	// LeaveGuild leaves a guild. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildDelete] Gateway event and a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberRemove] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/user#leave-guild
	LeaveGuild(guildID snowflake.ID, opts ...RequestOpt) error
	// CreateDMChannel creates a new DM channel with a user. Returns a [discord.DMChannel] (if one already exists, it will be returned instead).
	//
	// See: https://discord.com/developers/docs/resources/user#create-dm
	CreateDMChannel(userID snowflake.ID, opts ...RequestOpt) (*discord.DMChannel, error)
}

type userImpl struct {
	client Client
}

func (s *userImpl) GetUser(userID snowflake.ID, opts ...RequestOpt) (user *discord.User, err error) {
	err = s.client.Do(GetUser.Compile(nil, userID), nil, &user, opts...)
	return
}

func (s *userImpl) UpdateCurrentUser(userUpdate discord.UserUpdate, opts ...RequestOpt) (selfUser *discord.OAuth2User, err error) {
	err = s.client.Do(UpdateCurrentUser.Compile(nil), userUpdate, &selfUser, opts...)
	return
}

func (s *userImpl) LeaveGuild(guildID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(LeaveGuild.Compile(nil, guildID), nil, nil, opts...)
}

func (s *userImpl) CreateDMChannel(userID snowflake.ID, opts ...RequestOpt) (channel *discord.DMChannel, err error) {
	err = s.client.Do(CreateDMChannel.Compile(nil), discord.DMChannelCreate{RecipientID: userID}, &channel, opts...)
	return
}
