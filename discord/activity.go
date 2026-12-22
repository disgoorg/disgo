package discord

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"time"

	"github.com/disgoorg/snowflake/v2"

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
	URL *string `json:"url,omitzero"`
	// CreatedAt is when the activity was added to the user's session.
	CreatedAt time.Time `json:"created_at"`
	// Timestamps are the start and/or end [ActivityTimestamps] of the game.
	Timestamps *ActivityTimestamps `json:"timestamps,omitzero"`
	// SyncID is the sync ID of the activity. It is not documented by Discord.
	SyncID *string `json:"sync_id,omitzero"`
	// ApplicationID is the [Application] ID for the game.
	// Discord sometimes sends it unquoted as an integer, both forms are accepted.
	ApplicationID snowflake.ID `json:"application_id,omitzero"`
	// StatusDisplayType is the [ActivityStatusDisplayType] which controls which field is displayed in the user's status text in the member list.
	StatusDisplayType *ActivityStatusDisplayType `json:"status_display_type,omitzero"`
	// Details is what the player is currently doing.
	Details *string `json:"details,omitzero"`
	// DetailsURL is the URL that is linked when clicking on the details text.
	DetailsURL *string `json:"details_url,omitzero"`
	// State is the user's current party status, or text used for a custom status.
	State *string `json:"state,omitzero"`
	// StateURL is the URL that is linked when clicking on the state text.
	StateURL *string `json:"state_url,omitzero"`
	// Emoji is the [PartialEmoji] used for a custom status.
	Emoji *PartialEmoji `json:"emoji,omitzero"`
	// Party is the [ActivityParty] information for the current party of the player.
	Party *ActivityParty `json:"party,omitzero"`
	// Assets are the [ActivityAssets] for the presence and their hover texts.
	Assets *ActivityAssets `json:"assets,omitzero"`
	// Secrets are the [ActivitySecrets] for Rich Presence joining and spectating.
	Secrets *ActivitySecrets `json:"secrets,omitzero"`
	// Instance is whether or not the activity is an instanced game session.
	Instance *bool `json:"instance,omitzero"`
	// Flags are the [ActivityFlags] OR'd together, describing what the payload includes.
	Flags ActivityFlags `json:"flags,omitzero"`
	// Buttons are the labels of the custom buttons shown in the Rich Presence (max 2).
	// Bots cannot access a user's activity button URLs.
	Buttons []string `json:"buttons,omitempty"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (a *Activity) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type activity Activity
	var v struct {
		CreatedAt     int64            `json:"created_at"`
		ApplicationID looseSnowflakeID `json:"application_id"`
		activity
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*a = Activity(v.activity)
	a.CreatedAt = time.UnixMilli(v.CreatedAt)
	a.ApplicationID = snowflake.ID(v.ApplicationID)
	return nil
}

// looseSnowflakeID is a [snowflake.ID] which can also be unmarshalled from an unquoted JSON number.
// JSON null and an empty string leave it zero.
type looseSnowflakeID snowflake.ID

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (id *looseSnowflakeID) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	v, err := dec.ReadValue()
	if err != nil {
		return err
	}
	switch v.Kind() {
	case 'n':
		return nil
	case '0':
	case '"':
		if bytes.IndexByte(v, '\\') >= 0 {
			return json.Unmarshal(v, (*snowflake.ID)(id))
		}
		if v = v[1 : len(v)-1]; len(v) == 0 {
			return nil
		}
	default:
		return fmt.Errorf("cannot unmarshal JSON %s into a snowflake", v.Kind())
	}
	n, err := strconv.ParseUint(string(v), 10, 64)
	if err != nil {
		return err
	}
	*id = looseSnowflakeID(n)
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (a Activity) MarshalJSONTo(enc *jsontext.Encoder) error {
	type activity Activity
	return json.MarshalEncode(enc, struct {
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

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (a *ActivityTimestamps) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	a.Start = time.UnixMilli(v.Start)
	a.End = time.UnixMilli(v.End)
	return nil
}

// MarshalJSONTo implements [json.MarshalerTo].
func (a ActivityTimestamps) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, struct {
		Start int64 `json:"start,omitzero"`
		End   int64 `json:"end,omitzero"`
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
	ID string `json:"id,omitzero"`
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
	LargeImage string `json:"large_image,omitzero"`
	// LargeText is the text displayed when hovering over the large image of the activity.
	LargeText string `json:"large_text,omitzero"`
	// LargeURL is the URL that is opened when clicking on the large image.
	LargeURL string `json:"large_url,omitzero"`
	// SmallImage is the small image of the activity.
	//
	// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-asset-image
	SmallImage string `json:"small_image,omitzero"`
	// SmallText is the text displayed when hovering over the small image of the activity.
	SmallText string `json:"small_text,omitzero"`
	// SmallURL is the URL that is opened when clicking on the small image.
	SmallURL string `json:"small_url,omitzero"`
}

// ActivitySecrets contain secrets for Rich Presence joining and spectating.
//
// See: https://discord.com/developers/docs/events/gateway-events#activity-object-activity-secrets
type ActivitySecrets struct {
	// Join is the secret for joining a party.
	Join string `json:"join,omitzero"`
	// Spectate is the secret for spectating a game.
	Spectate string `json:"spectate,omitzero"`
	// Match is the secret for a specific instanced match.
	Match string `json:"match,omitzero"`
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
