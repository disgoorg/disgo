package voice

import (
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// GatewayMessage represents a voice gateway message.
//
// See: https://discord.com/developers/docs/topics/voice-connections
type GatewayMessage struct {
	// Op is the [Opcode] of the message.
	Op Opcode `json:"op"`
	// D is the parsed [GatewayMessageData] of the message.
	D GatewayMessageData `json:"d,omitzero"`
	// RawD is the raw JSON data of the message. It is populated when unmarshalling with [GatewayMessage.UnmarshalJSONFrom],
	// the voice [Gateway] decodes the data directly and leaves it empty.
	RawD jsontext.Value `json:"-"`
	// Seq is the sequence number of the message, used for buffered resumes.
	Seq int `json:"seq,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [GatewayMessage] from JSON.
func (m *GatewayMessage) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return m.unmarshalFrom(dec, true)
}

// unmarshalFrom unmarshals the message from dec.
// If op comes before d, d is decoded straight from dec into its [GatewayMessageData] type, unless keepRawD is set.
// RawD is only populated if keepRawD is set.
func (m *GatewayMessage) unmarshalFrom(dec *jsontext.Decoder, keepRawD bool) error {
	var (
		op          Opcode
		seq         int
		haveOp      bool
		rawD        jsontext.Value
		messageData GatewayMessageData
		decoded     bool
	)
	err := jsonhelper.ReadObject(dec, func(name string) error {
		switch name {
		case "op":
			haveOp = true
			return json.UnmarshalDecode(dec, &op)
		case "seq":
			return json.UnmarshalDecode(dec, &seq)
		case "d":
			if !keepRawD && haveOp {
				decoded = true
				var err error
				if messageData, err = unmarshalGatewayMessageData(op, jsonhelper.DecodeFrom(dec)); err != nil {
					return fmt.Errorf("failed to unmarshal voice gateway message data: op %d: %w", op, err)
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
		if messageData, err = unmarshalGatewayMessageData(op, jsonhelper.DecodeBytes(rawD)); err != nil {
			return fmt.Errorf("failed to unmarshal voice gateway message data: %s: %w", rawDString(rawD), err)
		}
	}
	m.Op = op
	m.D = messageData
	if keepRawD {
		m.RawD = rawD
	}
	m.Seq = seq
	return nil
}

// unmarshalGatewayMessageData decodes the d of a message into the [GatewayMessageData] type matching op.
func unmarshalGatewayMessageData(op Opcode, decode jsonhelper.DecodeFunc) (GatewayMessageData, error) {
	var (
		messageData GatewayMessageData
		err         error
	)

	switch op {
	case OpcodeIdentify:
		var d GatewayMessageDataIdentify
		err = decode(&d)
		messageData = d

	case OpcodeSelectProtocol:
		var d GatewayMessageDataSelectProtocol
		err = decode(&d)
		messageData = d

	case OpcodeReady:
		var d GatewayMessageDataReady
		err = decode(&d)
		messageData = d

	case OpcodeHeartbeat:
		var d GatewayMessageDataHeartbeat
		err = decode(&d)
		messageData = d

	case OpcodeSessionDescription:
		var d GatewayMessageDataSessionDescription
		err = decode(&d)
		messageData = d

	case OpcodeSpeaking:
		var d GatewayMessageDataSpeaking
		err = decode(&d)
		messageData = d

	case OpcodeHeartbeatACK:
		var d GatewayMessageDataHeartbeatACK
		err = decode(&d)
		messageData = d

	case OpcodeResume:
		var d GatewayMessageDataResume
		err = decode(&d)
		messageData = d

	case OpcodeHello:
		var d GatewayMessageDataHello
		err = decode(&d)
		messageData = d

	case OpcodeResumed:
		err = decode(nil)
		messageData = GatewayMessageDataResumed{}

	case OpcodeClientsConnect:
		var d GatewayMessageDataClientsConnect
		err = decode(&d)
		messageData = d

	case OpcodeClientDisconnect:
		var d GatewayMessageDataClientDisconnect
		err = decode(&d)
		messageData = d

	case OpcodeGuildSync:
		err = decode(nil)
		messageData = GatewayMessageDataGuildSync{}

	case OpcodeDavePrepareTransition:
		var d GatewayMessageDataDaveProtocolPrepareTransition
		err = decode(&d)
		messageData = d

	case OpcodeDaveExecuteTransition:
		var d GatewayMessageDataDaveProtocolExecuteTransition
		err = decode(&d)
		messageData = d

	case OpcodeDavePrepareEpoch:
		var d GatewayMessageDataDaveProtocolPrepareEpoch
		err = decode(&d)
		messageData = d

	default:
		var d GatewayMessageDataUnknown
		err = decode(&d)
		messageData = d
	}
	return messageData, err
}

// UnmarshalBinary reads a binary voice gateway message (sequence number, opcode and payload) from r.
//
// See: https://discord.com/developers/docs/topics/voice-connections#binary-websocket-messages
func (m *GatewayMessage) UnmarshalBinary(r io.Reader) error {
	var v struct {
		Seq uint16
		Op  uint8
	}

	if err := binary.Read(r, binary.BigEndian, &v); err != nil {
		return err
	}

	var (
		messageData GatewayMessageData
		err         error
	)

	switch Opcode(v.Op) {
	case OpcodeDaveMLSExternalSenderPackage:
		var d GatewayMessageDataDaveMLSExternalSenderPackage
		d, err = io.ReadAll(r)
		messageData = d

	case OpcodeDaveMLSProposals:
		var d GatewayMessageDataDaveMLSProposals
		d, err = io.ReadAll(r)
		messageData = d

	case OpcodeDaveMLSPrepareCommitTransition:
		var d GatewayMessageDataDaveMLSAnnounceCommitTransition
		if err = binary.Read(r, binary.BigEndian, &d.TransitionID); err != nil {
			return fmt.Errorf("failed to parse voice gateway binary message data: %w", err)
		}
		d.CommitMessage, err = io.ReadAll(r)
		messageData = d

	case OpcodeDaveMLSWelcome:
		var d GatewayMessageDataDaveMLSWelcome
		if err = binary.Read(r, binary.BigEndian, &d.TransitionID); err != nil {
			return fmt.Errorf("failed to parse voice gateway binary message data: %w", err)
		}
		d.WelcomeMessage, err = io.ReadAll(r)
		messageData = d

	default:
		var d GatewayBinaryMessageUnknown
		d, err = io.ReadAll(r)
		messageData = d
	}
	if err != nil {
		return fmt.Errorf("failed to parse voice gateway binary message data: %w", err)
	}

	m.Op = Opcode(v.Op)
	m.Seq = int(v.Seq)
	m.D = messageData
	return nil
}

// GatewayMessageData represents the data of a voice gateway message.
type GatewayMessageData interface {
	voiceGatewayMessageData()
}

// GatewayMessageDataIdentify is the data of an [OpcodeIdentify] message, used to begin a voice websocket connection.
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-websocket-connection
type GatewayMessageDataIdentify struct {
	// GuildID is the ID of the guild (server_id) to connect to.
	GuildID snowflake.ID `json:"server_id"`
	// UserID is the ID of the connecting user.
	UserID snowflake.ID `json:"user_id"`
	// SessionID is the session ID received from the gateway Voice State Update ([gateway.EventVoiceStateUpdate]).
	SessionID string `json:"session_id"`
	// Token is the voice token received from the gateway Voice Server Update ([gateway.EventVoiceServerUpdate]).
	Token string `json:"token"`
	// MaxDaveProtocolVersion is the highest DAVE protocol version supported. Sending 0 indicates no DAVE protocol support.
	MaxDaveProtocolVersion int `json:"max_dave_protocol_version"`
}

func (GatewayMessageDataIdentify) voiceGatewayMessageData() {}

// GatewayMessageDataReady is the data of an [OpcodeReady] message, which informs us of the SSRC, UDP IP/port, and supported encryption modes the voice server expects.
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-websocket-connection
type GatewayMessageDataReady struct {
	// SSRC is the SSRC assigned to this connection.
	SSRC uint32 `json:"ssrc"`
	// IP is the IP of the UDP voice server.
	IP string `json:"ip"`
	// Port is the port of the UDP voice server.
	Port int `json:"port"`
	// Modes are the [EncryptionMode] values supported by the voice server.
	Modes []EncryptionMode `json:"modes"`
}

func (GatewayMessageDataReady) voiceGatewayMessageData() {}

// GatewayMessageDataHello is the data of an [OpcodeHello] message.
//
// See: https://discord.com/developers/docs/topics/voice-connections#heartbeating
type GatewayMessageDataHello struct {
	// HeartbeatInterval is the time to wait between sending heartbeats in milliseconds.
	HeartbeatInterval float64 `json:"heartbeat_interval"`
}

func (GatewayMessageDataHello) voiceGatewayMessageData() {}

// GatewayMessageDataResumed is the data of an [OpcodeResumed] message, signaling that the client is now resumed.
//
// See: https://discord.com/developers/docs/topics/voice-connections#resuming-voice-connection
type GatewayMessageDataResumed struct{}

func (GatewayMessageDataResumed) voiceGatewayMessageData() {}

// GatewayMessageDataGuildSync is the data of an [OpcodeGuildSync] message. It is not documented by Discord.
type GatewayMessageDataGuildSync struct{}

func (GatewayMessageDataGuildSync) voiceGatewayMessageData() {}

// GatewayMessageDataHeartbeat is the data of an [OpcodeHeartbeat] message, used to keep the websocket connection alive.
//
// See: https://discord.com/developers/docs/topics/voice-connections#heartbeating
type GatewayMessageDataHeartbeat struct {
	// T is an integer nonce. disgo sends the current unix timestamp in milliseconds.
	T int64 `json:"t"`
	// SeqAck is the sequence number of the last numbered message received from the gateway.
	SeqAck int `json:"seq_ack"`
}

func (GatewayMessageDataHeartbeat) voiceGatewayMessageData() {}

// GatewayMessageDataSessionDescription is the data of an [OpcodeSessionDescription] message.
//
// See: https://discord.com/developers/docs/topics/voice-connections#transport-encryption-modes
type GatewayMessageDataSessionDescription struct {
	// Mode is the selected transport [EncryptionMode].
	Mode EncryptionMode `json:"mode"`
	// SecretKey is the 32 byte key used for transport encryption and sending voice data.
	SecretKey []byte `json:"secret_key"`
	// DaveProtocolVersion is the initial DAVE protocol version.
	DaveProtocolVersion int `json:"dave_protocol_version"`
}

func (GatewayMessageDataSessionDescription) voiceGatewayMessageData() {}

// Protocol is the voice protocol selected via [OpcodeSelectProtocol].
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-udp-connection
type Protocol string

const (
	// ProtocolUDP is the UDP voice protocol.
	ProtocolUDP Protocol = "udp"
)

// GatewayMessageDataSelectProtocol is the data of an [OpcodeSelectProtocol] message, used to tell the voice websocket our external IP and port.
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-udp-connection
type GatewayMessageDataSelectProtocol struct {
	// Protocol is the voice [Protocol] to use.
	Protocol Protocol `json:"protocol"`
	// Data is the [GatewayMessageDataSelectProtocolData] protocol data.
	Data GatewayMessageDataSelectProtocolData `json:"data"`
}

func (GatewayMessageDataSelectProtocol) voiceGatewayMessageData() {}

// GatewayMessageDataSelectProtocolData is the data of a [GatewayMessageDataSelectProtocol].
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-udp-connection-example-select-protocol-payload
type GatewayMessageDataSelectProtocolData struct {
	// Address is our external IP address.
	Address string `json:"address"`
	// Port is our external UDP port.
	Port int `json:"port"`
	// Mode is the selected transport [EncryptionMode].
	Mode EncryptionMode `json:"mode"`
}

// EncryptionMode is the transport encryption mode used for voice data.
//
// See: https://discord.com/developers/docs/topics/voice-connections#transport-encryption-modes
type EncryptionMode string

// All possible [EncryptionMode] values.
const (
	// EncryptionModeNone is no encryption. This mode is not supported by Discord.
	EncryptionModeNone EncryptionMode = ""
	// EncryptionModeAEADAES256GCMRTPSize is AEAD AES256-GCM (RTP Size), the preferred encryption mode.
	EncryptionModeAEADAES256GCMRTPSize EncryptionMode = "aead_aes256_gcm_rtpsize"
	// EncryptionModeAEADXChaCha20Poly1305RTPSize is AEAD XChaCha20 Poly1305 (RTP Size), the required encryption mode.
	EncryptionModeAEADXChaCha20Poly1305RTPSize EncryptionMode = "aead_xchacha20_poly1305_rtpsize"
)

// AllEncryptionModes is a list of all supported [EncryptionMode] values.
var AllEncryptionModes = []EncryptionMode{
	EncryptionModeAEADAES256GCMRTPSize,         // preferred
	EncryptionModeAEADXChaCha20Poly1305RTPSize, // required
}

// ChooseEncryptionMode chooses the best supported [EncryptionMode] from the given list of modes.
// It returns an error if no supported mode is found.
func ChooseEncryptionMode(modes []EncryptionMode) (EncryptionMode, error) {
	for _, preferred := range AllEncryptionModes {
		for _, mode := range modes {
			if mode == preferred {
				return mode, nil
			}
		}
	}
	return "", fmt.Errorf("no supported encryption mode found in %v", modes)
}

// GatewayMessageDataSpeaking is the data of an [OpcodeSpeaking] message, used to update the speaking mode of a client.
//
// See: https://discord.com/developers/docs/topics/voice-connections#speaking
type GatewayMessageDataSpeaking struct {
	// Speaking is the speaking mode as [SpeakingFlags].
	Speaking SpeakingFlags `json:"speaking"`
	// Delay is the speaking delay. It should be set to 0 for bots.
	Delay int `json:"delay"`
	// SSRC is the SSRC of the voice data.
	SSRC uint32 `json:"ssrc"`
	// UserID is the ID of the speaking user. It is only present in speaking payloads received for other users.
	UserID snowflake.ID `json:"user_id,omitzero"`
}

func (GatewayMessageDataSpeaking) voiceGatewayMessageData() {}

// SpeakingFlags are the speaking modes of a client, used as a bitwise mask.
//
// See: https://discord.com/developers/docs/topics/voice-connections#speaking
type SpeakingFlags int

const (
	// SpeakingFlagMicrophone is normal transmission of voice audio.
	SpeakingFlagMicrophone SpeakingFlags = 1 << iota
	// SpeakingFlagSoundshare is transmission of context audio for video, no speaking indicator.
	SpeakingFlagSoundshare
	// SpeakingFlagPriority is priority speaker, lowering audio of other speakers.
	SpeakingFlagPriority
	// SpeakingFlagNone is no speaking mode.
	SpeakingFlagNone SpeakingFlags = 0
)

// GatewayMessageDataResume is the data of an [OpcodeResume] message, used to resume a severed connection.
//
// See: https://discord.com/developers/docs/topics/voice-connections#resuming-voice-connection
type GatewayMessageDataResume struct {
	// GuildID is the ID of the guild (server_id) of the voice connection.
	GuildID snowflake.ID `json:"server_id"`
	// SessionID is the session ID of the voice connection.
	SessionID string `json:"session_id"`
	// Token is the voice token of the voice connection.
	Token string `json:"token"`
	// SeqAck is the sequence number of the last numbered message received from the gateway.
	SeqAck int `json:"seq_ack"`
}

func (GatewayMessageDataResume) voiceGatewayMessageData() {}

// GatewayMessageDataHeartbeatACK is the data of an [OpcodeHeartbeatACK] message, sent to acknowledge a received client heartbeat.
//
// See: https://discord.com/developers/docs/topics/voice-connections#heartbeating
type GatewayMessageDataHeartbeatACK struct {
	// T is the nonce of the acknowledged heartbeat.
	T int64 `json:"t"`
}

func (GatewayMessageDataHeartbeatACK) voiceGatewayMessageData() {}

// GatewayMessageDataClientsConnect is the data of an [OpcodeClientsConnect] message, sent when one or more clients have connected to the voice channel.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#voice-voice-opcodes
type GatewayMessageDataClientsConnect struct {
	// UserIDs are the IDs of the connected users.
	UserIDs []snowflake.ID `json:"user_ids"`
}

func (GatewayMessageDataClientsConnect) voiceGatewayMessageData() {}

// GatewayMessageDataClientConnect is the data of a single client connecting. It is not documented by Discord.
type GatewayMessageDataClientConnect struct {
	// UserID is the ID of the connected user.
	UserID snowflake.ID `json:"user_id"`
	// AudioCodec is the audio codec of the client.
	AudioCodec string `json:"audio_codec"`
	// VideoCodec is the video codec of the client.
	VideoCodec string `json:"video_codec"`
}

func (GatewayMessageDataClientConnect) voiceGatewayMessageData() {}

// GatewayMessageDataClientDisconnect is the data of an [OpcodeClientDisconnect] message, sent when a client has disconnected from the voice channel.
//
// See: https://discord.com/developers/docs/topics/opcodes-and-status-codes#voice-voice-opcodes
type GatewayMessageDataClientDisconnect struct {
	// UserID is the ID of the disconnected user.
	UserID snowflake.ID `json:"user_id"`
}

func (GatewayMessageDataClientDisconnect) voiceGatewayMessageData() {}

// GatewayMessageDataDaveProtocolPrepareTransition is the data of an [OpcodeDavePrepareTransition] message, announcing an upcoming downgrade from the DAVE protocol.
//
// See: https://discord.com/developers/docs/topics/voice-connections#downgrade
type GatewayMessageDataDaveProtocolPrepareTransition struct {
	// ProtocolVersion is the protocol version to transition to.
	ProtocolVersion uint16 `json:"protocol_version"`
	// TransitionID is the ID of the transition.
	TransitionID uint16 `json:"transition_id"`
}

func (GatewayMessageDataDaveProtocolPrepareTransition) voiceGatewayMessageData() {}

// GatewayMessageDataDaveProtocolExecuteTransition is the data of an [OpcodeDaveExecuteTransition] message, confirming the execution of a previously announced transition.
//
// See: https://discord.com/developers/docs/topics/voice-connections#protocol-transitions
type GatewayMessageDataDaveProtocolExecuteTransition struct {
	// TransitionID is the ID of the transition to execute.
	TransitionID uint16 `json:"transition_id"`
}

func (GatewayMessageDataDaveProtocolExecuteTransition) voiceGatewayMessageData() {}

// GatewayMessageDataDaveProtocolReadyForTransition is the data of an [OpcodeDaveTransitionReady] message, indicating that the client is ready to execute the transition.
//
// See: https://discord.com/developers/docs/topics/voice-connections#protocol-transitions
type GatewayMessageDataDaveProtocolReadyForTransition struct {
	// TransitionID is the ID of the transition the client is ready for.
	TransitionID uint16 `json:"transition_id"`
}

func (GatewayMessageDataDaveProtocolReadyForTransition) voiceGatewayMessageData() {}

// GatewayMessageDataDaveProtocolPrepareEpoch is the data of an [OpcodeDavePrepareEpoch] message, announcing a DAVE protocol version or group change.
//
// See: https://discord.com/developers/docs/topics/voice-connections#protocol-transitions
type GatewayMessageDataDaveProtocolPrepareEpoch struct {
	// ProtocolVersion is the protocol version of the upcoming epoch.
	ProtocolVersion uint16 `json:"protocol_version"`
	// Epoch is the upcoming MLS epoch. An epoch of 1 indicates that a new MLS group is being created.
	Epoch int `json:"epoch"`
}

func (GatewayMessageDataDaveProtocolPrepareEpoch) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSExternalSenderPackage is the binary data of an [OpcodeDaveMLSExternalSenderPackage] message, containing the credential and public key for the MLS external sender.
//
// See: https://discord.com/developers/docs/topics/voice-connections#external-sender
type GatewayMessageDataDaveMLSExternalSenderPackage []byte

func (GatewayMessageDataDaveMLSExternalSenderPackage) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSKeyPackage is the binary data of an [OpcodeDaveMLSKeyPackage] message, containing the MLS key package for a pending group member.
//
// See: https://discord.com/developers/docs/topics/voice-connections#key-packages
type GatewayMessageDataDaveMLSKeyPackage []byte

func (GatewayMessageDataDaveMLSKeyPackage) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSProposals is the binary data of an [OpcodeDaveMLSProposals] message, containing MLS proposals to be appended or revoked.
//
// See: https://discord.com/developers/docs/topics/voice-connections#proposals-and-commits
type GatewayMessageDataDaveMLSProposals []byte

func (GatewayMessageDataDaveMLSProposals) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSCommitWelcome is the binary data of an [OpcodeDaveMLSCommitWelcome] message, containing an MLS commit with optional MLS welcome messages.
//
// See: https://discord.com/developers/docs/topics/voice-connections#proposals-and-commits
type GatewayMessageDataDaveMLSCommitWelcome []byte

func (GatewayMessageDataDaveMLSCommitWelcome) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSAnnounceCommitTransition is the data of an [OpcodeDaveMLSPrepareCommitTransition] (DAVE MLS Announce Commit Transition) message, containing an MLS commit to be processed for an upcoming transition.
//
// See: https://discord.com/developers/docs/topics/voice-connections#mls-group-changes
type GatewayMessageDataDaveMLSAnnounceCommitTransition struct {
	// TransitionID is the ID of the transition.
	TransitionID uint16
	// CommitMessage is the binary MLS commit message.
	CommitMessage []byte
}

func (GatewayMessageDataDaveMLSAnnounceCommitTransition) voiceGatewayMessageData() {}

// GatewayMessageDataDaveMLSWelcome is the data of an [OpcodeDaveMLSWelcome] message, welcoming the client to the MLS group for an upcoming transition.
//
// See: https://discord.com/developers/docs/topics/voice-connections#welcome
type GatewayMessageDataDaveMLSWelcome struct {
	// TransitionID is the ID of the transition.
	TransitionID uint16
	// WelcomeMessage is the binary MLS welcome message.
	WelcomeMessage []byte
}

func (GatewayMessageDataDaveMLSWelcome) voiceGatewayMessageData() {}

// GatewayMessageDataDaveInvalidCommitWelcome is the data of an [OpcodeDaveMLSInvalidCommitWelcome] message, flagging an invalid commit or welcome and requesting a re-add.
//
// See: https://discord.com/developers/docs/topics/voice-connections#invalid-group
type GatewayMessageDataDaveInvalidCommitWelcome struct {
	// TransitionID is the ID of the transition with the invalid commit or welcome.
	TransitionID uint16 `json:"transition_id"`
}

func (GatewayMessageDataDaveInvalidCommitWelcome) voiceGatewayMessageData() {}

// GatewayBinaryMessageUnknown is the raw payload of a binary voice gateway message with an opcode unknown to disgo.
type GatewayBinaryMessageUnknown []byte

func (GatewayBinaryMessageUnknown) voiceGatewayMessageData() {}

// GatewayMessageDataUnknown is the raw data of a voice gateway message with an opcode unknown to disgo.
type GatewayMessageDataUnknown jsontext.Value

func (GatewayMessageDataUnknown) voiceGatewayMessageData() {}

// MarshalJSONTo marshals the raw data as-is.
func (m GatewayMessageDataUnknown) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.WriteRaw(enc, jsontext.Value(m))
}

// UnmarshalJSONFrom stores the raw data as-is.
func (m *GatewayMessageDataUnknown) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := jsonhelper.ReadRaw(dec)
	*m = GatewayMessageDataUnknown(data)
	return err
}

// rawDString returns raw d for error messages, or "missing d" if there is none.
func rawDString(rawD jsontext.Value) string {
	if len(rawD) == 0 {
		return "missing d"
	}
	return string(rawD)
}
