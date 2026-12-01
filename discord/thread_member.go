package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// ThreadMember contains information about a [User] that has joined a thread ([GuildThread]).
//
// See: https://discord.com/developers/docs/resources/channel#thread-member-object
type ThreadMember struct {
	// ThreadID is the id of the thread. It is omitted on the member sent within each thread in the [github.com/disgoorg/disgo/gateway.EventTypeGuildCreate] event.
	ThreadID snowflake.ID `json:"id"`
	// UserID is the id of the [User]. It is omitted on the member sent within each thread in the [github.com/disgoorg/disgo/gateway.EventTypeGuildCreate] event.
	UserID snowflake.ID `json:"user_id"`
	// JoinTimestamp is the time the user last joined the thread.
	JoinTimestamp time.Time `json:"join_timestamp"`
	// Flags are any user-thread settings ([ThreadMemberFlags]), currently only used for notifications.
	Flags ThreadMemberFlags `json:"flags"`
	// Member is additional information ([Member]) about the user.
	// It is only present when with_member is set to true when calling List Thread Members or Get Thread Member
	// ([github.com/disgoorg/disgo/rest.Threads.GetThreadMember]).
	Member *Member `json:"member,omitempty"`
}

// ThreadMemberFlags are any user-thread settings, currently only used for notifications.
//
// See: https://discord.com/developers/docs/resources/channel#thread-member-object-thread-member-structure
type ThreadMemberFlags int
