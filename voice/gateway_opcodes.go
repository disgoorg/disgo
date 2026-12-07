package voice

// Opcode is a voice gateway opcode, which denotes the payload type of a voice gateway message.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#voice-voice-opcodes
type Opcode int

const (
	// OpcodeIdentify begins a voice websocket connection.
	OpcodeIdentify Opcode = iota
	// OpcodeSelectProtocol selects the voice protocol.
	OpcodeSelectProtocol
	// OpcodeReady completes the websocket handshake.
	OpcodeReady
	// OpcodeHeartbeat keeps the websocket connection alive.
	OpcodeHeartbeat
	// OpcodeSessionDescription describes the session.
	OpcodeSessionDescription
	// OpcodeSpeaking indicates which users are speaking.
	OpcodeSpeaking
	// OpcodeHeartbeatACK is sent to acknowledge a received client heartbeat.
	OpcodeHeartbeatACK
	// OpcodeResume resumes a connection.
	OpcodeResume
	// OpcodeHello contains the time to wait between sending heartbeats in milliseconds.
	OpcodeHello
	// OpcodeResumed acknowledges a successful session resume.
	OpcodeResumed
	_
	// OpcodeClientsConnect is sent when one or more clients have connected to the voice channel.
	OpcodeClientsConnect
	_
	// OpcodeClientDisconnect is sent when a client has disconnected from the voice channel.
	OpcodeClientDisconnect
	// OpcodeGuildSync is not documented by Discord.
	OpcodeGuildSync
	_
	_
	_
	_
	_
	_
	// OpcodeDavePrepareTransition is sent when a downgrade from the DAVE protocol is upcoming.
	OpcodeDavePrepareTransition
	// OpcodeDaveExecuteTransition executes a previously announced protocol transition.
	OpcodeDaveExecuteTransition
	// OpcodeDaveTransitionReady acknowledges readiness for a previously announced transition.
	OpcodeDaveTransitionReady
	// OpcodeDavePrepareEpoch is sent when a DAVE protocol version or group change is upcoming.
	OpcodeDavePrepareEpoch
	// OpcodeDaveMLSExternalSenderPackage contains the credential and public key for the MLS external sender.
	OpcodeDaveMLSExternalSenderPackage
	// OpcodeDaveMLSKeyPackage contains the MLS Key Package for a pending group member.
	OpcodeDaveMLSKeyPackage
	// OpcodeDaveMLSProposals contains MLS Proposals to be appended or revoked.
	OpcodeDaveMLSProposals
	// OpcodeDaveMLSCommitWelcome contains an MLS Commit with optional MLS Welcome messages.
	OpcodeDaveMLSCommitWelcome
	// OpcodeDaveMLSPrepareCommitTransition (DAVE MLS Announce Commit Transition) contains an MLS Commit to be processed for an upcoming transition.
	OpcodeDaveMLSPrepareCommitTransition
	// OpcodeDaveMLSWelcome contains an MLS Welcome to the group for an upcoming transition.
	OpcodeDaveMLSWelcome
	// OpcodeDaveMLSInvalidCommitWelcome flags an invalid commit or welcome and requests a re-add.
	OpcodeDaveMLSInvalidCommitWelcome
)

// IsBinary reports whether messages with this [Opcode] are sent as binary websocket messages instead of JSON text.
//
// See: https://discord.com/developers/docs/topics/voice-connections#binary-websocket-messages
func (o Opcode) IsBinary() bool {
	switch o {
	case OpcodeDavePrepareTransition,
		OpcodeDaveMLSKeyPackage,
		OpcodeDaveMLSProposals,
		OpcodeDaveMLSCommitWelcome,
		OpcodeDaveMLSPrepareCommitTransition,
		OpcodeDaveMLSWelcome:
		return true
	default:
		return false
	}
}

// GatewayCloseEventCode is a voice gateway close event code together with disgo's information on how to handle it.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#voice-voice-close-event-codes
type GatewayCloseEventCode struct {
	// Code is the numeric close code.
	Code int
	// Description is Discord's short description of the close code.
	Description string
	// Explanation is Discord's explanation of the close code.
	Explanation string
	// Reconnect indicates whether we should reconnect to the voice [Gateway] with the same session id, endpoint, token & channel id.
	Reconnect bool
	// NewConnection indicates whether we should start a new connection when the error is received.
	NewConnection bool
}

var (
	// GatewayCloseEventCodeHeartbeatTimeout is sent when we did not heartbeat in time. This code is not documented by Discord.
	GatewayCloseEventCodeHeartbeatTimeout = GatewayCloseEventCode{
		Code:          1000,
		Description:   "Heartbeat timeout",
		Explanation:   "We did not heartbeat in time.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeUnknownError is sent when something unknown went wrong.
	GatewayCloseEventCodeUnknownError = GatewayCloseEventCode{
		Code:          4000,
		Description:   "Unknown error",
		Explanation:   "We're not sure what went wrong. Try reconnecting?",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeUnknownOpcode is sent when you sent an invalid opcode.
	GatewayCloseEventCodeUnknownOpcode = GatewayCloseEventCode{
		Code:          4001,
		Description:   "Unknown opcode",
		Explanation:   "You sent an invalid opcode.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeFailedDecode is sent when you sent an invalid payload in your identify to the [Gateway].
	GatewayCloseEventCodeFailedDecode = GatewayCloseEventCode{
		Code:          4002,
		Description:   "Failed to decode payload",
		Explanation:   "You sent a invalid payload in your identifying to the Gateway.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeNotAuthenticated is sent when you sent a payload before identifying with the [Gateway].
	GatewayCloseEventCodeNotAuthenticated = GatewayCloseEventCode{
		Code:          4003,
		Description:   "Not authenticated",
		Explanation:   "You sent a payload before identifying with the Gateway.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeAuthenticationFailed is sent when the token you sent in your identify payload is incorrect.
	GatewayCloseEventCodeAuthenticationFailed = GatewayCloseEventCode{
		Code:          4004,
		Description:   "Authentication failed",
		Explanation:   "The token you sent in your identify payload is incorrect.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeAlreadyAuthenticated is sent when you sent more than one identify payload.
	GatewayCloseEventCodeAlreadyAuthenticated = GatewayCloseEventCode{
		Code:          4005,
		Description:   "Already authenticated",
		Explanation:   "You sent more than one identify payload. Stahp.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeSessionNoLongerValid is sent when your session is no longer valid.
	GatewayCloseEventCodeSessionNoLongerValid = GatewayCloseEventCode{
		Code:          4006,
		Description:   "Session no longer valid",
		Explanation:   "Your session is no longer valid.",
		Reconnect:     false,
		NewConnection: true,
	}

	// GatewayCloseEventCodeSessionTimeout is sent when your session has timed out.
	GatewayCloseEventCodeSessionTimeout = GatewayCloseEventCode{
		Code:          4009,
		Description:   "Session timeout",
		Explanation:   "Your session has timed out.",
		Reconnect:     false,
		NewConnection: true,
	}

	// GatewayCloseEventCodeServerNotFound is sent when Discord can't find the server you're trying to connect to.
	GatewayCloseEventCodeServerNotFound = GatewayCloseEventCode{
		Code:          4011,
		Description:   "Server not found",
		Explanation:   "We can't find the server you're trying to connect to.",
		Reconnect:     false,
		NewConnection: true,
	}

	// GatewayCloseEventCodeUnknownProtocol is sent when Discord didn't recognize the protocol you sent.
	GatewayCloseEventCodeUnknownProtocol = GatewayCloseEventCode{
		Code:          4012,
		Description:   "Unknown protocol",
		Explanation:   "We didn't recognize the protocol you sent.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeDisconnected is sent when an individual client was disconnected (you were kicked, the main gateway session was dropped, etc.). Should not reconnect.
	GatewayCloseEventCodeDisconnected = GatewayCloseEventCode{
		Code:          4014,
		Description:   "Disconnected",
		Explanation:   "Disconnect individual client (you were kicked, the main gateway session was dropped, etc.). Should not reconnect.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeVoiceServerCrash is sent when the voice server crashed. Try resuming.
	GatewayCloseEventCodeVoiceServerCrash = GatewayCloseEventCode{
		Code:          4015,
		Description:   "Voice server crashed",
		Explanation:   "The server crashed. Our bad! Try resuming.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeUnknownEncryptionMode is sent when Discord didn't recognize your [EncryptionMode].
	GatewayCloseEventCodeUnknownEncryptionMode = GatewayCloseEventCode{
		Code:          4016,
		Description:   "Unknown encryption mode",
		Explanation:   "We didn't recognize your encryption.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeEndtoEndEncryptionDAVEProtocolRequired is sent when the channel requires a client supporting E2EE via the DAVE Protocol.
	GatewayCloseEventCodeEndtoEndEncryptionDAVEProtocolRequired = GatewayCloseEventCode{
		Code:          4017,
		Description:   "E2EE/DAVE protocol required",
		Explanation:   "This channel requires a client supporting E2EE via the DAVE Protocol.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeBadRequest is sent when you sent a malformed request.
	GatewayCloseEventCodeBadRequest = GatewayCloseEventCode{
		Code:          4020,
		Description:   "Bad request",
		Explanation:   "You sent a malformed request.",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodeRateLimited is sent when you were disconnected due to rate limit exceeded. Should not reconnect.
	GatewayCloseEventCodeRateLimited = GatewayCloseEventCode{
		Code:          4021,
		Description:   "Disconnected: Rate Limited",
		Explanation:   "Disconnect due to rate limit exceeded. Should not reconnect.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeCallTerminated is sent when all clients were disconnected due to the call being terminated (channel deleted, voice server changed, etc.). Should not reconnect.
	GatewayCloseEventCodeCallTerminated = GatewayCloseEventCode{
		Code:          4022,
		Description:   "Disconnected: Call Terminated",
		Explanation:   "Disconnect all clients due to call terminated (channel deleted, voice server changed, etc.). Should not reconnect.",
		Reconnect:     false,
		NewConnection: false,
	}

	// GatewayCloseEventCodeUnknown is returned by [GatewayCloseEventCodeByCode] for close codes unknown to disgo.
	GatewayCloseEventCodeUnknown = GatewayCloseEventCode{
		Code:          0,
		Description:   "Unknown",
		Explanation:   "Unknown Voice Close Event Code",
		Reconnect:     true,
		NewConnection: true,
	}

	// GatewayCloseEventCodes maps all known close codes to their [GatewayCloseEventCode].
	GatewayCloseEventCodes = map[int]GatewayCloseEventCode{
		GatewayCloseEventCodeHeartbeatTimeout.Code:                       GatewayCloseEventCodeHeartbeatTimeout,
		GatewayCloseEventCodeUnknownError.Code:                           GatewayCloseEventCodeUnknownError,
		GatewayCloseEventCodeUnknownOpcode.Code:                          GatewayCloseEventCodeUnknownOpcode,
		GatewayCloseEventCodeFailedDecode.Code:                           GatewayCloseEventCodeFailedDecode,
		GatewayCloseEventCodeNotAuthenticated.Code:                       GatewayCloseEventCodeNotAuthenticated,
		GatewayCloseEventCodeAuthenticationFailed.Code:                   GatewayCloseEventCodeAuthenticationFailed,
		GatewayCloseEventCodeAlreadyAuthenticated.Code:                   GatewayCloseEventCodeAlreadyAuthenticated,
		GatewayCloseEventCodeSessionNoLongerValid.Code:                   GatewayCloseEventCodeSessionNoLongerValid,
		GatewayCloseEventCodeSessionTimeout.Code:                         GatewayCloseEventCodeSessionTimeout,
		GatewayCloseEventCodeServerNotFound.Code:                         GatewayCloseEventCodeServerNotFound,
		GatewayCloseEventCodeUnknownProtocol.Code:                        GatewayCloseEventCodeUnknownProtocol,
		GatewayCloseEventCodeDisconnected.Code:                           GatewayCloseEventCodeDisconnected,
		GatewayCloseEventCodeVoiceServerCrash.Code:                       GatewayCloseEventCodeVoiceServerCrash,
		GatewayCloseEventCodeUnknownEncryptionMode.Code:                  GatewayCloseEventCodeUnknownEncryptionMode,
		GatewayCloseEventCodeEndtoEndEncryptionDAVEProtocolRequired.Code: GatewayCloseEventCodeEndtoEndEncryptionDAVEProtocolRequired,
		GatewayCloseEventCodeBadRequest.Code:                             GatewayCloseEventCodeBadRequest,
		GatewayCloseEventCodeRateLimited.Code:                            GatewayCloseEventCodeRateLimited,
		GatewayCloseEventCodeCallTerminated.Code:                         GatewayCloseEventCodeCallTerminated,
	}
)

// GatewayCloseEventCodeByCode returns the [GatewayCloseEventCode] for the given close code or [GatewayCloseEventCodeUnknown] if it is not known.
func GatewayCloseEventCodeByCode(code int) GatewayCloseEventCode {
	closeCode, ok := GatewayCloseEventCodes[code]
	if !ok {
		return GatewayCloseEventCodeUnknown
	}
	return closeCode
}
