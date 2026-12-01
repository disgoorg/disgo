package gateway

// Opcode is a Gateway opcode, which denotes the payload type of a Gateway event.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#gateway-gateway-opcodes
type Opcode int

// Gateway opcodes.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#gateway-gateway-opcodes
const (
	// OpcodeDispatch (receive) means an event was dispatched.
	OpcodeDispatch Opcode = iota
	// OpcodeHeartbeat (send/receive) is fired periodically by the client to keep the connection alive.
	OpcodeHeartbeat
	// OpcodeIdentify (send) starts a new session during the initial handshake.
	OpcodeIdentify
	// OpcodePresenceUpdate (send) updates the client's presence.
	OpcodePresenceUpdate
	// OpcodeVoiceStateUpdate (send) is used to join/leave or move between voice channels.
	OpcodeVoiceStateUpdate
	_
	// OpcodeResume (send) resumes a previous session that was disconnected.
	OpcodeResume
	// OpcodeReconnect (receive) means you should attempt to reconnect and resume immediately.
	OpcodeReconnect
	// OpcodeRequestGuildMembers (send) requests information about offline guild members in a large guild.
	OpcodeRequestGuildMembers
	// OpcodeInvalidSession (receive) means the session has been invalidated. You should reconnect and identify/resume accordingly.
	OpcodeInvalidSession
	// OpcodeHello (receive) is sent immediately after connecting and contains the heartbeat_interval to use.
	OpcodeHello
	// OpcodeHeartbeatACK (receive) is sent in response to receiving a heartbeat to acknowledge that it has been received.
	OpcodeHeartbeatACK
	// OpcodeRequestSoundboardSounds (send) requests information about soundboard sounds in a set of guilds.
	OpcodeRequestSoundboardSounds Opcode = 31
	// OpcodeRequestChannelInfo (send) requests ephemeral channel data for channels in a guild.
	OpcodeRequestChannelInfo Opcode = 43
)

// CloseEventCode is a Gateway close event code, which tells you why your connection to the gateway was closed
// and whether you should attempt to reconnect.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#gateway-gateway-close-event-codes
type CloseEventCode struct {
	// Code is the numeric close code.
	Code int
	// Description is a short description of the close code.
	Description string
	// Explanation explains why the connection was closed.
	Explanation string
	// Reconnect is whether you should attempt to reconnect after receiving this close code.
	Reconnect bool
}

// Gateway close event codes.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#gateway-gateway-close-event-codes
var (
	// CloseEventCodeUnknownError is close code 4000 Unknown error: we're not sure what went wrong. Try reconnecting?
	CloseEventCodeUnknownError = CloseEventCode{
		Code:        4000,
		Description: "Unknown error",
		Explanation: "We're not sure what went wrong. Try reconnecting?",
		Reconnect:   true,
	}

	// CloseEventCodeUnknownOpcode is close code 4001 Unknown opcode: you sent an invalid Gateway opcode ([Opcode]) or an invalid payload for an opcode.
	CloseEventCodeUnknownOpcode = CloseEventCode{
		Code:        4001,
		Description: "Unknown opcode",
		Explanation: "You sent an invalid Gateway opcode or an invalid payload for an opcode. Don't do that!",
		Reconnect:   true,
	}

	// CloseEventCodeDecodeError is close code 4002 Decode error: you sent an invalid payload to Discord.
	CloseEventCodeDecodeError = CloseEventCode{
		Code:        4002,
		Description: "Decode error",
		Explanation: "You sent an invalid payload to Discord. Don't do that!",
		Reconnect:   true,
	}

	// CloseEventCodeNotAuthenticated is close code 4003 Not authenticated: you sent a payload prior to identifying, or this session has been invalidated.
	CloseEventCodeNotAuthenticated = CloseEventCode{
		Code:        4003,
		Description: "Not authenticated",
		Explanation: "You sent us a payload prior to identifying.",
		Reconnect:   true,
	}

	// CloseEventCodeAuthenticationFailed is close code 4004 Authentication failed: the account token sent with your identify payload is incorrect.
	CloseEventCodeAuthenticationFailed = CloseEventCode{
		Code:        4004,
		Description: "Authentication failed",
		Explanation: "The account token sent with your identify payload is incorrect.",
		Reconnect:   false,
	}

	// CloseEventCodeAlreadyAuthenticated is close code 4005 Already authenticated: you sent more than one identify payload.
	CloseEventCodeAlreadyAuthenticated = CloseEventCode{
		Code:        4005,
		Description: "Already authenticated",
		Explanation: "You sent more than one identify payload. Don't do that!",
		Reconnect:   true,
	}

	// CloseEventCodeInvalidSeq is close code 4007 Invalid seq: the sequence sent when resuming the session was invalid. Reconnect and start a new session.
	CloseEventCodeInvalidSeq = CloseEventCode{
		Code:        4007,
		Description: "Invalid seq",
		Explanation: "The sequence sent when resuming the session was invalid. Reconnect and start a new session.",
		Reconnect:   true,
	}

	// CloseEventCodeRateLimited is close code 4008 Rate limited: you're sending payloads too quickly. You will be disconnected on receiving this.
	CloseEventCodeRateLimited = CloseEventCode{
		Code:        4008,
		Description: "Rate limited.",
		Explanation: "You're sending payloads to us too quickly. Slow it down! You will be disconnected on receiving this.",
		Reconnect:   true,
	}

	// CloseEventCodeSessionTimed is close code 4009 Session timed out: your session timed out. Reconnect and start a new one.
	CloseEventCodeSessionTimed = CloseEventCode{
		Code:        4009,
		Description: "Session timed out",
		Explanation: "Your session timed out. Reconnect and start a new one.",
		Reconnect:   true,
	}

	// CloseEventCodeInvalidShard is close code 4010 Invalid shard: you sent an invalid shard when identifying.
	CloseEventCodeInvalidShard = CloseEventCode{
		Code:        4010,
		Description: "Invalid shard",
		Explanation: "You sent us an invalid shard when identifying.",
		Reconnect:   false,
	}

	// CloseEventCodeShardingRequired is close code 4011 Sharding required: the session would have handled too many guilds - you are required to shard your connection in order to connect.
	CloseEventCodeShardingRequired = CloseEventCode{
		Code:        4011,
		Description: "Sharding required",
		Explanation: "The session would have handled too many guilds - you are required to shard your connection in order to connect.",
		Reconnect:   false,
	}

	// CloseEventCodeInvalidAPIVersion is close code 4012 Invalid API version: you sent an invalid version for the gateway.
	CloseEventCodeInvalidAPIVersion = CloseEventCode{
		Code:        4012,
		Description: "Invalid API version",
		Explanation: "You sent an invalid version for the gateway.",
		Reconnect:   false,
	}

	// CloseEventCodeInvalidIntent is close code 4013 Invalid intents: you sent an invalid intent for a Gateway Intent ([Intents]). You may have incorrectly calculated the bitwise value.
	CloseEventCodeInvalidIntent = CloseEventCode{
		Code:        4013,
		Description: "Invalid intent(s)",
		Explanation: "You sent an invalid intent for a Gateway Intent. You may have incorrectly calculated the bitwise value.",
		Reconnect:   false,
	}

	// CloseEventCodeDisallowedIntent is close code 4014 Disallowed intents: you sent a disallowed intent for a Gateway Intent ([Intents]). You may have tried to specify an intent that you have not enabled or are not approved for.
	CloseEventCodeDisallowedIntent = CloseEventCode{
		Code:        4014,
		Description: "Disallowed intent(s)",
		Explanation: "You sent a disallowed intent for a Gateway Intent. You may have tried to specify an intent that you have not enabled or are not approved for.",
		Reconnect:   false,
	}

	// CloseEventCodeUnknown is a disgo fallback returned by [CloseEventCodeByCode] for close codes not known to disgo.
	CloseEventCodeUnknown = CloseEventCode{
		Code:        0,
		Description: "Unknown",
		Explanation: "Unknown Gateway Close Event Code",
		Reconnect:   true,
	}

	// CloseEventCodes maps each known close code to its [CloseEventCode].
	CloseEventCodes = map[int]CloseEventCode{
		CloseEventCodeUnknownError.Code:         CloseEventCodeUnknownError,
		CloseEventCodeUnknownOpcode.Code:        CloseEventCodeUnknownOpcode,
		CloseEventCodeDecodeError.Code:          CloseEventCodeDecodeError,
		CloseEventCodeNotAuthenticated.Code:     CloseEventCodeNotAuthenticated,
		CloseEventCodeAuthenticationFailed.Code: CloseEventCodeAuthenticationFailed,
		CloseEventCodeAlreadyAuthenticated.Code: CloseEventCodeAlreadyAuthenticated,
		CloseEventCodeInvalidSeq.Code:           CloseEventCodeInvalidSeq,
		CloseEventCodeRateLimited.Code:          CloseEventCodeRateLimited,
		CloseEventCodeSessionTimed.Code:         CloseEventCodeSessionTimed,
		CloseEventCodeInvalidShard.Code:         CloseEventCodeInvalidShard,
		CloseEventCodeShardingRequired.Code:     CloseEventCodeShardingRequired,
		CloseEventCodeInvalidAPIVersion.Code:    CloseEventCodeInvalidAPIVersion,
		CloseEventCodeInvalidIntent.Code:        CloseEventCodeInvalidIntent,
		CloseEventCodeDisallowedIntent.Code:     CloseEventCodeDisallowedIntent,
	}
)

// CloseEventCodeByCode returns the [CloseEventCode] for the given code, or [CloseEventCodeUnknown] if the code is not known.
func CloseEventCodeByCode(code int) CloseEventCode {
	closeCode, ok := CloseEventCodes[code]
	if !ok {
		return CloseEventCodeUnknown
	}
	return closeCode
}
