package discord

import (
	"time"

	"github.com/disgoorg/json/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// ActivityType is the type of an [Activity], one of Playing, Streaming, Listening, Watching, Custom or Competing.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-types
type ActivityType int

// All [ActivityType] values.
const (
	// ActivityTypeGame is displayed as "Playing {name}".
	ActivityTypeGame ActivityType = iota
	// ActivityTypeStreaming is displayed as "Streaming {details}".
	// The streaming type currently only supports Twitch and YouTube URLs.
	ActivityTypeStreaming
	// ActivityTypeListening is displayed as "Listening to {name}".
	ActivityTypeListening
	// ActivityTypeWatching is displayed as "Watching {name}".
	ActivityTypeWatching
	// ActivityTypeCustom is displayed as "{emoji} {state}".
	ActivityTypeCustom
	// ActivityTypeCompeting is displayed as "Competing in {name}".
	ActivityTypeCompeting
)

// Activity represents an activity of a [User]'s presence.
// Bot users are only able to set [Activity.Name], [Activity.State], [Activity.Type] and [Activity.URL].
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-structure
type Activity struct {
	// ID is the ID of the activity. It is not documented by Discord.
	ID string `json:"id"`
	// Name is the activity's name.
	Name string `json:"name"`
	// Type is the [ActivityType].
	Type ActivityType `json:"type"`
	// URL is the stream URL, validated when Type is [ActivityTypeStreaming].
	URL *string `json:"url,omitempty"`
	// CreatedAt is when the activity was added to the user's session.
	CreatedAt time.Time `json:"created_at"`
	// Timestamps are the start and/or end [ActivityTimestamps] of the game.
	Timestamps *ActivityTimestamps `json:"timestamps,omitempty"`
	// SyncID is the sync ID of the activity. It is not documented by Discord.
	SyncID *string `json:"sync_id,omitempty"`
	// ApplicationID is the [Application] ID for the game.
	// It is usually a [snowflake.ID] but for some fucking reason Discord sometimes sends it unquoted as an integer, fuck you Discord.
	ApplicationID json.Number `json:"application_id,omitempty"`
	// StatusDisplayType is the [ActivityStatusDisplayType] which controls which field is displayed in the user's status text in the member list.
	StatusDisplayType *ActivityStatusDisplayType `json:"status_display_type,omitempty"`
	// Details is what the player is currently doing.
	Details *string `json:"details,omitempty"`
	// DetailsURL is the URL that is linked when clicking on the details text.
	DetailsURL *string `json:"details_url,omitempty"`
	// State is the user's current party status, or text used for a custom status.
	State *string `json:"state,omitempty"`
	// StateURL is the URL that is linked when clicking on the state text.
	StateURL *string `json:"state_url,omitempty"`
	// Emoji is the [PartialEmoji] used for a custom status.
	Emoji *PartialEmoji `json:"emoji,omitempty"`
	// Party is the [ActivityParty] information for the current party of the player.
	Party *ActivityParty `json:"party,omitempty"`
	// Assets are the [ActivityAssets] for the presence and their hover texts.
	Assets *ActivityAssets `json:"assets,omitempty"`
	// Secrets are the [ActivitySecrets] for Rich Presence joining and spectating.
	Secrets *ActivitySecrets `json:"secrets,omitempty"`
	// Instance is whether or not the activity is an instanced game session.
	Instance *bool `json:"instance,omitempty"`
	// Flags are the [ActivityFlags] OR'd together, describing what the payload includes.
	Flags ActivityFlags `json:"flags,omitempty"`
	// Buttons are the labels of the custom buttons shown in the Rich Presence (max 2).
	// Bots cannot access a user's activity button URLs.
	Buttons []string `json:"buttons,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *Activity) UnmarshalJSON(data []byte) error {
	type activity Activity
	var v struct {
		CreatedAt int64 `json:"created_at"`
		activity
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*a = Activity(v.activity)
	a.CreatedAt = time.UnixMilli(v.CreatedAt)
	return nil
}

// MarshalJSON implements json.Marshaler.
func (a Activity) MarshalJSON() ([]byte, error) {
	type activity Activity
	return json.Marshal(struct {
		CreatedAt int64 `json:"created_at"`
		activity
	}{
		CreatedAt: a.CreatedAt.UnixMilli(),
		activity:  activity(a),
	})
}

// ActivityFlags add additional information to an [Activity], describing what the payload includes.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-flags
type ActivityFlags int

// All [ActivityFlags].
const (
	ActivityFlagInstance ActivityFlags = 1 << iota
	ActivityFlagJoin
	ActivityFlagSpectate
	ActivityFlagJoinRequest
	ActivityFlagSync
	ActivityFlagPlay
	ActivityFlagPartyPrivacyFriends
	ActivityFlagPartyPrivacyVoiceChannel
	ActivityFlagEmbedded
)

// Add allows you to add multiple bits together, producing a new bit.
func (f ActivityFlags) Add(bits ...ActivityFlags) ActivityFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f ActivityFlags) Remove(bits ...ActivityFlags) ActivityFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f ActivityFlags) Has(bits ...ActivityFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f ActivityFlags) Missing(bits ...ActivityFlags) bool {
	return flags.Missing(f, bits...)
}

// ActivityButton is a custom button shown in the Rich Presence of an [Activity].
// When received over the gateway, only the button labels are sent.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-buttons
type ActivityButton struct {
	// Label is the text shown on the button (1-32 characters).
	Label string `json:"label"`
	// URL is the URL opened when clicking the button (1-512 characters).
	URL string `json:"url"`
}

// ActivityTimestamps represents when a [User] started and ended their [Activity].
// For [ActivityTypeListening] and [ActivityTypeWatching] activities, you can include both start and end timestamps to display a time bar.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-timestamps
type ActivityTimestamps struct {
	// Start is when the activity started.
	Start time.Time
	// End is when the activity ends.
	End time.Time
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *ActivityTimestamps) UnmarshalJSON(data []byte) error {
	var v struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	a.Start = time.UnixMilli(v.Start)
	a.End = time.UnixMilli(v.End)
	return nil
}

// MarshalJSON implements json.Marshaler.
func (a ActivityTimestamps) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Start int64 `json:"start,omitempty"`
		End   int64 `json:"end,omitempty"`
	}{
		Start: a.Start.UnixMilli(),
		End:   a.End.UnixMilli(),
	})
}

// ActivityParty is information for the current party of the player.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-party
type ActivityParty struct {
	// ID is the ID of the party.
	ID string `json:"id,omitempty"`
	// Size is used to show the party's current and maximum size (current_size, max_size).
	Size [2]int `json:"size,omitempty"`
}

// ActivityAssets are the images for the presence and their hover texts.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-assets
type ActivityAssets struct {
	// LargeImage is the large image of the activity.
	//
	// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-asset-image
	LargeImage string `json:"large_image,omitempty"`
	// LargeText is the text displayed when hovering over the large image of the activity.
	LargeText string `json:"large_text,omitempty"`
	// LargeURL is the URL that is opened when clicking on the large image.
	LargeURL string `json:"large_url,omitempty"`
	// SmallImage is the small image of the activity.
	//
	// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-asset-image
	SmallImage string `json:"small_image,omitempty"`
	// SmallText is the text displayed when hovering over the small image of the activity.
	SmallText string `json:"small_text,omitempty"`
	// SmallURL is the URL that is opened when clicking on the small image.
	SmallURL string `json:"small_url,omitempty"`
}

// ActivitySecrets contain secrets for Rich Presence joining and spectating.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-secrets
type ActivitySecrets struct {
	// Join is the secret for joining a party.
	Join string `json:"join,omitempty"`
	// Spectate is the secret for spectating a game.
	Spectate string `json:"spectate,omitempty"`
	// Match is the secret for a specific instanced match.
	Match string `json:"match,omitempty"`
}

// ActivityStatusDisplayType controls which field of an [Activity] is displayed in the user's status text in the member list.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-status-display-types
type ActivityStatusDisplayType int

// All [ActivityStatusDisplayType] values.
const (
	// ActivityStatusDisplayTypeName displays the [Activity.Name], e.g. "Listening to Spotify".
	ActivityStatusDisplayTypeName ActivityStatusDisplayType = iota
	// ActivityStatusDisplayTypeState displays the [Activity.State], e.g. "Listening to Rick Astley".
	ActivityStatusDisplayTypeState
	// ActivityStatusDisplayTypeDetails displays the [Activity.Details], e.g. "Listening to Never Gonna Give You Up".
	ActivityStatusDisplayTypeDetails
)
