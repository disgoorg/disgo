package events

import (
	"github.com/disgoorg/disgo/discord"
)

// SelfUpdate is called when properties about the current bot's user ([discord.OAuth2User]) change.
//
// See: https://discord.com/developers/docs/events/gateway-events#user-update
type SelfUpdate struct {
	*GenericEvent
	// SelfUser is the updated current user ([discord.OAuth2User]).
	SelfUser discord.OAuth2User
	// OldSelfUser is the cached current user ([discord.OAuth2User]) before the update, if it was cached.
	OldSelfUser discord.OAuth2User
}
