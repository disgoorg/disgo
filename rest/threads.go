package rest

import (
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Threads = (*threadImpl)(nil)

// NewThreads returns a new [Threads] which uses the given [Client] to make requests.
func NewThreads(client Client) Threads {
	return &threadImpl{client: client}
}

// Threads provides access to Discord's thread endpoints.
//
// See: https://discord.com/developers/docs/topics/threads
type Threads interface {
	// CreateThreadFromMessage creates a new thread from an existing [discord.Message].
	// Returns a [discord.GuildThread] on success, and a 400 BAD REQUEST on invalid parameters.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadCreate] and a [github.com/disgoorg/disgo/gateway.EventTypeMessageUpdate] Gateway event.
	// This does not work for [discord.ChannelTypeGuildForum] or [discord.ChannelTypeGuildMedia] channels, use [Threads.CreatePostInThreadChannel] instead.
	//
	// See: https://discord.com/developers/docs/resources/channel#start-thread-from-message
	CreateThreadFromMessage(channelID snowflake.ID, messageID snowflake.ID, threadCreateFromMessage discord.ThreadCreateFromMessage, opts ...RequestOpt) (thread *discord.GuildThread, err error)
	// CreatePostInThreadChannel creates a new thread in a forum or a media channel, and sends a message within the created thread.
	// Returns a [discord.ThreadChannelPost], with a nested [discord.Message], on success, and a 400 BAD REQUEST on invalid parameters.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadCreate] and [github.com/disgoorg/disgo/gateway.EventTypeMessageCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#start-thread-in-forum-or-media-channel
	CreatePostInThreadChannel(channelID snowflake.ID, postCreateInChannel discord.ThreadChannelPostCreate, opts ...RequestOpt) (post *discord.ThreadChannelPost, err error)
	// CreateThread creates a new thread that is not connected to an existing message.
	// Returns a [discord.GuildThread] on success, and a 400 BAD REQUEST on invalid parameters. Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
	CreateThread(channelID snowflake.ID, threadCreate discord.ThreadCreate, opts ...RequestOpt) (thread *discord.GuildThread, err error)
	// JoinThread adds the current user to a thread. Also requires the thread is not archived.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadMembersUpdate] and a [github.com/disgoorg/disgo/gateway.EventTypeThreadCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#join-thread
	JoinThread(threadID snowflake.ID, opts ...RequestOpt) error
	// LeaveThread removes the current user from a thread. Also requires the thread is not archived.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadMembersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#leave-thread
	LeaveThread(threadID snowflake.ID, opts ...RequestOpt) error
	// AddThreadMember adds another member to a thread. Requires the ability to send messages in the thread. Also requires the thread is not archived.
	// Returns a 204 empty response if the member is successfully added or was already a member of the thread.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadMembersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#add-thread-member
	AddThreadMember(threadID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error
	// RemoveThreadMember removes another member from a thread. Requires the [discord.PermissionManageThreads] permission,
	// or the creator of the thread if it is a PRIVATE_THREAD ([discord.ChannelTypeGuildPrivateThread]). Also requires the thread is not archived.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeThreadMembersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#remove-thread-member
	RemoveThreadMember(threadID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error
	// GetThreadMember returns a [discord.ThreadMember] for the specified user if they are a member of the thread, returns a 404 response otherwise.
	//
	// withMember is whether to include a [discord.Member] for the thread member.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-thread-member
	GetThreadMember(threadID snowflake.ID, userID snowflake.ID, withMember bool, opts ...RequestOpt) (threadMember *discord.ThreadMember, err error)
	// GetThreadMembers returns array of [discord.ThreadMember] objects that are members of the thread.
	// This endpoint is restricted according to whether the GUILD_MEMBERS Privileged Intent ([github.com/disgoorg/disgo/gateway.IntentGuildMembers]) is enabled for your application.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-thread-members
	GetThreadMembers(threadID snowflake.ID, opts ...RequestOpt) (threadMembers []discord.ThreadMember, err error)
	// GetThreadMembersPage returns a [ThreadMemberPage] which pages through the members of a thread, starting at startID.
	// The members are requested with with_member set to true, so each thread member includes a [discord.Member].
	// limit is the max number of thread members to return per page (1-100).
	//
	// See: https://discord.com/developers/docs/resources/channel#list-thread-members
	GetThreadMembersPage(threadID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) ThreadMemberPage

	// GetPublicArchivedThreads returns archived threads ([discord.GetThreads]) in the channel that are public.
	// When called on a GUILD_TEXT ([discord.ChannelTypeGuildText]) channel, returns threads of type PUBLIC_THREAD ([discord.ChannelTypeGuildPublicThread]).
	// When called on a GUILD_ANNOUNCEMENT ([discord.ChannelTypeGuildNews]) channel returns threads of type ANNOUNCEMENT_THREAD ([discord.ChannelTypeGuildNewsThread]).
	// Threads are ordered by archive_timestamp, in descending order. Requires the [discord.PermissionReadMessageHistory] permission.
	//
	// before returns threads archived before this timestamp, a zero value omits the param.
	// limit is the optional maximum number of threads to return.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-public-archived-threads
	GetPublicArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error)
	// GetPrivateArchivedThreads returns archived threads ([discord.GetThreads]) in the channel that are of type PRIVATE_THREAD ([discord.ChannelTypeGuildPrivateThread]).
	// Threads are ordered by archive_timestamp, in descending order. Requires both the [discord.PermissionReadMessageHistory] and [discord.PermissionManageThreads] permissions.
	//
	// before returns threads archived before this timestamp, a zero value omits the param.
	// limit is the optional maximum number of threads to return.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-private-archived-threads
	GetPrivateArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error)
	// GetJoinedPrivateArchivedThreads returns archived threads ([discord.GetThreads]) in the channel that are of type PRIVATE_THREAD ([discord.ChannelTypeGuildPrivateThread]), and the user has joined.
	// Threads are ordered by their id, in descending order. Requires the [discord.PermissionReadMessageHistory] permission.
	//
	// before is sent as an RFC3339 timestamp, a zero value omits the param. Discord documents this param as a thread id.
	// limit is the optional maximum number of threads to return.
	//
	// See: https://discord.com/developers/docs/resources/channel#list-joined-private-archived-threads
	GetJoinedPrivateArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error)
	// GetActiveGuildThreads returns all active threads ([discord.GuildActiveThreads]) in the guild, including public and private threads.
	// Threads are ordered by their id, in descending order.
	//
	// See: https://discord.com/developers/docs/resources/guild#list-active-guild-threads
	GetActiveGuildThreads(guildID snowflake.ID, opts ...RequestOpt) (*discord.GuildActiveThreads, error)
}

type threadImpl struct {
	client Client
}

func (s *threadImpl) CreateThreadFromMessage(channelID snowflake.ID, messageID snowflake.ID, threadCreateWithMessage discord.ThreadCreateFromMessage, opts ...RequestOpt) (thread *discord.GuildThread, err error) {
	err = s.client.Do(CreateThreadWithMessage.Compile(nil, channelID, messageID), threadCreateWithMessage, &thread, opts...)
	return
}

func (s *threadImpl) CreatePostInThreadChannel(channelID snowflake.ID, postCreateInChannel discord.ThreadChannelPostCreate, opts ...RequestOpt) (thread *discord.ThreadChannelPost, err error) {
	body, err := postCreateInChannel.ToBody()
	if err != nil {
		return
	}

	err = s.client.Do(CreateThread.Compile(nil, channelID), body, &thread, opts...)
	return
}

func (s *threadImpl) CreateThread(channelID snowflake.ID, threadCreate discord.ThreadCreate, opts ...RequestOpt) (thread *discord.GuildThread, err error) {
	err = s.client.Do(CreateThread.Compile(nil, channelID), threadCreate, &thread, opts...)
	return
}

func (s *threadImpl) JoinThread(threadID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(JoinThread.Compile(nil, threadID), nil, nil, opts...)
}

func (s *threadImpl) LeaveThread(threadID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(LeaveThread.Compile(nil, threadID), nil, nil, opts...)
}

func (s *threadImpl) AddThreadMember(threadID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(AddThreadMember.Compile(nil, threadID, userID), nil, nil, opts...)
}

func (s *threadImpl) RemoveThreadMember(threadID snowflake.ID, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveThreadMember.Compile(nil, threadID, userID), nil, nil, opts...)
}

func (s *threadImpl) GetThreadMember(threadID snowflake.ID, userID snowflake.ID, withMember bool, opts ...RequestOpt) (threadMember *discord.ThreadMember, err error) {
	err = s.client.Do(GetThreadMember.Compile(discord.QueryValues{"with_member": withMember}, threadID, userID), nil, &threadMember, opts...)
	return
}

func (s *threadImpl) GetThreadMembers(threadID snowflake.ID, opts ...RequestOpt) ([]discord.ThreadMember, error) {
	return s.getThreadMembers(threadID, nil, opts...)
}

func (s *threadImpl) GetThreadMembersPage(threadID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) ThreadMemberPage {
	return ThreadMemberPage{
		getItems: func(after snowflake.ID) ([]discord.ThreadMember, error) {
			queryValues := discord.QueryValues{
				"with_member": true,
				"after":       after,
			}
			if limit != 0 {
				queryValues["limit"] = limit
			}
			return s.getThreadMembers(threadID, queryValues, opts...)
		},
		ID: startID,
	}
}

func (s *threadImpl) GetPublicArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error) {
	queryValues := discord.QueryValues{}
	if !before.IsZero() {
		queryValues["before"] = before.Format(time.RFC3339)
	}
	if limit != 0 {
		queryValues["limit"] = limit
	}
	err = s.client.Do(GetPublicArchivedThreads.Compile(queryValues, channelID), nil, &threads, opts...)
	return
}

func (s *threadImpl) GetPrivateArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error) {
	queryValues := discord.QueryValues{}
	if !before.IsZero() {
		queryValues["before"] = before.Format(time.RFC3339)
	}
	if limit != 0 {
		queryValues["limit"] = limit
	}
	err = s.client.Do(GetPrivateArchivedThreads.Compile(queryValues, channelID), nil, &threads, opts...)
	return
}

func (s *threadImpl) GetJoinedPrivateArchivedThreads(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (threads *discord.GetThreads, err error) {
	queryValues := discord.QueryValues{}
	if !before.IsZero() {
		queryValues["before"] = before.Format(time.RFC3339)
	}
	if limit != 0 {
		queryValues["limit"] = limit
	}
	err = s.client.Do(GetJoinedPrivateArchivedThreads.Compile(queryValues, channelID), nil, &threads, opts...)
	return
}

func (s *threadImpl) GetActiveGuildThreads(guildID snowflake.ID, opts ...RequestOpt) (activeThreads *discord.GuildActiveThreads, err error) {
	err = s.client.Do(GetActiveGuildThreads.Compile(nil, guildID), nil, &activeThreads, opts...)
	return
}

func (s *threadImpl) getThreadMembers(threadID snowflake.ID, queryValues discord.QueryValues, opts ...RequestOpt) (threadMembers []discord.ThreadMember, err error) {
	err = s.client.Do(GetThreadMembers.Compile(queryValues, threadID), nil, &threadMembers, opts...)
	return
}
