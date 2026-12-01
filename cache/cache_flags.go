package cache

import "github.com/disgoorg/disgo/internal/flags"

// Flags are used to enable/disable certain internal caches.
type Flags int

// Constants for the [Flags].
const (
	// FlagGuilds enables caching of guilds ([discord.Guild]).
	FlagGuilds Flags = 1 << iota
	// FlagGuildScheduledEvents enables caching of guild scheduled events ([discord.GuildScheduledEvent]).
	FlagGuildScheduledEvents
	// FlagMembers enables caching of guild members ([discord.Member]).
	FlagMembers
	// FlagThreadMembers enables caching of thread members ([discord.ThreadMember]).
	FlagThreadMembers
	// FlagMessages enables caching of messages ([discord.Message]).
	FlagMessages
	// FlagPresences enables caching of presences ([discord.Presence]).
	FlagPresences
	// FlagChannels enables caching of channels ([discord.GuildChannel]).
	FlagChannels
	// FlagRoles enables caching of roles ([discord.Role]).
	FlagRoles
	// FlagEmojis enables caching of emojis ([discord.Emoji]).
	FlagEmojis
	// FlagStickers enables caching of stickers ([discord.Sticker]).
	FlagStickers
	// FlagVoiceStates enables caching of voice states ([discord.VoiceState]).
	FlagVoiceStates
	// FlagStageInstances enables caching of stage instances ([discord.StageInstance]).
	FlagStageInstances
	// FlagGuildSoundboardSounds enables caching of guild soundboard sounds ([discord.SoundboardSound]).
	FlagGuildSoundboardSounds

	// FlagsNone disables all caches.
	FlagsNone Flags = 0
	// FlagsAll enables all caches.
	FlagsAll = FlagGuilds |
		FlagGuildScheduledEvents |
		FlagMembers |
		FlagThreadMembers |
		FlagMessages |
		FlagPresences |
		FlagChannels |
		FlagRoles |
		FlagEmojis |
		FlagStickers |
		FlagVoiceStates |
		FlagStageInstances |
		FlagGuildSoundboardSounds
)

// Add allows you to add multiple bits together, producing a new bit.
func (f Flags) Add(bits ...Flags) Flags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f Flags) Remove(bits ...Flags) Flags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f Flags) Has(bits ...Flags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f Flags) Missing(bits ...Flags) bool {
	return flags.Missing(f, bits...)
}
