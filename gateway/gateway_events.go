package gateway

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// EventData is the interface implemented by all Gateway dispatch event data types (see [EventType]).
//
// See: https://discord.com/developers/docs/events/gateway-events#receive-events
type EventData interface {
	MessageData
	eventData()
}

// EventUnknown is the raw data of a dispatch event which is not known to disgo.
type EventUnknown jsontext.Value

// MarshalJSONTo writes the raw JSON data.
func (e EventUnknown) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.WriteRaw(enc, jsontext.Value(e))
}

// UnmarshalJSONFrom stores a copy of the raw JSON data.
func (e *EventUnknown) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := jsonhelper.ReadRaw(dec)
	*e = EventUnknown(data)
	return err
}

func (EventUnknown) messageData() {}
func (EventUnknown) eventData()   {}

// EventReady is dispatched when a client has completed the initial handshake with the gateway (for new sessions).
// It contains all the state required for a client to begin interacting with the rest of the platform.
//
// See: https://discord.com/developers/docs/events/gateway-events#ready
type EventReady struct {
	// Version is the API version.
	Version int `json:"v"`
	// User is information about the [discord.OAuth2User] including email.
	User discord.OAuth2User `json:"user"`
	// Guilds are the guilds ([discord.UnavailableGuild]) the user is in. When sharding is used they are filtered to that shard.
	// They start out as unavailable and become available via Guild Create events ([EventGuildCreate]).
	Guilds []discord.UnavailableGuild `json:"guilds"`
	// SessionID is used for resuming connections.
	SessionID string `json:"session_id"`
	// ResumeGatewayURL is the gateway URL for resuming connections.
	ResumeGatewayURL string `json:"resume_gateway_url"`
	// Shard is the shard information (shard_id, num_shards) associated with this session, if sent when identifying.
	Shard [2]int `json:"shard,omitempty"`
	// Application is a partial application object ([discord.PartialApplication]) containing id and flags.
	Application discord.PartialApplication `json:"application"`
}

func (EventReady) messageData() {}
func (EventReady) eventData()   {}

// EventResumed is dispatched when a client has sent a resume payload ([MessageDataResume]) to the gateway (for resuming existing sessions).
//
// See: https://discord.com/developers/docs/events/gateway-events#resumed
type EventResumed struct{}

func (EventResumed) messageData() {}
func (EventResumed) eventData()   {}

// RateLimitedMetadata is the metadata for the event that was rate limited. The type depends on the rate limited opcode:
//   - [RateLimitedMetadataRequestGuildMembers]
//   - [RateLimitedMetadataUnknown]
//
// See: https://discord.com/developers/docs/events/gateway-events#rate-limited-rate-limit-metadata-for-opcode-structure
type RateLimitedMetadata interface {
	// ratelimitedmetadata is a marker to simulate unions.
	ratelimitedmetadata()
}

// RateLimitedMetadataRequestGuildMembers is the rate limit metadata for [OpcodeRequestGuildMembers].
//
// See: https://discord.com/developers/docs/events/gateway-events#rate-limited-request-guild-member-rate-limit-metadata-structure
type RateLimitedMetadataRequestGuildMembers struct {
	// GuildID is the ID of the [discord.Guild] to get members for.
	GuildID snowflake.ID `json:"guild_id"`
	// Nonce is the nonce to identify the Guild Members Chunk response ([EventGuildMembersChunk]).
	Nonce string `json:"nonce"`
}

func (RateLimitedMetadataRequestGuildMembers) ratelimitedmetadata() {}

// RateLimitedMetadataUnknown is the raw rate limit metadata for opcodes not known to disgo.
type RateLimitedMetadataUnknown jsontext.Value

// MarshalJSONTo writes the raw JSON data.
func (m RateLimitedMetadataUnknown) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.WriteRaw(enc, jsontext.Value(m))
}

// UnmarshalJSONFrom stores a copy of the raw JSON data.
func (m *RateLimitedMetadataUnknown) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := jsonhelper.ReadRaw(dec)
	*m = RateLimitedMetadataUnknown(data)
	return err
}

func (RateLimitedMetadataUnknown) ratelimitedmetadata() {}

// EventRateLimited is sent when an app encounters a gateway rate limit for an event, such as Request Guild Members ([OpcodeRequestGuildMembers]).
//
// See: https://discord.com/developers/docs/events/gateway-events#rate-limited
type EventRateLimited struct {
	// Opcode is the Gateway [Opcode] of the event that was rate limited.
	Opcode Opcode `json:"opcode"`
	// RetryAfter is the number of seconds to wait before submitting another request.
	RetryAfter float64 `json:"retry_after"`
	// Meta is the metadata ([RateLimitedMetadata]) for the event that was rate limited.
	Meta RateLimitedMetadata `json:"meta"`
}

// UnmarshalJSONFrom unmarshals the event and decodes Meta into the [RateLimitedMetadata] type matching Opcode.
func (e *EventRateLimited) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var event struct {
		Opcode     Opcode         `json:"opcode"`
		RetryAfter float64        `json:"retry_after"`
		Meta       jsontext.Value `json:"meta"`
	}

	if err := json.UnmarshalDecode(dec, &event); err != nil {
		return err
	}

	var (
		meta RateLimitedMetadata
		err  error
	)

	switch event.Opcode {
	case OpcodeRequestGuildMembers:
		var v RateLimitedMetadataRequestGuildMembers
		err = json.Unmarshal(event.Meta, &v)
		meta = v

	default:
		meta = RateLimitedMetadataUnknown(event.Meta)
	}

	if err != nil {
		return fmt.Errorf("failed to deserialize metadata payload for opcode %d: %w", event.Opcode, err)
	}

	e.Opcode = event.Opcode
	e.RetryAfter = event.RetryAfter
	e.Meta = meta

	return nil
}

func (EventRateLimited) messageData() {}
func (EventRateLimited) eventData()   {}

// EventApplicationCommandPermissionsUpdate is sent when an application command's permissions ([discord.ApplicationCommandPermissions]) are updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#application-command-permissions-update
type EventApplicationCommandPermissionsUpdate struct {
	discord.ApplicationCommandPermissions
}

// MarshalJSONTo implements [json.MarshalerTo].
// encoding/json/v2 does not inline embedded types with their own JSON methods, so this marshals the embedded [discord.ApplicationCommandPermissions].
func (e EventApplicationCommandPermissionsUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, e.ApplicationCommandPermissions)
}

func (EventApplicationCommandPermissionsUpdate) messageData() {}
func (EventApplicationCommandPermissionsUpdate) eventData()   {}

// EventChannelCreate is sent when a new guild channel ([discord.GuildChannel]) is created, relevant to the current user.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-create
type EventChannelCreate struct {
	discord.GuildChannel
}

// UnmarshalJSONFrom unmarshals the channel into a [discord.GuildChannel].
func (e *EventChannelCreate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return json.UnmarshalDecode(dec, &e.GuildChannel, discord.UnmarshalOptions)
}

func (EventChannelCreate) messageData() {}
func (EventChannelCreate) eventData()   {}

// EventChannelUpdate is sent when a [discord.GuildChannel] is updated. This is not sent when the field last_message_id is altered.
// To keep track of the last_message_id changes, you must listen for Message Create events ([EventMessageCreate]) (or
// Thread Create events ([EventThreadCreate]) for [discord.ChannelTypeGuildForum] and [discord.ChannelTypeGuildMedia] channels).
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-update
type EventChannelUpdate struct {
	discord.GuildChannel
}

// UnmarshalJSONFrom unmarshals the channel into a [discord.GuildChannel].
func (e *EventChannelUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return json.UnmarshalDecode(dec, &e.GuildChannel, discord.UnmarshalOptions)
}

func (EventChannelUpdate) messageData() {}
func (EventChannelUpdate) eventData()   {}

// EventChannelDelete is sent when a channel ([discord.GuildChannel]) relevant to the current user is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-delete
type EventChannelDelete struct {
	discord.GuildChannel
}

// UnmarshalJSONFrom unmarshals the channel into a [discord.GuildChannel].
func (e *EventChannelDelete) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return json.UnmarshalDecode(dec, &e.GuildChannel, discord.UnmarshalOptions)
}

func (EventChannelDelete) messageData() {}
func (EventChannelDelete) eventData()   {}

// ChannelInfo contains ephemeral data for a single channel within an [EventChannelInfo] event.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-info-channel-info-channel-structure
type ChannelInfo struct {
	// ID is the [discord.Channel] id.
	ID snowflake.ID `json:"id"`
	// Status is the voice channel status.
	Status *string `json:"status,omitzero"`
	// VoiceStartTime is when the voice session started.
	VoiceStartTime *time.Time
}

// UnmarshalJSONFrom unmarshals the channel info, converting voice_start_time from Unix seconds.
func (c *ChannelInfo) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type channelInfo ChannelInfo
	var v struct {
		VoiceStartTime *int64 `json:"voice_start_time,omitzero"`
		channelInfo
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*c = ChannelInfo(v.channelInfo)
	if v.VoiceStartTime != nil {
		t := time.Unix(*v.VoiceStartTime, 0)
		c.VoiceStartTime = &t
	}
	return nil
}

// MarshalJSONTo marshals the channel info, converting VoiceStartTime to Unix seconds.
func (c ChannelInfo) MarshalJSONTo(enc *jsontext.Encoder) error {
	type channelInfo ChannelInfo
	var voiceStartTime *int64
	if c.VoiceStartTime != nil {
		unix := c.VoiceStartTime.Unix()
		voiceStartTime = &unix
	}
	return json.MarshalEncode(enc, struct {
		VoiceStartTime *int64 `json:"voice_start_time,omitzero"`
		channelInfo
	}{
		VoiceStartTime: voiceStartTime,
		channelInfo:    channelInfo(c),
	})
}

// EventChannelInfo includes ephemeral data for channels in a guild. It is sent in response to Request Channel Info
// ([MessageDataRequestChannelInfo]).
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-info
type EventChannelInfo struct {
	// GuildID is the [discord.Guild] id.
	GuildID snowflake.ID `json:"guild_id"`
	// Channels is the ephemeral data ([ChannelInfo]) for channels in the guild.
	Channels []ChannelInfo `json:"channels"`
}

func (EventChannelInfo) messageData() {}
func (EventChannelInfo) eventData()   {}

// EventThreadCreate is sent when a thread ([discord.GuildThread]) is created, relevant to the current user, or when the current user is added
// to a thread.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-create
type EventThreadCreate struct {
	discord.GuildThread
	// ThreadMember is the [discord.ThreadMember] included when being added to an existing private thread.
	ThreadMember discord.ThreadMember `json:"thread_member"`
	// NewlyCreated is true when the thread was just created.
	NewlyCreated bool `json:"newly_created"`
}

// UnmarshalJSONFrom unmarshals the thread and the extra thread_member and newly_created fields.
func (e *EventThreadCreate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var guildThread discord.GuildThread
	if err := json.Unmarshal(data, &guildThread); err != nil {
		return err
	}

	e.GuildThread = guildThread

	var v struct {
		ThreadMember discord.ThreadMember `json:"thread_member"`
		NewlyCreated bool                 `json:"newly_created"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	e.ThreadMember = v.ThreadMember
	e.NewlyCreated = v.NewlyCreated
	return nil
}

// MarshalJSONTo marshals the thread merged with the extra thread_member and newly_created fields.
func (e EventThreadCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.MarshalMerged(enc, e.GuildThread, struct {
		ThreadMember discord.ThreadMember `json:"thread_member"`
		NewlyCreated bool                 `json:"newly_created"`
	}{
		ThreadMember: e.ThreadMember,
		NewlyCreated: e.NewlyCreated,
	})
}

func (EventThreadCreate) messageData() {}
func (EventThreadCreate) eventData()   {}

// EventThreadUpdate is sent when a thread ([discord.GuildThread]) is updated. This is not sent when the field last_message_id is altered.
// To keep track of the last_message_id changes, you must listen for Message Create events ([EventMessageCreate]).
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-update
type EventThreadUpdate struct {
	discord.GuildThread
}

func (EventThreadUpdate) messageData() {}
func (EventThreadUpdate) eventData()   {}

// EventThreadDelete is sent when a thread relevant to the current user is deleted. The payload is a subset of the
// channel object ([discord.Channel]), containing just the id, guild_id, parent_id, and type fields.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-delete
type EventThreadDelete struct {
	// ID is the id of the thread.
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// ParentID is the id of the parent [discord.Channel] of the thread.
	ParentID snowflake.ID `json:"parent_id"`
	// Type is the type of the thread ([discord.ChannelType]).
	Type discord.ChannelType `json:"type"`
}

func (EventThreadDelete) messageData() {}
func (EventThreadDelete) eventData()   {}

// EventThreadListSync is sent when the current user gains access to a channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-list-sync
type EventThreadListSync struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// ChannelIDs are the parent channel IDs whose threads are being synced. If omitted, then threads were synced for
	// the entire guild. This array may contain channel_ids that have no active threads as well, so you know to clear
	// that data.
	ChannelIDs []snowflake.ID `json:"channel_ids"`
	// Threads are all active threads ([discord.GuildThread]) in the given channels that the current user can access.
	Threads []discord.GuildThread `json:"threads"`
	// Members are all thread member objects ([discord.ThreadMember]) from the synced threads for the current user, indicating which threads
	// the current user has been added to.
	Members []discord.ThreadMember `json:"members"`
}

func (EventThreadListSync) messageData() {}
func (EventThreadListSync) eventData()   {}

// EventThreadMemberUpdate is sent when the thread member object ([discord.ThreadMember]) for the current user is updated. For bots, this event
// largely is just a signal that you are a member of the thread.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-member-update
type EventThreadMemberUpdate struct {
	discord.ThreadMember
}

func (EventThreadMemberUpdate) messageData() {}
func (EventThreadMemberUpdate) eventData()   {}

// AddedThreadMember is a thread member ([discord.ThreadMember]) in an [EventThreadMembersUpdate], which also includes the
// guild member ([discord.Member]) and nullable presence ([discord.Presence]) objects for the added thread member.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-members-update-thread-members-update-event-fields
type AddedThreadMember struct {
	discord.ThreadMember
	// Member is the guild member ([discord.Member]) of the added thread member.
	Member discord.Member `json:"member"`
	// Presence is the [discord.Presence] of the added thread member.
	Presence *discord.Presence `json:"presence"`
}

// EventThreadMembersUpdate is sent when anyone is added to or removed from a thread. If the current user does not have
// the GUILD_MEMBERS Gateway Intent ([IntentGuildMembers]), then this event will only be sent if the current user was added to or removed from
// the thread.
//
// See: https://discord.com/developers/docs/events/gateway-events#thread-members-update
type EventThreadMembersUpdate struct {
	// ID is the ID of the thread.
	ID snowflake.ID `json:"id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// MemberCount is the approximate number of members in the thread, capped at 50.
	MemberCount int `json:"member_count"`
	// AddedMembers are the users ([AddedThreadMember]) who were added to the thread.
	AddedMembers []AddedThreadMember `json:"added_members"`
	// RemovedMemberIDs are the IDs of the users who were removed from the thread.
	RemovedMemberIDs []snowflake.ID `json:"removed_member_ids"`
}

func (EventThreadMembersUpdate) messageData() {}
func (EventThreadMembersUpdate) eventData()   {}

// EventGuildCreate is sent when a user is initially connecting, to lazily load and backfill information for all
// unavailable guilds sent in the Ready event ([EventReady]), when a guild becomes available again to the client, or when the current
// user joins a new guild.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-create
type EventGuildCreate struct {
	discord.GatewayGuild
}

// MarshalJSONTo implements [json.MarshalerTo].
// encoding/json/v2 does not inline embedded types with their own JSON methods, so this marshals the embedded [discord.GatewayGuild].
func (e EventGuildCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, e.GatewayGuild)
}

func (EventGuildCreate) messageData() {}
func (EventGuildCreate) eventData()   {}

// EventGuildUpdate is sent when a [discord.Guild] is updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-update
type EventGuildUpdate struct {
	discord.Guild
}

func (EventGuildUpdate) messageData() {}
func (EventGuildUpdate) eventData()   {}

// EventGuildDelete is sent when a guild ([discord.UnavailableGuild]) becomes or was already unavailable due to an outage, or when the user leaves
// or is removed from a guild. If unavailable is true, the guild is currently unavailable.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-delete
type EventGuildDelete struct {
	discord.UnavailableGuild
}

func (EventGuildDelete) messageData() {}
func (EventGuildDelete) eventData()   {}

// EventGuildAuditLogEntryCreate is sent when a guild audit log entry ([discord.AuditLogEntry]) is created. This event
// is only sent to bots with the [discord.PermissionViewAuditLog] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-audit-log-entry-create
type EventGuildAuditLogEntryCreate struct {
	discord.AuditLogEntry
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildAuditLogEntryCreate) messageData() {}
func (EventGuildAuditLogEntryCreate) eventData()   {}

// EventMessageReactionAdd is sent when a user adds a reaction to a [discord.Message].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-add
type EventMessageReactionAdd struct {
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// Member is the [discord.Member] who reacted if this happened in a guild.
	Member *discord.Member `json:"member"`
	// Emoji is the [discord.PartialEmoji] used to react.
	Emoji discord.PartialEmoji `json:"emoji"`
	// MessageAuthorID is the ID of the [discord.User] who authored the message which was reacted to.
	MessageAuthorID *snowflake.ID `json:"message_author_id"`
	// BurstColors are the colors used for super-reaction animation in "#rrggbb" format.
	BurstColors []string `json:"burst_colors"`
	// Burst is true if this is a super-reaction.
	Burst bool `json:"burst"`
	// Type is the type of reaction ([discord.MessageReactionType]).
	Type discord.MessageReactionType `json:"type"`
}

// UnmarshalJSONFrom unmarshals the event and populates the GuildID of [discord.Member].
func (e *EventMessageReactionAdd) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventMessageReactionAdd EventMessageReactionAdd
	var v eventMessageReactionAdd
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventMessageReactionAdd(v)
	if e.Member != nil && e.GuildID != nil {
		e.Member.GuildID = *e.GuildID
	}
	return nil
}

func (EventMessageReactionAdd) messageData() {}
func (EventMessageReactionAdd) eventData()   {}

// EventMessageReactionRemove is sent when a user removes a reaction from a [discord.Message].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove
type EventMessageReactionRemove struct {
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// Emoji is the [discord.PartialEmoji] used to react.
	Emoji discord.PartialEmoji `json:"emoji"`
	// BurstColors are the colors used for super-reaction animation in "#rrggbb" format.
	BurstColors []string `json:"burst_colors"`
	// Burst is true if this was a super-reaction.
	Burst bool `json:"burst"`
	// Type is the type of reaction ([discord.MessageReactionType]).
	Type discord.MessageReactionType `json:"type"`
}

func (EventMessageReactionRemove) messageData() {}
func (EventMessageReactionRemove) eventData()   {}

// EventMessageReactionRemoveEmoji is sent when a bot removes all instances of a given emoji from the reactions of a
// [discord.Message].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-emoji
type EventMessageReactionRemoveEmoji struct {
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// Emoji is the [discord.PartialEmoji] that was removed.
	Emoji discord.PartialEmoji `json:"emoji"`
}

func (EventMessageReactionRemoveEmoji) messageData() {}
func (EventMessageReactionRemoveEmoji) eventData()   {}

// EventMessageReactionRemoveAll is sent when a user explicitly removes all reactions from a [discord.Message].
//
// See: https://discord.com/developers/docs/events/gateway-events#message-reaction-remove-all
type EventMessageReactionRemoveAll struct {
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
}

func (EventMessageReactionRemoveAll) messageData() {}
func (EventMessageReactionRemoveAll) eventData()   {}

// EventChannelPinsUpdate is sent when a [discord.Message] is pinned or unpinned in a text channel. This is not sent when a
// pinned message is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#channel-pins-update
type EventChannelPinsUpdate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// LastPinTimestamp is the time at which the most recent pinned message was pinned.
	LastPinTimestamp *time.Time `json:"last_pin_timestamp"`
}

func (EventChannelPinsUpdate) messageData() {}
func (EventChannelPinsUpdate) eventData()   {}

// EventGuildMembersChunk is sent in response to Request Guild Members ([MessageDataRequestGuildMembers]). You can use
// [EventGuildMembersChunk.ChunkIndex] and [EventGuildMembersChunk.ChunkCount] to
// calculate how many chunks are left for your request.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-members-chunk
type EventGuildMembersChunk struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Members is the set of guild members ([discord.Member]).
	Members []discord.Member `json:"members"`
	// ChunkIndex is the chunk index in the expected chunks for this response (0 <= chunk_index < chunk_count).
	ChunkIndex int `json:"chunk_index"`
	// ChunkCount is the total number of expected chunks for this response.
	ChunkCount int `json:"chunk_count"`
	// NotFound contains the invalid IDs passed to Request Guild Members ([MessageDataRequestGuildMembers]).
	NotFound []snowflake.ID `json:"not_found"`
	// Presences are the presences ([discord.Presence]) of the returned members when passing true to Request Guild Members ([MessageDataRequestGuildMembers.Presences]).
	Presences []discord.Presence `json:"presences"`
	// Nonce is the nonce used in the Request Guild Members request ([MessageDataRequestGuildMembers]).
	Nonce string `json:"nonce"`
}

func (EventGuildMembersChunk) messageData() {}
func (EventGuildMembersChunk) eventData()   {}

// EventGuildBanAdd is sent when a user is banned from a guild. This event is only sent to bots with the
// [discord.PermissionBanMembers] or [discord.PermissionViewAuditLog] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-ban-add
type EventGuildBanAdd struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// User is the [discord.User] who was banned.
	User discord.User `json:"user"`
}

func (EventGuildBanAdd) messageData() {}
func (EventGuildBanAdd) eventData()   {}

// EventGuildBanRemove is sent when a user is unbanned from a guild. This event is only sent to bots with the
// [discord.PermissionBanMembers] or [discord.PermissionViewAuditLog] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-ban-remove
type EventGuildBanRemove struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// User is the [discord.User] who was unbanned.
	User discord.User `json:"user"`
}

func (EventGuildBanRemove) messageData() {}
func (EventGuildBanRemove) eventData()   {}

// EventGuildEmojisUpdate is sent when a guild's emojis have been updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-emojis-update
type EventGuildEmojisUpdate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Emojis are the emojis ([discord.Emoji]) of the guild.
	Emojis []discord.Emoji `json:"emojis"`
}

// UnmarshalJSONFrom unmarshals the event and populates the GuildID of each [discord.Emoji].
func (e *EventGuildEmojisUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventGuildEmojisUpdate EventGuildEmojisUpdate
	var v eventGuildEmojisUpdate
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventGuildEmojisUpdate(v)
	for i := range e.Emojis {
		e.Emojis[i].GuildID = e.GuildID
	}
	return nil
}

func (EventGuildEmojisUpdate) messageData() {}
func (EventGuildEmojisUpdate) eventData()   {}

// EventGuildStickersUpdate is sent when a guild's stickers have been updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-stickers-update
type EventGuildStickersUpdate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Stickers are the stickers ([discord.Sticker]) of the guild.
	Stickers []discord.Sticker `json:"stickers"`
}

func (EventGuildStickersUpdate) messageData() {}
func (EventGuildStickersUpdate) eventData()   {}

// EventGuildIntegrationsUpdate is sent when a guild integration ([discord.Integration]) is updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-integrations-update
type EventGuildIntegrationsUpdate struct {
	// GuildID is the ID of the [discord.Guild] whose integrations were updated.
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildIntegrationsUpdate) messageData() {}
func (EventGuildIntegrationsUpdate) eventData()   {}

// EventGuildMemberAdd is sent when a user joins a guild. This event may also be sent for users who are already members
// of the guild. The GUILD_MEMBERS intent ([IntentGuildMembers]) is required to receive this event.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-add
type EventGuildMemberAdd struct {
	discord.Member
}

func (EventGuildMemberAdd) messageData() {}
func (EventGuildMemberAdd) eventData()   {}

// EventGuildMemberUpdate is sent when a guild member ([discord.Member]) is updated. This will also fire when the user
// object ([discord.User]) of a guild member changes. The GUILD_MEMBERS intent ([IntentGuildMembers]) is required to
// receive this event.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-update
type EventGuildMemberUpdate struct {
	discord.Member
}

func (EventGuildMemberUpdate) messageData() {}
func (EventGuildMemberUpdate) eventData()   {}

// EventGuildMemberRemove is sent when a user is removed from a guild (leave/kick/ban). The GUILD_MEMBERS intent
// ([IntentGuildMembers]) is required to receive this event.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-member-remove
type EventGuildMemberRemove struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// User is the [discord.User] who was removed.
	User discord.User `json:"user"`
}

func (EventGuildMemberRemove) messageData() {}
func (EventGuildMemberRemove) eventData()   {}

// EventGuildRoleCreate is sent when a guild [discord.Role] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-create
type EventGuildRoleCreate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Role is the [discord.Role] that was created.
	Role discord.Role `json:"role"`
}

// UnmarshalJSONFrom unmarshals the event and populates the GuildID of [discord.Role].
func (e *EventGuildRoleCreate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventGuildRoleCreate EventGuildRoleCreate
	var v eventGuildRoleCreate
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventGuildRoleCreate(v)
	e.Role.GuildID = e.GuildID
	return nil
}

// MarshalJSONTo sets GuildID from [discord.Role] and marshals the event.
func (e *EventGuildRoleCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type eventGuildRoleCreate EventGuildRoleCreate
	e.GuildID = e.Role.GuildID
	return json.MarshalEncode(enc, eventGuildRoleCreate(*e))
}

func (EventGuildRoleCreate) messageData() {}
func (EventGuildRoleCreate) eventData()   {}

// EventGuildRoleDelete is sent when a guild [discord.Role] is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-delete
type EventGuildRoleDelete struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// RoleID is the ID of the [discord.Role].
	RoleID snowflake.ID `json:"role_id"`
}

func (EventGuildRoleDelete) messageData() {}
func (EventGuildRoleDelete) eventData()   {}

// EventGuildRoleUpdate is sent when a guild [discord.Role] is updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-role-update
type EventGuildRoleUpdate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Role is the [discord.Role] that was updated.
	Role discord.Role `json:"role"`
}

// UnmarshalJSONFrom unmarshals the event and populates the GuildID of [discord.Role].
func (e *EventGuildRoleUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventGuildRoleUpdate EventGuildRoleUpdate
	var v eventGuildRoleUpdate
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventGuildRoleUpdate(v)
	e.Role.GuildID = e.GuildID
	return nil
}

// MarshalJSONTo sets GuildID from [discord.Role] and marshals the event.
func (e *EventGuildRoleUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type eventGuildRoleUpdate EventGuildRoleUpdate
	e.GuildID = e.Role.GuildID
	return json.MarshalEncode(enc, eventGuildRoleUpdate(*e))
}

func (EventGuildRoleUpdate) messageData() {}
func (EventGuildRoleUpdate) eventData()   {}

// EventGuildScheduledEventCreate is sent when a [discord.GuildScheduledEvent] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-create
type EventGuildScheduledEventCreate struct {
	discord.GuildScheduledEvent
}

func (EventGuildScheduledEventCreate) messageData() {}
func (EventGuildScheduledEventCreate) eventData()   {}

// EventGuildScheduledEventUpdate is sent when a [discord.GuildScheduledEvent] is updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-update
type EventGuildScheduledEventUpdate struct {
	discord.GuildScheduledEvent
}

func (EventGuildScheduledEventUpdate) messageData() {}
func (EventGuildScheduledEventUpdate) eventData()   {}

// EventGuildScheduledEventDelete is sent when a [discord.GuildScheduledEvent] is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-delete
type EventGuildScheduledEventDelete struct {
	discord.GuildScheduledEvent
}

func (EventGuildScheduledEventDelete) messageData() {}
func (EventGuildScheduledEventDelete) eventData()   {}

// EventGuildScheduledEventUserAdd is sent when a user has subscribed to a [discord.GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-user-add
type EventGuildScheduledEventUserAdd struct {
	// GuildScheduledEventID is the ID of the [discord.GuildScheduledEvent].
	GuildScheduledEventID snowflake.ID `json:"guild_scheduled_event_id"`
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildScheduledEventUserAdd) messageData() {}
func (EventGuildScheduledEventUserAdd) eventData()   {}

// EventGuildScheduledEventUserRemove is sent when a user has unsubscribed from a [discord.GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-scheduled-event-user-remove
type EventGuildScheduledEventUserRemove struct {
	// GuildScheduledEventID is the ID of the [discord.GuildScheduledEvent].
	GuildScheduledEventID snowflake.ID `json:"guild_scheduled_event_id"`
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildScheduledEventUserRemove) messageData() {}
func (EventGuildScheduledEventUserRemove) eventData()   {}

// EventGuildSoundboardSoundCreate is sent when a guild [discord.SoundboardSound] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-create
type EventGuildSoundboardSoundCreate struct {
	discord.SoundboardSound
}

func (EventGuildSoundboardSoundCreate) messageData() {}
func (EventGuildSoundboardSoundCreate) eventData()   {}

// EventGuildSoundboardSoundUpdate is sent when a guild [discord.SoundboardSound] is updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-update
type EventGuildSoundboardSoundUpdate struct {
	discord.SoundboardSound
}

func (EventGuildSoundboardSoundUpdate) messageData() {}
func (EventGuildSoundboardSoundUpdate) eventData()   {}

// EventGuildSoundboardSoundDelete is sent when a guild [discord.SoundboardSound] is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sound-delete
type EventGuildSoundboardSoundDelete struct {
	// SoundID is the ID of the [discord.SoundboardSound] that was deleted.
	SoundID snowflake.ID `json:"sound_id"`
	// GuildID is the ID of the [discord.Guild] the sound was in.
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildSoundboardSoundDelete) messageData() {}
func (EventGuildSoundboardSoundDelete) eventData()   {}

// EventGuildSoundboardSoundsUpdate is sent when multiple guild soundboard sounds ([discord.SoundboardSound]) are updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#guild-soundboard-sounds-update
type EventGuildSoundboardSoundsUpdate struct {
	// SoundboardSounds are the guild's soundboard sounds ([discord.SoundboardSound]).
	SoundboardSounds []discord.SoundboardSound `json:"soundboard_sounds"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventGuildSoundboardSoundsUpdate) messageData() {}
func (EventGuildSoundboardSoundsUpdate) eventData()   {}

// EventInteractionCreate is sent when a user uses an Application Command ([discord.ApplicationCommandInteraction]) or
// Message Component ([discord.ComponentInteraction]).
//
// See: https://discord.com/developers/docs/events/gateway-events#interaction-create
type EventInteractionCreate struct {
	discord.Interaction
}

// UnmarshalJSONFrom unmarshals the interaction into the matching [discord.Interaction] type.
func (e *EventInteractionCreate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return json.UnmarshalDecode(dec, &e.Interaction, discord.UnmarshalOptions)
}

// MarshalJSONTo marshals the underlying [discord.Interaction].
func (e EventInteractionCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, e.Interaction)
}

func (EventInteractionCreate) messageData() {}
func (EventInteractionCreate) eventData()   {}

// EventInviteCreate is sent when a new invite ([discord.Invite]) to a channel is created. This event is only sent to bot
// users with the [discord.PermissionManageChannels] permission on the channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#invite-create
type EventInviteCreate struct {
	// ChannelID is the [discord.Channel] the invite is for.
	ChannelID snowflake.ID `json:"channel_id"`
	// Code is the unique invite code.
	Code string `json:"code"`
	// CreatedAt is the time at which the invite was created.
	CreatedAt time.Time `json:"created_at"`
	// GuildID is the [discord.Guild] of the invite.
	GuildID *snowflake.ID `json:"guild_id"`
	// Inviter is the [discord.User] that created the invite.
	Inviter *discord.User `json:"inviter"`
	// MaxAge is how long the invite is valid for (in seconds).
	MaxAge int `json:"max_age"`
	// MaxUses is the maximum number of times the invite can be used.
	MaxUses int `json:"max_uses"`
	// TargetType is the type of target ([discord.InviteTargetType]) for this voice channel invite.
	TargetType discord.InviteTargetType `json:"target_type"`
	// TargetUser is the [discord.User] whose stream to display for this voice channel stream invite.
	TargetUser *discord.User `json:"target_user"`
	// TargetApplication is the embedded application ([discord.PartialApplication]) to open for this voice channel embedded application invite.
	TargetApplication *discord.PartialApplication `json:"target_application"`
	// Temporary is whether or not the invite is temporary (invited users will be kicked on disconnect unless they're
	// assigned a role).
	Temporary bool `json:"temporary"`
	// Uses is how many times the invite has been used (always will be 0).
	Uses int `json:"uses"`
	// ExpiresAt is the expiration date of this invite.
	ExpiresAt *time.Time `json:"expires_at"`
	// RoleIDs are the role IDs for roles ([discord.Role]) in the guild given to the users that accept this invite.
	RoleIDs *[]snowflake.ID `json:"role_ids"`
}

func (EventInviteCreate) messageData() {}
func (EventInviteCreate) eventData()   {}

// EventInviteDelete is sent when an invite ([discord.Invite]) is deleted. This event is only sent to bot users with the
// [discord.PermissionManageChannels] permission on the channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#invite-delete
type EventInviteDelete struct {
	// ChannelID is the [discord.Channel] of the invite.
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the [discord.Guild] of the invite.
	GuildID *snowflake.ID `json:"guild_id"`
	// Code is the unique invite code.
	Code string `json:"code"`
}

func (EventInviteDelete) messageData() {}
func (EventInviteDelete) eventData()   {}

// EventMessageCreate is sent when a [discord.Message] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-create
type EventMessageCreate struct {
	discord.Message
}

// MarshalJSONTo implements [json.MarshalerTo].
// encoding/json/v2 does not inline embedded types with their own JSON methods, so this marshals the embedded [discord.Message].
func (e EventMessageCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, e.Message)
}

func (EventMessageCreate) messageData() {}
func (EventMessageCreate) eventData()   {}

// EventMessageUpdate is sent when a [discord.Message] is updated. The value for TTS will always be false in message updates.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-update
type EventMessageUpdate struct {
	discord.Message
}

// MarshalJSONTo implements [json.MarshalerTo].
// encoding/json/v2 does not inline embedded types with their own JSON methods, so this marshals the embedded [discord.Message].
func (e EventMessageUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, e.Message)
}

func (EventMessageUpdate) messageData() {}
func (EventMessageUpdate) eventData()   {}

// EventMessageDelete is sent when a [discord.Message] is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete
type EventMessageDelete struct {
	// ID is the ID of the [discord.Message].
	ID snowflake.ID `json:"id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id,omitzero"`
}

func (EventMessageDelete) messageData() {}
func (EventMessageDelete) eventData()   {}

// EventMessageDeleteBulk is sent when multiple messages ([discord.Message]) are deleted at once.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-delete-bulk
type EventMessageDeleteBulk struct {
	// IDs are the IDs of the messages.
	IDs []snowflake.ID `json:"ids"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id,omitzero"`
}

func (EventMessageDeleteBulk) messageData() {}
func (EventMessageDeleteBulk) eventData()   {}

// EventMessagePollVoteAdd is sent when a user votes on a [discord.Poll]. If the poll allows multiple selection, one event will be
// sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-add
type EventMessagePollVoteAdd struct {
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// AnswerID is the ID of the [discord.PollAnswer].
	AnswerID int `json:"answer_id"`
}

func (EventMessagePollVoteAdd) messageData() {}
func (EventMessagePollVoteAdd) eventData()   {}

// EventMessagePollVoteRemove is sent when a user removes their vote on a [discord.Poll]. If the poll allows for multiple
// selections, one event will be sent per answer.
//
// See: https://discord.com/developers/docs/events/gateway-events#message-poll-vote-remove
type EventMessagePollVoteRemove struct {
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// MessageID is the ID of the [discord.Message].
	MessageID snowflake.ID `json:"message_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id"`
	// AnswerID is the ID of the [discord.PollAnswer].
	AnswerID int `json:"answer_id"`
}

func (EventMessagePollVoteRemove) messageData() {}
func (EventMessagePollVoteRemove) eventData()   {}

// EventPresenceUpdate is sent when a user's presence ([discord.Presence]) or info, such as name or avatar, is updated.
// The GUILD_PRESENCES intent ([IntentGuildPresences]) is required to receive this event.
//
// See: https://discord.com/developers/docs/events/gateway-events#presence-update
type EventPresenceUpdate struct {
	discord.Presence
}

func (EventPresenceUpdate) messageData() {}
func (EventPresenceUpdate) eventData()   {}

// EventSoundboardSounds includes a guild's list of soundboard sounds. It is sent in response to Request Soundboard
// Sounds ([MessageDataRequestSoundboardSounds]).
//
// See: https://discord.com/developers/docs/events/gateway-events#soundboard-sounds
type EventSoundboardSounds struct {
	// SoundboardSounds are the guild's soundboard sounds ([discord.SoundboardSound]).
	SoundboardSounds []discord.SoundboardSound `json:"soundboard_sounds"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

func (EventSoundboardSounds) messageData() {}
func (EventSoundboardSounds) eventData()   {}

// EventStageInstanceCreate is sent when a Stage instance ([discord.StageInstance]) is created (i.e. the Stage is now "live").
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-create
type EventStageInstanceCreate struct {
	discord.StageInstance
}

func (EventStageInstanceCreate) messageData() {}
func (EventStageInstanceCreate) eventData()   {}

// EventStageInstanceUpdate is sent when a Stage instance ([discord.StageInstance]) has been updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-update
type EventStageInstanceUpdate struct {
	discord.StageInstance
}

func (EventStageInstanceUpdate) messageData() {}
func (EventStageInstanceUpdate) eventData()   {}

// EventStageInstanceDelete is sent when a Stage instance ([discord.StageInstance]) has been deleted (i.e. the Stage has been closed).
//
// See: https://discord.com/developers/docs/events/gateway-events#stage-instance-delete
type EventStageInstanceDelete struct {
	discord.StageInstance
}

func (EventStageInstanceDelete) messageData() {}
func (EventStageInstanceDelete) eventData()   {}

// EventTypingStart is sent when a [discord.User] starts typing in a channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#typing-start
type EventTypingStart struct {
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID *snowflake.ID `json:"guild_id,omitzero"`
	// UserID is the ID of the [discord.User].
	UserID snowflake.ID `json:"user_id"`
	// Timestamp is when the user started typing.
	Timestamp time.Time `json:"timestamp"`
	// Member is the [discord.Member] who started typing if this happened in a guild.
	Member *discord.Member `json:"member,omitzero"`
	// User is the user field ([discord.User]) of the payload, which is not documented by Discord for this event.
	User discord.User `json:"user"`
}

// UnmarshalJSONFrom unmarshals the event, converting timestamp from Unix seconds.
func (e *EventTypingStart) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type typingStartEvent EventTypingStart
	var v struct {
		Timestamp int64 `json:"timestamp"`
		typingStartEvent
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventTypingStart(v.typingStartEvent)
	e.Timestamp = time.Unix(v.Timestamp, 0)
	return nil
}

func (EventTypingStart) messageData() {}
func (EventTypingStart) eventData()   {}

// EventUserUpdate is sent when properties about the current bot's user ([discord.OAuth2User]) change.
//
// See: https://discord.com/developers/docs/events/gateway-events#user-update
type EventUserUpdate struct {
	discord.OAuth2User
}

func (EventUserUpdate) messageData() {}
func (EventUserUpdate) eventData()   {}

// EventVoiceChannelEffectSend is sent when someone sends an effect, such as an emoji reaction or a soundboard sound, in
// a voice channel the current user is connected to.
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-effect-send
type EventVoiceChannelEffectSend struct {
	// ChannelID is the ID of the [discord.Channel] the effect was sent in.
	ChannelID snowflake.ID `json:"channel_id"`
	// GuildID is the ID of the [discord.Guild] the effect was sent in.
	GuildID snowflake.ID `json:"guild_id"`
	// UserID is the ID of the [discord.User] who sent the effect.
	UserID snowflake.ID `json:"user_id"`
	// Emoji is the [discord.Emoji] sent, for emoji reaction and soundboard effects.
	Emoji *discord.Emoji `json:"emoji"`
	// AnimationType is the type of emoji animation ([discord.VoiceChannelEffectAnimationType]), for emoji reaction and soundboard effects.
	AnimationType *discord.VoiceChannelEffectAnimationType `json:"animation_type,omitzero"`
	// AnimationID is the ID of the emoji animation, for emoji reaction and soundboard effects.
	AnimationID *int `json:"animation_id,omitzero"`
	// SoundID is the ID of the [discord.SoundboardSound], for soundboard effects.
	SoundID *int64 `json:"-"`
	// SoundVolume is the volume of the soundboard sound, from 0 to 1, for soundboard effects.
	SoundVolume *float64 `json:"sound_volume,omitzero"`
}

// UnmarshalJSONFrom unmarshals the event, accepting sound_id as either a snowflake string or an integer.
func (e *EventVoiceChannelEffectSend) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventVoiceChannelEffectSend EventVoiceChannelEffectSend
	var v struct {
		SoundID jsontext.Value `json:"sound_id"`
		eventVoiceChannelEffectSend
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventVoiceChannelEffectSend(v.eventVoiceChannelEffectSend)
	if len(v.SoundID) == 0 {
		return nil
	}
	n, err := jsonhelper.UnquoteNumber(v.SoundID)
	if err != nil || n == "" {
		return err
	}
	i, err := strconv.ParseInt(n, 10, 64)
	if err != nil {
		return err
	}
	e.SoundID = &i
	return nil
}

func (EventVoiceChannelEffectSend) messageData() {}
func (EventVoiceChannelEffectSend) eventData()   {}

// EventVoiceChannelStatusUpdate is sent when the voice channel status changes.
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-status-update
type EventVoiceChannelStatusUpdate struct {
	// ID is the [discord.Channel] id.
	ID snowflake.ID `json:"id"`
	// GuildID is the [discord.Guild] id.
	GuildID snowflake.ID `json:"guild_id"`
	// Status is the new voice channel status.
	Status *string `json:"status"`
}

func (EventVoiceChannelStatusUpdate) messageData() {}
func (EventVoiceChannelStatusUpdate) eventData()   {}

// EventVoiceChannelStartTimeUpdate is sent when the voice channel start time changes.
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-channel-start-time-update
type EventVoiceChannelStartTimeUpdate struct {
	// ID is the [discord.Channel] id.
	ID snowflake.ID `json:"id"`
	// GuildID is the [discord.Guild] id.
	GuildID snowflake.ID `json:"guild_id"`
	// VoiceStartTime is when the voice session started.
	VoiceStartTime *time.Time
}

// UnmarshalJSONFrom unmarshals the event, converting voice_start_time from Unix seconds.
func (e *EventVoiceChannelStartTimeUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventVoiceChannelStartTimeUpdate EventVoiceChannelStartTimeUpdate
	var v struct {
		VoiceStartTime *int64 `json:"voice_start_time"`
		eventVoiceChannelStartTimeUpdate
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventVoiceChannelStartTimeUpdate(v.eventVoiceChannelStartTimeUpdate)
	if v.VoiceStartTime != nil {
		t := time.Unix(*v.VoiceStartTime, 0)
		e.VoiceStartTime = &t
	}
	return nil
}

// MarshalJSONTo marshals the event, converting VoiceStartTime to Unix seconds.
func (e EventVoiceChannelStartTimeUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type eventVoiceChannelStartTimeUpdate EventVoiceChannelStartTimeUpdate
	var voiceStartTime *int64
	if e.VoiceStartTime != nil {
		unix := e.VoiceStartTime.Unix()
		voiceStartTime = &unix
	}
	return json.MarshalEncode(enc, struct {
		VoiceStartTime *int64 `json:"voice_start_time"`
		eventVoiceChannelStartTimeUpdate
	}{
		VoiceStartTime:                   voiceStartTime,
		eventVoiceChannelStartTimeUpdate: eventVoiceChannelStartTimeUpdate(e),
	})
}

func (EventVoiceChannelStartTimeUpdate) messageData() {}
func (EventVoiceChannelStartTimeUpdate) eventData()   {}

// EventVoiceStateUpdate is sent when someone joins/leaves/moves voice channels. It contains the updated
// [discord.VoiceState].
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-state-update
type EventVoiceStateUpdate struct {
	discord.VoiceState
	// Member is the guild member ([discord.Member]) this voice state is for.
	Member discord.Member `json:"member"`
}

// UnmarshalJSONFrom unmarshals the event and populates the GuildID of [discord.Member].
func (e *EventVoiceStateUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type eventVoiceStateUpdate EventVoiceStateUpdate
	var v eventVoiceStateUpdate
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*e = EventVoiceStateUpdate(v)
	e.Member.GuildID = e.GuildID
	return nil
}

func (EventVoiceStateUpdate) messageData() {}
func (EventVoiceStateUpdate) eventData()   {}

// EventVoiceServerUpdate is sent when a guild's voice server is updated. This is sent when initially connecting to
// voice, and when the current voice instance fails over to a new server.
//
// See: https://discord.com/developers/docs/events/gateway-events#voice-server-update
type EventVoiceServerUpdate struct {
	// Token is the voice connection token.
	Token string `json:"token"`
	// GuildID is the [discord.Guild] this voice server update is for.
	GuildID snowflake.ID `json:"guild_id"`
	// Endpoint is the voice server host. A nil endpoint means that the voice server allocated has gone away and is
	// trying to be reallocated. You should attempt to disconnect from the currently connected voice server, and not
	// attempt to reconnect until a new voice server is allocated.
	Endpoint *string `json:"endpoint"`
}

func (EventVoiceServerUpdate) messageData() {}
func (EventVoiceServerUpdate) eventData()   {}

// EventWebhooksUpdate is sent when a guild channel's webhook ([discord.Webhook]) is created, updated, or deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#webhooks-update
type EventWebhooksUpdate struct {
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// ChannelID is the ID of the [discord.Channel].
	ChannelID snowflake.ID `json:"channel_id"`
}

func (EventWebhooksUpdate) messageData() {}
func (EventWebhooksUpdate) eventData()   {}

// EventIntegrationCreate is sent when an integration is created. The payload is an integration object
// ([discord.Integration]) with user omitted and an additional guild_id key.
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-create
type EventIntegrationCreate struct {
	discord.Integration
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

// UnmarshalJSONFrom unmarshals the integration into the matching [discord.Integration] type and the extra guild_id field.
func (e *EventIntegrationCreate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var integration discord.Integration
	if err := json.Unmarshal(data, &integration, discord.UnmarshalOptions); err != nil {
		return err
	}

	var v struct {
		GuildID snowflake.ID `json:"guild_id"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	e.Integration = integration
	e.GuildID = v.GuildID
	return nil
}

// MarshalJSONTo marshals the integration merged with the extra guild_id field.
func (e EventIntegrationCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.MarshalMerged(enc, e.Integration, struct {
		GuildID snowflake.ID `json:"guild_id"`
	}{
		GuildID: e.GuildID,
	})
}

func (EventIntegrationCreate) messageData() {}
func (EventIntegrationCreate) eventData()   {}

// EventIntegrationUpdate is sent when an integration is updated. The payload is an integration object
// ([discord.Integration]) with user omitted and an additional guild_id key.
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-update
type EventIntegrationUpdate struct {
	discord.Integration
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
}

// UnmarshalJSONFrom unmarshals the integration into the matching [discord.Integration] type and the extra guild_id field.
func (e *EventIntegrationUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var integration discord.Integration
	if err := json.Unmarshal(data, &integration, discord.UnmarshalOptions); err != nil {
		return err
	}

	var v struct {
		GuildID snowflake.ID `json:"guild_id"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	e.Integration = integration
	e.GuildID = v.GuildID
	return nil
}

// MarshalJSONTo marshals the integration merged with the extra guild_id field.
func (e EventIntegrationUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.MarshalMerged(enc, e.Integration, struct {
		GuildID snowflake.ID `json:"guild_id"`
	}{
		GuildID: e.GuildID,
	})
}

func (EventIntegrationUpdate) messageData() {}
func (EventIntegrationUpdate) eventData()   {}

// EventIntegrationDelete is sent when an integration ([discord.Integration]) is deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#integration-delete
type EventIntegrationDelete struct {
	// ID is the [discord.Integration] ID.
	ID snowflake.ID `json:"id"`
	// GuildID is the ID of the [discord.Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// ApplicationID is the ID of the bot/OAuth2 application ([discord.Application]) for this discord integration.
	ApplicationID *snowflake.ID `json:"application_id"`
}

func (EventIntegrationDelete) messageData() {}
func (EventIntegrationDelete) eventData()   {}

// EventAutoModerationRuleCreate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is created. Auto Moderation events are only sent
// to bot users which have the [discord.PermissionManageGuild] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-create
type EventAutoModerationRuleCreate struct {
	discord.AutoModerationRule
}

func (EventAutoModerationRuleCreate) messageData() {}
func (EventAutoModerationRuleCreate) eventData()   {}

// EventAutoModerationRuleUpdate is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is updated. Auto Moderation events are only sent
// to bot users which have the [discord.PermissionManageGuild] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-update
type EventAutoModerationRuleUpdate struct {
	discord.AutoModerationRule
}

func (EventAutoModerationRuleUpdate) messageData() {}
func (EventAutoModerationRuleUpdate) eventData()   {}

// EventAutoModerationRuleDelete is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is deleted. Auto Moderation events are only sent
// to bot users which have the [discord.PermissionManageGuild] permission.
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-rule-delete
type EventAutoModerationRuleDelete struct {
	discord.AutoModerationRule
}

func (EventAutoModerationRuleDelete) messageData() {}
func (EventAutoModerationRuleDelete) eventData()   {}

// EventAutoModerationActionExecution is sent when an Auto Moderation rule ([discord.AutoModerationRule]) is triggered and an action is executed
// (e.g. when a message is blocked).
//
// See: https://discord.com/developers/docs/events/gateway-events#auto-moderation-action-execution
type EventAutoModerationActionExecution struct {
	// GuildID is the ID of the [discord.Guild] in which action was executed.
	GuildID snowflake.ID `json:"guild_id"`
	// Action is the [discord.AutoModerationAction] which was executed.
	Action discord.AutoModerationAction `json:"action"`
	// RuleID is the ID of the rule ([discord.AutoModerationRule]) which action belongs to.
	RuleID snowflake.ID `json:"rule_id"`
	// RuleTriggerType is the trigger type ([discord.AutoModerationTriggerType]) of rule which was triggered.
	RuleTriggerType discord.AutoModerationTriggerType `json:"rule_trigger_type"`
	// UserID is the ID of the [discord.User] which generated the content which triggered the rule.
	UserID snowflake.ID `json:"user_id"`
	// ChannelID is the ID of the [discord.Channel] in which user content was posted.
	ChannelID *snowflake.ID `json:"channel_id,omitzero"`
	// MessageID is the ID of any user message ([discord.Message]) which content belongs to. It will not exist if the message was blocked
	// by Auto Moderation or content was not part of any message.
	MessageID *snowflake.ID `json:"message_id,omitzero"`
	// AlertSystemMessageID is the ID of any system auto moderation messages posted as a result of this action. It will
	// not exist if this event does not correspond to an action with type SEND_ALERT_MESSAGE
	// ([discord.AutoModerationActionTypeSendAlertMessage]).
	AlertSystemMessageID snowflake.ID `json:"alert_system_message_id"`
	// Content is the user-generated text content. The MESSAGE_CONTENT intent ([IntentMessageContent]) is required to receive this field.
	Content string `json:"content"`
	// MatchedKeywords is the word or phrase configured in the rule that triggered the rule.
	MatchedKeywords *string `json:"matched_keywords"`
	// MatchedContent is the substring in content that triggered the rule. The MESSAGE_CONTENT intent ([IntentMessageContent]) is
	// required to receive this field.
	MatchedContent *string `json:"matched_content"`
}

func (EventAutoModerationActionExecution) messageData() {}
func (EventAutoModerationActionExecution) eventData()   {}

// EventRaw is a disgo specific event which contains the raw payload of a dispatch event. It is only sent when raw
// events are enabled (see [WithEnableRawEvents]).
type EventRaw struct {
	// EventType is the name ([EventType]) of the dispatched event.
	EventType EventType
	// Payload is the raw event data.
	Payload io.Reader
}

func (EventRaw) messageData() {}
func (EventRaw) eventData()   {}

// EventHeartbeatAck is a disgo specific event which is sent when a Heartbeat ACK ([OpcodeHeartbeatACK]) is received.
type EventHeartbeatAck struct {
	// LastHeartbeat is the time the last heartbeat ACK was received (currently the same as NewHeartbeat).
	LastHeartbeat time.Time
	// NewHeartbeat is the time this heartbeat ACK was received.
	NewHeartbeat time.Time
}

func (EventHeartbeatAck) messageData() {}
func (EventHeartbeatAck) eventData()   {}

// EventEntitlementCreate is sent when a [discord.Entitlement] is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-create
type EventEntitlementCreate struct {
	discord.Entitlement
}

func (EventEntitlementCreate) messageData() {}
func (EventEntitlementCreate) eventData()   {}

// EventEntitlementUpdate is sent when a [discord.Entitlement] is updated. For subscription entitlements, this event is
// triggered only when a user's subscription ends, providing an ends_at timestamp that indicates the end of the
// entitlement.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-update
type EventEntitlementUpdate struct {
	discord.Entitlement
}

func (EventEntitlementUpdate) messageData() {}
func (EventEntitlementUpdate) eventData()   {}

// EventEntitlementDelete is sent when a [discord.Entitlement] is deleted. Entitlements are not deleted when they expire.
//
// See: https://discord.com/developers/docs/events/gateway-events#entitlement-delete
type EventEntitlementDelete struct {
	discord.Entitlement
}

func (EventEntitlementDelete) messageData() {}
func (EventEntitlementDelete) eventData()   {}

// EventSubscriptionCreate is sent when a [discord.Subscription] for a Premium App is created.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-create
type EventSubscriptionCreate struct {
	discord.Subscription
}

func (EventSubscriptionCreate) messageData() {}
func (EventSubscriptionCreate) eventData()   {}

// EventSubscriptionUpdate is sent when a [discord.Subscription] for a Premium App has been updated.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-update
type EventSubscriptionUpdate struct {
	discord.Subscription
}

func (EventSubscriptionUpdate) messageData() {}
func (EventSubscriptionUpdate) eventData()   {}

// EventSubscriptionDelete is sent when a [discord.Subscription] for a Premium App has been deleted.
//
// See: https://discord.com/developers/docs/events/gateway-events#subscription-delete
type EventSubscriptionDelete struct {
	discord.Subscription
}

func (EventSubscriptionDelete) messageData() {}
func (EventSubscriptionDelete) eventData()   {}
