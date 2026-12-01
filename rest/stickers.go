package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Stickers = (*stickerImpl)(nil)

// NewStickers returns a new [Stickers] which uses the given [Client] to make requests.
func NewStickers(client Client) Stickers {
	return &stickerImpl{client: client}
}

// Stickers provides access to Discord's sticker endpoints.
//
// See: https://discord.com/developers/docs/resources/sticker
type Stickers interface {
	// GetNitroStickerPacks returns a list of available [discord.StickerPack] objects.
	//
	// See: https://discord.com/developers/docs/resources/sticker#list-sticker-packs
	GetNitroStickerPacks(opts ...RequestOpt) ([]discord.StickerPack, error)
	// GetNitroStickerPack returns a [discord.StickerPack] for the given sticker pack ID.
	//
	// See: https://discord.com/developers/docs/resources/sticker#get-sticker-pack
	GetNitroStickerPack(packID snowflake.ID, opts ...RequestOpt) (*discord.StickerPack, error)
	// GetSticker returns a [discord.Sticker] for the given sticker ID.
	//
	// See: https://discord.com/developers/docs/resources/sticker#get-sticker
	GetSticker(stickerID snowflake.ID, opts ...RequestOpt) (*discord.Sticker, error)
	// GetStickers returns an array of [discord.Sticker] objects for the given guild.
	// Includes user fields if the bot has the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	//
	// See: https://discord.com/developers/docs/resources/sticker#list-guild-stickers
	GetStickers(guildID snowflake.ID, opts ...RequestOpt) ([]discord.Sticker, error)
	// CreateSticker creates a new sticker for the guild. Requires the [discord.PermissionCreateGuildExpressions] permission.
	// Returns the new [discord.Sticker] on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildStickersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/sticker#create-guild-sticker
	CreateSticker(guildID snowflake.ID, createSticker discord.StickerCreate, opts ...RequestOpt) (*discord.Sticker, error)
	// UpdateSticker modifies the given sticker.
	// For stickers created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other stickers, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns the updated [discord.Sticker] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildStickersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/sticker#modify-guild-sticker
	UpdateSticker(guildID snowflake.ID, stickerID snowflake.ID, stickerUpdate discord.StickerUpdate, opts ...RequestOpt) (*discord.Sticker, error)
	// DeleteSticker deletes the given sticker.
	// For stickers created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other stickers, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns 204 No Content on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildStickersUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/sticker#delete-guild-sticker
	DeleteSticker(guildID snowflake.ID, stickerID snowflake.ID, opts ...RequestOpt) error
}

type stickerImpl struct {
	client Client
}

func (s *stickerImpl) GetNitroStickerPacks(opts ...RequestOpt) (stickerPacks []discord.StickerPack, err error) {
	var stickerPacksRs discord.StickerPacks
	err = s.client.Do(GetNitroStickerPacks.Compile(nil), nil, &stickerPacksRs, opts...)
	if err == nil {
		stickerPacks = stickerPacksRs.StickerPacks
	}
	return
}

func (s *stickerImpl) GetNitroStickerPack(packID snowflake.ID, opts ...RequestOpt) (pack *discord.StickerPack, err error) {
	err = s.client.Do(GetNitroStickerPack.Compile(nil, packID), nil, &pack, opts...)
	return
}

func (s *stickerImpl) GetSticker(stickerID snowflake.ID, opts ...RequestOpt) (sticker *discord.Sticker, err error) {
	err = s.client.Do(GetSticker.Compile(nil, stickerID), nil, &sticker, opts...)
	return
}

func (s *stickerImpl) GetStickers(guildID snowflake.ID, opts ...RequestOpt) (stickers []discord.Sticker, err error) {
	err = s.client.Do(GetGuildStickers.Compile(nil, guildID), nil, &stickers, opts...)
	return
}

func (s *stickerImpl) CreateSticker(guildID snowflake.ID, createSticker discord.StickerCreate, opts ...RequestOpt) (sticker *discord.Sticker, err error) {
	body, err := createSticker.ToBody()
	if err != nil {
		return
	}
	err = s.client.Do(CreateGuildSticker.Compile(nil, guildID), body, &sticker, opts...)
	return
}

func (s *stickerImpl) UpdateSticker(guildID snowflake.ID, stickerID snowflake.ID, stickerUpdate discord.StickerUpdate, opts ...RequestOpt) (sticker *discord.Sticker, err error) {
	err = s.client.Do(UpdateGuildSticker.Compile(nil, guildID, stickerID), stickerUpdate, &sticker, opts...)
	return
}

func (s *stickerImpl) DeleteSticker(guildID snowflake.ID, stickerID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteGuildSticker.Compile(nil, guildID, stickerID), nil, nil, opts...)
}
