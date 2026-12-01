package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ GuildScheduledEvents = (*guildScheduledEventImpl)(nil)

// NewGuildScheduledEvents returns a new [GuildScheduledEvents] which uses the given [Client] to make requests.
func NewGuildScheduledEvents(client Client) GuildScheduledEvents {
	return &guildScheduledEventImpl{client: client}
}

// GuildScheduledEvents provides access to Discord's guild scheduled event endpoints.
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event
type GuildScheduledEvents interface {
	// GetGuildScheduledEvents returns a list of [discord.GuildScheduledEvent] objects for the given guild.
	//
	// withUserCount is whether to include the number of users subscribed to each event.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#list-scheduled-events-for-guild
	GetGuildScheduledEvents(guildID snowflake.ID, withUserCount bool, opts ...RequestOpt) ([]discord.GuildScheduledEvent, error)
	// GetGuildScheduledEvent gets a guild scheduled event. Returns a [discord.GuildScheduledEvent] on success.
	//
	// withUserCount is whether to include the number of users subscribed to this event.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#get-guild-scheduled-event
	GetGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withUserCount bool, opts ...RequestOpt) (*discord.GuildScheduledEvent, error)
	// CreateGuildScheduledEvent creates a guild scheduled event in the guild. Returns a [discord.GuildScheduledEvent] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildScheduledEventCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#create-guild-scheduled-event
	CreateGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventCreate discord.GuildScheduledEventCreate, opts ...RequestOpt) (*discord.GuildScheduledEvent, error)
	// UpdateGuildScheduledEvent modifies a guild scheduled event. Returns the modified [discord.GuildScheduledEvent] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildScheduledEventUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#modify-guild-scheduled-event
	UpdateGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, guildScheduledEventUpdate discord.GuildScheduledEventUpdate, opts ...RequestOpt) (*discord.GuildScheduledEvent, error)
	// DeleteGuildScheduledEvent deletes a guild scheduled event. Returns a 204 on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildScheduledEventDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#delete-guild-scheduled-event
	DeleteGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, opts ...RequestOpt) error

	// GetGuildScheduledEventUsers gets a list of guild scheduled event users subscribed to a guild scheduled event.
	// Returns a list of [discord.GuildScheduledEventUser] objects on success.
	//
	// withMember is whether to include guild member data if it exists.
	// before considers only users before the given user id.
	// after considers only users after the given user id.
	// limit is the number of users to return (up to maximum 100).
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#get-guild-scheduled-event-users
	GetGuildScheduledEventUsers(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withMember bool, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) ([]discord.GuildScheduledEventUser, error)
	// GetGuildScheduledEventUsersPage returns a [Page] which pages through the users subscribed to a guild scheduled event
	// using [GuildScheduledEvents.GetGuildScheduledEventUsers], starting at startID.
	// limit is the number of users to return per page (up to maximum 100).
	//
	// See: https://discord.com/developers/docs/resources/guild-scheduled-event#get-guild-scheduled-event-users
	GetGuildScheduledEventUsersPage(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withMember bool, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.GuildScheduledEventUser]
}

type guildScheduledEventImpl struct {
	client Client
}

func (s *guildScheduledEventImpl) GetGuildScheduledEvents(guildID snowflake.ID, withUserCount bool, opts ...RequestOpt) (guildScheduledEvents []discord.GuildScheduledEvent, err error) {
	queryValues := discord.QueryValues{}
	if withUserCount {
		queryValues["with_user_count"] = true
	}
	err = s.client.Do(GetGuildScheduledEvents.Compile(queryValues, guildID), nil, &guildScheduledEvents, opts...)
	return
}

func (s *guildScheduledEventImpl) GetGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withUserCount bool, opts ...RequestOpt) (guildScheduledEvent *discord.GuildScheduledEvent, err error) {
	queryValues := discord.QueryValues{}
	if withUserCount {
		queryValues["with_user_count"] = true
	}
	err = s.client.Do(GetGuildScheduledEvent.Compile(queryValues, guildID, guildScheduledEventID), nil, &guildScheduledEvent, opts...)
	return
}

func (s *guildScheduledEventImpl) CreateGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventCreate discord.GuildScheduledEventCreate, opts ...RequestOpt) (guildScheduledEvent *discord.GuildScheduledEvent, err error) {
	err = s.client.Do(CreateGuildScheduledEvent.Compile(nil, guildID), guildScheduledEventCreate, &guildScheduledEvent, opts...)
	return
}

func (s *guildScheduledEventImpl) UpdateGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, guildScheduledEventUpdate discord.GuildScheduledEventUpdate, opts ...RequestOpt) (guildScheduledEvent *discord.GuildScheduledEvent, err error) {
	err = s.client.Do(UpdateGuildScheduledEvent.Compile(nil, guildID, guildScheduledEventID), guildScheduledEventUpdate, &guildScheduledEvent, opts...)
	return
}

func (s *guildScheduledEventImpl) DeleteGuildScheduledEvent(guildID snowflake.ID, guildScheduledEventID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteGuildScheduledEvent.Compile(nil, guildID, guildScheduledEventID), nil, nil, opts...)
}

func (s *guildScheduledEventImpl) GetGuildScheduledEventUsers(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withMember bool, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) (guildScheduledEventUsers []discord.GuildScheduledEventUser, err error) {
	queryValues := discord.QueryValues{}
	if limit > 0 {
		queryValues["limit"] = limit
	}
	if withMember {
		queryValues["withMember"] = true
	}
	if before != 0 {
		queryValues["before"] = before
	}
	if after != 0 {
		queryValues["after"] = after
	}
	err = s.client.Do(GetGuildScheduledEventUsers.Compile(nil, guildID, guildScheduledEventID), nil, &guildScheduledEventUsers, opts...)
	return
}

func (s *guildScheduledEventImpl) GetGuildScheduledEventUsersPage(guildID snowflake.ID, guildScheduledEventID snowflake.ID, withMember bool, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.GuildScheduledEventUser] {
	return Page[discord.GuildScheduledEventUser]{
		getItemsFunc: func(before snowflake.ID, after snowflake.ID) ([]discord.GuildScheduledEventUser, error) {
			return s.GetGuildScheduledEventUsers(guildID, guildScheduledEventID, withMember, before, after, limit, opts...)
		},
		getIDFunc: func(user discord.GuildScheduledEventUser) snowflake.ID {
			return user.User.ID
		},
		ID: startID,
	}
}
