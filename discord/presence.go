package discord

import (
	"github.com/disgoorg/snowflake/v2"
)

// Presence is a [User]'s current state on a [Guild].
//
// See: https://discord.com/developers/docs/events/gateway-events#presence-update
type Presence struct {
	// PresenceUser is the user whose presence is being updated.
	PresenceUser PresenceUser `json:"user"`
	// GuildID is the id of the [Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Status is either [OnlineStatusIdle], [OnlineStatusDND], [OnlineStatusOnline] or [OnlineStatusOffline].
	Status OnlineStatus `json:"status"`
	// Activities are the user's current activities ([Activity]).
	Activities []Activity `json:"activities"`
	// ClientStatus is the user's platform-dependent status ([ClientStatus]).
	ClientStatus ClientStatus `json:"client_status"`
}

// PresenceUser is the partial [User] within a [Presence]. The only field which must be sent is the id field.
//
// See: https://discord.com/developers/docs/events/gateway-events#presence-update
type PresenceUser struct {
	// ID is the id of the [User].
	ID snowflake.ID `json:"id"`
}

// OnlineStatus is the status of a [User].
//
// See: https://discord.com/developers/docs/events/gateway-events#update-presence-status-types
type OnlineStatus string

const (
	// OnlineStatusOnline means the user is online.
	OnlineStatusOnline OnlineStatus = "online"
	// OnlineStatusDND means the user is in do not disturb mode.
	OnlineStatusDND OnlineStatus = "dnd"
	// OnlineStatusIdle means the user is AFK.
	OnlineStatusIdle OnlineStatus = "idle"
	// OnlineStatusInvisible means the user is invisible and shown as offline.
	OnlineStatusInvisible OnlineStatus = "invisible"
	// OnlineStatusOffline means the user is offline.
	OnlineStatusOffline OnlineStatus = "offline"
)

// ClientStatus is a [User]'s platform-dependent status.
// Active sessions are indicated with an "online", "idle", or "dnd" string per platform.
// If a user is offline or invisible, the corresponding field is not present.
//
// See: https://discord.com/developers/docs/events/gateway-events#client-status-object
type ClientStatus struct {
	// Desktop is the user's status set for an active desktop (Windows, Linux, Mac) application session.
	Desktop OnlineStatus `json:"desktop,omitempty"`
	// Mobile is the user's status set for an active mobile (iOS, Android) application session.
	Mobile OnlineStatus `json:"mobile,omitempty"`
	// Web is the user's status set for an active web (browser, bot user) application session.
	Web OnlineStatus `json:"web,omitempty"`
	// VR is the user's status set for an active virtual reality application session.
	VR OnlineStatus `json:"vr,omitempty"`
}
