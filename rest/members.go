package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Members = (*memberImpl)(nil)

// NewMembers returns a new [Members] which uses the given [Client] to make requests.
func NewMembers(client Client) Members {
	return &memberImpl{client: client}
}

// Members provides access to Discord's guild member and voice state endpoints.
//
// See: https://discord.com/developers/docs/resources/guild#guild-member-object
type Members interface {
	// GetMember returns a [discord.Member] for the specified user.
	// The [discord.Member.GuildID] of the returned member is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-member
	GetMember(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (*discord.Member, error)
	// GetMembers returns a list of [discord.Member] objects that are members of the guild.
	// The [discord.Member.GuildID] of the returned members is populated by disgo.
	//
	// limit is the max number of members to return (1-1000).
	// after is the highest user id in the previous page.
	//
	// See: https://discord.com/developers/docs/resources/guild#list-guild-members
	GetMembers(guildID snowflake.ID, limit int, after snowflake.ID, opts ...RequestOpt) ([]discord.Member, error)
	// SearchMembers returns a list of [discord.Member] objects whose username or nickname starts with a provided string.
	// The [discord.Member.GuildID] of the returned members is populated by disgo.
	//
	// query is the query string to match usernames and nicknames against.
	// limit is the max number of members to return (1-1000).
	//
	// See: https://discord.com/developers/docs/resources/guild#search-guild-members
	SearchMembers(guildID snowflake.ID, query string, limit int, opts ...RequestOpt) ([]discord.Member, error)
	// AddMember adds a user to the guild, provided you have a valid oauth2 access token for the user with the guilds.join scope ([discord.OAuth2ScopeGuildsJoin]).
	// Returns a 201 Created with the [discord.Member] as the body, or 204 No Content if the user is already a member of the guild.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberAdd] Gateway event.
	// The [discord.Member.GuildID] of the returned member is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#add-guild-member
	AddMember(guildID snowflake.ID, userID snowflake.ID, memberAdd discord.MemberAdd, opts ...RequestOpt) (*discord.Member, error)
	// RemoveMember removes a member from a guild. Requires [discord.PermissionKickMembers] permission. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberRemove] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-member
	RemoveMember(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error
	// UpdateMember modifies attributes of a guild member. Returns a 200 OK with the [discord.Member] as the body.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberUpdate] Gateway event. If the channel_id is set to null, this will force the target user to be disconnected from voice.
	// The [discord.Member.GuildID] of the returned member is populated by disgo.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-guild-member
	UpdateMember(guildID snowflake.ID, userID snowflake.ID, memberUpdate discord.MemberUpdate, opts ...RequestOpt) (*discord.Member, error)

	// AddMemberRole adds a [discord.Role] to a guild member. Requires the [discord.PermissionManageRoles] permission. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#add-guild-member-role
	AddMemberRole(guildID snowflake.ID, userID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error
	// RemoveMemberRole removes a [discord.Role] from a guild member. Requires the [discord.PermissionManageRoles] permission. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#remove-guild-member-role
	RemoveMemberRole(guildID snowflake.ID, userID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error

	// UpdateCurrentMember modifies the current member in a guild. Returns a 200 with the updated [discord.Member] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildMemberUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/guild#modify-current-member
	UpdateCurrentMember(guildID snowflake.ID, memberUpdate discord.CurrentMemberUpdate, opts ...RequestOpt) (*discord.Member, error)

	// GetCurrentUserVoiceState returns the current user's [discord.VoiceState] in the guild.
	//
	// See: https://discord.com/developers/docs/resources/voice#get-current-user-voice-state
	GetCurrentUserVoiceState(guildID snowflake.ID, opts ...RequestOpt) (*discord.VoiceState, error)
	// GetUserVoiceState returns the specified user's [discord.VoiceState] in the guild.
	//
	// See: https://discord.com/developers/docs/resources/voice#get-user-voice-state
	GetUserVoiceState(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (*discord.VoiceState, error)
	// UpdateCurrentUserVoiceState updates the current user's voice state. Returns 204 No Content on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeVoiceStateUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/voice#modify-current-user-voice-state
	UpdateCurrentUserVoiceState(guildID snowflake.ID, currentUserVoiceStateUpdate discord.CurrentUserVoiceStateUpdate, opts ...RequestOpt) error
	// UpdateUserVoiceState updates another user's voice state. Returns 204 No Content on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeVoiceStateUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/voice#modify-user-voice-state
	UpdateUserVoiceState(guildID snowflake.ID, userID snowflake.ID, userVoiceStateUpdate discord.UserVoiceStateUpdate, opts ...RequestOpt) error
}

type memberImpl struct {
	client Client
}

func (s *memberImpl) GetMember(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (member *discord.Member, err error) {
	err = s.client.Do(GetMember.Compile(nil, guildID, userID), nil, &member, opts...)
	if err == nil {
		member.GuildID = guildID
	}
	return
}

func (s *memberImpl) GetMembers(guildID snowflake.ID, limit int, after snowflake.ID, opts ...RequestOpt) (members []discord.Member, err error) {
	values := discord.QueryValues{
		"limit": limit,
		"after": after,
	}
	err = s.client.Do(GetMembers.Compile(values, guildID), nil, &members, opts...)
	if err == nil {
		for i := range members {
			members[i].GuildID = guildID
		}
	}
	return
}

func (s *memberImpl) SearchMembers(guildID snowflake.ID, query string, limit int, opts ...RequestOpt) (members []discord.Member, err error) {
	values := discord.QueryValues{}
	if query != "" {
		values["query"] = query
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(SearchMembers.Compile(values, guildID), nil, &members, opts...)
	if err == nil {
		for i := range members {
			members[i].GuildID = guildID
		}
	}
	return
}

func (s *memberImpl) AddMember(guildID snowflake.ID, userID snowflake.ID, memberAdd discord.MemberAdd, opts ...RequestOpt) (member *discord.Member, err error) {
	err = s.client.Do(AddMember.Compile(nil, guildID, userID), memberAdd, &member, opts...)
	if err == nil && member != nil {
		member.GuildID = guildID
	}
	return
}

func (s *memberImpl) RemoveMember(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveMember.Compile(nil, guildID, userID), nil, nil, opts...)
}

func (s *memberImpl) UpdateMember(guildID snowflake.ID, userID snowflake.ID, memberUpdate discord.MemberUpdate, opts ...RequestOpt) (member *discord.Member, err error) {
	err = s.client.Do(UpdateMember.Compile(nil, guildID, userID), memberUpdate, &member, opts...)
	if err == nil {
		member.GuildID = guildID
	}
	return
}

func (s *memberImpl) AddMemberRole(guildID snowflake.ID, userID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(AddMemberRole.Compile(nil, guildID, userID, roleID), nil, nil, opts...)
}

func (s *memberImpl) RemoveMemberRole(guildID snowflake.ID, userID snowflake.ID, roleID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveMemberRole.Compile(nil, guildID, userID, roleID), nil, nil, opts...)
}

func (s *memberImpl) UpdateCurrentMember(guildID snowflake.ID, memberUpdate discord.CurrentMemberUpdate, opts ...RequestOpt) (member *discord.Member, err error) {
	err = s.client.Do(UpdateCurrentMember.Compile(nil, guildID), memberUpdate, &member, opts...)
	return
}

func (s *memberImpl) GetCurrentUserVoiceState(guildID snowflake.ID, opts ...RequestOpt) (state *discord.VoiceState, err error) {
	err = s.client.Do(GetCurrentUserVoiceState.Compile(nil, guildID), nil, &state, opts...)
	return
}

func (s *memberImpl) GetUserVoiceState(guildID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) (state *discord.VoiceState, err error) {
	err = s.client.Do(GetUserVoiceState.Compile(nil, guildID, userID), nil, &state, opts...)
	return
}

func (s *memberImpl) UpdateCurrentUserVoiceState(guildID snowflake.ID, currentUserVoiceStateUpdate discord.CurrentUserVoiceStateUpdate, opts ...RequestOpt) error {
	return s.client.Do(UpdateCurrentUserVoiceState.Compile(nil, guildID), currentUserVoiceStateUpdate, nil, opts...)
}

func (s *memberImpl) UpdateUserVoiceState(guildID snowflake.ID, userID snowflake.ID, userVoiceStateUpdate discord.UserVoiceStateUpdate, opts ...RequestOpt) error {
	return s.client.Do(UpdateUserVoiceState.Compile(nil, guildID, userID), userVoiceStateUpdate, nil, opts...)
}
