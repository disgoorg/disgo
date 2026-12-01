package events

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
)

// StickersUpdate is dispatched when a guild's stickers are updated (requires [gateway.IntentGuildExpressions]).
// This event does not depend on a cache like [StickerCreate], [StickerUpdate] or [StickerDelete].
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-stickers-update
type StickersUpdate struct {
	*GenericEvent
	gateway.EventGuildStickersUpdate
}

// GenericSticker is called upon receiving [StickerCreate], [StickerUpdate] or [StickerDelete] (requires [gateway.IntentGuildExpressions]).
// These events are computed by disgo from Guild Stickers Update events ([gateway.EventTypeGuildStickersUpdate]) and the cached stickers.
type GenericSticker struct {
	*GenericEvent
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID
	// Sticker is the [discord.Sticker].
	Sticker discord.Sticker
}

// StickerCreate indicates that a new [discord.Sticker] got created in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type StickerCreate struct {
	*GenericSticker
}

// StickerUpdate indicates that a [discord.Sticker] got updated in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type StickerUpdate struct {
	*GenericSticker
	// OldSticker is the cached [discord.Sticker] before the update.
	OldSticker discord.Sticker
}

// StickerDelete indicates that a [discord.Sticker] got deleted in a [discord.Guild] (requires [gateway.IntentGuildExpressions]).
type StickerDelete struct {
	*GenericSticker
}
