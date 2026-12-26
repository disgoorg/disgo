package rest

import (
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Channels = (*channelImpl)(nil)

// NewChannels returns a new [Channels] which uses the given [Client] to make requests.
// defaultAllowedMentions are applied to created or updated messages which do not set their own [discord.AllowedMentions].
func NewChannels(client Client, defaultAllowedMentions discord.AllowedMentions) Channels {
	return &channelImpl{client: client, defaultAllowedMentions: defaultAllowedMentions}
}

// Channels provides access to Discord's channel, message, reaction, pin and poll endpoints.
//
// See: https://discord.com/developers/docs/resources/channel
type Channels interface {
	// GetChannel gets a channel by ID. Returns a [discord.Channel].
	// If the channel is a thread, a [discord.ThreadMember] is included in the returned result.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel
	GetChannel(channelID snowflake.ID, opts ...RequestOpt) (discord.Channel, error)
	// UpdateChannel updates a channel's settings. Returns a [discord.Channel] on success, and a 400 BAD REQUEST on invalid parameters.
	//
	// See: https://discord.com/developers/docs/resources/channel#modify-channel
	UpdateChannel(channelID snowflake.ID, channelUpdate discord.ChannelUpdate, opts ...RequestOpt) (discord.Channel, error)
	// DeleteChannel deletes a channel, or closes a private message.
	// Requires the [discord.PermissionManageChannels] permission for the guild, or [discord.PermissionManageThreads] if the channel is a thread.
	// Deleting a category does not delete its child channels; they will have their parent_id removed and a [github.com/disgoorg/disgo/gateway.EventTypeChannelUpdate] Gateway event will fire for each of them.
	//
	// See: https://discord.com/developers/docs/resources/channel#deleteclose-channel
	DeleteChannel(channelID snowflake.ID, opts ...RequestOpt) error

	// GetWebhooks returns a list of channel [discord.Webhook] objects. Requires the [discord.PermissionManageWebhooks] permission.
	//
	// See: https://discord.com/developers/docs/resources/webhook#get-channel-webhooks
	GetWebhooks(channelID snowflake.ID, opts ...RequestOpt) ([]discord.Webhook, error)
	// CreateWebhook creates a new webhook and returns a [discord.Webhook] on success. Requires the [discord.PermissionManageWebhooks] permission.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeWebhooksUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/webhook#create-webhook
	CreateWebhook(channelID snowflake.ID, webhookCreate discord.WebhookCreate, opts ...RequestOpt) (*discord.IncomingWebhook, error)

	// UpdatePermissionOverwrite edits the channel [discord.PermissionOverwrite] for a user or role in a channel. Only usable for guild channels.
	// Requires the [discord.PermissionManageRoles] permission. Only permissions your bot has in the guild or parent channel (if applicable) can be allowed/denied
	// (unless your bot has a MANAGE_ROLES overwrite in the channel). Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeChannelUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
	UpdatePermissionOverwrite(channelID snowflake.ID, overwriteID snowflake.ID, permissionOverwrite discord.PermissionOverwriteUpdate, opts ...RequestOpt) error
	// DeletePermissionOverwrite deletes a channel permission overwrite for a user or role in a channel. Only usable for guild channels.
	// Requires the [discord.PermissionManageRoles] permission. Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeChannelUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#delete-channel-permission
	DeletePermissionOverwrite(channelID snowflake.ID, overwriteID snowflake.ID, opts ...RequestOpt) error

	// GetChannelMemberPermissions returns the member's computed permissions in the channel, including their roles and member-specific overwrites.
	// Threads use their parent channel's overwrites. Requires the [discord.PermissionViewChannel] permission, and additionally [discord.PermissionConnect] for voice and stage channels.
	//
	// implicit is whether to apply implicit permission masking for missing VIEW_CHANNEL or voice/stage CONNECT. Not applied when the target member is a bot.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-member-permissions
	GetChannelMemberPermissions(channelID snowflake.ID, userID snowflake.ID, implicit bool, opts ...RequestOpt) (discord.Permissions, error)
	// GetChannelRolePermissions returns the permissions granted by the specified role together with @everyone, applying their channel overwrites.
	// Other roles and member-specific overwrites are not included. Threads use their parent channel's overwrites.
	// Requires the [discord.PermissionViewChannel] permission, and additionally [discord.PermissionConnect] for voice and stage channels.
	//
	// implicit is whether to apply implicit permission masking for missing VIEW_CHANNEL or voice/stage CONNECT.
	//
	// See: https://discord.com/developers/docs/resources/channel#get-channel-role-permissions
	GetChannelRolePermissions(channelID snowflake.ID, roleID snowflake.ID, implicit bool, opts ...RequestOpt) (discord.Permissions, error)

	// SendTyping posts a typing indicator for the specified channel, which expires after 10 seconds.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeTypingStart] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#trigger-typing-indicator
	SendTyping(channelID snowflake.ID, opts ...RequestOpt) error

	// GetMessage retrieves a specific message in the channel. Returns a [discord.Message] on success.
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-message
	GetMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (*discord.Message, error)
	// GetMessages retrieves the messages in a channel. Returns an array of [discord.Message] objects from newest to oldest on success.
	// around, before and after are mutually exclusive, a zero value omits the param.
	//
	// around gets messages around this message ID.
	// before gets messages before this message ID.
	// after gets messages after this message ID.
	// limit is the max number of messages to return (1-100).
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-messages
	GetMessages(channelID snowflake.ID, around snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) ([]discord.Message, error)
	// GetMessagesPage returns a [Page] which pages through the messages of a channel using [Channels.GetMessages], starting at startID.
	// limit is the max number of messages to return per page (1-100).
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-messages
	GetMessagesPage(channelID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Message]
	// CreateMessage posts a message to a guild text or DM channel. Returns a [discord.Message]. Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageCreate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#create-message
	CreateMessage(channelID snowflake.ID, messageCreate discord.MessageCreate, opts ...RequestOpt) (*discord.Message, error)
	// UpdateMessage edits a previously sent message. The fields content, embeds, flags and components can be edited by the original message author.
	// Other users can only edit flags and only if they have the [discord.PermissionManageMessages] permission in the corresponding channel.
	// When specifying flags, ensure to include all previously set flags/bits in addition to ones that you are modifying.
	//
	// See: https://discord.com/developers/docs/resources/message#edit-message
	UpdateMessage(channelID snowflake.ID, messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (*discord.Message, error)
	// DeleteMessage deletes a message. If operating on a guild channel and trying to delete a message that was not sent by the current user,
	// this endpoint requires the [discord.PermissionManageMessages] permission. Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageDelete] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-message
	DeleteMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error
	// BulkDeleteMessages deletes multiple messages in a single request.
	// This endpoint can only be used on guild channels and requires the [discord.PermissionManageMessages] permission.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageDeleteBulk] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#bulk-delete-messages
	BulkDeleteMessages(channelID snowflake.ID, messageIDs []snowflake.ID, opts ...RequestOpt) error
	// CrosspostMessage crossposts a message in an Announcement Channel to following channels.
	// This endpoint requires the [discord.PermissionSendMessages] permission, if the current user sent the message,
	// or additionally the [discord.PermissionManageMessages] permission, for all other messages, to be present for the current user.
	//
	// See: https://discord.com/developers/docs/resources/message#crosspost-message
	CrosspostMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (*discord.Message, error)

	// GetReactions gets a list of users that reacted with this emoji. Returns an array of [discord.User] objects on success.
	// The emoji must be URL Encoded or the request will fail with 10014: Unknown Emoji.
	// To use custom emoji, you must encode it in the format name:id with the emoji name and emoji id.
	//
	// reactionType is the [discord.MessageReactionType] of reaction.
	// after gets users after this user ID.
	// limit is the max number of users to return (1-100).
	//
	// See: https://discord.com/developers/docs/resources/message#get-reactions
	GetReactions(channelID snowflake.ID, messageID snowflake.ID, emoji string, reactionType discord.MessageReactionType, after int, limit int, opts ...RequestOpt) ([]discord.User, error)
	// AddReaction creates a reaction for the message. This endpoint requires the [discord.PermissionReadMessageHistory] permission to be present on the current user.
	// Additionally, if nobody else has reacted to the message using this emoji, this endpoint requires the [discord.PermissionAddReactions] permission to be present on the current user.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageReactionAdd] Gateway event.
	// The emoji must be URL Encoded or the request will fail with 10014: Unknown Emoji.
	// To use custom emoji, you must encode it in the format name:id with the emoji name and emoji id.
	//
	// See: https://discord.com/developers/docs/resources/message#create-reaction
	AddReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error
	// RemoveOwnReaction deletes a reaction the current user has made for the message. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageReactionRemove] Gateway event.
	// The emoji must be URL Encoded or the request will fail with 10014: Unknown Emoji.
	// To use custom emoji, you must encode it in the format name:id with the emoji name and emoji id.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-own-reaction
	RemoveOwnReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error
	// RemoveUserReaction deletes another user's reaction. This endpoint requires the [discord.PermissionManageMessages] permission to be present on the current user.
	// Returns a 204 empty response on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageReactionRemove] Gateway event.
	// The emoji must be URL Encoded or the request will fail with 10014: Unknown Emoji.
	// To use custom emoji, you must encode it in the format name:id with the emoji name and emoji id.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-user-reaction
	RemoveUserReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, userID snowflake.ID, opts ...RequestOpt) error
	// RemoveAllReactions deletes all reactions on a message. This endpoint requires the [discord.PermissionManageMessages] permission to be present on the current user.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageReactionRemoveAll] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-all-reactions
	RemoveAllReactions(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error
	// RemoveAllReactionsForEmoji deletes all the reactions for a given emoji on a message.
	// This endpoint requires the [discord.PermissionManageMessages] permission to be present on the current user.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeMessageReactionRemoveEmoji] Gateway event.
	// The emoji must be URL Encoded or the request will fail with 10014: Unknown Emoji.
	// To use custom emoji, you must encode it in the format name:id with the emoji name and emoji id.
	//
	// See: https://discord.com/developers/docs/resources/message#delete-all-reactions-for-emoji
	RemoveAllReactionsForEmoji(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error

	// GetChannelPins retrieves the list of pins in a channel. Requires the [discord.PermissionViewChannel] permission.
	// If the user is missing the [discord.PermissionReadMessageHistory] permission in the channel, then no pins will be returned.
	//
	// before gets messages pinned before this timestamp, a zero value omits the param.
	// limit is the max number of pins to return (1-50).
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-pins
	GetChannelPins(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (*discord.ChannelPins, error)
	// GetChannelPinsPage returns a [ChannelPinsPage] which pages through the pins of a channel using [Channels.GetChannelPins], starting at start.
	// limit is the max number of pins to return per page (1-50).
	//
	// See: https://discord.com/developers/docs/resources/message#get-channel-pins
	GetChannelPinsPage(channelID snowflake.ID, start time.Time, limit int, opts ...RequestOpt) ChannelPinsPage
	// PinMessage pins a message in a channel. Requires the [discord.PermissionPinMessages] permission. Fires a [github.com/disgoorg/disgo/gateway.EventTypeChannelPinsUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#pin-message
	PinMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error
	// UnpinMessage unpins a message in a channel. Requires the [discord.PermissionPinMessages] permission. Returns a 204 empty response on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeChannelPinsUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/message#unpin-message
	UnpinMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error

	// Follow follows an Announcement Channel to send messages to a target channel. Requires the [discord.PermissionManageWebhooks] permission in the target channel.
	// Returns a [discord.FollowedChannel]. Fires a [github.com/disgoorg/disgo/gateway.EventTypeWebhooksUpdate] Gateway event for the target channel.
	//
	// See: https://discord.com/developers/docs/resources/channel#follow-announcement-channel
	Follow(channelID snowflake.ID, targetChannelID snowflake.ID, opts ...RequestOpt) (*discord.FollowedChannel, error)

	// GetPollAnswerVotes gets a list of [discord.User] objects that voted for this specific answer.
	//
	// after gets users after this user ID.
	// limit is the max number of users to return (1-100).
	//
	// See: https://discord.com/developers/docs/resources/poll#get-answer-voters
	GetPollAnswerVotes(channelID snowflake.ID, messageID snowflake.ID, answerID int, after snowflake.ID, limit int, opts ...RequestOpt) ([]discord.User, error)
	// GetPollAnswerVotesPage returns a [PollAnswerVotesPage] which pages through the voters of a poll answer using [Channels.GetPollAnswerVotes], starting at startID.
	// limit is the max number of users to return per page (1-100).
	//
	// See: https://discord.com/developers/docs/resources/poll#get-answer-voters
	GetPollAnswerVotesPage(channelID snowflake.ID, messageID snowflake.ID, answerID int, startID snowflake.ID, limit int, opts ...RequestOpt) PollAnswerVotesPage
	// ExpirePoll immediately ends the [discord.Poll]. You cannot end polls from other users.
	//
	// See: https://discord.com/developers/docs/resources/poll#end-poll
	ExpirePoll(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (*discord.Message, error)

	// SetVoiceChannelStatus sets a voice channel's status. Requires the [discord.PermissionSetVoiceChannelStatus] permission,
	// and additionally the [discord.PermissionManageChannels] permission if the current user is not connected to the voice channel.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeVoiceChannelStatusUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/channel#set-voice-channel-status
	SetVoiceChannelStatus(channelID snowflake.ID, update discord.VoiceChannelStatusUpdate, opts ...RequestOpt) error
}

type channelImpl struct {
	client                 Client
	defaultAllowedMentions discord.AllowedMentions
}

func (s *channelImpl) GetChannel(channelID snowflake.ID, opts ...RequestOpt) (channel discord.Channel, err error) {
	var ch discord.UnmarshalChannel
	err = s.client.Do(GetChannel.Compile(nil, channelID), nil, &ch, opts...)
	if err == nil {
		channel = ch.Channel
	}
	return
}

func (s *channelImpl) UpdateChannel(channelID snowflake.ID, channelUpdate discord.ChannelUpdate, opts ...RequestOpt) (channel discord.Channel, err error) {
	var ch discord.UnmarshalChannel
	err = s.client.Do(UpdateChannel.Compile(nil, channelID), channelUpdate, &ch, opts...)
	if err == nil {
		channel = ch.Channel
	}
	return
}

func (s *channelImpl) DeleteChannel(channelID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteChannel.Compile(nil, channelID), nil, nil, opts...)
}

func (s *channelImpl) GetWebhooks(channelID snowflake.ID, opts ...RequestOpt) (webhooks []discord.Webhook, err error) {
	var whs []discord.UnmarshalWebhook
	err = s.client.Do(GetChannelWebhooks.Compile(nil, channelID), nil, &whs, opts...)
	if err == nil {
		webhooks = make([]discord.Webhook, len(whs))
		for i := range whs {
			webhooks[i] = whs[i].Webhook
		}
	}
	return
}

func (s *channelImpl) CreateWebhook(channelID snowflake.ID, webhookCreate discord.WebhookCreate, opts ...RequestOpt) (webhook *discord.IncomingWebhook, err error) {
	err = s.client.Do(CreateWebhook.Compile(nil, channelID), webhookCreate, &webhook, opts...)
	return
}

func (s *channelImpl) UpdatePermissionOverwrite(channelID snowflake.ID, overwriteID snowflake.ID, permissionOverwrite discord.PermissionOverwriteUpdate, opts ...RequestOpt) error {
	return s.client.Do(UpdatePermissionOverwrite.Compile(nil, channelID, overwriteID), permissionOverwrite, nil, opts...)
}

func (s *channelImpl) DeletePermissionOverwrite(channelID snowflake.ID, overwriteID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeletePermissionOverwrite.Compile(nil, channelID, overwriteID), nil, nil, opts...)
}

func (s *channelImpl) GetChannelMemberPermissions(channelID snowflake.ID, userID snowflake.ID, implicit bool, opts ...RequestOpt) (permissions discord.Permissions, err error) {
	values := discord.QueryValues{
		"implicit": implicit,
	}
	var rs permissionsResponse
	err = s.client.Do(GetChannelMemberPermissions.Compile(values, channelID, userID), nil, &rs, opts...)
	if err == nil {
		permissions = rs.Permissions
	}
	return
}

func (s *channelImpl) GetChannelRolePermissions(channelID snowflake.ID, roleID snowflake.ID, implicit bool, opts ...RequestOpt) (permissions discord.Permissions, err error) {
	values := discord.QueryValues{
		"implicit": implicit,
	}
	var rs permissionsResponse
	err = s.client.Do(GetChannelRolePermissions.Compile(values, channelID, roleID), nil, &rs, opts...)
	if err == nil {
		permissions = rs.Permissions
	}
	return
}

func (s *channelImpl) SendTyping(channelID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(SendTyping.Compile(nil, channelID), nil, nil, opts...)
}

func (s *channelImpl) GetMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(GetMessage.Compile(nil, channelID, messageID), nil, &message, opts...)
	return
}

func (s *channelImpl) GetMessages(channelID snowflake.ID, around snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, opts ...RequestOpt) (messages []discord.Message, err error) {
	values := discord.QueryValues{}
	if around != 0 {
		values["around"] = around
	}
	if before != 0 {
		values["before"] = before
	}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(GetMessages.Compile(values, channelID), nil, &messages, opts...)
	return
}

func (s *channelImpl) GetMessagesPage(channelID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Message] {
	return Page[discord.Message]{
		getItemsFunc: func(before snowflake.ID, after snowflake.ID) ([]discord.Message, error) {
			return s.GetMessages(channelID, 0, before, after, limit, opts...)
		},
		getIDFunc: func(msg discord.Message) snowflake.ID {
			return msg.ID
		},
		ID: startID,
	}
}

func (s *channelImpl) CreateMessage(channelID snowflake.ID, messageCreate discord.MessageCreate, opts ...RequestOpt) (message *discord.Message, err error) {
	if messageCreate.AllowedMentions == nil {
		messageCreate.AllowedMentions = &s.defaultAllowedMentions
	}
	body, err := messageCreate.ToBody()
	if err != nil {
		return
	}
	err = s.client.Do(CreateMessage.Compile(nil, channelID), body, &message, opts...)
	return
}

func (s *channelImpl) UpdateMessage(channelID snowflake.ID, messageID snowflake.ID, messageUpdate discord.MessageUpdate, opts ...RequestOpt) (message *discord.Message, err error) {
	if messageUpdate.AllowedMentions == nil && (!messageUpdate.Content.IsZero() || (messageUpdate.Flags != nil && messageUpdate.Flags.Has(discord.MessageFlagIsComponentsV2))) {
		messageUpdate.AllowedMentions = &s.defaultAllowedMentions
	}
	body, err := messageUpdate.ToBody()
	if err != nil {
		return
	}
	err = s.client.Do(UpdateMessage.Compile(nil, channelID, messageID), body, &message, opts...)
	return
}

func (s *channelImpl) DeleteMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteMessage.Compile(nil, channelID, messageID), nil, nil, opts...)
}

func (s *channelImpl) BulkDeleteMessages(channelID snowflake.ID, messageIDs []snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(BulkDeleteMessages.Compile(nil, channelID), discord.MessageBulkDelete{Messages: messageIDs}, nil, opts...)
}

func (s *channelImpl) CrosspostMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(CrosspostMessage.Compile(nil, channelID, messageID), nil, &message, opts...)
	return
}

func (s *channelImpl) GetReactions(channelID snowflake.ID, messageID snowflake.ID, emoji string, reactionType discord.MessageReactionType, after int, limit int, opts ...RequestOpt) (users []discord.User, err error) {
	values := discord.QueryValues{
		"type": reactionType,
	}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(GetReactions.Compile(values, channelID, messageID, emoji), nil, &users, opts...)
	return
}

func (s *channelImpl) AddReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error {
	return s.client.Do(AddReaction.Compile(nil, channelID, messageID, emoji), nil, nil, opts...)
}

func (s *channelImpl) RemoveOwnReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error {
	return s.client.Do(RemoveOwnReaction.Compile(nil, channelID, messageID, emoji), nil, nil, opts...)
}

func (s *channelImpl) RemoveUserReaction(channelID snowflake.ID, messageID snowflake.ID, emoji string, userID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveUserReaction.Compile(nil, channelID, messageID, emoji, userID), nil, nil, opts...)
}

func (s *channelImpl) RemoveAllReactions(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(RemoveAllReactions.Compile(nil, channelID, messageID), nil, nil, opts...)
}

func (s *channelImpl) RemoveAllReactionsForEmoji(channelID snowflake.ID, messageID snowflake.ID, emoji string, opts ...RequestOpt) error {
	return s.client.Do(RemoveAllReactionsForEmoji.Compile(nil, channelID, messageID, emoji), nil, nil, opts...)
}

func (s *channelImpl) GetChannelPins(channelID snowflake.ID, before time.Time, limit int, opts ...RequestOpt) (pins *discord.ChannelPins, err error) {
	values := discord.QueryValues{}
	if !before.IsZero() {
		values["before"] = before.Format(time.RFC3339)
	}
	if limit != 0 {
		values["limit"] = limit
	}
	err = s.client.Do(GetChannelPins.Compile(values, channelID), nil, &pins, opts...)
	return
}

func (s *channelImpl) GetChannelPinsPage(channelID snowflake.ID, start time.Time, limit int, opts ...RequestOpt) ChannelPinsPage {
	return ChannelPinsPage{
		getItems: func(before time.Time) ([]discord.MessagePin, error) {
			pins, err := s.GetChannelPins(channelID, before, limit, opts...)
			if err != nil {
				return nil, err
			}
			return pins.Items, nil
		},
		Time: start,
	}
}

func (s *channelImpl) PinMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(PinMessage.Compile(nil, channelID, messageID), nil, nil, opts...)
}

func (s *channelImpl) UnpinMessage(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(UnpinMessage.Compile(nil, channelID, messageID), nil, nil, opts...)
}

func (s *channelImpl) Follow(channelID snowflake.ID, targetChannelID snowflake.ID, opts ...RequestOpt) (followedChannel *discord.FollowedChannel, err error) {
	err = s.client.Do(FollowChannel.Compile(nil, channelID), discord.FollowChannel{ChannelID: targetChannelID}, &followedChannel, opts...)
	return
}

func (s *channelImpl) GetPollAnswerVotes(channelID snowflake.ID, messageID snowflake.ID, answerID int, after snowflake.ID, limit int, opts ...RequestOpt) (users []discord.User, err error) {
	values := discord.QueryValues{}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	var rs pollAnswerVotesResponse
	err = s.client.Do(GetPollAnswerVotes.Compile(values, channelID, messageID, answerID), nil, &rs, opts...)
	if err == nil {
		users = rs.Users
	}
	return
}

func (s *channelImpl) GetPollAnswerVotesPage(channelID snowflake.ID, messageID snowflake.ID, answerID int, startID snowflake.ID, limit int, opts ...RequestOpt) PollAnswerVotesPage {
	return PollAnswerVotesPage{
		getItems: func(after snowflake.ID) ([]discord.User, error) {
			return s.GetPollAnswerVotes(channelID, messageID, answerID, after, limit, opts...)
		},
		ID: startID,
	}
}

func (s *channelImpl) ExpirePoll(channelID snowflake.ID, messageID snowflake.ID, opts ...RequestOpt) (message *discord.Message, err error) {
	err = s.client.Do(ExpirePoll.Compile(nil, channelID, messageID), nil, &message, opts...)
	return
}

func (s *channelImpl) SetVoiceChannelStatus(channelID snowflake.ID, update discord.VoiceChannelStatusUpdate, opts ...RequestOpt) error {
	return s.client.Do(SetVoiceChannelStatus.Compile(nil, channelID), update, nil, opts...)
}

type pollAnswerVotesResponse struct {
	Users []discord.User `json:"users"`
}
