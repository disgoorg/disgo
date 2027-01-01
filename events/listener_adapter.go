package events

import (
	"fmt"
	"log/slog"

	"github.com/disgoorg/disgo/bot"
)

var _ bot.EventListener = (*ListenerAdapter)(nil)

// ListenerAdapter is a [bot.EventListener] which lets you set handler funcs for the events you want to receive.
type ListenerAdapter struct {
	// OnRaw is called for [Raw] events.
	OnRaw func(event *Raw)

	// OnHeartbeatAck is called for [HeartbeatAck] events.
	OnHeartbeatAck func(event *HeartbeatAck)

	// OnGatewayRateLimited is called for [GatewayRateLimited] events.
	OnGatewayRateLimited func(event *GatewayRateLimited)

	// OnGuildApplicationCommandPermissionsUpdate is called for [GuildApplicationCommandPermissionsUpdate] events.
	OnGuildApplicationCommandPermissionsUpdate func(event *GuildApplicationCommandPermissionsUpdate)

	// AutoModeration

	// OnAutoModerationRuleCreate is called for [AutoModerationRuleCreate] events.
	OnAutoModerationRuleCreate func(event *AutoModerationRuleCreate)
	// OnAutoModerationRuleUpdate is called for [AutoModerationRuleUpdate] events.
	OnAutoModerationRuleUpdate func(event *AutoModerationRuleUpdate)
	// OnAutoModerationRuleDelete is called for [AutoModerationRuleDelete] events.
	OnAutoModerationRuleDelete func(event *AutoModerationRuleDelete)
	// OnAutoModerationActionExecution is called for [AutoModerationActionExecution] events.
	OnAutoModerationActionExecution func(event *AutoModerationActionExecution)

	// Thread Events

	// OnThreadCreate is called for [ThreadCreate] events.
	OnThreadCreate func(event *ThreadCreate)
	// OnThreadUpdate is called for [ThreadUpdate] events.
	OnThreadUpdate func(event *ThreadUpdate)
	// OnThreadDelete is called for [ThreadDelete] events.
	OnThreadDelete func(event *ThreadDelete)
	// OnThreadShow is called for [ThreadShow] events.
	OnThreadShow func(event *ThreadShow)
	// OnThreadHide is called for [ThreadHide] events.
	OnThreadHide func(event *ThreadHide)

	// ThreadMember Events

	// OnThreadMemberAdd is called for [ThreadMemberAdd] events.
	OnThreadMemberAdd func(event *ThreadMemberAdd)
	// OnThreadMemberUpdate is called for [ThreadMemberUpdate] events.
	OnThreadMemberUpdate func(event *ThreadMemberUpdate)
	// OnThreadMemberRemove is called for [ThreadMemberRemove] events.
	OnThreadMemberRemove func(event *ThreadMemberRemove)

	// Guild Channel Events

	// OnGuildChannelCreate is called for [GuildChannelCreate] events.
	OnGuildChannelCreate func(event *GuildChannelCreate)
	// OnGuildChannelUpdate is called for [GuildChannelUpdate] events.
	OnGuildChannelUpdate func(event *GuildChannelUpdate)
	// OnGuildChannelDelete is called for [GuildChannelDelete] events.
	OnGuildChannelDelete func(event *GuildChannelDelete)
	// OnGuildChannelInfo is called for [GuildChannelInfo] events.
	OnGuildChannelInfo func(event *GuildChannelInfo)
	// OnGuildChannelPinsUpdate is called for [GuildChannelPinsUpdate] events.
	OnGuildChannelPinsUpdate func(event *GuildChannelPinsUpdate)

	// DM Channel Events

	// OnDMChannelPinsUpdate is called for [DMChannelPinsUpdate] events.
	OnDMChannelPinsUpdate func(event *DMChannelPinsUpdate)

	// Channel Message Events

	// OnDMMessageCreate is called for [DMMessageCreate] events.
	OnDMMessageCreate func(event *DMMessageCreate)
	// OnDMMessageUpdate is called for [DMMessageUpdate] events.
	OnDMMessageUpdate func(event *DMMessageUpdate)
	// OnDMMessageDelete is called for [DMMessageDelete] events.
	OnDMMessageDelete func(event *DMMessageDelete)

	// Channel Reaction Events

	// OnDMMessageReactionAdd is called for [DMMessageReactionAdd] events.
	OnDMMessageReactionAdd func(event *DMMessageReactionAdd)
	// OnDMMessageReactionRemove is called for [DMMessageReactionRemove] events.
	OnDMMessageReactionRemove func(event *DMMessageReactionRemove)
	// OnDMMessageReactionRemoveEmoji is called for [DMMessageReactionRemoveEmoji] events.
	OnDMMessageReactionRemoveEmoji func(event *DMMessageReactionRemoveEmoji)
	// OnDMMessageReactionRemoveAll is called for [DMMessageReactionRemoveAll] events.
	OnDMMessageReactionRemoveAll func(event *DMMessageReactionRemoveAll)

	// Emoji Events

	// OnEmojisUpdate is called for [EmojisUpdate] events.
	OnEmojisUpdate func(event *EmojisUpdate)
	// OnEmojiCreate is called for [EmojiCreate] events.
	OnEmojiCreate func(event *EmojiCreate)
	// OnEmojiUpdate is called for [EmojiUpdate] events.
	OnEmojiUpdate func(event *EmojiUpdate)
	// OnEmojiDelete is called for [EmojiDelete] events.
	OnEmojiDelete func(event *EmojiDelete)

	// Entitlement Events

	// OnEntitlementCreate is called for [EntitlementCreate] events.
	OnEntitlementCreate func(event *EntitlementCreate)
	// OnEntitlementUpdate is called for [EntitlementUpdate] events.
	OnEntitlementUpdate func(event *EntitlementUpdate)
	// OnEntitlementDelete is called for [EntitlementDelete] events.
	OnEntitlementDelete func(event *EntitlementDelete)

	// Subscription Events

	// OnSubscriptionCreate is called for [SubscriptionCreate] events.
	OnSubscriptionCreate func(event *SubscriptionCreate)
	// OnSubscriptionUpdate is called for [SubscriptionUpdate] events.
	OnSubscriptionUpdate func(event *SubscriptionUpdate)
	// OnSubscriptionDelete is called for [SubscriptionDelete] events.
	OnSubscriptionDelete func(event *SubscriptionDelete)

	// Sticker Events

	// OnStickersUpdate is called for [StickersUpdate] events.
	OnStickersUpdate func(event *StickersUpdate)
	// OnStickerCreate is called for [StickerCreate] events.
	OnStickerCreate func(event *StickerCreate)
	// OnStickerUpdate is called for [StickerUpdate] events.
	OnStickerUpdate func(event *StickerUpdate)
	// OnStickerDelete is called for [StickerDelete] events.
	OnStickerDelete func(event *StickerDelete)

	// gateway status Events

	// OnReady is called for [Ready] events.
	OnReady func(event *Ready)
	// OnResumed is called for [Resumed] events.
	OnResumed func(event *Resumed)

	// Guild Events

	// OnGuildJoin is called for [GuildJoin] events.
	OnGuildJoin func(event *GuildJoin)
	// OnGuildUpdate is called for [GuildUpdate] events.
	OnGuildUpdate func(event *GuildUpdate)
	// OnGuildLeave is called for [GuildLeave] events.
	OnGuildLeave func(event *GuildLeave)
	// OnGuildAvailable is called for [GuildAvailable] events.
	OnGuildAvailable func(event *GuildAvailable)
	// OnGuildUnavailable is called for [GuildUnavailable] events.
	OnGuildUnavailable func(event *GuildUnavailable)
	// OnGuildReady is called for [GuildReady] events.
	OnGuildReady func(event *GuildReady)
	// OnGuildsReady is called for [GuildsReady] events.
	OnGuildsReady func(event *GuildsReady)
	// OnGuildBan is called for [GuildBan] events.
	OnGuildBan func(event *GuildBan)
	// OnGuildUnban is called for [GuildUnban] events.
	OnGuildUnban func(event *GuildUnban)
	// OnGuildAuditLogEntryCreate is called for [GuildAuditLogEntryCreate] events.
	OnGuildAuditLogEntryCreate func(event *GuildAuditLogEntryCreate)

	// Guild Invite Events

	// OnGuildInviteCreate is called for [InviteCreate] events.
	OnGuildInviteCreate func(event *InviteCreate)
	// OnGuildInviteDelete is called for [InviteDelete] events.
	OnGuildInviteDelete func(event *InviteDelete)

	// Guild Member Events

	// OnGuildMemberJoin is called for [GuildMemberJoin] events.
	OnGuildMemberJoin func(event *GuildMemberJoin)
	// OnGuildMemberUpdate is called for [GuildMemberUpdate] events.
	OnGuildMemberUpdate func(event *GuildMemberUpdate)
	// OnGuildMemberLeave is called for [GuildMemberLeave] events.
	OnGuildMemberLeave func(event *GuildMemberLeave)

	// Guild Message Events

	// OnGuildMessageCreate is called for [GuildMessageCreate] events.
	OnGuildMessageCreate func(event *GuildMessageCreate)
	// OnGuildMessageUpdate is called for [GuildMessageUpdate] events.
	OnGuildMessageUpdate func(event *GuildMessageUpdate)
	// OnGuildMessageDelete is called for [GuildMessageDelete] events.
	OnGuildMessageDelete func(event *GuildMessageDelete)
	// OnGuildMessageDeleteBulk is called for [GuildMessageDeleteBulk] events.
	OnGuildMessageDeleteBulk func(event *GuildMessageDeleteBulk)

	// Guild Message Reaction Events

	// OnGuildMessageReactionAdd is called for [GuildMessageReactionAdd] events.
	OnGuildMessageReactionAdd func(event *GuildMessageReactionAdd)
	// OnGuildMessageReactionRemove is called for [GuildMessageReactionRemove] events.
	OnGuildMessageReactionRemove func(event *GuildMessageReactionRemove)
	// OnGuildMessageReactionRemoveEmoji is called for [GuildMessageReactionRemoveEmoji] events.
	OnGuildMessageReactionRemoveEmoji func(event *GuildMessageReactionRemoveEmoji)
	// OnGuildMessageReactionRemoveAll is called for [GuildMessageReactionRemoveAll] events.
	OnGuildMessageReactionRemoveAll func(event *GuildMessageReactionRemoveAll)

	// Guild Soundboard Events

	// OnGuildSoundboardSoundCreate is called for [GuildSoundboardSoundCreate] events.
	OnGuildSoundboardSoundCreate func(event *GuildSoundboardSoundCreate)
	// OnGuildSoundboardSoundUpdate is called for [GuildSoundboardSoundUpdate] events.
	OnGuildSoundboardSoundUpdate func(event *GuildSoundboardSoundUpdate)
	// OnGuildSoundboardSoundDelete is called for [GuildSoundboardSoundDelete] events.
	OnGuildSoundboardSoundDelete func(event *GuildSoundboardSoundDelete)
	// OnGuildSoundboardSoundsUpdate is called for [GuildSoundboardSoundsUpdate] events.
	OnGuildSoundboardSoundsUpdate func(event *GuildSoundboardSoundsUpdate)
	// OnSoundboardSounds is called for [SoundboardSounds] events.
	OnSoundboardSounds func(event *SoundboardSounds)

	// Guild Voice Events

	// OnVoiceServerUpdate is called for [VoiceServerUpdate] events.
	OnVoiceServerUpdate func(event *VoiceServerUpdate)
	// OnGuildVoiceChannelEffectSend is called for [GuildVoiceChannelEffectSend] events.
	OnGuildVoiceChannelEffectSend func(event *GuildVoiceChannelEffectSend)
	// OnGuildVoiceChannelStatusUpdate is called for [GuildVoiceChannelStatusUpdate] events.
	OnGuildVoiceChannelStatusUpdate func(event *GuildVoiceChannelStatusUpdate)
	// OnGuildVoiceChannelStartTimeUpdate is called for [GuildVoiceChannelStartTimeUpdate] events.
	OnGuildVoiceChannelStartTimeUpdate func(event *GuildVoiceChannelStartTimeUpdate)
	// OnGuildVoiceStateUpdate is called for [GuildVoiceStateUpdate] events.
	OnGuildVoiceStateUpdate func(event *GuildVoiceStateUpdate)
	// OnGuildVoiceJoin is called for [GuildVoiceJoin] events.
	OnGuildVoiceJoin func(event *GuildVoiceJoin)
	// OnGuildVoiceMove is called for [GuildVoiceMove] events.
	OnGuildVoiceMove func(event *GuildVoiceMove)
	// OnGuildVoiceLeave is called for [GuildVoiceLeave] events.
	OnGuildVoiceLeave func(event *GuildVoiceLeave)

	// Guild StageInstance Events

	// OnStageInstanceCreate is called for [StageInstanceCreate] events.
	OnStageInstanceCreate func(event *StageInstanceCreate)
	// OnStageInstanceUpdate is called for [StageInstanceUpdate] events.
	OnStageInstanceUpdate func(event *StageInstanceUpdate)
	// OnStageInstanceDelete is called for [StageInstanceDelete] events.
	OnStageInstanceDelete func(event *StageInstanceDelete)

	// Guild Role Events

	// OnRoleCreate is called for [RoleCreate] events.
	OnRoleCreate func(event *RoleCreate)
	// OnRoleUpdate is called for [RoleUpdate] events.
	OnRoleUpdate func(event *RoleUpdate)
	// OnRoleDelete is called for [RoleDelete] events.
	OnRoleDelete func(event *RoleDelete)

	// Guild Scheduled Events

	// OnGuildScheduledEventCreate is called for [GuildScheduledEventCreate] events.
	OnGuildScheduledEventCreate func(event *GuildScheduledEventCreate)
	// OnGuildScheduledEventUpdate is called for [GuildScheduledEventUpdate] events.
	OnGuildScheduledEventUpdate func(event *GuildScheduledEventUpdate)
	// OnGuildScheduledEventDelete is called for [GuildScheduledEventDelete] events.
	OnGuildScheduledEventDelete func(event *GuildScheduledEventDelete)
	// OnGuildScheduledEventUserAdd is called for [GuildScheduledEventUserAdd] events.
	OnGuildScheduledEventUserAdd func(event *GuildScheduledEventUserAdd)
	// OnGuildScheduledEventUserRemove is called for [GuildScheduledEventUserRemove] events.
	OnGuildScheduledEventUserRemove func(event *GuildScheduledEventUserRemove)

	// Interaction Events

	// OnInteraction is called for [InteractionCreate] events.
	OnInteraction func(event *InteractionCreate)
	// OnApplicationCommandInteraction is called for [ApplicationCommandInteractionCreate] events.
	OnApplicationCommandInteraction func(event *ApplicationCommandInteractionCreate)
	// OnComponentInteraction is called for [ComponentInteractionCreate] events.
	OnComponentInteraction func(event *ComponentInteractionCreate)
	// OnAutocompleteInteraction is called for [AutocompleteInteractionCreate] events.
	OnAutocompleteInteraction func(event *AutocompleteInteractionCreate)
	// OnModalSubmit is called for [ModalSubmitInteractionCreate] events.
	OnModalSubmit func(event *ModalSubmitInteractionCreate)

	// Message Events

	// OnMessageCreate is called for [MessageCreate] events.
	OnMessageCreate func(event *MessageCreate)
	// OnMessageUpdate is called for [MessageUpdate] events.
	OnMessageUpdate func(event *MessageUpdate)
	// OnMessageDelete is called for [MessageDelete] events.
	OnMessageDelete func(event *MessageDelete)
	// OnMessageDeleteBulk is called for [MessageDeleteBulk] events.
	OnMessageDeleteBulk func(event *MessageDeleteBulk)

	// Message Poll Events

	// OnMessagePollVoteAdd is called for [MessagePollVoteAdd] events.
	OnMessagePollVoteAdd func(event *MessagePollVoteAdd)
	// OnMessagePollVoteRemove is called for [MessagePollVoteRemove] events.
	OnMessagePollVoteRemove func(event *MessagePollVoteRemove)

	// DM Message Poll Events

	// OnDMMessagePollVoteAdd is called for [DMMessagePollVoteAdd] events.
	OnDMMessagePollVoteAdd func(event *DMMessagePollVoteAdd)
	// OnDMMessagePollVoteRemove is called for [DMMessagePollVoteRemove] events.
	OnDMMessagePollVoteRemove func(event *DMMessagePollVoteRemove)

	// Guild Message Poll Events

	// OnGuildMessagePollVoteAdd is called for [GuildMessagePollVoteAdd] events.
	OnGuildMessagePollVoteAdd func(event *GuildMessagePollVoteAdd)
	// OnGuildMessagePollVoteRemove is called for [GuildMessagePollVoteRemove] events.
	OnGuildMessagePollVoteRemove func(event *GuildMessagePollVoteRemove)

	// Message Reaction Events

	// OnMessageReactionAdd is called for [MessageReactionAdd] events.
	OnMessageReactionAdd func(event *MessageReactionAdd)
	// OnMessageReactionRemove is called for [MessageReactionRemove] events.
	OnMessageReactionRemove func(event *MessageReactionRemove)
	// OnMessageReactionRemoveEmoji is called for [MessageReactionRemoveEmoji] events.
	OnMessageReactionRemoveEmoji func(event *MessageReactionRemoveEmoji)
	// OnMessageReactionRemoveAll is called for [MessageReactionRemoveAll] events.
	OnMessageReactionRemoveAll func(event *MessageReactionRemoveAll)

	// Self Events

	// OnSelfUpdate is called for [SelfUpdate] events.
	OnSelfUpdate func(event *SelfUpdate)

	// User Events

	// OnUserUpdate is called for [UserUpdate] events.
	OnUserUpdate func(event *UserUpdate)
	// OnUserTypingStart is called for [UserTypingStart] events.
	OnUserTypingStart func(event *UserTypingStart)
	// OnGuildMemberTypingStart is called for [GuildMemberTypingStart] events.
	OnGuildMemberTypingStart func(event *GuildMemberTypingStart)
	// OnDMUserTypingStart is called for [DMUserTypingStart] events.
	OnDMUserTypingStart func(event *DMUserTypingStart)

	// OnPresenceUpdate is called for [PresenceUpdate] events.
	OnPresenceUpdate func(event *PresenceUpdate)

	// User Activity Events

	// OnUserActivityStart is called for [UserActivityStart] events.
	OnUserActivityStart func(event *UserActivityStart)
	// OnUserActivityUpdate is called for [UserActivityUpdate] events.
	OnUserActivityUpdate func(event *UserActivityUpdate)
	// OnUserActivityStop is called for [UserActivityStop] events.
	OnUserActivityStop func(event *UserActivityStop)

	// OnUserStatusUpdate is called for [UserStatusUpdate] events.
	OnUserStatusUpdate func(event *UserStatusUpdate)
	// OnUserClientStatusUpdate is called for [UserClientStatusUpdate] events.
	OnUserClientStatusUpdate func(event *UserClientStatusUpdate)

	// OnIntegrationCreate is called for [IntegrationCreate] events.
	OnIntegrationCreate func(event *IntegrationCreate)
	// OnIntegrationUpdate is called for [IntegrationUpdate] events.
	OnIntegrationUpdate func(event *IntegrationUpdate)
	// OnIntegrationDelete is called for [IntegrationDelete] events.
	OnIntegrationDelete func(event *IntegrationDelete)
	// OnGuildIntegrationsUpdate is called for [GuildIntegrationsUpdate] events.
	OnGuildIntegrationsUpdate func(event *GuildIntegrationsUpdate)

	// OnGuildWebhooksUpdate is called for [WebhooksUpdate] events.
	OnGuildWebhooksUpdate func(event *WebhooksUpdate)
}

// OnEvent is called for every event and dispatches it to the matching handler func, if set.
func (l *ListenerAdapter) OnEvent(event bot.Event) {
	switch e := event.(type) {
	case *Raw:
		if listener := l.OnRaw; listener != nil {
			listener(e)
		}

	case *HeartbeatAck:
		if listener := l.OnHeartbeatAck; listener != nil {
			listener(e)
		}

	case *GatewayRateLimited:
		if listener := l.OnGatewayRateLimited; listener != nil {
			listener(e)
		}

	case *GuildApplicationCommandPermissionsUpdate:
		if listener := l.OnGuildApplicationCommandPermissionsUpdate; listener != nil {
			listener(e)
		}

	// Automoderation Events
	case *AutoModerationRuleCreate:
		if listener := l.OnAutoModerationRuleCreate; listener != nil {
			listener(e)
		}
	case *AutoModerationRuleUpdate:
		if listener := l.OnAutoModerationRuleUpdate; listener != nil {
			listener(e)
		}
	case *AutoModerationRuleDelete:
		if listener := l.OnAutoModerationRuleDelete; listener != nil {
			listener(e)
		}
	case *AutoModerationActionExecution:
		if listener := l.OnAutoModerationActionExecution; listener != nil {
			listener(e)
		}

	// Thread Events
	case *ThreadCreate:
		if listener := l.OnThreadCreate; listener != nil {
			listener(e)
		}
	case *ThreadUpdate:
		if listener := l.OnThreadUpdate; listener != nil {
			listener(e)
		}
	case *ThreadDelete:
		if listener := l.OnThreadDelete; listener != nil {
			listener(e)
		}
	case *ThreadShow:
		if listener := l.OnThreadShow; listener != nil {
			listener(e)
		}
	case *ThreadHide:
		if listener := l.OnThreadHide; listener != nil {
			listener(e)
		}

	// ThreadMember Events
	case *ThreadMemberAdd:
		if listener := l.OnThreadMemberAdd; listener != nil {
			listener(e)
		}
	case *ThreadMemberUpdate:
		if listener := l.OnThreadMemberUpdate; listener != nil {
			listener(e)
		}
	case *ThreadMemberRemove:
		if listener := l.OnThreadMemberRemove; listener != nil {
			listener(e)
		}

	// GuildChannel Events
	case *GuildChannelCreate:
		if listener := l.OnGuildChannelCreate; listener != nil {
			listener(e)
		}
	case *GuildChannelUpdate:
		if listener := l.OnGuildChannelUpdate; listener != nil {
			listener(e)
		}
	case *GuildChannelDelete:
		if listener := l.OnGuildChannelDelete; listener != nil {
			listener(e)
		}
	case *GuildChannelInfo:
		if listener := l.OnGuildChannelInfo; listener != nil {
			listener(e)
		}
	case *GuildChannelPinsUpdate:
		if listener := l.OnGuildChannelPinsUpdate; listener != nil {
			listener(e)
		}

	// DMChannel Events
	case *DMChannelPinsUpdate:
		if listener := l.OnDMChannelPinsUpdate; listener != nil {
			listener(e)
		}

	// DMChannel Message Events
	case *DMMessageCreate:
		if listener := l.OnDMMessageCreate; listener != nil {
			listener(e)
		}
	case *DMMessageUpdate:
		if listener := l.OnDMMessageUpdate; listener != nil {
			listener(e)
		}
	case *DMMessageDelete:
		if listener := l.OnDMMessageDelete; listener != nil {
			listener(e)
		}

	// DMChannel Events// Category Events
	case *DMMessageReactionAdd:
		if listener := l.OnDMMessageReactionAdd; listener != nil {
			listener(e)
		}
	case *DMMessageReactionRemove:
		if listener := l.OnDMMessageReactionRemove; listener != nil {
			listener(e)
		}
	case *DMMessageReactionRemoveEmoji:
		if listener := l.OnDMMessageReactionRemoveEmoji; listener != nil {
			listener(e)
		}
	case *DMMessageReactionRemoveAll:
		if listener := l.OnDMMessageReactionRemoveAll; listener != nil {
			listener(e)
		}

	// Emoji Events
	case *EmojisUpdate:
		if listener := l.OnEmojisUpdate; listener != nil {
			listener(e)
		}
	case *EmojiCreate:
		if listener := l.OnEmojiCreate; listener != nil {
			listener(e)
		}
	case *EmojiUpdate:
		if listener := l.OnEmojiUpdate; listener != nil {
			listener(e)
		}
	case *EmojiDelete:
		if listener := l.OnEmojiDelete; listener != nil {
			listener(e)
		}

	// Entitlement Events
	case *EntitlementCreate:
		if listener := l.OnEntitlementCreate; listener != nil {
			listener(e)
		}
	case *EntitlementUpdate:
		if listener := l.OnEntitlementUpdate; listener != nil {
			listener(e)
		}
	case *EntitlementDelete:
		if listener := l.OnEntitlementDelete; listener != nil {
			listener(e)
		}

	// Subscription Events
	case *SubscriptionCreate:
		if listener := l.OnSubscriptionCreate; listener != nil {
			listener(e)
		}
	case *SubscriptionUpdate:
		if listener := l.OnSubscriptionUpdate; listener != nil {
			listener(e)
		}
	case *SubscriptionDelete:
		if listener := l.OnSubscriptionDelete; listener != nil {
			listener(e)
		}

	// Sticker Events
	case *StickersUpdate:
		if listener := l.OnStickersUpdate; listener != nil {
			listener(e)
		}
	case *StickerCreate:
		if listener := l.OnStickerCreate; listener != nil {
			listener(e)
		}
	case *StickerUpdate:
		if listener := l.OnStickerUpdate; listener != nil {
			listener(e)
		}
	case *StickerDelete:
		if listener := l.OnStickerDelete; listener != nil {
			listener(e)
		}

	// gateway Status Events
	case *Ready:
		if listener := l.OnReady; listener != nil {
			listener(e)
		}
	case *Resumed:
		if listener := l.OnResumed; listener != nil {
			listener(e)
		}

	// Guild Events
	case *GuildJoin:
		if listener := l.OnGuildJoin; listener != nil {
			listener(e)
		}
	case *GuildUpdate:
		if listener := l.OnGuildUpdate; listener != nil {
			listener(e)
		}
	case *GuildLeave:
		if listener := l.OnGuildLeave; listener != nil {
			listener(e)
		}
	case *GuildAvailable:
		if listener := l.OnGuildAvailable; listener != nil {
			listener(e)
		}
	case *GuildUnavailable:
		if listener := l.OnGuildUnavailable; listener != nil {
			listener(e)
		}
	case *GuildReady:
		if listener := l.OnGuildReady; listener != nil {
			listener(e)
		}
	case *GuildsReady:
		if listener := l.OnGuildsReady; listener != nil {
			listener(e)
		}
	case *GuildBan:
		if listener := l.OnGuildBan; listener != nil {
			listener(e)
		}
	case *GuildUnban:
		if listener := l.OnGuildUnban; listener != nil {
			listener(e)
		}
	case *GuildAuditLogEntryCreate:
		if listener := l.OnGuildAuditLogEntryCreate; listener != nil {
			listener(e)
		}

	// Guild Invite Events
	case *InviteCreate:
		if listener := l.OnGuildInviteCreate; listener != nil {
			listener(e)
		}
	case *InviteDelete:
		if listener := l.OnGuildInviteDelete; listener != nil {
			listener(e)
		}

	// Member Events
	case *GuildMemberJoin:
		if listener := l.OnGuildMemberJoin; listener != nil {
			listener(e)
		}
	case *GuildMemberUpdate:
		if listener := l.OnGuildMemberUpdate; listener != nil {
			listener(e)
		}
	case *GuildMemberLeave:
		if listener := l.OnGuildMemberLeave; listener != nil {
			listener(e)
		}

	// Guild Message Events
	case *GuildMessageCreate:
		if listener := l.OnGuildMessageCreate; listener != nil {
			listener(e)
		}
	case *GuildMessageUpdate:
		if listener := l.OnGuildMessageUpdate; listener != nil {
			listener(e)
		}
	case *GuildMessageDelete:
		if listener := l.OnGuildMessageDelete; listener != nil {
			listener(e)
		}
	case *GuildMessageDeleteBulk:
		if listener := l.OnGuildMessageDeleteBulk; listener != nil {
			listener(e)
		}

	// Guild Message Reaction Events
	case *GuildMessageReactionAdd:
		if listener := l.OnGuildMessageReactionAdd; listener != nil {
			listener(e)
		}
	case *GuildMessageReactionRemove:
		if listener := l.OnGuildMessageReactionRemove; listener != nil {
			listener(e)
		}
	case *GuildMessageReactionRemoveEmoji:
		if listener := l.OnGuildMessageReactionRemoveEmoji; listener != nil {
			listener(e)
		}
	case *GuildMessageReactionRemoveAll:
		if listener := l.OnGuildMessageReactionRemoveAll; listener != nil {
			listener(e)
		}

	// Guild Soundboard Sound Events
	case *GuildSoundboardSoundCreate:
		if listener := l.OnGuildSoundboardSoundCreate; listener != nil {
			listener(e)
		}
	case *GuildSoundboardSoundUpdate:
		if listener := l.OnGuildSoundboardSoundUpdate; listener != nil {
			listener(e)
		}
	case *GuildSoundboardSoundDelete:
		if listener := l.OnGuildSoundboardSoundDelete; listener != nil {
			listener(e)
		}
	case *GuildSoundboardSoundsUpdate:
		if listener := l.OnGuildSoundboardSoundsUpdate; listener != nil {
			listener(e)
		}
	case *SoundboardSounds:
		if listener := l.OnSoundboardSounds; listener != nil {
			listener(e)
		}

	// Guild Voice Events
	case *VoiceServerUpdate:
		if listener := l.OnVoiceServerUpdate; listener != nil {
			listener(e)
		}
	case *GuildVoiceChannelEffectSend:
		if listener := l.OnGuildVoiceChannelEffectSend; listener != nil {
			listener(e)
		}
	case *GuildVoiceChannelStatusUpdate:
		if listener := l.OnGuildVoiceChannelStatusUpdate; listener != nil {
			listener(e)
		}
	case *GuildVoiceChannelStartTimeUpdate:
		if listener := l.OnGuildVoiceChannelStartTimeUpdate; listener != nil {
			listener(e)
		}
	case *GuildVoiceStateUpdate:
		if listener := l.OnGuildVoiceStateUpdate; listener != nil {
			listener(e)
		}
	case *GuildVoiceJoin:
		if listener := l.OnGuildVoiceJoin; listener != nil {
			listener(e)
		}
	case *GuildVoiceMove:
		if listener := l.OnGuildVoiceMove; listener != nil {
			listener(e)
		}
	case *GuildVoiceLeave:
		if listener := l.OnGuildVoiceLeave; listener != nil {
			listener(e)
		}

	// Guild StageInstance Events
	case *StageInstanceCreate:
		if listener := l.OnStageInstanceCreate; listener != nil {
			listener(e)
		}
	case *StageInstanceUpdate:
		if listener := l.OnStageInstanceUpdate; listener != nil {
			listener(e)
		}
	case *StageInstanceDelete:
		if listener := l.OnStageInstanceDelete; listener != nil {
			listener(e)
		}

	// Guild Role Events
	case *RoleCreate:
		if listener := l.OnRoleCreate; listener != nil {
			listener(e)
		}
	case *RoleUpdate:
		if listener := l.OnRoleUpdate; listener != nil {
			listener(e)
		}
	case *RoleDelete:
		if listener := l.OnRoleDelete; listener != nil {
			listener(e)
		}

	// Guild ScheduledEvents
	case *GuildScheduledEventCreate:
		if listener := l.OnGuildScheduledEventCreate; listener != nil {
			listener(e)
		}
	case *GuildScheduledEventUpdate:
		if listener := l.OnGuildScheduledEventUpdate; listener != nil {
			listener(e)
		}
	case *GuildScheduledEventDelete:
		if listener := l.OnGuildScheduledEventDelete; listener != nil {
			listener(e)
		}
	case *GuildScheduledEventUserAdd:
		if listener := l.OnGuildScheduledEventUserAdd; listener != nil {
			listener(e)
		}
	case *GuildScheduledEventUserRemove:
		if listener := l.OnGuildScheduledEventUserRemove; listener != nil {
			listener(e)
		}

	// Interaction Events
	case *InteractionCreate:
		if listener := l.OnInteraction; listener != nil {
			listener(e)
		}
	case *ApplicationCommandInteractionCreate:
		if listener := l.OnApplicationCommandInteraction; listener != nil {
			listener(e)
		}
	case *ComponentInteractionCreate:
		if listener := l.OnComponentInteraction; listener != nil {
			listener(e)
		}
	case *AutocompleteInteractionCreate:
		if listener := l.OnAutocompleteInteraction; listener != nil {
			listener(e)
		}
	case *ModalSubmitInteractionCreate:
		if listener := l.OnModalSubmit; listener != nil {
			listener(e)
		}

	// Message Events
	case *MessageCreate:
		if listener := l.OnMessageCreate; listener != nil {
			listener(e)
		}
	case *MessageUpdate:
		if listener := l.OnMessageUpdate; listener != nil {
			listener(e)
		}
	case *MessageDelete:
		if listener := l.OnMessageDelete; listener != nil {
			listener(e)
		}
	case *MessageDeleteBulk:
		if listener := l.OnMessageDeleteBulk; listener != nil {
			listener(e)
		}

	// Message Poll Events
	case *MessagePollVoteAdd:
		if listener := l.OnMessagePollVoteAdd; listener != nil {
			listener(e)
		}
	case *MessagePollVoteRemove:
		if listener := l.OnMessagePollVoteRemove; listener != nil {
			listener(e)
		}
	case *DMMessagePollVoteAdd:
		if listener := l.OnDMMessagePollVoteAdd; listener != nil {
			listener(e)
		}
	case *DMMessagePollVoteRemove:
		if listener := l.OnDMMessagePollVoteRemove; listener != nil {
			listener(e)
		}
	case *GuildMessagePollVoteAdd:
		if listener := l.OnGuildMessagePollVoteAdd; listener != nil {
			listener(e)
		}
	case *GuildMessagePollVoteRemove:
		if listener := l.OnGuildMessagePollVoteRemove; listener != nil {
			listener(e)
		}

	// Message Reaction Events
	case *MessageReactionAdd:
		if listener := l.OnMessageReactionAdd; listener != nil {
			listener(e)
		}
	case *MessageReactionRemove:
		if listener := l.OnMessageReactionRemove; listener != nil {
			listener(e)
		}
	case *MessageReactionRemoveEmoji:
		if listener := l.OnMessageReactionRemoveEmoji; listener != nil {
			listener(e)
		}
	case *MessageReactionRemoveAll:
		if listener := l.OnMessageReactionRemoveAll; listener != nil {
			listener(e)
		}

	// Self Events
	case *SelfUpdate:
		if listener := l.OnSelfUpdate; listener != nil {
			listener(e)
		}

	// User Events
	case *UserUpdate:
		if listener := l.OnUserUpdate; listener != nil {
			listener(e)
		}
	case *UserTypingStart:
		if listener := l.OnUserTypingStart; listener != nil {
			listener(e)
		}
	case *GuildMemberTypingStart:
		if listener := l.OnGuildMemberTypingStart; listener != nil {
			listener(e)
		}
	case *DMUserTypingStart:
		if listener := l.OnDMUserTypingStart; listener != nil {
			listener(e)
		}

	case *PresenceUpdate:
		if listener := l.OnPresenceUpdate; listener != nil {
			listener(e)
		}

	// User Activity Events
	case *UserActivityStart:
		if listener := l.OnUserActivityStart; listener != nil {
			listener(e)
		}
	case *UserActivityUpdate:
		if listener := l.OnUserActivityUpdate; listener != nil {
			listener(e)
		}
	case *UserActivityStop:
		if listener := l.OnUserActivityStop; listener != nil {
			listener(e)
		}

	// User Status Events
	case *UserStatusUpdate:
		if listener := l.OnUserStatusUpdate; listener != nil {
			listener(e)
		}
	case *UserClientStatusUpdate:
		if listener := l.OnUserClientStatusUpdate; listener != nil {
			listener(e)
		}

	// Integration Events
	case *IntegrationCreate:
		if listener := l.OnIntegrationCreate; listener != nil {
			listener(e)
		}
	case *IntegrationUpdate:
		if listener := l.OnIntegrationUpdate; listener != nil {
			listener(e)
		}
	case *IntegrationDelete:
		if listener := l.OnIntegrationDelete; listener != nil {
			listener(e)
		}
	case *GuildIntegrationsUpdate:
		if listener := l.OnGuildIntegrationsUpdate; listener != nil {
			listener(e)
		}

	case *WebhooksUpdate:
		if listener := l.OnGuildWebhooksUpdate; listener != nil {
			listener(e)
		}

	default:
		e.Client().Logger.Error("unexpected event received", slog.String("type", fmt.Sprintf("%T", event)), slog.String("data", fmt.Sprintf("%+v", event)))
	}
}
