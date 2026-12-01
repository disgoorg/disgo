package discord

// Connection is a connection that the user has attached.
//
// See: https://discord.com/developers/docs/resources/user#connection-object
type Connection struct {
	// ID is the id of the connection account.
	ID string `json:"id"`
	// Name is the username of the connection account.
	Name string `json:"name"`
	// Type is the service of this connection.
	Type ConnectionType `json:"type"`
	// Revoked is whether the connection is revoked.
	Revoked bool `json:"revoked,omitempty"`
	// Integrations is an array of partial server [Integration] objects.
	Integrations []Integration `json:"integrations,omitempty"`
	// Verified is whether the connection is verified.
	Verified bool `json:"verified"`
	// FriendSync is whether friend sync is enabled for this connection.
	FriendSync bool `json:"friend_sync"`
	// ShowActivity is whether activities related to this connection will be shown in presence updates.
	ShowActivity bool `json:"show_activity"`
	// Visibility is the visibility of this connection.
	Visibility VisibilityType `json:"visibility"`
}

// ConnectionType is the service of a [Connection].
//
// See: https://discord.com/developers/docs/resources/user#connection-object-services
type ConnectionType string

const (
	// ConnectionTypeAmazonMusic is the Amazon Music service.
	ConnectionTypeAmazonMusic ConnectionType = "amazon-music"
	// ConnectionTypeBattleNet is the Battle.net service.
	//
	// Deprecated: will be removed permanently on 2026-09-22.
	ConnectionTypeBattleNet ConnectionType = "battlenet"
	// ConnectionTypeBluesky is the Bluesky service.
	ConnectionTypeBluesky ConnectionType = "bluesky"
	// ConnectionTypeBungie is the Bungie.net service.
	ConnectionTypeBungie ConnectionType = "bungie"
	// ConnectionTypeCrunchyroll is the Crunchyroll service.
	ConnectionTypeCrunchyroll ConnectionType = "crunchyroll"
	// ConnectionTypeDomain is the Domain service.
	ConnectionTypeDomain ConnectionType = "domain"
	// ConnectionTypeEbay is the eBay service.
	ConnectionTypeEbay ConnectionType = "ebay"
	// ConnectionTypeEpicGames is the Epic Games service.
	ConnectionTypeEpicGames ConnectionType = "epicgames"
	// ConnectionTypeFacebook is the Facebook service.
	ConnectionTypeFacebook ConnectionType = "facebook"
	// ConnectionTypeGitHub is the GitHub service.
	ConnectionTypeGitHub ConnectionType = "github"
	// ConnectionTypeInstagram is the Instagram service. This service can no longer be added by users.
	ConnectionTypeInstagram ConnectionType = "instagram"
	// ConnectionTypeLeagueOfLegends is the League of Legends service.
	ConnectionTypeLeagueOfLegends ConnectionType = "leagueoflegends"
	// ConnectionTypeMastodon is the Mastodon service.
	ConnectionTypeMastodon ConnectionType = "mastodon"
	// ConnectionTypePayPal is the PayPal service.
	ConnectionTypePayPal ConnectionType = "paypal"
	// ConnectionTypePlayStationNetwork is the PlayStation Network service.
	ConnectionTypePlayStationNetwork ConnectionType = "playstation"
	// ConnectionTypeReddit is the Reddit service.
	ConnectionTypeReddit ConnectionType = "reddit"
	// ConnectionTypeRiotGames is the Riot Games service.
	ConnectionTypeRiotGames ConnectionType = "riotgames"
	// ConnectionTypeRoblox is the Roblox service.
	ConnectionTypeRoblox ConnectionType = "roblox"
	// ConnectionTypeSpotify is the Spotify service.
	ConnectionTypeSpotify ConnectionType = "spotify"
	// ConnectionTypeSkype is the Skype service. This service can no longer be added by users.
	ConnectionTypeSkype ConnectionType = "skype"
	// ConnectionTypeSteam is the Steam service.
	ConnectionTypeSteam ConnectionType = "steam"
	// ConnectionTypeTikTok is the TikTok service.
	ConnectionTypeTikTok ConnectionType = "tiktok"
	// ConnectionTypeTwitch is the Twitch service.
	ConnectionTypeTwitch ConnectionType = "twitch"
	// ConnectionTypeX is the X (Twitter) service.
	ConnectionTypeX ConnectionType = "twitter"
	// ConnectionTypeXbox is the Xbox service.
	ConnectionTypeXbox ConnectionType = "xbox"
	// ConnectionTypeYouTube is the YouTube service.
	ConnectionTypeYouTube ConnectionType = "youtube"
)

// VisibilityType is the visibility of a [Connection].
//
// See: https://discord.com/developers/docs/resources/user#connection-object-visibility-types
type VisibilityType int

const (
	// VisibilityTypeNone is invisible to everyone except the user themselves.
	VisibilityTypeNone VisibilityType = iota
	// VisibilityTypeEveryone is visible to everyone.
	VisibilityTypeEveryone
)
