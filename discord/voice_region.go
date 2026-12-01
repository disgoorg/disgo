package discord

// VoiceRegion is a voice region that can be used when setting a voice or stage channel's rtc_region ([GuildAudioChannel.RTCRegion]).
//
// See: https://discord.com/developers/docs/resources/voice#voice-region-object
type VoiceRegion struct {
	// ID is the unique id for the region.
	ID string `json:"id"`
	// Name is the name of the region.
	Name string `json:"name"`
	// Optimal is true for a single server that is closest to the current user's client.
	Optimal bool `json:"optimal"`
	// Deprecated is whether this is a deprecated voice region (avoid switching to these).
	Deprecated bool `json:"deprecated"`
	// Custom is whether this is a custom voice region (used for events/etc).
	Custom bool `json:"custom"`
}
