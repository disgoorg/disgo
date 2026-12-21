package gateway

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/flags"
	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// Message is a Gateway event payload. Gateway event payloads have a common structure, but the contents of the
// associated data (d) varies between the different events.
//
// See: https://discord.com/developers/docs/events/gateway-events#payload-structure
type Message struct {
	// Op is the Gateway [Opcode], which indicates the payload type.
	Op Opcode `json:"op"`
	// S is the sequence number of the event used for resuming sessions and heartbeating. Only set when Op is [OpcodeDispatch].
	S int `json:"s,omitzero"`
	// T is the event name ([EventType]). Only set when Op is [OpcodeDispatch].
	T EventType `json:"t,omitzero"`
	// D is the event data ([MessageData]).
	D MessageData `json:"d,omitzero"`
	// RawD is the raw, undecoded event data. It is populated when unmarshalling with [Message.UnmarshalJSONFrom],
	// and by the [Gateway] only if raw events are enabled (see [WithEnableRawEvents]).
	RawD jsontext.Value `json:"-"`
}

// UnmarshalJSONFrom unmarshals the payload and decodes D into the [MessageData] type matching Op (and T for dispatch events).
func (e *Message) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return e.unmarshalFrom(dec, true)
}

// unmarshalFrom unmarshals the payload from dec.
// Discord sends op and t before d, so d is decoded straight from dec into its [MessageData] type, unless keepRawD is set.
// RawD is only populated if keepRawD is set.
func (e *Message) unmarshalFrom(dec *jsontext.Decoder, keepRawD bool) error {
	var (
		op            Opcode
		s             int
		t             EventType
		haveOp, haveT bool
		rawD          jsontext.Value
		messageData   MessageData
		decoded       bool
	)
	err := jsonhelper.ReadObject(dec, func(name string) error {
		switch name {
		case "op":
			haveOp = true
			return json.UnmarshalDecode(dec, &op)
		case "s":
			return json.UnmarshalDecode(dec, &s)
		case "t":
			haveT = true
			return json.UnmarshalDecode(dec, &t)
		case "d":
			if !keepRawD && haveOp && (haveT || op != OpcodeDispatch) {
				decoded = true
				var err error
				if messageData, err = unmarshalMessageData(op, t, jsonhelper.DecodeFrom(dec)); err != nil {
					return fmt.Errorf("failed to unmarshal message data: op %d, t %q: %w", op, t, err)
				}
				return nil
			}
			var err error
			rawD, err = jsonhelper.ReadRaw(dec)
			return err
		default:
			return dec.SkipValue()
		}
	})
	if err != nil {
		return err
	}
	if !decoded {
		if messageData, err = unmarshalMessageData(op, t, jsonhelper.DecodeBytes(rawD)); err != nil {
			return fmt.Errorf("failed to unmarshal message data: %s: %w", rawDString(rawD), err)
		}
	}
	e.Op = op
	e.S = s
	e.T = t
	e.D = messageData
	if keepRawD {
		e.RawD = rawD
	}
	return nil
}

// unmarshalMessageData decodes the d of a payload into the [MessageData] type matching op (and t for dispatch events).
func unmarshalMessageData(op Opcode, t EventType, decode jsonhelper.DecodeFunc) (MessageData, error) {
	var (
		messageData MessageData
		err         error
	)

	switch op {
	case OpcodeDispatch:
		messageData, err = unmarshalEventData(t, decode)

	case OpcodeHeartbeat:
		var d MessageDataHeartbeat
		err = decode(&d)
		messageData = d

	case OpcodeIdentify:
		var d MessageDataIdentify
		err = decode(&d)
		messageData = d

	case OpcodePresenceUpdate:
		var d MessageDataPresenceUpdate
		err = decode(&d)
		messageData = d

	case OpcodeVoiceStateUpdate:
		var d MessageDataVoiceStateUpdate
		err = decode(&d)
		messageData = d

	case OpcodeResume:
		var d MessageDataResume
		err = decode(&d)
		messageData = d

	case OpcodeReconnect:
		err = decode(nil)
		messageData = MessageDataReconnect{}

	case OpcodeRequestGuildMembers:
		var d MessageDataRequestGuildMembers
		err = decode(&d)
		messageData = d

	case OpcodeInvalidSession:
		var d MessageDataInvalidSession
		err = decode(&d)
		messageData = d

	case OpcodeHello:
		var d MessageDataHello
		err = decode(&d)
		messageData = d

	case OpcodeHeartbeatACK:
		err = decode(nil)
		messageData = MessageDataHeartbeatACK{}

	case OpcodeRequestSoundboardSounds:
		var d MessageDataRequestSoundboardSounds
		err = decode(&d)
		messageData = d

	case OpcodeRequestChannelInfo:
		var d MessageDataRequestChannelInfo
		err = decode(&d)
		messageData = d

	default:
		var d MessageDataUnknown
		err = decode(&d)
		messageData = d
	}
	return messageData, err
}

// MessageData is the interface implemented by all Gateway event payload data (d) types.
type MessageData interface {
	messageData()
}

// unmarshalEventData decodes the data of a dispatch event into the [EventData] type matching eventType.
// Unknown event types are decoded into [EventUnknown].
func unmarshalEventData(eventType EventType, decode jsonhelper.DecodeFunc) (EventData, error) {
	var (
		eventData EventData
		err       error
	)
	switch eventType {
	case EventTypeReady:
		var d EventReady
		err = decode(&d)
		eventData = d

	case EventTypeResumed:
		eventData = EventResumed{}

	case EventTypeRateLimited:
		var d EventRateLimited
		err = decode(&d)
		eventData = d

	case EventTypeApplicationCommandPermissionsUpdate:
		var d EventApplicationCommandPermissionsUpdate
		err = decode(&d)
		eventData = d

	case EventTypeAutoModerationRuleCreate:
		var d EventAutoModerationRuleCreate
		err = decode(&d)
		eventData = d

	case EventTypeAutoModerationRuleUpdate:
		var d EventAutoModerationRuleUpdate
		err = decode(&d)
		eventData = d

	case EventTypeAutoModerationRuleDelete:
		var d EventAutoModerationRuleDelete
		err = decode(&d)
		eventData = d

	case EventTypeAutoModerationActionExecution:
		var d EventAutoModerationActionExecution
		err = decode(&d)
		eventData = d

	case EventTypeChannelCreate:
		var d EventChannelCreate
		err = decode(&d)
		eventData = d

	case EventTypeChannelUpdate:
		var d EventChannelUpdate
		err = decode(&d)
		eventData = d

	case EventTypeChannelDelete:
		var d EventChannelDelete
		err = decode(&d)
		eventData = d

	case EventTypeChannelInfo:
		var d EventChannelInfo
		err = decode(&d)
		eventData = d

	case EventTypeChannelPinsUpdate:
		var d EventChannelPinsUpdate
		err = decode(&d)
		eventData = d

	case EventTypeEntitlementCreate:
		var d EventEntitlementCreate
		err = decode(&d)
		eventData = d

	case EventTypeEntitlementUpdate:
		var d EventEntitlementUpdate
		err = decode(&d)
		eventData = d

	case EventTypeEntitlementDelete:
		var d EventEntitlementDelete
		err = decode(&d)
		eventData = d

	case EventTypeThreadCreate:
		var d EventThreadCreate
		err = decode(&d)
		eventData = d

	case EventTypeThreadUpdate:
		var d EventThreadUpdate
		err = decode(&d)
		eventData = d

	case EventTypeThreadDelete:
		var d EventThreadDelete
		err = decode(&d)
		eventData = d

	case EventTypeThreadListSync:
		var d EventThreadListSync
		err = decode(&d)
		eventData = d

	case EventTypeThreadMemberUpdate:
		var d EventThreadMemberUpdate
		err = decode(&d)
		eventData = d

	case EventTypeThreadMembersUpdate:
		var d EventThreadMembersUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildCreate:
		var d EventGuildCreate
		err = decode(&d)
		eventData = d

	case EventTypeGuildUpdate:
		var d EventGuildUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildDelete:
		var d EventGuildDelete
		err = decode(&d)
		eventData = d

	case EventTypeGuildAuditLogEntryCreate:
		var d EventGuildAuditLogEntryCreate
		err = decode(&d)
		eventData = d

	case EventTypeGuildBanAdd:
		var d EventGuildBanAdd
		err = decode(&d)
		eventData = d

	case EventTypeGuildBanRemove:
		var d EventGuildBanRemove
		err = decode(&d)
		eventData = d

	case EventTypeGuildEmojisUpdate:
		var d EventGuildEmojisUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildStickersUpdate:
		var d EventGuildStickersUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildIntegrationsUpdate:
		var d EventGuildIntegrationsUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildMemberAdd:
		var d EventGuildMemberAdd
		err = decode(&d)
		eventData = d

	case EventTypeGuildMemberRemove:
		var d EventGuildMemberRemove
		err = decode(&d)
		eventData = d

	case EventTypeGuildMemberUpdate:
		var d EventGuildMemberUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildMembersChunk:
		var d EventGuildMembersChunk
		err = decode(&d)
		eventData = d

	case EventTypeGuildRoleCreate:
		var d EventGuildRoleCreate
		err = decode(&d)
		eventData = d

	case EventTypeGuildRoleUpdate:
		var d EventGuildRoleUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildRoleDelete:
		var d EventGuildRoleDelete
		err = decode(&d)
		eventData = d

	case EventTypeGuildScheduledEventCreate:
		var d EventGuildScheduledEventCreate
		err = decode(&d)
		eventData = d

	case EventTypeGuildScheduledEventUpdate:
		var d EventGuildScheduledEventUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildScheduledEventDelete:
		var d EventGuildScheduledEventDelete
		err = decode(&d)
		eventData = d

	case EventTypeGuildScheduledEventUserAdd:
		var d EventGuildScheduledEventUserAdd
		err = decode(&d)
		eventData = d

	case EventTypeGuildScheduledEventUserRemove:
		var d EventGuildScheduledEventUserRemove
		err = decode(&d)
		eventData = d

	case EventTypeGuildSoundboardSoundCreate:
		var d EventGuildSoundboardSoundCreate
		err = decode(&d)
		eventData = d

	case EventTypeGuildSoundboardSoundUpdate:
		var d EventGuildSoundboardSoundUpdate
		err = decode(&d)
		eventData = d

	case EventTypeGuildSoundboardSoundDelete:
		var d EventGuildSoundboardSoundDelete
		err = decode(&d)
		eventData = d

	case EventTypeGuildSoundboardSoundsUpdate:
		var d EventGuildSoundboardSoundsUpdate
		err = decode(&d)
		eventData = d

	case EventTypeIntegrationCreate:
		var d EventIntegrationCreate
		err = decode(&d)
		eventData = d

	case EventTypeIntegrationUpdate:
		var d EventIntegrationUpdate
		err = decode(&d)
		eventData = d

	case EventTypeIntegrationDelete:
		var d EventIntegrationDelete
		err = decode(&d)
		eventData = d

	case EventTypeInteractionCreate:
		var d EventInteractionCreate
		err = decode(&d)
		eventData = d

	case EventTypeInviteCreate:
		var d EventInviteCreate
		err = decode(&d)
		eventData = d

	case EventTypeInviteDelete:
		var d EventInviteDelete
		err = decode(&d)
		eventData = d

	case EventTypeMessageCreate:
		var d EventMessageCreate
		err = decode(&d)
		eventData = d

	case EventTypeMessageUpdate:
		var d EventMessageUpdate
		err = decode(&d)
		eventData = d

	case EventTypeMessageDelete:
		var d EventMessageDelete
		err = decode(&d)
		eventData = d

	case EventTypeMessageDeleteBulk:
		var d EventMessageDeleteBulk
		err = decode(&d)
		eventData = d

	case EventTypeMessagePollVoteAdd:
		var d EventMessagePollVoteAdd
		err = decode(&d)
		eventData = d

	case EventTypeMessagePollVoteRemove:
		var d EventMessagePollVoteRemove
		err = decode(&d)
		eventData = d

	case EventTypeMessageReactionAdd:
		var d EventMessageReactionAdd
		err = decode(&d)
		eventData = d

	case EventTypeMessageReactionRemove:
		var d EventMessageReactionRemove
		err = decode(&d)
		eventData = d

	case EventTypeMessageReactionRemoveAll:
		var d EventMessageReactionRemoveAll
		err = decode(&d)
		eventData = d

	case EventTypeMessageReactionRemoveEmoji:
		var d EventMessageReactionRemoveEmoji
		err = decode(&d)
		eventData = d

	case EventTypePresenceUpdate:
		var d EventPresenceUpdate
		err = decode(&d)
		eventData = d

	case EventTypeSoundboardSounds:
		var d EventSoundboardSounds
		err = decode(&d)
		eventData = d

	case EventTypeStageInstanceCreate:
		var d EventStageInstanceCreate
		err = decode(&d)
		eventData = d

	case EventTypeStageInstanceUpdate:
		var d EventStageInstanceUpdate
		err = decode(&d)
		eventData = d

	case EventTypeStageInstanceDelete:
		var d EventStageInstanceDelete
		err = decode(&d)
		eventData = d

	case EventTypeSubscriptionCreate:
		var d EventSubscriptionCreate
		err = decode(&d)
		eventData = d

	case EventTypeSubscriptionUpdate:
		var d EventSubscriptionUpdate
		err = decode(&d)
		eventData = d

	case EventTypeSubscriptionDelete:
		var d EventSubscriptionDelete
		err = decode(&d)
		eventData = d

	case EventTypeTypingStart:
		var d EventTypingStart
		err = decode(&d)
		eventData = d

	case EventTypeUserUpdate:
		var d EventUserUpdate
		err = decode(&d)
		eventData = d

	case EventTypeVoiceChannelEffectSend:
		var d EventVoiceChannelEffectSend
		err = decode(&d)
		eventData = d

	case EventTypeVoiceChannelStatusUpdate:
		var d EventVoiceChannelStatusUpdate
		err = decode(&d)
		eventData = d

	case EventTypeVoiceChannelStartTimeUpdate:
		var d EventVoiceChannelStartTimeUpdate
		err = decode(&d)
		eventData = d

	case EventTypeVoiceStateUpdate:
		var d EventVoiceStateUpdate
		err = decode(&d)
		eventData = d

	case EventTypeVoiceServerUpdate:
		var d EventVoiceServerUpdate
		err = decode(&d)
		eventData = d

	case EventTypeWebhooksUpdate:
		var d EventWebhooksUpdate
		err = decode(&d)
		eventData = d

	default:
		var d EventUnknown
		err = decode(&d)
		eventData = d
	}

	return eventData, err
}

// MessageDataUnknown is the raw data of a Gateway payload with an opcode not known to disgo.
type MessageDataUnknown jsontext.Value

// MarshalJSONTo writes the raw JSON data.
func (m MessageDataUnknown) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.WriteRaw(enc, jsontext.Value(m))
}

// UnmarshalJSONFrom stores a copy of the raw JSON data.
func (m *MessageDataUnknown) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := jsonhelper.ReadRaw(dec)
	*m = MessageDataUnknown(data)
	return err
}

func (MessageDataUnknown) messageData() {}

// MessageDataHeartbeat is used to maintain an active gateway connection. Its value is the last sequence number
// received by the client.
//
// See: https://discord.com/developers/docs/events/gateway-events#heartbeat
type MessageDataHeartbeat int

// MarshalJSONTo marshals the sequence number, or null if no sequence number has been received yet (0).
func (m MessageDataHeartbeat) MarshalJSONTo(enc *jsontext.Encoder) error {
	if m == 0 {
		return enc.WriteToken(jsontext.Null)
	}
	return enc.WriteToken(jsontext.Int(int64(m)))
}

func (MessageDataHeartbeat) messageData() {}

// MessageDataIdentify is used to trigger the initial handshake with the gateway.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify
type MessageDataIdentify struct {
	// Token is the authentication token.
	Token string `json:"token"`
	// Properties are the connection properties ([IdentifyCommandDataProperties]).
	Properties IdentifyCommandDataProperties `json:"properties"`
	// Compress is whether this connection supports compression of packets.
	Compress bool `json:"compress,omitzero"`
	// LargeThreshold is a value between 50 and 250, the total number of members where the gateway will stop sending
	// offline members in the guild member list.
	LargeThreshold int `json:"large_threshold,omitzero"`
	// Shard is used for guild sharding, as (shard_id, num_shards).
	Shard *[2]int `json:"shard,omitzero"`
	// Intents are the Gateway [Intents] you wish to receive.
	Intents Intents `json:"intents"`
	// Presence is the presence structure ([MessageDataPresenceUpdate]) for initial presence information.
	Presence *MessageDataPresenceUpdate `json:"presence,omitzero"`
	// Capabilities is a bitfield ([GatewayCapabilities]) representing capabilities of your gateway client.
	Capabilities GatewayCapabilities `json:"capabilities,omitzero"`
}

func (MessageDataIdentify) messageData() {}

// GatewayCapabilities is a bitfield you can use to opt a bot client into gateway behaviors. It's a separate Identify
// bitfield from [Intents]: intents control which events your bot client receives, while capabilities affect gateway
// behaviors.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-gateway-capabilities
type GatewayCapabilities int

// Gateway capabilities.
const (
	// GatewayCapabilityChannelObfuscation opts the app into receiving obfuscated channel metadata
	// over the Gateway for channels it can't view (temporary).
	GatewayCapabilityChannelObfuscation GatewayCapabilities = 1 << 15
	// GatewayCapabilitiesNone represents no capabilities.
	GatewayCapabilitiesNone GatewayCapabilities = 0
)

// Add returns a new [GatewayCapabilities] with the given bits added.
func (c GatewayCapabilities) Add(bits ...GatewayCapabilities) GatewayCapabilities {
	return flags.Add(c, bits...)
}

// Remove returns a new [GatewayCapabilities] with the given bits removed.
func (c GatewayCapabilities) Remove(bits ...GatewayCapabilities) GatewayCapabilities {
	return flags.Remove(c, bits...)
}

// Has returns whether all the given bits are set.
func (c GatewayCapabilities) Has(bits ...GatewayCapabilities) bool {
	return flags.Has(c, bits...)
}

// Missing returns whether any of the given bits is not set.
func (c GatewayCapabilities) Missing(bits ...GatewayCapabilities) bool {
	return flags.Missing(c, bits...)
}

// IdentifyCommandDataProperties are the connection properties sent when identifying, specifying which library and OS
// the bot is using. This is automatically handled by the library and should rarely be used.
//
// See: https://discord.com/developers/docs/events/gateway-events#identify-identify-connection-properties
type IdentifyCommandDataProperties struct {
	// OS is your operating system.
	OS string `json:"os"`
	// Browser is your library name.
	Browser string `json:"browser"`
	// Device is your library name.
	Device string `json:"device"`
}

// MessageDataPresenceUpdate is sent by the client to indicate a presence or status update.
//
// See: https://discord.com/developers/docs/events/gateway-events#update-presence
type MessageDataPresenceUpdate struct {
	// Since is the Unix time (in milliseconds) of when the client went idle, or nil if the client is not idle.
	Since *int64 `json:"since"`
	// Activities are the user's activities ([discord.Activity]).
	Activities []discord.Activity `json:"activities"`
	// Status is the user's new status ([discord.OnlineStatus]).
	Status discord.OnlineStatus `json:"status"`
	// AFK is whether the client is afk.
	AFK bool `json:"afk"`
}

func (MessageDataPresenceUpdate) messageData() {}

// PresenceOpt is a function that modifies a [MessageDataPresenceUpdate].
type PresenceOpt func(presenceUpdate *MessageDataPresenceUpdate)

// WithPlayingActivity creates a new "Playing ..." activity of type [discord.ActivityTypeGame].
func WithPlayingActivity(name string, opts ...ActivityOpt) PresenceOpt {
	return withActivity(discord.Activity{
		Name: name,
		Type: discord.ActivityTypeGame,
	}, opts...)
}

// WithStreamingActivity creates a new "Streaming ..." activity of type [discord.ActivityTypeStreaming].
func WithStreamingActivity(name string, url string, opts ...ActivityOpt) PresenceOpt {
	activity := discord.Activity{
		Name: name,
		Type: discord.ActivityTypeStreaming,
	}
	if url != "" {
		activity.URL = &url
	}
	return withActivity(activity, opts...)
}

// WithListeningActivity creates a new "Listening to ..." activity of type [discord.ActivityTypeListening].
func WithListeningActivity(name string, opts ...ActivityOpt) PresenceOpt {
	return withActivity(discord.Activity{
		Name: name,
		Type: discord.ActivityTypeListening,
	}, opts...)
}

// WithWatchingActivity creates a new "Watching ..." activity of type [discord.ActivityTypeWatching].
func WithWatchingActivity(name string, opts ...ActivityOpt) PresenceOpt {
	return withActivity(discord.Activity{
		Name: name,
		Type: discord.ActivityTypeWatching,
	}, opts...)
}

// WithCustomActivity creates a new activity of type [discord.ActivityTypeCustom] with the given status as its state.
func WithCustomActivity(status string, opts ...ActivityOpt) PresenceOpt {
	return withActivity(discord.Activity{
		Name:  "Custom Status",
		Type:  discord.ActivityTypeCustom,
		State: &status,
	}, opts...)
}

// WithCompetingActivity creates a new "Competing in ..." activity of type [discord.ActivityTypeCompeting].
func WithCompetingActivity(name string, opts ...ActivityOpt) PresenceOpt {
	return withActivity(discord.Activity{
		Name: name,
		Type: discord.ActivityTypeCompeting,
	}, opts...)
}

func withActivity(activity discord.Activity, opts ...ActivityOpt) PresenceOpt {
	return func(presence *MessageDataPresenceUpdate) {
		for _, opt := range opts {
			opt(&activity)
		}
		presence.Activities = []discord.Activity{activity}
	}
}

// WithOnlineStatus sets the online status to the provided [discord.OnlineStatus].
func WithOnlineStatus(status discord.OnlineStatus) PresenceOpt {
	return func(presence *MessageDataPresenceUpdate) {
		presence.Status = status
	}
}

// WithAfk sets whether the client is afk.
func WithAfk(afk bool) PresenceOpt {
	return func(presence *MessageDataPresenceUpdate) {
		presence.AFK = afk
	}
}

// WithSince sets the Unix time (in milliseconds) of when the client went idle.
func WithSince(since *int64) PresenceOpt {
	return func(presence *MessageDataPresenceUpdate) {
		presence.Since = since
	}
}

// ActivityOpt is a function that sets optional data for a [discord.Activity].
type ActivityOpt func(activity *discord.Activity)

// WithActivityState sets the [discord.Activity.State].
func WithActivityState(state string) ActivityOpt {
	return func(activity *discord.Activity) {
		activity.State = &state
	}
}

// MessageDataVoiceStateUpdate is sent when a client wants to join, move, or disconnect from a voice channel.
//
// See: https://discord.com/developers/docs/events/gateway-events#update-voice-state
type MessageDataVoiceStateUpdate struct {
	// GuildID is the ID of the guild.
	GuildID snowflake.ID `json:"guild_id"`
	// ChannelID is the ID of the voice channel the client wants to join (nil if disconnecting).
	ChannelID *snowflake.ID `json:"channel_id"`
	// SelfMute is whether the client is muted.
	SelfMute bool `json:"self_mute"`
	// SelfDeaf is whether the client is deafened.
	SelfDeaf bool `json:"self_deaf"`
}

func (MessageDataVoiceStateUpdate) messageData() {}

// MessageDataResume is used to replay missed events when a disconnected client resumes. This is automatically
// handled by the library and should rarely be used.
//
// See: https://discord.com/developers/docs/events/gateway-events#resume
type MessageDataResume struct {
	// Token is the session token.
	Token string `json:"token"`
	// SessionID is the session ID.
	SessionID string `json:"session_id"`
	// Seq is the last sequence number received.
	Seq int `json:"seq"`
}

func (MessageDataResume) messageData() {}

// MessageDataReconnect is sent when a client should reconnect to the gateway (and resume their existing session, if
// they have one). A few seconds after it is sent, the connection may be closed by the server.
//
// See: https://discord.com/developers/docs/events/gateway-events#reconnect
type MessageDataReconnect struct{}

func (MessageDataReconnect) messageData() {}

// MessageDataRequestGuildMembers is used to request all members for a guild or a list of guilds. The server will send
// Guild Members Chunk events ([EventGuildMembersChunk]) in response with up to 1000 members per chunk until all members that match the request
// have been sent. It is recommended you have a strict member caching policy when using this.
//
// See: https://discord.com/developers/docs/events/gateway-events#request-guild-members
type MessageDataRequestGuildMembers struct {
	// GuildID is the ID of the guild to get members for.
	GuildID snowflake.ID `json:"guild_id"`
	// Query is the string that username starts with, or an empty string to return all members.
	// One of Query or UserIDs is required.
	Query *string `json:"query,omitzero"`
	// Limit is the maximum number of members to send matching the Query; a limit of 0 can be used with an empty
	// string Query to return all members. Required when specifying Query.
	Limit *int `json:"limit,omitzero"`
	// Presences is used to specify if we want the presences of the matched members.
	Presences bool `json:"presences,omitzero"`
	// UserIDs is used to specify which users you wish to fetch. One of Query or UserIDs is required.
	UserIDs []snowflake.ID `json:"user_ids,omitempty"`
	// Nonce is used to identify the Guild Members Chunk response ([EventGuildMembersChunk]). It can only be up to 32 bytes.
	Nonce string `json:"nonce,omitzero"`
}

func (MessageDataRequestGuildMembers) messageData() {}

// MessageDataInvalidSession is sent to indicate that the gateway could not initialize or resume a session, or has
// invalidated an active session. Its value indicates whether the session may be resumable.
//
// See: https://discord.com/developers/docs/events/gateway-events#invalid-session
type MessageDataInvalidSession bool

func (MessageDataInvalidSession) messageData() {}

// MessageDataHello is sent on connection to the websocket and defines the heartbeat interval that an app should
// heartbeat to.
//
// See: https://discord.com/developers/docs/events/gateway-events#hello
type MessageDataHello struct {
	// HeartbeatInterval is the interval (in milliseconds) an app should heartbeat with.
	HeartbeatInterval int `json:"heartbeat_interval"`
}

func (MessageDataHello) messageData() {}

// MessageDataHeartbeatACK is sent in response to receiving a heartbeat to acknowledge that it has been received.
//
// See: https://discord.com/developers/docs/events/gateway#heartbeat-interval
type MessageDataHeartbeatACK struct{}

func (MessageDataHeartbeatACK) messageData() {}

// MessageDataRequestSoundboardSounds is used to request soundboard sounds for a list of guilds. The server will send
// Soundboard Sounds events ([EventSoundboardSounds]) for each guild in response.
//
// See: https://discord.com/developers/docs/events/gateway-events#request-soundboard-sounds
type MessageDataRequestSoundboardSounds struct {
	// GuildIDs are the IDs of the guilds to get soundboard sounds for.
	GuildIDs []snowflake.ID `json:"guild_ids"`
}

func (MessageDataRequestSoundboardSounds) messageData() {}

// MessageDataRequestChannelInfo requests ephemeral channel data for channels in a guild (opcode 43).
// The server will send an [EventChannelInfo] event in response.
//
// See: https://discord.com/developers/docs/events/gateway-events#request-channel-info
type MessageDataRequestChannelInfo struct {
	// GuildID is the guild id to request channel info for.
	GuildID snowflake.ID `json:"guild_id"`
	// Fields are the fields to request. The current available fields are "status" and "voice_start_time".
	Fields []string `json:"fields"`
}

func (MessageDataRequestChannelInfo) messageData() {}

// rawDString returns raw d for error messages, or "missing d" if there is none.
func rawDString(rawD jsontext.Value) string {
	if len(rawD) == 0 {
		return "missing d"
	}
	return string(rawD)
}
