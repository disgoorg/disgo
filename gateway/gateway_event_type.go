package gateway

// EventType is the name of a Gateway dispatch event, sent in the t field of a Gateway event payload.
//
// See: https://discord.com/developers/docs/events/gateway-events#event-names
type EventType string

// Gateway receive event names.
//
// See: https://discord.com/developers/docs/events/gateway-events#receive-events
const (
	// EventTypeHeartbeatAck is not a real event type, but is used by disgo to dispatch heartbeat ACKs ([OpcodeHeartbeatACK]) to the [github.com/disgoorg/disgo/bot.EventManager].
	EventTypeHeartbeatAck EventType = "__HEARTBEAT_ACK__"
	// EventTypeUnknown is not a real event type, but is used by disgo to pass events not known to it ([EventUnknown]) to the [EventHandlerFunc].
	EventTypeUnknown EventType = "__UNKNOWN__"
	// EventTypeReady contains the initial state information ([EventReady]).
	EventTypeReady EventType = "READY"
	// EventTypeResumed is the response to Resume ([OpcodeResume]).
	EventTypeResumed EventType = "RESUMED"
	// EventTypeRateLimited is sent when the application was rate limited for a gateway [Opcode].
	EventTypeRateLimited EventType = "RATE_LIMITED"
	// EventTypeApplicationCommandPermissionsUpdate is sent when an application command permission ([discord.ApplicationCommandPermissions]) was updated.
	EventTypeApplicationCommandPermissionsUpdate EventType = "APPLICATION_COMMAND_PERMISSIONS_UPDATE"
	// EventTypeAutoModerationRuleCreate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) was created.
	EventTypeAutoModerationRuleCreate EventType = "AUTO_MODERATION_RULE_CREATE"
	// EventTypeAutoModerationRuleUpdate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) was updated.
	EventTypeAutoModerationRuleUpdate EventType = "AUTO_MODERATION_RULE_UPDATE"
	// EventTypeAutoModerationRuleDelete is sent when an Auto Moderation rule ([discord.AutoModerationRule]) was deleted.
	EventTypeAutoModerationRuleDelete EventType = "AUTO_MODERATION_RULE_DELETE"
	// EventTypeAutoModerationActionExecution is sent when an Auto Moderation rule was triggered and an action was executed (e.g. a message was blocked).
	EventTypeAutoModerationActionExecution EventType = "AUTO_MODERATION_ACTION_EXECUTION"
	// EventTypeChannelCreate is sent when a new guild channel ([discord.GuildChannel]) was created.
	EventTypeChannelCreate EventType = "CHANNEL_CREATE"
	// EventTypeChannelUpdate is sent when a [discord.Channel] was updated.
	EventTypeChannelUpdate EventType = "CHANNEL_UPDATE"
	// EventTypeChannelDelete is sent when a [discord.Channel] was deleted.
	EventTypeChannelDelete EventType = "CHANNEL_DELETE"
	// EventTypeChannelInfo is the response to Request Channel Info ([OpcodeRequestChannelInfo]).
	EventTypeChannelInfo EventType = "CHANNEL_INFO"
	// EventTypeChannelPinsUpdate is sent when a [discord.Message] was pinned or unpinned.
	EventTypeChannelPinsUpdate EventType = "CHANNEL_PINS_UPDATE"
	// EventTypeEntitlementCreate is sent when a [discord.Entitlement] was created.
	EventTypeEntitlementCreate EventType = "ENTITLEMENT_CREATE"
	// EventTypeEntitlementUpdate is sent when a [discord.Entitlement] was updated or renewed.
	EventTypeEntitlementUpdate EventType = "ENTITLEMENT_UPDATE"
	// EventTypeEntitlementDelete is sent when a [discord.Entitlement] was deleted.
	EventTypeEntitlementDelete EventType = "ENTITLEMENT_DELETE"
	// EventTypeThreadCreate is sent when a thread ([discord.GuildThread]) was created, also sent when being added to a private thread.
	EventTypeThreadCreate EventType = "THREAD_CREATE"
	// EventTypeThreadUpdate is sent when a thread ([discord.GuildThread]) was updated.
	EventTypeThreadUpdate EventType = "THREAD_UPDATE"
	// EventTypeThreadDelete is sent when a thread ([discord.GuildThread]) was deleted.
	EventTypeThreadDelete EventType = "THREAD_DELETE"
	// EventTypeThreadListSync is sent when gaining access to a channel, contains all active threads in that channel.
	EventTypeThreadListSync EventType = "THREAD_LIST_SYNC"
	// EventTypeThreadMemberUpdate is sent when the [discord.ThreadMember] for the current user was updated.
	EventTypeThreadMemberUpdate EventType = "THREAD_MEMBER_UPDATE"
	// EventTypeThreadMembersUpdate is sent when some users were added to or removed from a thread.
	EventTypeThreadMembersUpdate EventType = "THREAD_MEMBERS_UPDATE"
	// EventTypeGuildCreate is sent to lazy-load an unavailable [discord.Guild], when a guild became available, or when the user joined a new guild.
	EventTypeGuildCreate EventType = "GUILD_CREATE"
	// EventTypeGuildUpdate is sent when a [discord.Guild] was updated.
	EventTypeGuildUpdate EventType = "GUILD_UPDATE"
	// EventTypeGuildDelete is sent when a [discord.Guild] became unavailable, or the user left/was removed from a guild.
	EventTypeGuildDelete EventType = "GUILD_DELETE"
	// EventTypeGuildAuditLogEntryCreate is sent when a guild audit log entry ([discord.AuditLogEntry]) was created.
	EventTypeGuildAuditLogEntryCreate EventType = "GUILD_AUDIT_LOG_ENTRY_CREATE"
	// EventTypeGuildBanAdd is sent when a [discord.User] was banned from a guild.
	EventTypeGuildBanAdd EventType = "GUILD_BAN_ADD"
	// EventTypeGuildBanRemove is sent when a [discord.User] was unbanned from a guild.
	EventTypeGuildBanRemove EventType = "GUILD_BAN_REMOVE"
	// EventTypeGuildEmojisUpdate is sent when guild emojis ([discord.Emoji]) were updated.
	EventTypeGuildEmojisUpdate EventType = "GUILD_EMOJIS_UPDATE"
	// EventTypeGuildStickersUpdate is sent when guild stickers ([discord.Sticker]) were updated.
	EventTypeGuildStickersUpdate EventType = "GUILD_STICKERS_UPDATE"
	// EventTypeGuildIntegrationsUpdate is sent when a guild [discord.Integration] was updated.
	EventTypeGuildIntegrationsUpdate EventType = "GUILD_INTEGRATIONS_UPDATE"
	// EventTypeGuildMemberAdd is sent when a new [discord.User] joined a guild.
	EventTypeGuildMemberAdd EventType = "GUILD_MEMBER_ADD"
	// EventTypeGuildMemberRemove is sent when a [discord.User] was removed from a guild.
	EventTypeGuildMemberRemove EventType = "GUILD_MEMBER_REMOVE"
	// EventTypeGuildMemberUpdate is sent when a guild member ([discord.Member]) was updated.
	EventTypeGuildMemberUpdate EventType = "GUILD_MEMBER_UPDATE"
	// EventTypeGuildMembersChunk is the response to Request Guild Members ([OpcodeRequestGuildMembers]).
	EventTypeGuildMembersChunk EventType = "GUILD_MEMBERS_CHUNK"
	// EventTypeGuildRoleCreate is sent when a guild [discord.Role] was created.
	EventTypeGuildRoleCreate EventType = "GUILD_ROLE_CREATE"
	// EventTypeGuildRoleUpdate is sent when a guild [discord.Role] was updated.
	EventTypeGuildRoleUpdate EventType = "GUILD_ROLE_UPDATE"
	// EventTypeGuildRoleDelete is sent when a guild [discord.Role] was deleted.
	EventTypeGuildRoleDelete EventType = "GUILD_ROLE_DELETE"
	// EventTypeGuildScheduledEventCreate is sent when a [discord.GuildScheduledEvent] was created.
	EventTypeGuildScheduledEventCreate EventType = "GUILD_SCHEDULED_EVENT_CREATE"
	// EventTypeGuildScheduledEventUpdate is sent when a [discord.GuildScheduledEvent] was updated.
	EventTypeGuildScheduledEventUpdate EventType = "GUILD_SCHEDULED_EVENT_UPDATE"
	// EventTypeGuildScheduledEventDelete is sent when a [discord.GuildScheduledEvent] was deleted.
	EventTypeGuildScheduledEventDelete EventType = "GUILD_SCHEDULED_EVENT_DELETE"
	// EventTypeGuildScheduledEventUserAdd is sent when a user subscribed to a [discord.GuildScheduledEvent].
	EventTypeGuildScheduledEventUserAdd EventType = "GUILD_SCHEDULED_EVENT_USER_ADD"
	// EventTypeGuildScheduledEventUserRemove is sent when a user unsubscribed from a [discord.GuildScheduledEvent].
	EventTypeGuildScheduledEventUserRemove EventType = "GUILD_SCHEDULED_EVENT_USER_REMOVE"
	// EventTypeGuildSoundboardSoundCreate is sent when a guild [discord.SoundboardSound] was created.
	EventTypeGuildSoundboardSoundCreate EventType = "GUILD_SOUNDBOARD_SOUND_CREATE"
	// EventTypeGuildSoundboardSoundUpdate is sent when a guild [discord.SoundboardSound] was updated.
	EventTypeGuildSoundboardSoundUpdate EventType = "GUILD_SOUNDBOARD_SOUND_UPDATE"
	// EventTypeGuildSoundboardSoundDelete is sent when a guild [discord.SoundboardSound] was deleted.
	EventTypeGuildSoundboardSoundDelete EventType = "GUILD_SOUNDBOARD_SOUND_DELETE"
	// EventTypeGuildSoundboardSoundsUpdate is sent when guild soundboard sounds ([discord.SoundboardSound]) were updated.
	EventTypeGuildSoundboardSoundsUpdate EventType = "GUILD_SOUNDBOARD_SOUNDS_UPDATE"
	// EventTypeIntegrationCreate is sent when a guild [discord.Integration] was created.
	EventTypeIntegrationCreate EventType = "INTEGRATION_CREATE"
	// EventTypeIntegrationUpdate is sent when a guild [discord.Integration] was updated.
	EventTypeIntegrationUpdate EventType = "INTEGRATION_UPDATE"
	// EventTypeIntegrationDelete is sent when a guild [discord.Integration] was deleted.
	EventTypeIntegrationDelete EventType = "INTEGRATION_DELETE"
	// EventTypeInteractionCreate is sent when a user used an interaction ([discord.Interaction]), such as an Application Command.
	EventTypeInteractionCreate EventType = "INTERACTION_CREATE"
	// EventTypeInviteCreate is sent when an [discord.Invite] to a channel was created.
	EventTypeInviteCreate EventType = "INVITE_CREATE"
	// EventTypeInviteDelete is sent when an [discord.Invite] to a channel was deleted.
	EventTypeInviteDelete EventType = "INVITE_DELETE"
	// EventTypeMessageCreate is sent when a [discord.Message] was created.
	EventTypeMessageCreate EventType = "MESSAGE_CREATE"
	// EventTypeMessageUpdate is sent when a [discord.Message] was edited.
	EventTypeMessageUpdate EventType = "MESSAGE_UPDATE"
	// EventTypeMessageDelete is sent when a [discord.Message] was deleted.
	EventTypeMessageDelete EventType = "MESSAGE_DELETE"
	// EventTypeMessageDeleteBulk is sent when multiple messages were deleted at once.
	EventTypeMessageDeleteBulk EventType = "MESSAGE_DELETE_BULK"
	// EventTypeMessagePollVoteAdd is sent when a user voted on a [discord.Poll].
	EventTypeMessagePollVoteAdd EventType = "MESSAGE_POLL_VOTE_ADD"
	// EventTypeMessagePollVoteRemove is sent when a user removed a vote on a [discord.Poll].
	EventTypeMessagePollVoteRemove EventType = "MESSAGE_POLL_VOTE_REMOVE"
	// EventTypeMessageReactionAdd is sent when a user reacted to a [discord.Message].
	EventTypeMessageReactionAdd EventType = "MESSAGE_REACTION_ADD"
	// EventTypeMessageReactionRemove is sent when a user removed a reaction from a [discord.Message].
	EventTypeMessageReactionRemove EventType = "MESSAGE_REACTION_REMOVE"
	// EventTypeMessageReactionRemoveAll is sent when all reactions were explicitly removed from a [discord.Message].
	EventTypeMessageReactionRemoveAll EventType = "MESSAGE_REACTION_REMOVE_ALL"
	// EventTypeMessageReactionRemoveEmoji is sent when all reactions for a given emoji were explicitly removed from a [discord.Message].
	EventTypeMessageReactionRemoveEmoji EventType = "MESSAGE_REACTION_REMOVE_EMOJI"
	// EventTypePresenceUpdate is sent when a user's presence ([discord.Presence]) or info was updated.
	EventTypePresenceUpdate EventType = "PRESENCE_UPDATE"
	// EventTypeSoundboardSounds is the response to Request Soundboard Sounds ([OpcodeRequestSoundboardSounds]).
	EventTypeSoundboardSounds EventType = "SOUNDBOARD_SOUNDS"
	// EventTypeStageInstanceCreate is sent when a [discord.StageInstance] was created.
	EventTypeStageInstanceCreate EventType = "STAGE_INSTANCE_CREATE"
	// EventTypeStageInstanceDelete is sent when a [discord.StageInstance] was deleted or closed.
	EventTypeStageInstanceDelete EventType = "STAGE_INSTANCE_DELETE"
	// EventTypeStageInstanceUpdate is sent when a [discord.StageInstance] was updated.
	EventTypeStageInstanceUpdate EventType = "STAGE_INSTANCE_UPDATE"
	// EventTypeSubscriptionCreate is sent when a Premium App Subscription ([discord.Subscription]) was created.
	EventTypeSubscriptionCreate EventType = "SUBSCRIPTION_CREATE"
	// EventTypeSubscriptionUpdate is sent when a Premium App Subscription ([discord.Subscription]) was updated.
	EventTypeSubscriptionUpdate EventType = "SUBSCRIPTION_UPDATE"
	// EventTypeSubscriptionDelete is sent when a Premium App Subscription ([discord.Subscription]) was deleted.
	EventTypeSubscriptionDelete EventType = "SUBSCRIPTION_DELETE"
	// EventTypeTypingStart is sent when a user started typing in a channel.
	EventTypeTypingStart EventType = "TYPING_START"
	// EventTypeUserUpdate is sent when properties about the [discord.User] changed.
	EventTypeUserUpdate EventType = "USER_UPDATE"
	// EventTypeVoiceChannelEffectSend is sent when someone sent an effect in a voice channel the current user is connected to.
	EventTypeVoiceChannelEffectSend EventType = "VOICE_CHANNEL_EFFECT_SEND"
	// EventTypeVoiceChannelStatusUpdate is sent when a voice channel status was updated.
	EventTypeVoiceChannelStatusUpdate EventType = "VOICE_CHANNEL_STATUS_UPDATE"
	// EventTypeVoiceChannelStartTimeUpdate is sent when a voice channel start time was updated.
	EventTypeVoiceChannelStartTimeUpdate EventType = "VOICE_CHANNEL_START_TIME_UPDATE"
	// EventTypeVoiceStateUpdate is sent when someone joined, left, or moved a voice channel ([discord.VoiceState]).
	EventTypeVoiceStateUpdate EventType = "VOICE_STATE_UPDATE"
	// EventTypeVoiceServerUpdate is sent when a guild's voice server was updated.
	EventTypeVoiceServerUpdate EventType = "VOICE_SERVER_UPDATE"
	// EventTypeWebhooksUpdate is sent when a guild channel [discord.Webhook] was created, updated, or deleted.
	EventTypeWebhooksUpdate EventType = "WEBHOOKS_UPDATE"
)
