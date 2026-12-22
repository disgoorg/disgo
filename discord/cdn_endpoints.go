package discord

import (
	"strings"
)

const (
	// CDN is the base URL of Discord's CDN.
	//
	// See: https://discord.com/developers/docs/reference#image-formatting
	CDN = "https://cdn.discordapp.com"
	// CDNMedia is the base URL of Discord's media proxy, used for GIF stickers.
	CDNMedia = "https://media.discordapp.net"
)

// The CDN endpoints of Discord.
//
// See: https://discord.com/developers/docs/reference#image-formatting-cdn-endpoints
var (
	// CustomEmoji is the CDN endpoint for custom [Emoji] images.
	CustomEmoji = NewCDN("/emojis/{emote.id}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)

	// GuildIcon is the CDN endpoint for [Guild] icons.
	GuildIcon = NewCDN("/icons/{guild.id}/{guild.icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)
	// GuildSplash is the CDN endpoint for guild splash images.
	GuildSplash = NewCDN("/splashes/{guild.id}/{guild.splash.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)
	// GuildDiscoverySplash is the CDN endpoint for guild discovery splash images.
	GuildDiscoverySplash = NewCDN("/discovery-splashes/{guild.id}/{guild.discovery.splash.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)
	// GuildBanner is the CDN endpoint for guild banners.
	GuildBanner = NewCDN("/banners/{guild.id}/{guild.banner.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)

	// GuildScheduledEventCover is the CDN endpoint for [GuildScheduledEvent] cover images.
	GuildScheduledEventCover = NewCDN("/guild-events/{event.id}/{event.cover.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// RoleIcon is the CDN endpoint for [Role] icons.
	RoleIcon = NewCDN("/role-icons/{role.id}/{role.icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// UserBanner is the CDN endpoint for [User] banners.
	UserBanner = NewCDN("/banners/{user.id}/{user.banner.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)
	// UserAvatar is the CDN endpoint for user avatars.
	UserAvatar = NewCDN("/avatars/{user.id}/{user.avatar.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)
	// DefaultUserAvatar is the CDN endpoint for default user avatars.
	DefaultUserAvatar = NewCDN("/embed/avatars/{index}", FileFormatPNG)

	// ChannelIcon is the CDN endpoint for [Channel] icons.
	ChannelIcon = NewCDN("/channel-icons/{channel.id}/{channel.icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP)

	// MemberAvatar is the CDN endpoint for guild [Member] avatars.
	MemberAvatar = NewCDN("/guilds/{guild.id}/users/{user.id}/avatars/{member.avatar.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)
	// MemberBanner is the CDN endpoint for guild member banners.
	MemberBanner = NewCDN("/guilds/{guild.id}/users/{user.id}/banners/{member.banner.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF, FileFormatGIF)

	// AvatarDecoration is the CDN endpoint for avatar decorations ([AvatarDecorationData]).
	AvatarDecoration = NewCDN("/avatar-decoration-presets/{user.avatar.decoration.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebM, FileFormatAVIF)

	// GuildTagBadge is the CDN endpoint for guild tag badges.
	GuildTagBadge = NewCDN("/guild-tag-badges/{guild.id}/{badge.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// ApplicationIcon is the CDN endpoint for [Application] icons.
	ApplicationIcon = NewCDN("/app-icons/{application.id}/{icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)
	// ApplicationCover is the CDN endpoint for application cover images.
	ApplicationCover = NewCDN("/app-assets/{application.id}/{cover.image.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)
	// ApplicationAsset is the CDN endpoint for application assets.
	ApplicationAsset = NewCDN("/app-assets/{application.id}/{asset.id}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// AchievementIcon is the CDN endpoint for achievement icons.
	AchievementIcon = NewCDN("/app-assets/{application.id}/achievements/{achievement.id}/icons/{icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// StorePageAsset is the CDN endpoint for store page assets.
	StorePageAsset = NewCDN("/app-assets/{application.id}/store/{asset.id}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// TeamIcon is the CDN endpoint for [Team] icons.
	TeamIcon = NewCDN("/team-icons/{team.id}/{team.icon.hash}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)

	// StickerPackBanner is the CDN endpoint for [StickerPack] banners.
	StickerPackBanner = NewCDN("/app-assets/710982414301790216/store/{banner.asset.id}", FileFormatPNG, FileFormatJPEG, FileFormatWebP, FileFormatAVIF)
	// CustomSticker is the CDN endpoint for [Sticker] images. GIF stickers are served from [CDNMedia] instead of [CDN].
	CustomSticker = NewCDN("/stickers/{sticker.id}", FileFormatPNG, FileFormatLottie, FileFormatGIF)

	// AttachmentFile is the CDN endpoint for message [Attachment] files.
	AttachmentFile = NewCDN("/attachments/{channel.id}/{attachment.id}/{file.name}", FileFormatNone)

	// SoundboardSoundFile is the CDN endpoint for [SoundboardSound] files.
	SoundboardSoundFile = NewCDN("/soundboard-sounds/{sound.id}", FileFormatNone)

	// NameplateAsset is the CDN endpoint for [Nameplate] collectible assets.
	NameplateAsset = NewCDN("/assets/collectibles/{nameplate.asset}/asset", FileFormatWebM)
)

// FileFormat is the type of file on Discord's CDN.
//
// See: https://discord.com/developers/docs/reference#image-formatting-image-formats
type FileFormat string

// The available [FileFormat] values.
const (
	// FileFormatNone is used for [CDNEndpoint] values which do not take a file extension.
	FileFormatNone FileFormat = ""
	// FileFormatPNG is the PNG format.
	FileFormatPNG FileFormat = "png"
	// FileFormatJPEG is the JPEG format.
	FileFormatJPEG FileFormat = "jpg"
	// FileFormatWebP is the WebP format.
	FileFormatWebP FileFormat = "webp"
	// FileFormatAVIF is the AVIF format.
	FileFormatAVIF FileFormat = "avif"
	// FileFormatGIF is the GIF format.
	FileFormatGIF FileFormat = "gif"
	// FileFormatLottie is the Lottie format.
	FileFormatLottie FileFormat = "json"
	// FileFormatWebM is the WebM format.
	FileFormatWebM FileFormat = "webm"
)

// String returns the string representation of the [FileFormat].
func (f FileFormat) String() string {
	return string(f)
}

// Animated returns true if the [FileFormat] supports animation.
func (f FileFormat) Animated() bool {
	switch f {
	case FileFormatWebP, FileFormatAVIF, FileFormatGIF, FileFormatWebM:
		return true
	default:
		return false
	}
}

// NewCDN returns a new [CDNEndpoint] with the given route and supported [FileFormat] values.
// The first file format is used as the default format.
func NewCDN(route string, fileFormats ...FileFormat) *CDNEndpoint {
	return &CDNEndpoint{
		Route:   route,
		Formats: fileFormats,
	}
}

// CDNEndpoint is an endpoint on Discord's CDN.
//
// See: https://discord.com/developers/docs/reference#image-formatting-cdn-endpoints
type CDNEndpoint struct {
	// Route is the route of the endpoint with its URL parameters as placeholders.
	Route string
	// Formats are the [FileFormat] values supported by the endpoint.
	Formats []FileFormat
}

// URL returns the full URL of the [CDNEndpoint] in the given [FileFormat] with the given query values and URL parameters.
func (e CDNEndpoint) URL(format FileFormat, values QueryValues, params ...any) string {
	query := values.Encode()
	if query != "" {
		query = "?" + query
	}

	// for some reason custom gif stickers use a different cdn url, blame discord for this one
	if format == FileFormatGIF && e.Route == "/stickers/{sticker.id}" {
		return urlPrint(CDNMedia+e.Route+"."+format.String(), params...) + query
	}
	route := CDN + e.Route
	// only append period and file extension if the format is not FileFormatNone
	if format != FileFormatNone {
		route += "." + format.String()
	}

	return urlPrint(route, params...) + query
}

// DefaultCDNConfig returns a new [CDNConfig] with the given [FileFormat] and no query values.
func DefaultCDNConfig(format FileFormat) *CDNConfig {
	return &CDNConfig{
		Format: format,
		Values: QueryValues{},
	}
}

// CDNConfig is the configuration used to build a CDN URL.
type CDNConfig struct {
	// Format is the [FileFormat] of the requested file.
	Format FileFormat
	// Values are the query values appended to the URL.
	Values QueryValues
}

// Apply applies the given [CDNOpt] values to the [CDNConfig].
func (c *CDNConfig) Apply(opts []CDNOpt) {
	for _, opt := range opts {
		opt(c)
	}
}

// CDNOpt is a functional option to configure a [CDNConfig].
type CDNOpt func(config *CDNConfig)

// WithSize sets the size query parameter of the requested image.
// Image size can be any power of two between 16 and 4096.
//
// See: https://discord.com/developers/docs/reference#image-formatting
func WithSize(size int) CDNOpt {
	return func(config *CDNConfig) {
		config.Values["size"] = size
	}
}

// WithFormat sets the [FileFormat] of the requested file.
func WithFormat(format FileFormat) CDNOpt {
	return func(config *CDNConfig) {
		config.Format = format
	}
}

func formatAssetURL(cdnRoute *CDNEndpoint, opts []CDNOpt, params ...any) string {
	format := FileFormatNone
	if len(cdnRoute.Formats) > 0 { // just in case someone fucks up
		// use the first provided format in the route definition itself. if the user provides a different format, this will be overriden by the apply function call below
		// previously, the default format was png, which would cause issues for cdn endpoints like attachments and soundboard sounds, requiring custom "overrides"
		format = cdnRoute.Formats[0]
	}
	cfg := DefaultCDNConfig(format)
	cfg.Apply(opts)

	var lastStringParam string
	lastParam := params[len(params)-1]
	if str, ok := lastParam.(string); ok {
		if str == "" {
			return ""
		}
		lastStringParam = str
	} else if ptrStr, ok := lastParam.(*string); ok {
		if ptrStr == nil {
			return ""
		}
		lastStringParam = *ptrStr
	}

	// some endpoints have a_ prefix for animated images except the AvatarDecoration endpoint does not like this
	if strings.HasPrefix(lastStringParam, "a_") && !cfg.Format.Animated() && cdnRoute.Route != "/avatar-decoration-presets/{user.avatar.decoration.hash}" {
		cfg.Format = FileFormatGIF
	}

	return cdnRoute.URL(cfg.Format, cfg.Values, params...)
}
