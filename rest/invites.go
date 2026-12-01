package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Invites = (*inviteImpl)(nil)

// NewInvites returns a new [Invites] which uses the given [Client] to make requests.
func NewInvites(client Client) Invites {
	return &inviteImpl{client: client}
}

// Invites provides access to Discord's invite endpoints.
//
// See: https://discord.com/developers/docs/resources/invite
type Invites interface {
	// GetInvite returns a [discord.Invite] for the given code.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-invite
	GetInvite(code string, opts ...RequestOpt) (*discord.Invite, error)
	// CreateInvite creates a new [discord.Invite] for the channel. Only usable for guild channels. Requires the [discord.PermissionCreateInstantInvite] permission.
	// Returns an invite object. Fires a [github.com/disgoorg/disgo/gateway.EventTypeInviteCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#create-channel-invite
	CreateInvite(channelID snowflake.ID, inviteCreate discord.InviteCreate, opts ...RequestOpt) (*discord.Invite, error)
	// DeleteInvite deletes an invite. Requires the [discord.PermissionManageChannels] permission on the channel this invite belongs to,
	// or [discord.PermissionManageGuild] to remove any invite across the guild. Returns a [discord.Invite] on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeInviteDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/invite#delete-invite
	DeleteInvite(code string, opts ...RequestOpt) (*discord.Invite, error)
	// GetInviteTargetUsers gets the users allowed to see and accept this invite.
	// Response is a CSV file with the header user_id and each user ID on its own line.
	// Requires the caller to be the inviter, or have [discord.PermissionManageGuild] permission, or have [discord.PermissionViewAuditLog] permission.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-target-users
	GetInviteTargetUsers(code string, opts ...RequestOpt) (targetUsers *string, err error)
	// UpdateInviteTargetUsers updates the users allowed to see and accept this invite.
	// Uploading a file with invalid user IDs will result in a 400 with the invalid IDs described.
	// Requires the caller to be the inviter or have the [discord.PermissionManageGuild] permission.
	//
	// See: https://discord.com/developers/docs/resources/invite#update-target-users
	UpdateInviteTargetUsers(code string, inviteTargetUsersUpdate discord.InviteTargetUsersUpdate, opts ...RequestOpt) (err error)
	// AddInviteTargetUser adds a target user to an existing invite.
	// Requires the caller to be the inviter or have the [discord.PermissionManageGuild] permission. Returns a 204 empty response on success.
	//
	// See: https://discord.com/developers/docs/resources/invite#add-target-user
	AddInviteTargetUser(code string, userID snowflake.ID, opts ...RequestOpt) error
	// RemoveInviteTargetUser removes a target user from an existing invite.
	// Requires the caller to be the inviter or have the [discord.PermissionManageGuild] permission. Returns a 204 empty response on success.
	//
	// See: https://discord.com/developers/docs/resources/invite#remove-target-user
	RemoveInviteTargetUser(code string, userID snowflake.ID, opts ...RequestOpt) error
	// BulkAddInviteTargetUsers adds multiple target users to an existing invite.
	// Requires the caller to be the inviter or have the [discord.PermissionManageGuild] permission. Returns a 204 empty response on success.
	//
	// See: https://discord.com/developers/docs/resources/invite#bulk-add-target-users
	BulkAddInviteTargetUsers(code string, userIDs []snowflake.ID, opts ...RequestOpt) error
	// BulkDeleteInviteTargetUsers removes multiple target users from an existing invite.
	// Requires the caller to be the inviter or have the [discord.PermissionManageGuild] permission. Returns a 204 empty response on success.
	//
	// See: https://discord.com/developers/docs/resources/invite#bulk-delete-target-users
	BulkDeleteInviteTargetUsers(code string, userIDs []snowflake.ID, opts ...RequestOpt) error
	// GetInviteTargetUsersJobStatus returns the [discord.TargetUsersJobStatus] of the job processing the target users of an invite.
	// Processing target users from a CSV when creating or updating an invite is done asynchronously.
	// Requires the caller to be the inviter, or have [discord.PermissionManageGuild] permission, or have [discord.PermissionViewAuditLog] permission.
	//
	// See: https://discord.com/developers/docs/resources/invite#get-target-users-job-status
	GetInviteTargetUsersJobStatus(code string, opts ...RequestOpt) (targetUsersJobStatus *discord.TargetUsersJobStatus, err error)
	// GetGuildInvites returns a list of [discord.ExtendedInvite] objects. Requires the [discord.PermissionManageGuild] or [discord.PermissionViewAuditLog] permission.
	// Invite Metadata is included with the MANAGE_GUILD permission.
	//
	// See: https://discord.com/developers/docs/resources/guild#get-guild-invites
	GetGuildInvites(guildID snowflake.ID, opts ...RequestOpt) ([]discord.ExtendedInvite, error)
	// GetChannelInvites returns a list of [discord.ExtendedInvite] objects (with invite metadata) for the channel.
	// Only usable for guild channels. Requires the [discord.PermissionManageChannels] permission.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-invites
	GetChannelInvites(channelID snowflake.ID, opts ...RequestOpt) ([]discord.ExtendedInvite, error)
}

type inviteImpl struct {
	client Client
}

func (s *inviteImpl) GetInvite(code string, opts ...RequestOpt) (invite *discord.Invite, err error) {
	err = s.client.Do(GetInvite.Compile(nil, code), nil, &invite, opts...)
	return
}

func (s *inviteImpl) CreateInvite(channelID snowflake.ID, inviteCreate discord.InviteCreate, opts ...RequestOpt) (invite *discord.Invite, err error) {
	body, err := inviteCreate.ToBody()
	if err != nil {
		return
	}
	err = s.client.Do(CreateInvite.Compile(nil, channelID), body, &invite, opts...)
	return
}

func (s *inviteImpl) DeleteInvite(code string, opts ...RequestOpt) (invite *discord.Invite, err error) {
	err = s.client.Do(DeleteInvite.Compile(nil, code), nil, &invite, opts...)
	return
}

func (s *inviteImpl) GetInviteTargetUsers(code string, opts ...RequestOpt) (targetUsers *string, err error) {
	err = s.client.Do(GetInviteTargetUsers.Compile(nil, code), nil, &targetUsers, opts...)
	return
}

func (s *inviteImpl) UpdateInviteTargetUsers(code string, inviteTargetUsersUpdate discord.InviteTargetUsersUpdate, opts ...RequestOpt) (err error) {
	body, err := inviteTargetUsersUpdate.ToBody()
	if err != nil {
		return
	}
	err = s.client.Do(SetInviteTargetUsers.Compile(nil, code), body, nil, opts...)
	return
}

func (s *inviteImpl) AddInviteTargetUser(code string, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(AddInviteTargetUser.Compile(nil, code, userID), nil, nil, opts...)
}

func (s *inviteImpl) RemoveInviteTargetUser(code string, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveInviteTargetUser.Compile(nil, code, userID), nil, nil, opts...)
}

func (s *inviteImpl) BulkAddInviteTargetUsers(code string, userIDs []snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(BulkAddInviteTargetUsers.Compile(nil, code), discord.InviteTargetUsersBulk{UserIDs: userIDs}, nil, opts...)
}

func (s *inviteImpl) BulkDeleteInviteTargetUsers(code string, userIDs []snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(BulkDeleteInviteTargetUsers.Compile(nil, code), discord.InviteTargetUsersBulk{UserIDs: userIDs}, nil, opts...)
}

func (s *inviteImpl) GetInviteTargetUsersJobStatus(code string, opts ...RequestOpt) (targetUsersJobStatus *discord.TargetUsersJobStatus, err error) {
	err = s.client.Do(GetInviteTargetUsersJobStatus.Compile(nil, code), nil, &targetUsersJobStatus, opts...)
	return
}

func (s *inviteImpl) GetGuildInvites(guildID snowflake.ID, opts ...RequestOpt) (invites []discord.ExtendedInvite, err error) {
	err = s.client.Do(GetGuildInvites.Compile(nil, guildID), nil, &invites, opts...)
	return
}

func (s *inviteImpl) GetChannelInvites(channelID snowflake.ID, opts ...RequestOpt) (invites []discord.ExtendedInvite, err error) {
	err = s.client.Do(GetChannelInvites.Compile(nil, channelID), nil, &invites, opts...)
	return
}
