package discord

import (
	"bytes"
	"fmt"
	"iter"
	"strconv"
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// MessageType is the type of a [Message].
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-types
type MessageType int

// Constants for the [MessageType].
const (
	// MessageTypeDefault is the DEFAULT message type.
	MessageTypeDefault MessageType = iota
	// MessageTypeRecipientAdd is the RECIPIENT_ADD message type.
	MessageTypeRecipientAdd
	// MessageTypeRecipientRemove is the RECIPIENT_REMOVE message type.
	MessageTypeRecipientRemove
	// MessageTypeCall is the CALL message type.
	MessageTypeCall
	// MessageTypeChannelNameChange is the CHANNEL_NAME_CHANGE message type.
	MessageTypeChannelNameChange
	// MessageTypeChannelIconChange is the CHANNEL_ICON_CHANGE message type.
	MessageTypeChannelIconChange
	// MessageTypeChannelPinnedMessage is the CHANNEL_PINNED_MESSAGE message type.
	MessageTypeChannelPinnedMessage
	// MessageTypeUserJoin is the USER_JOIN message type.
	MessageTypeUserJoin
	// MessageTypeGuildBoost is the GUILD_BOOST message type.
	MessageTypeGuildBoost
	// MessageTypeGuildBoostTier1 is the GUILD_BOOST_TIER_1 message type.
	MessageTypeGuildBoostTier1
	// MessageTypeGuildBoostTier2 is the GUILD_BOOST_TIER_2 message type.
	MessageTypeGuildBoostTier2
	// MessageTypeGuildBoostTier3 is the GUILD_BOOST_TIER_3 message type.
	MessageTypeGuildBoostTier3
	// MessageTypeChannelFollowAdd is the CHANNEL_FOLLOW_ADD message type.
	MessageTypeChannelFollowAdd
	_
	// MessageTypeGuildDiscoveryDisqualified is the GUILD_DISCOVERY_DISQUALIFIED message type.
	MessageTypeGuildDiscoveryDisqualified
	// MessageTypeGuildDiscoveryRequalified is the GUILD_DISCOVERY_REQUALIFIED message type.
	MessageTypeGuildDiscoveryRequalified
	// MessageTypeGuildDiscoveryGracePeriodInitialWarning is the GUILD_DISCOVERY_GRACE_PERIOD_INITIAL_WARNING message type.
	MessageTypeGuildDiscoveryGracePeriodInitialWarning
	// MessageTypeGuildDiscoveryGracePeriodFinalWarning is the GUILD_DISCOVERY_GRACE_PERIOD_FINAL_WARNING message type.
	MessageTypeGuildDiscoveryGracePeriodFinalWarning
	// MessageTypeThreadCreated is the THREAD_CREATED message type.
	MessageTypeThreadCreated
	// MessageTypeReply is the REPLY message type.
	MessageTypeReply
	// MessageTypeSlashCommand is the CHAT_INPUT_COMMAND message type.
	MessageTypeSlashCommand
	// MessageTypeThreadStarterMessage is the THREAD_STARTER_MESSAGE message type.
	MessageTypeThreadStarterMessage
	// MessageTypeGuildInviteReminder is the GUILD_INVITE_REMINDER message type.
	MessageTypeGuildInviteReminder
	// MessageTypeContextMenuCommand is the CONTEXT_MENU_COMMAND message type.
	MessageTypeContextMenuCommand
	// MessageTypeAutoModerationAction is the AUTO_MODERATION_ACTION message type.
	// It can only be deleted by members with the [PermissionManageMessages] permission.
	MessageTypeAutoModerationAction
	// MessageTypeRoleSubscriptionPurchase is the ROLE_SUBSCRIPTION_PURCHASE message type.
	MessageTypeRoleSubscriptionPurchase
	// MessageTypeInteractionPremiumUpsell is the INTERACTION_PREMIUM_UPSELL message type.
	MessageTypeInteractionPremiumUpsell
	// MessageTypeStageStart is the STAGE_START message type.
	MessageTypeStageStart
	// MessageTypeStageEnd is the STAGE_END message type.
	MessageTypeStageEnd
	// MessageTypeStageSpeaker is the STAGE_SPEAKER message type.
	MessageTypeStageSpeaker
	_
	// MessageTypeStageTopic is the STAGE_TOPIC message type.
	MessageTypeStageTopic
	// MessageTypeGuildApplicationPremiumSubscription is the GUILD_APPLICATION_PREMIUM_SUBSCRIPTION message type.
	MessageTypeGuildApplicationPremiumSubscription
	_
	_
	_
	// MessageTypeGuildIncidentAlertModeEnabled is the GUILD_INCIDENT_ALERT_MODE_ENABLED message type.
	MessageTypeGuildIncidentAlertModeEnabled
	// MessageTypeGuildIncidentAlertModeDisabled is the GUILD_INCIDENT_ALERT_MODE_DISABLED message type.
	MessageTypeGuildIncidentAlertModeDisabled
	// MessageTypeGuildIncidentReportRaid is the GUILD_INCIDENT_REPORT_RAID message type.
	MessageTypeGuildIncidentReportRaid
	// MessageTypeGuildIncidentReportFalseAlarm is the GUILD_INCIDENT_REPORT_FALSE_ALARM message type.
	MessageTypeGuildIncidentReportFalseAlarm
	_
	_
	_
	_
	// MessageTypePurchaseNotification is the PURCHASE_NOTIFICATION message type.
	MessageTypePurchaseNotification
	_
	// MessageTypePollResult is the POLL_RESULT message type.
	MessageTypePollResult
)

// System returns whether the [MessageType] is a system message type.
// All types except [MessageTypeDefault], [MessageTypeReply], [MessageTypeSlashCommand], [MessageTypeThreadStarterMessage] and [MessageTypeContextMenuCommand] are considered system messages.
func (t MessageType) System() bool {
	switch t {
	case MessageTypeDefault, MessageTypeReply, MessageTypeSlashCommand, MessageTypeThreadStarterMessage, MessageTypeContextMenuCommand:
		return false

	default:
		return true
	}
}

// Deleteable returns whether a [Message] of this [MessageType] can be deleted.
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-types
func (t MessageType) Deleteable() bool {
	switch t {
	case MessageTypeRecipientAdd, MessageTypeRecipientRemove, MessageTypeCall,
		MessageTypeChannelNameChange, MessageTypeChannelIconChange, MessageTypeThreadStarterMessage:
		return false

	default:
		return true
	}
}

// MessageURLFmt is the format string used to build a [Message] jump URL from a guild id, channel id and message id.
const MessageURLFmt = "https://discord.com/channels/%s/%d/%d"

// MessageURL returns the URL which can be used to jump to the [Message] with the given guild id, channel id and message id in the discord client.
func MessageURL(guildID snowflake.ID, channelID snowflake.ID, messageID snowflake.ID) string {
	return fmt.Sprintf(MessageURLFmt, guildID, channelID, messageID)
}

// Message represents a message sent in a [Channel] within Discord.
//
// See: https://discord.com/developers/docs/resources/message#message-object
type Message struct {
	// ID is the id of the message.
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [Guild] the message was sent in - unless it is an ephemeral message.
	// It is sent as an extra field in [github.com/disgoorg/disgo/gateway.EventTypeMessageCreate] and [github.com/disgoorg/disgo/gateway.EventTypeMessageUpdate] gateway events.
	GuildID *snowflake.ID `json:"guild_id"`
	// Reactions are the reactions ([MessageReaction]) to the message.
	Reactions []MessageReaction `json:"reactions"`
	// Attachments are any attached files ([Attachment]) that are not referenced in embeds or components.
	Attachments []Attachment `json:"attachments"`
	// TTS is whether this was a TTS message.
	TTS bool `json:"tts"`
	// Embeds is any embedded content ([Embed]).
	Embeds []Embed `json:"embeds,omitempty"`
	// Components are sent if the message contains components like buttons, action rows, or other interactive components ([LayoutComponent]).
	Components []LayoutComponent `json:"components,omitempty"`
	// CreatedAt is when this message was sent.
	CreatedAt time.Time `json:"timestamp"`
	// Mentions are the users ([User]) specifically mentioned in the message.
	Mentions []User `json:"mentions"`
	// MentionEveryone is whether this message mentions everyone.
	MentionEveryone bool `json:"mention_everyone"`
	// MentionRoles are the ids of the roles ([Role]) specifically mentioned in this message.
	MentionRoles []snowflake.ID `json:"mention_roles"`
	// MentionChannels are the channels ([MentionChannel]) specifically mentioned in this message.
	// Only textual channels that are visible to everyone in a public guild will ever be included,
	// and only crossposted messages (via Channel Following) currently include them at all.
	MentionChannels []MentionChannel `json:"mention_channels"`
	// Pinned is whether this message is pinned.
	Pinned bool `json:"pinned"`
	// EditedTimestamp is when this message was edited (or nil if never).
	EditedTimestamp *time.Time `json:"edited_timestamp"`
	// Author is the author of this message.
	// It is only a valid [User] in the case where the message is generated by a user or bot user.
	// If the message is generated by a webhook, the author corresponds to the webhook's id, username, and avatar.
	Author User `json:"author"`
	// Member is the [Member] properties for this message's author. Missing for ephemeral messages and messages from webhooks.
	// It is sent as an extra field in [github.com/disgoorg/disgo/gateway.EventTypeMessageCreate] and [github.com/disgoorg/disgo/gateway.EventTypeMessageUpdate] gateway events.
	Member *Member `json:"member"`
	// Content is the contents of the message.
	Content string `json:"content,omitempty"`
	// ChannelID is the id of the [Channel] the message was sent in.
	ChannelID snowflake.ID `json:"channel_id"`
	// Type is the [MessageType] of the message.
	Type MessageType `json:"type"`
	// Flags are the [MessageFlags] combined as a bitfield.
	Flags MessageFlags `json:"flags"`
	// MessageReference is the data showing the source of a crosspost, channel follow add, pin, or reply message.
	MessageReference *MessageReference `json:"message_reference,omitempty"`
	// MessageSnapshots are the messages ([MessageSnapshot]) associated with the [Message.MessageReference].
	// This is a minimal subset of fields in a message (e.g. author is excluded).
	MessageSnapshots []MessageSnapshot `json:"message_snapshots,omitempty"`
	// Interaction is sent if the message is a response to an [Interaction].
	//
	// Deprecated: use [Message.InteractionMetadata] instead.
	Interaction *MessageInteraction `json:"interaction,omitempty"`
	// WebhookID is the id of the [Webhook] if the message is generated by a webhook.
	WebhookID *snowflake.ID `json:"webhook_id,omitempty"`
	// Activity is sent with Rich Presence-related chat embeds.
	Activity *MessageActivity `json:"activity,omitempty"`
	// Application is sent with Rich Presence-related chat embeds.
	Application *MessageApplication `json:"application,omitempty"`
	// ApplicationID is the id of the [Application] if the message is an interaction or application-owned webhook.
	ApplicationID *snowflake.ID `json:"application_id,omitempty"`
	// StickerItems are sent if the message contains stickers ([MessageSticker]).
	StickerItems []MessageSticker `json:"sticker_items,omitempty"`
	// ReferencedMessage is the message associated with the [Message.MessageReference].
	// It is only returned for messages of [MessageTypeReply], [MessageTypeThreadStarterMessage] or [MessageTypeContextMenuCommand].
	// If it is not present, the backend did not attempt to fetch the referenced message.
	// If it is nil, the referenced message was deleted or, for a MessageTypeThreadStarterMessage, is unavailable to the requester.
	ReferencedMessage *Message `json:"referenced_message,omitempty"`
	// LastUpdated is not documented by Discord.
	LastUpdated *time.Time `json:"last_updated,omitempty"`
	// Thread is the thread that was started from this message, includes the [ThreadMember].
	Thread *MessageThread `json:"thread,omitempty"`
	// Position is a generally increasing integer (there may be gaps or duplicates) that represents the approximate position of the message in a thread,
	// it can be used to estimate the relative position of the message in a thread in company with total_message_sent on the parent thread.
	Position *int `json:"position,omitempty"`
	// RoleSubscriptionData is the data of the role subscription purchase or renewal that prompted this [MessageTypeRoleSubscriptionPurchase] message.
	RoleSubscriptionData *RoleSubscriptionData `json:"role_subscription_data,omitempty"`
	// InteractionMetadata is sent if the message is sent as a result of an [Interaction].
	InteractionMetadata *InteractionMetadata `json:"interaction_metadata,omitempty"`
	// Resolved is the data ([ResolvedData]) for users, members, channels, and roles referenced in this message.
	Resolved *ResolvedData `json:"resolved,omitempty"`
	// Poll is the poll attached to this message.
	Poll *Poll `json:"poll,omitempty"`
	// Call is the call associated with the message.
	Call *MessageCall `json:"call,omitempty"`
	// SharedClientTheme is the custom client-side theme shared via the message.
	SharedClientTheme *SharedClientTheme `json:"shared_client_theme,omitempty"`
	// Actor is the user who triggered this message if not the author,
	// e.g. the user who added the bot for a bot join message.
	Actor *User `json:"actor,omitempty"`
	// Nonce is used for validating a message was sent.
	Nonce Nonce `json:"nonce,omitempty"`
}

// UnmarshalJSON unmarshals the [Message], decoding its components and setting the [Member.GuildID] if present.
func (m *Message) UnmarshalJSON(data []byte) error {
	type message Message
	var v struct {
		Components []UnmarshalComponent `json:"components"`
		message
	}

	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*m = Message(v.message)

	if len(v.Components) > 0 {
		m.Components = unmarshalComponents(v.Components)
	}

	if m.Member != nil && m.GuildID != nil {
		m.Member.GuildID = *m.GuildID
	}

	return nil
}

// AllComponents returns an [iter.Seq] of all components ([Component]) in the message.
func (m Message) AllComponents() iter.Seq[Component] {
	return componentIter(m.Components)
}

// JumpURL returns the URL which can be used to jump to the message in the discord client.
func (m Message) JumpURL() string {
	guildID := "@me"
	if m.GuildID != nil {
		guildID = m.GuildID.String()
	}
	return fmt.Sprintf(MessageURLFmt, guildID, m.ChannelID, m.ID) // duplicate code, but there isn't a better way without sacrificing user convenience
}

// MentionChannel is a channel specifically mentioned in a [Message].
//
// See: https://discord.com/developers/docs/resources/message#channel-mention-object
type MentionChannel struct {
	// ID is the id of the [Channel].
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [Guild] containing the channel.
	GuildID snowflake.ID `json:"guild_id"`
	// Type is the [ChannelType] of the channel.
	Type ChannelType `json:"type"`
	// Name is the name of the channel.
	Name string `json:"name"`
}

// MessageThread is the thread that was started from a [Message], including the [ThreadMember].
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-structure
type MessageThread struct {
	GuildThread
	// Member is the [ThreadMember] for the current user, if they have joined the thread.
	Member ThreadMember `json:"member"`
}

// MessageSticker is the smallest amount of data required to render a sticker. A partial [Sticker] object.
//
// See: https://discord.com/developers/docs/resources/sticker#sticker-item-object
type MessageSticker struct {
	// ID is the id of the sticker.
	ID snowflake.ID `json:"id"`
	// Name is the name of the sticker.
	Name string `json:"name"`
	// FormatType is the [StickerFormatType] of the sticker.
	FormatType StickerFormatType `json:"format_type"`
}

// MessageReaction is a reaction to a [Message].
//
// See: https://discord.com/developers/docs/resources/message#reaction-object
type MessageReaction struct {
	// Count is the total number of times this emoji has been used to react (including super reacts).
	Count int `json:"count"`
	// CountDetails is the breakdown of normal and super reaction counts for this emoji ([ReactionCountDetails]).
	CountDetails ReactionCountDetails `json:"count_details"`
	// Me is whether the current user reacted using this emoji.
	Me bool `json:"me"`
	// MeBurst is whether the current user super-reacted using this emoji.
	MeBurst bool `json:"me_burst"`
	// Emoji is the [Emoji] information.
	Emoji Emoji `json:"emoji"`
	// BurstColors are the HEX colors used for super reaction.
	BurstColors []string `json:"burst_colors"`
}

// ReactionCountDetails contains a breakdown of normal and super reaction counts for the associated emoji.
//
// See: https://discord.com/developers/docs/resources/message#reaction-count-details-object
type ReactionCountDetails struct {
	// Burst is the count of super reactions.
	Burst int `json:"burst"`
	// Normal is the count of normal reactions.
	Normal int `json:"normal"`
}

// MessageReactionType is the type of reaction.
//
// See: https://discord.com/developers/docs/resources/message#get-reactions-reaction-types
type MessageReactionType int

const (
	// MessageReactionTypeNormal is a normal reaction.
	MessageReactionTypeNormal MessageReactionType = iota
	// MessageReactionTypeBurst is a super reaction.
	MessageReactionTypeBurst
)

// MessageActivityType is the type of [MessageActivity].
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-activity-types
type MessageActivityType int

// Constants for [MessageActivityType].
const (
	// MessageActivityTypeJoin is the JOIN message activity type.
	MessageActivityTypeJoin MessageActivityType = iota + 1
	// MessageActivityTypeSpectate is the SPECTATE message activity type.
	MessageActivityTypeSpectate
	// MessageActivityTypeListen is the LISTEN message activity type.
	MessageActivityTypeListen
	_
	// MessageActivityTypeJoinRequest is the JOIN_REQUEST message activity type.
	MessageActivityTypeJoinRequest
	// MessageActivityTypeStreamRequest is the STREAM_REQUEST message activity type.
	MessageActivityTypeStreamRequest
)

// MessageActivity is sent with Rich Presence-related chat embeds in a [Message].
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-activity-structure
type MessageActivity struct {
	// Type is the [MessageActivityType] of the message activity.
	Type MessageActivityType `json:"type"`
	// PartyID is the party_id from a Rich Presence event.
	PartyID *string `json:"party_id,omitempty"`
}

// MessageApplication is a partial [Application] sent with Rich Presence-related chat embeds in a [Message].
//
// See: https://discord.com/developers/docs/resources/application#application-object
type MessageApplication struct {
	// ID is the id of the app.
	ID snowflake.ID `json:"id"`
	// CoverImage is the app's default rich presence invite cover image.
	CoverImage *string `json:"cover_image,omitempty"`
	// Description is the description of the app.
	Description string `json:"description"`
	// Icon is the icon hash of the app.
	Icon *string `json:"icon,omitempty"`
	// Name is the name of the app.
	Name string `json:"name"`
}

// MessageReference is the data showing the source of a crosspost, channel follow add, pin, forward or reply message.
//
// See: https://discord.com/developers/docs/resources/message#message-reference-structure
type MessageReference struct {
	// Type is the [MessageReferenceType] of the reference. If unset, [MessageReferenceTypeDefault] can be assumed.
	Type MessageReferenceType `json:"type,omitempty"`
	// MessageID is the id of the originating [Message].
	MessageID *snowflake.ID `json:"message_id"`
	// ChannelID is the id of the originating message's [Channel].
	// It is optional when creating a reply, but will always be present when receiving an event/response that includes this data model.
	// It is required for forwards.
	ChannelID *snowflake.ID `json:"channel_id,omitempty"`
	// GuildID is the id of the originating message's [Guild].
	GuildID *snowflake.ID `json:"guild_id,omitempty"`
	// FailIfNotExists is, when sending, whether to error if the referenced message doesn't exist instead of sending as a normal (non-reply) message, default true.
	FailIfNotExists *bool `json:"fail_if_not_exists,omitempty"`
}

// MessageReferenceType determines how associated data of a [MessageReference] is populated.
//
// See: https://discord.com/developers/docs/resources/message#message-reference-types
type MessageReferenceType int

const (
	// MessageReferenceTypeDefault is a standard reference used by replies.
	MessageReferenceTypeDefault MessageReferenceType = iota
	// MessageReferenceTypeForward is a reference used to point to a [Message] at a point in time.
	MessageReferenceTypeForward
)

// MessageSnapshot is a snapshot of a forwarded [Message].
//
// See: https://discord.com/developers/docs/resources/message#message-snapshot-object
type MessageSnapshot struct {
	// Message is the minimal subset of fields ([PartialMessage]) in the forwarded message.
	Message PartialMessage `json:"message"`
}

// PartialMessage is the minimal subset of [Message] fields contained in a [MessageSnapshot].
//
// See: https://discord.com/developers/docs/resources/message#message-snapshot-structure
type PartialMessage struct {
	// Type is the [MessageType] of the message.
	Type MessageType `json:"type"`
	// Content is the contents of the message.
	Content string `json:"content,omitempty"`
	// Embeds is any embedded content ([Embed]).
	Embeds []Embed `json:"embeds,omitempty"`
	// Attachments are any attached files ([Attachment]) that are not referenced in embeds or components.
	Attachments []Attachment `json:"attachments"`
	// CreatedAt is when this message was sent.
	CreatedAt time.Time `json:"timestamp"`
	// EditedTimestamp is when this message was edited (or nil if never).
	EditedTimestamp *time.Time `json:"edited_timestamp"`
	// Flags are the [MessageFlags] combined as a bitfield.
	Flags MessageFlags `json:"flags"`
	// Mentions are the users ([User]) specifically mentioned in the message.
	Mentions []User `json:"mentions"`
	// MentionRoles are the ids of the roles ([Role]) specifically mentioned in this message.
	MentionRoles []snowflake.ID `json:"mention_roles"`
	// Stickers are the stickers ([Sticker]) sent with the message.
	Stickers []Sticker `json:"stickers"`
	// StickerItems are sent if the message contains stickers ([MessageSticker]).
	StickerItems []MessageSticker `json:"sticker_items,omitempty"`
	// Components are sent if the message contains components like buttons, action rows, or other interactive components ([LayoutComponent]).
	Components []LayoutComponent `json:"components,omitempty"`
}

// UnmarshalJSON unmarshals the [PartialMessage], decoding its components.
func (m *PartialMessage) UnmarshalJSON(data []byte) error {
	type partialMessage PartialMessage
	var v struct {
		Components []UnmarshalComponent `json:"components"`
		partialMessage
	}

	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*m = PartialMessage(v.partialMessage)

	if len(v.Components) > 0 {
		m.Components = unmarshalComponents(v.Components)
	}

	return nil
}

// AllComponents returns an [iter.Seq] of all components ([Component]) in the message.
func (m PartialMessage) AllComponents() iter.Seq[Component] {
	return componentIter(m.Components)
}

// MessageInteraction is sent on the [Message] object when the message is a response to an [Interaction] without an existing message.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#message-interaction-object
type MessageInteraction struct {
	// ID is the id of the interaction.
	ID snowflake.ID `json:"id"`
	// Type is the [InteractionType] of the interaction.
	Type InteractionType `json:"type"`
	// Name is the name of the application command, including subcommands and subcommand groups.
	Name string `json:"name"`
	// User is the [User] who invoked the interaction.
	User User `json:"user"`
}

// MessageBulkDelete is used to delete multiple messages in a single request,
// see [github.com/disgoorg/disgo/rest.Channels.BulkDeleteMessages].
//
// See: https://discord.com/developers/docs/resources/message#bulk-delete-messages
type MessageBulkDelete struct {
	// Messages is an array of [Message] ids to delete (2-100).
	Messages []snowflake.ID `json:"messages"`
}

// MessageFlags are the flags of a [Message] combined as a bitfield.
//
// See: https://discord.com/developers/docs/resources/message#message-object-message-flags
type MessageFlags int

// Constants for [MessageFlags].
const (
	// MessageFlagCrossposted means this message has been published to subscribed channels (via Channel Following).
	MessageFlagCrossposted MessageFlags = 1 << iota
	// MessageFlagIsCrosspost means this message originated from a message in another channel (via Channel Following).
	MessageFlagIsCrosspost
	// MessageFlagSuppressEmbeds means do not include any embeds when serializing this message.
	MessageFlagSuppressEmbeds
	// MessageFlagSourceMessageDeleted means the source message for this crosspost has been deleted (via Channel Following).
	MessageFlagSourceMessageDeleted
	// MessageFlagUrgent means this message came from the urgent message system.
	MessageFlagUrgent
	// MessageFlagHasThread means this message has an associated thread, with the same id as the message.
	MessageFlagHasThread
	// MessageFlagEphemeral means this message is only visible to the user who invoked the [Interaction].
	MessageFlagEphemeral
	// MessageFlagLoading means this message is an [Interaction] Response and the bot is "thinking".
	// It is set for an interaction response of type 5 ([InteractionResponseTypeDeferredCreateMessage]) that is awaiting a further response.
	MessageFlagLoading
	// MessageFlagFailedToMentionSomeRolesInThread means this message failed to mention some roles and add their members to the thread.
	MessageFlagFailedToMentionSomeRolesInThread
	_
	_
	_
	// MessageFlagSuppressNotifications means this message will not trigger push and desktop notifications.
	MessageFlagSuppressNotifications
	// MessageFlagIsVoiceMessage means this message is a voice message.
	MessageFlagIsVoiceMessage
	// MessageFlagHasSnapshot means this message has a snapshot (via Message Forwarding).
	MessageFlagHasSnapshot
	// MessageFlagIsComponentsV2 allows you to create fully component-driven messages and should be set when you want to send v2 components.
	// After setting this, you will not be allowed to send message content and embeds anymore.
	// Once a message with the flag has been sent, it cannot be removed by editing the message.
	MessageFlagIsComponentsV2
	// MessageFlagsNone is the zero value of [MessageFlags].
	MessageFlagsNone MessageFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f MessageFlags) Add(bits ...MessageFlags) MessageFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f MessageFlags) Remove(bits ...MessageFlags) MessageFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f MessageFlags) Has(bits ...MessageFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f MessageFlags) Missing(bits ...MessageFlags) bool {
	return flags.Missing(f, bits...)
}

// RoleSubscriptionData is the data of the role subscription purchase or renewal that prompted a [MessageTypeRoleSubscriptionPurchase] message.
//
// See: https://discord.com/developers/docs/resources/message#role-subscription-data-object
type RoleSubscriptionData struct {
	// RoleSubscriptionListingID is the id of the [SKU] and listing that the user is subscribed to.
	RoleSubscriptionListingID snowflake.ID `json:"role_subscription_listing_id"`
	// TierName is the name of the tier that the user is subscribed to.
	TierName string `json:"tier_name"`
	// TotalMonthsSubscribed is the cumulative number of months that the user has been subscribed for.
	TotalMonthsSubscribed int `json:"total_months_subscribed"`
	// IsRenewal is whether this notification is for a renewal rather than a new purchase.
	IsRenewal bool `json:"is_renewal"`
}

// InteractionMetadata is metadata about the [Interaction], including the source of the interaction and relevant server and user IDs.
//
// See: https://discord.com/developers/docs/resources/message#message-interaction-metadata-object
type InteractionMetadata struct {
	// ID is the id of the interaction.
	ID snowflake.ID `json:"id"`
	// Type is the [InteractionType] of the interaction.
	Type InteractionType `json:"type"`
	// User is the [User] who triggered the interaction.
	User User `json:"user"`
	// AuthorizingIntegrationOwners are the ids for installation contexts ([ApplicationIntegrationType]) related to an interaction.
	AuthorizingIntegrationOwners map[ApplicationIntegrationType]snowflake.ID `json:"authorizing_integration_owners"`
	// OriginalResponseMessageID is the id of the original response message, present only on follow-up messages.
	OriginalResponseMessageID *snowflake.ID `json:"original_response_message_id"`
	// TargetUser is the [User] the command was run on, present only on user command ([ApplicationCommandTypeUser]) interactions.
	//
	// See: https://discord.com/developers/docs/resources/message#message-interaction-metadata-object-application-command-interaction-metadata-structure
	TargetUser *User `json:"target_user"`
	// TargetMessageID is the id of the [Message] the command was run on, present only on message command ([ApplicationCommandTypeMessage]) interactions.
	// The original response message will also have [Message.MessageReference] and [Message.ReferencedMessage] pointing to this message.
	//
	// See: https://discord.com/developers/docs/resources/message#message-interaction-metadata-object-application-command-interaction-metadata-structure
	TargetMessageID *snowflake.ID `json:"target_message_id"`
	// InteractedMessageID is the id of the [Message] that contained the interactive component, present only on [InteractionTypeComponent] interactions.
	//
	// See: https://discord.com/developers/docs/resources/message#message-interaction-metadata-object-message-component-interaction-metadata-structure
	InteractedMessageID *snowflake.ID `json:"interacted_message_id"`
	// TriggeringInteractionMetadata is the metadata for the interaction that was used to open the modal, present only on [InteractionTypeModalSubmit] interactions.
	//
	// See: https://discord.com/developers/docs/resources/message#message-interaction-metadata-object-modal-submit-interaction-metadata-structure
	TriggeringInteractionMetadata *InteractionMetadata `json:"triggering_interaction_metadata"`
}

// MessageCall is information about the call in a private channel.
//
// See: https://discord.com/developers/docs/resources/message#message-call-object
type MessageCall struct {
	// Participants is an array of [User] ids that participated in the call.
	Participants []snowflake.ID `json:"participants"`
	// EndedTimestamp is the time when the call ended.
	EndedTimestamp *time.Time `json:"ended_timestamp"`
}

func unmarshalComponents(components []UnmarshalComponent) []LayoutComponent {
	c := make([]LayoutComponent, 0, len(components))
	for i := range components {
		if layout, ok := components[i].Component.(LayoutComponent); ok {
			c = append(c, layout)
		}
	}
	return c
}

// Nonce is a string or int used for validating a [Message] was sent.
type Nonce string

// UnmarshalJSON unmarshals the [Nonce] from a string or int.
func (n *Nonce) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		return nil
	}

	unquoted, err := strconv.Unquote(string(b))
	if err != nil {
		i, err := strconv.ParseInt(string(b), 10, 64)
		if err != nil {
			return err
		}
		*n = Nonce(strconv.FormatInt(i, 10))
	} else {
		*n = Nonce(unquoted)
	}

	return nil
}

// ChannelPins is the response of the Get Channel Pins endpoint
// ([github.com/disgoorg/disgo/rest.Channels.GetChannelPins]).
//
// See: https://discord.com/developers/docs/resources/message#get-channel-pins-response-structure
type ChannelPins struct {
	// Items are the pinned messages ([MessagePin]).
	Items []MessagePin `json:"items"`
	// HasMore is whether there are more pins to fetch.
	HasMore bool `json:"has_more"`
}

// MessagePin is a pinned [Message] in a [Channel].
//
// See: https://discord.com/developers/docs/resources/message#message-pin-object
type MessagePin struct {
	// PinnedAt is the time the message was pinned.
	PinnedAt time.Time `json:"pinned_at"`
	// Message is the pinned [Message].
	Message Message `json:"message"`
}
