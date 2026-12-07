package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// Sticker represents a sticker that can be sent in messages ([Message]).
//
// See: https://discord.com/developers/docs/resources/sticker#sticker-object
type Sticker struct {
	// ID is the id of the sticker.
	ID snowflake.ID `json:"id"`
	// PackID is, for standard stickers, the id of the pack ([StickerPack]) the sticker is from.
	PackID *snowflake.ID `json:"pack_id"`
	// Name is the name of the sticker.
	Name string `json:"name"`
	// Description is the description of the sticker.
	Description string `json:"description"`
	// Tags are the autocomplete/suggestion tags for the sticker (max 200 characters).
	Tags string `json:"tags"`
	// Type is the [StickerType] of the sticker.
	Type StickerType `json:"type"`
	// FormatType is the [StickerFormatType] of the sticker.
	FormatType StickerFormatType `json:"format_type"`
	// Available is whether this guild sticker can be used, may be false due to loss of Server Boosts.
	Available *bool `json:"available"`
	// GuildID is the id of the [Guild] that owns this sticker.
	GuildID *snowflake.ID `json:"guild_id,omitempty"`
	// User is the [User] that uploaded the guild sticker.
	User *User `json:"user,omitempty"`
	// SortValue is the standard sticker's sort order within its pack.
	SortValue *int `json:"sort_value"`
}

// URL returns the URL of the sticker, using the file format matching its [StickerFormatType].
func (s Sticker) URL(opts ...CDNOpt) string {
	var format FileFormat
	switch s.FormatType {
	case StickerFormatTypeLottie:
		format = FileFormatLottie
	case StickerFormatTypeGIF:
		format = FileFormatGIF
	default:
		format = FileFormatPNG
	}
	return formatAssetURL(CustomSticker, append(opts, WithFormat(format)), s.ID)
}

// CreatedAt returns the creation time of the sticker, derived from its ID.
func (s Sticker) CreatedAt() time.Time {
	return s.ID.Time()
}

// StickerType is the type of [Sticker].
//
// See: https://discord.com/developers/docs/resources/sticker#sticker-object-sticker-types
type StickerType int

const (
	// StickerTypeStandard is an official sticker in a pack.
	StickerTypeStandard StickerType = iota + 1
	// StickerTypeGuild is a sticker uploaded to a [Guild] for the guild's members.
	StickerTypeGuild
)

// StickerFormatType is the format type of [Sticker].
//
// See: https://discord.com/developers/docs/resources/sticker#sticker-object-sticker-format-types
type StickerFormatType int

// Constants for [StickerFormatType].
const (
	// StickerFormatTypePNG is the PNG sticker format type.
	StickerFormatTypePNG StickerFormatType = iota + 1
	// StickerFormatTypeAPNG is the APNG sticker format type.
	StickerFormatTypeAPNG
	// StickerFormatTypeLottie is the LOTTIE sticker format type.
	StickerFormatTypeLottie
	// StickerFormatTypeGIF is the GIF sticker format type.
	StickerFormatTypeGIF
)

// StickerCreate is used to create a new [Sticker] for the [Guild].
//
// See: https://discord.com/developers/docs/resources/sticker#create-guild-sticker
type StickerCreate struct {
	// Name is the name of the sticker (2-30 characters).
	Name string `json:"name"`
	// Description is the description of the sticker (empty or 2-100 characters).
	Description string `json:"description,omitempty"`
	// Tags are the autocomplete/suggestion tags for the sticker (max 200 characters).
	Tags string `json:"tags"`
	// File is the sticker [File] to upload, must be a PNG, APNG, GIF, or Lottie JSON file, max 512 KiB.
	File *File `json:"-"`
}

// ToBody returns the [StickerCreate] ready for body.
func (c StickerCreate) ToBody() (any, error) {
	if c.File != nil {
		return PayloadWithFiles(c, c.File)
	}
	return c, nil
}

// StickerUpdate is used to modify the given [Sticker].
//
// See: https://discord.com/developers/docs/resources/sticker#modify-guild-sticker
type StickerUpdate struct {
	// Name is the name of the sticker (2-30 characters).
	Name *string `json:"name,omitempty"`
	// Description is the description of the sticker (2-100 characters).
	Description *string `json:"description,omitempty"`
	// Tags are the autocomplete/suggestion tags for the sticker (max 200 characters).
	Tags *string `json:"tags,omitempty"`
}

// StickerPack represents a pack of standard stickers.
//
// See: https://discord.com/developers/docs/resources/sticker#sticker-pack-object
type StickerPack struct {
	// ID is the id of the sticker pack.
	ID snowflake.ID `json:"id"`
	// Stickers are the stickers ([Sticker]) in the pack.
	Stickers []Sticker `json:"stickers"`
	// Name is the name of the sticker pack.
	Name string `json:"name"`
	// SkuID is the id of the pack's [SKU].
	SkuID snowflake.ID `json:"sku_id"`
	// CoverStickerID is the id of a sticker in the pack which is shown as the pack's icon.
	CoverStickerID snowflake.ID `json:"cover_sticker_id"`
	// Description is the description of the sticker pack.
	Description string `json:"description"`
	// BannerAssetID is the id of the sticker pack's banner image.
	BannerAssetID *snowflake.ID `json:"banner_asset_id"`
}

// BannerURL returns the sticker pack banner URL if set or nil.
func (p StickerPack) BannerURL(opts ...CDNOpt) *string {
	if p.BannerAssetID == nil {
		return nil
	}
	url := formatAssetURL(StickerPackBanner, opts, p.BannerAssetID)
	return &url
}

// StickerPacks is the response of the List Sticker Packs endpoint.
//
// See: https://discord.com/developers/docs/resources/sticker#list-sticker-packs
type StickerPacks struct {
	// StickerPacks are the sticker packs ([StickerPack]).
	StickerPacks []StickerPack `json:"sticker_packs"`
}
