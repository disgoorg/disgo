package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// GenericThread is the base struct for all thread events (requires [gateway.IntentGuilds]).
type GenericThread struct {
	*GenericEvent
	// Thread is the thread ([discord.GuildThread]). For [ThreadDelete] this is the cached thread, if it was cached.
	Thread discord.GuildThread
	// ThreadID is the ID of the [discord.GuildThread].
	ThreadID snowflake.ID
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// ParentID is the ID of the parent [discord.Channel] of the thread.
	ParentID snowflake.ID
}

// ThreadCreate is dispatched when a thread ([discord.GuildThread]) is created, relevant to the current user, or when the current user is added
// to a thread (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-create
type ThreadCreate struct {
	*GenericThread
	// ThreadMember is the [discord.ThreadMember] included when being added to an existing private thread.
	ThreadMember discord.ThreadMember
	// NewlyCreated is true when the thread was just created.
	NewlyCreated bool
}

// ThreadUpdate is dispatched when a thread ([discord.GuildThread]) is updated (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-update
type ThreadUpdate struct {
	*GenericThread
	// OldThread is the cached thread ([discord.GuildThread]) before the update, if it was cached.
	OldThread discord.GuildThread
}

// ThreadDelete is dispatched when a thread ([discord.GuildThread]) relevant to the current user is deleted (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-delete
type ThreadDelete struct {
	*GenericThread
}

// ThreadShow is dispatched when your bot gains access to a thread ([discord.GuildThread]) (requires [gateway.IntentGuilds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-list-sync
type ThreadShow struct {
	*GenericThread
}

// ThreadHide is dispatched when your bot loses access to a thread ([discord.GuildThread]) (requires [gateway.IntentGuilds]).
type ThreadHide struct {
	*GenericThread
}

// GenericThreadMember is the base struct for all thread member ([discord.ThreadMember]) events.
type GenericThreadMember struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// ThreadID is the ID of the [discord.GuildThread].
	ThreadID snowflake.ID
	// ThreadMemberID is the ID of the [discord.User] of the thread member.
	ThreadMemberID snowflake.ID
	// ThreadMember is the [discord.ThreadMember]. For [ThreadMemberRemove] this is the cached thread member, if it was cached.
	ThreadMember discord.ThreadMember
}

// ThreadMemberAdd is dispatched when a user is added to a thread ([discord.GuildThread]). If the current user does not have the
// [gateway.IntentGuildMembers] intent, then this event will only be sent if the current user was added to the thread.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-members-update
type ThreadMemberAdd struct {
	*GenericThreadMember
	// Member is the guild member ([discord.Member]) of the added thread member.
	Member discord.Member
	// Presence is the [discord.Presence] of the added thread member.
	Presence *discord.Presence
}

// ThreadMemberUpdate is dispatched when a user is updated in a thread ([discord.GuildThread]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-member-update
type ThreadMemberUpdate struct {
	*GenericThreadMember
	// OldThreadMember is the cached [discord.ThreadMember] before the update, if it was cached.
	OldThreadMember discord.ThreadMember
}

// ThreadMemberRemove is dispatched when a user is removed from a thread ([discord.GuildThread]). If the current user does not have the
// [gateway.IntentGuildMembers] intent, then this event will only be sent if the current user was removed from the thread.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-members-update
type ThreadMemberRemove struct {
	*GenericThreadMember
}
