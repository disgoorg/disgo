package gateway

import "github.com/disgoorg/disgo/internal/flags"

// Intents are bitwise values passed in the intents parameter when identifying, which correlate to a set of related
// Gateway events. If you do not specify an intent when identifying, you will not receive any of the Gateway events
// associated with that intent.
//
// See: https://discord.com/developers/docs/events/gateway#gateway-intents
type Intents int64

// Gateway intents and the events they are associated with.
//
// See: https://discord.com/developers/docs/events/gateway#list-of-intents
const (
	// IntentGuilds is the GUILDS (1 << 0) intent for guild, role, channel, thread, stage instance and voice channel status/start time events.
	IntentGuilds Intents = 1 << iota
	// IntentGuildMembers is the privileged GUILD_MEMBERS (1 << 1) intent for [EventTypeGuildMemberAdd], [EventTypeGuildMemberUpdate], [EventTypeGuildMemberRemove] and [EventTypeThreadMembersUpdate] events.
	IntentGuildMembers
	// IntentGuildModeration is the GUILD_MODERATION (1 << 2) intent for [EventTypeGuildAuditLogEntryCreate], [EventTypeGuildBanAdd] and [EventTypeGuildBanRemove] events.
	IntentGuildModeration
	// IntentGuildExpressions is the GUILD_EXPRESSIONS (1 << 3) intent for guild emoji, sticker and soundboard sound events.
	IntentGuildExpressions
	// IntentGuildIntegrations is the GUILD_INTEGRATIONS (1 << 4) intent for [EventTypeGuildIntegrationsUpdate], [EventTypeIntegrationCreate], [EventTypeIntegrationUpdate] and [EventTypeIntegrationDelete] events.
	IntentGuildIntegrations
	// IntentGuildWebhooks is the GUILD_WEBHOOKS (1 << 5) intent for [EventTypeWebhooksUpdate] events.
	IntentGuildWebhooks
	// IntentGuildInvites is the GUILD_INVITES (1 << 6) intent for [EventTypeInviteCreate] and [EventTypeInviteDelete] events.
	IntentGuildInvites
	// IntentGuildVoiceStates is the GUILD_VOICE_STATES (1 << 7) intent for [EventTypeVoiceChannelEffectSend] and [EventTypeVoiceStateUpdate] events.
	IntentGuildVoiceStates
	// IntentGuildPresences is the privileged GUILD_PRESENCES (1 << 8) intent for [EventTypePresenceUpdate] events.
	IntentGuildPresences
	// IntentGuildMessages is the GUILD_MESSAGES (1 << 9) intent for [EventTypeMessageCreate], [EventTypeMessageUpdate], [EventTypeMessageDelete] and [EventTypeMessageDeleteBulk] events in guilds.
	IntentGuildMessages
	// IntentGuildMessageReactions is the GUILD_MESSAGE_REACTIONS (1 << 10) intent for message reaction events in guilds.
	IntentGuildMessageReactions
	// IntentGuildMessageTyping is the GUILD_MESSAGE_TYPING (1 << 11) intent for [EventTypeTypingStart] events in guilds.
	IntentGuildMessageTyping
	// IntentDirectMessages is the DIRECT_MESSAGES (1 << 12) intent for [EventTypeMessageCreate], [EventTypeMessageUpdate], [EventTypeMessageDelete] and [EventTypeChannelPinsUpdate] events in DMs.
	IntentDirectMessages
	// IntentDirectMessageReactions is the DIRECT_MESSAGE_REACTIONS (1 << 13) intent for message reaction events in DMs.
	IntentDirectMessageReactions
	// IntentDirectMessageTyping is the DIRECT_MESSAGE_TYPING (1 << 14) intent for [EventTypeTypingStart] events in DMs.
	IntentDirectMessageTyping
	// IntentMessageContent is the privileged MESSAGE_CONTENT (1 << 15) intent. It does not represent individual events, but
	// rather affects what data is present for events that could contain message content fields.
	//
	// See: https://discord.com/developers/docs/events/gateway#message-content-intent
	IntentMessageContent
	// IntentGuildScheduledEvents is the GUILD_SCHEDULED_EVENTS (1 << 16) intent for guild scheduled event events.
	IntentGuildScheduledEvents
	_
	_
	_
	// IntentAutoModerationConfiguration is the AUTO_MODERATION_CONFIGURATION (1 << 20) intent for [EventTypeAutoModerationRuleCreate], [EventTypeAutoModerationRuleUpdate] and [EventTypeAutoModerationRuleDelete] events.
	IntentAutoModerationConfiguration
	// IntentAutoModerationExecution is the AUTO_MODERATION_EXECUTION (1 << 21) intent for [EventTypeAutoModerationActionExecution] events.
	IntentAutoModerationExecution
	_
	_
	// IntentGuildMessagePolls is the GUILD_MESSAGE_POLLS (1 << 24) intent for [EventTypeMessagePollVoteAdd] and [EventTypeMessagePollVoteRemove] events in guilds.
	IntentGuildMessagePolls
	// IntentDirectMessagePolls is the DIRECT_MESSAGE_POLLS (1 << 25) intent for [EventTypeMessagePollVoteAdd] and [EventTypeMessagePollVoteRemove] events in DMs.
	IntentDirectMessagePolls

	// IntentsGuild is a disgo combination of all guild related intents (excluding auto moderation).
	IntentsGuild = IntentGuilds |
		IntentGuildMembers |
		IntentGuildModeration |
		IntentGuildExpressions |
		IntentGuildIntegrations |
		IntentGuildWebhooks |
		IntentGuildInvites |
		IntentGuildVoiceStates |
		IntentGuildPresences |
		IntentGuildMessages |
		IntentGuildMessageReactions |
		IntentGuildMessageTyping |
		IntentGuildScheduledEvents |
		IntentGuildMessagePolls

	// IntentsDirectMessage is a disgo combination of all direct message related intents.
	IntentsDirectMessage = IntentDirectMessages |
		IntentDirectMessageReactions |
		IntentDirectMessageTyping |
		IntentDirectMessagePolls

	// IntentsMessagePolls is a disgo combination of all message poll related intents.
	IntentsMessagePolls = IntentGuildMessagePolls |
		IntentDirectMessagePolls

	// IntentsNonPrivileged is a disgo combination of all standard (non-privileged) intents.
	IntentsNonPrivileged = IntentGuilds |
		IntentGuildModeration |
		IntentGuildExpressions |
		IntentGuildIntegrations |
		IntentGuildWebhooks |
		IntentGuildInvites |
		IntentGuildVoiceStates |
		IntentGuildMessages |
		IntentGuildMessageReactions |
		IntentGuildMessageTyping |
		IntentDirectMessages |
		IntentDirectMessageReactions |
		IntentDirectMessageTyping |
		IntentGuildScheduledEvents |
		IntentAutoModerationConfiguration |
		IntentAutoModerationExecution |
		IntentGuildMessagePolls |
		IntentDirectMessagePolls

	// IntentsPrivileged is a disgo combination of all privileged intents, which need to be enabled for your app in the
	// Developer Portal before they can be used.
	//
	// See: https://discord.com/developers/docs/events/gateway#privileged-intents
	IntentsPrivileged = IntentGuildMembers |
		IntentGuildPresences | IntentMessageContent

	// IntentsAll is a disgo combination of all intents.
	IntentsAll = IntentsNonPrivileged |
		IntentsPrivileged

	// IntentsDefault is the default intents used by disgo, which is [IntentsNone].
	IntentsDefault = IntentsNone

	// IntentsNone represents no intents.
	IntentsNone Intents = 0
)

// Add returns a new [Intents] with the given bits added.
func (i Intents) Add(bits ...Intents) Intents {
	return flags.Add(i, bits...)
}

// Remove returns a new [Intents] with the given bits removed.
func (i Intents) Remove(bits ...Intents) Intents {
	return flags.Remove(i, bits...)
}

// Has returns whether all the given bits are set.
func (i Intents) Has(bits ...Intents) bool {
	return flags.Has(i, bits...)
}

// Missing returns whether any of the given bits is not set.
func (i Intents) Missing(bits ...Intents) bool {
	return flags.Missing(i, bits...)
}
