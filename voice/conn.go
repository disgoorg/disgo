package voice

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/godave"
	"github.com/disgoorg/snowflake/v2"
	"github.com/gorilla/websocket"

	botgateway "github.com/disgoorg/disgo/gateway"
)

type (
	// ConnCreateFunc is a function that creates a new [Conn].
	ConnCreateFunc func(guildID snowflake.ID, userID snowflake.ID, voiceStateUpdateFunc StateUpdateFunc, removeConnFunc func(), opts ...ConnConfigOpt) Conn

	// Conn is a complete voice connection to Discord. It holds the [Gateway] and [UDPConn] and combines them.
	//
	// See: https://discord.com/developers/docs/topics/voice-connections
	Conn interface {
		// Gateway returns the voice [Gateway] used by the voice [Conn].
		Gateway() Gateway

		// UDP returns the voice [UDPConn] used by the voice [Conn].
		UDP() UDPConn

		// DAVE returns the DAVE (end-to-end encryption) [godave.Session] used by the voice [Conn].
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#end-to-end-encryption-dave-protocol
		DAVE() godave.Session

		// ChannelID returns the ID of the voice channel the voice [Conn] is connected to or nil if it is not connected.
		ChannelID() *snowflake.ID

		// GuildID returns the ID of the guild the voice [Conn] is connected to.
		GuildID() snowflake.ID

		// UserIDBySSRC returns the ID of the user for the given SSRC.
		UserIDBySSRC(ssrc uint32) snowflake.ID

		// SetSpeaking sends an [OpcodeSpeaking] message with the given [SpeakingFlags] to the voice [Gateway].
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#speaking
		SetSpeaking(ctx context.Context, flags SpeakingFlags) error

		// SetOpusFrameProvider lets you inject your own [OpusFrameProvider].
		SetOpusFrameProvider(handler OpusFrameProvider)

		// SetOpusFrameReceiver lets you inject your own [OpusFrameReceiver].
		SetOpusFrameReceiver(handler OpusFrameReceiver)

		// Open opens the voice [Conn]. It sends a voice state update ([gateway.MessageDataVoiceStateUpdate]) to the main gateway and waits until the voice connection is established or ctx is done.
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#connecting-to-voice
		Open(ctx context.Context, channelID snowflake.ID, selfMute bool, selfDeaf bool) error

		// Close closes the voice [Conn]. It closes the [UDPConn] and the voice [Gateway] and leaves the voice channel.
		Close(ctx context.Context)

		// HandleVoiceStateUpdate provides the [gateway.EventVoiceStateUpdate] to the voice [Conn], which is needed to connect to the voice [Gateway].
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#retrieving-voice-server-information
		HandleVoiceStateUpdate(update botgateway.EventVoiceStateUpdate)

		// HandleVoiceServerUpdate provides the [gateway.EventVoiceServerUpdate] to the voice [Conn], which is needed to connect to the voice [Gateway].
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#retrieving-voice-server-information
		HandleVoiceServerUpdate(update botgateway.EventVoiceServerUpdate)
	}
)

const voiceReconnectTimeout = 30 * time.Second

// NewConn returns a new default voice [Conn].
func NewConn(guildID snowflake.ID, userID snowflake.ID, voiceStateUpdateFunc StateUpdateFunc, removeConnFunc func(), opts ...ConnConfigOpt) Conn {
	cfg := defaultConnConfig()
	cfg.apply(opts)

	conn := &connImpl{
		config:               cfg,
		voiceStateUpdateFunc: voiceStateUpdateFunc,
		removeConnFunc:       removeConnFunc,
		state: State{
			GuildID: guildID,
			UserID:  userID,
		},
		ssrcs: map[uint32]snowflake.ID{},
	}

	daveSession := cfg.DaveSessionCreate(cfg.DaveSessionLogger, godave.UserID(userID.String()), conn)
	conn.dave = daveSession
	conn.gateway = cfg.GatewayCreateFunc(daveSession, conn.handleMessage, conn.handleGatewayClose, append([]GatewayConfigOpt{WithGatewayLogger(cfg.Logger)}, cfg.GatewayConfigOpts...)...)
	conn.udp = cfg.UDPConnCreateFunc(daveSession, conn.UserIDBySSRC, append([]UDPConnConfigOpt{WithUDPConnLogger(cfg.Logger), withUDPConnCanSendFunc(conn.canSend)}, cfg.UDPConnConfigOpts...)...)

	return conn
}

type connImpl struct {
	config               connConfig
	voiceStateUpdateFunc StateUpdateFunc
	removeConnFunc       func()

	state   State
	stateMu sync.Mutex

	gateway Gateway
	udp     UDPConn
	dave    godave.Session

	audioSender   AudioSender
	audioReceiver AudioReceiver

	openedFunc context.CancelFunc

	// Discord completes a voice handshake with one event from each gateway.
	// Only open after receiving a fresh pair so old state is never reused.
	voiceStateReceived  bool
	voiceServerReceived bool
	// disconnected is set when Discord ended the voice connection (4014/4022), until the conn reconnects or is closed.
	// If the channel's voice server changes (e.g. its region), only a voice server update follows, so that update alone reconnects.
	disconnected bool

	// speakingFlags are the flags last set with SetSpeaking, they are sent again on every new voice gateway connection.
	speakingFlags SpeakingFlags
	speakingSet   bool

	ssrcs   map[uint32]snowflake.ID
	ssrcsMu sync.Mutex
}

func (c *connImpl) SendMLSKeyPackage(mlsKeyPackage []byte) error {
	return c.gateway.Send(context.Background(), OpcodeDaveMLSKeyPackage, GatewayMessageDataDaveMLSKeyPackage(mlsKeyPackage))
}

func (c *connImpl) SendMLSCommitWelcome(mlsCommitWelcome []byte) error {
	return c.gateway.Send(context.Background(), OpcodeDaveMLSCommitWelcome, GatewayMessageDataDaveMLSCommitWelcome(mlsCommitWelcome))
}

func (c *connImpl) SendReadyForTransition(transitionID uint16) error {
	return c.gateway.Send(context.Background(), OpcodeDaveTransitionReady, GatewayMessageDataDaveProtocolReadyForTransition{TransitionID: transitionID})
}

func (c *connImpl) SendInvalidCommitWelcome(transitionID uint16) error {
	return c.gateway.Send(context.Background(), OpcodeDaveMLSInvalidCommitWelcome, GatewayMessageDataDaveInvalidCommitWelcome{TransitionID: transitionID})
}

func (c *connImpl) ChannelID() *snowflake.ID {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.state.ChannelID == 0 {
		return nil
	}
	channelID := c.state.ChannelID
	return &channelID
}

func (c *connImpl) GuildID() snowflake.ID {
	return c.state.GuildID
}

func (c *connImpl) UserIDBySSRC(ssrc uint32) snowflake.ID {
	c.ssrcsMu.Lock()
	defer c.ssrcsMu.Unlock()
	return c.ssrcs[ssrc]
}

func (c *connImpl) Gateway() Gateway {
	return c.gateway
}

func (c *connImpl) SetSpeaking(ctx context.Context, flags SpeakingFlags) error {
	c.stateMu.Lock()
	c.speakingFlags = flags
	c.speakingSet = true
	c.stateMu.Unlock()

	return c.gateway.Send(ctx, OpcodeSpeaking, GatewayMessageDataSpeaking{
		SSRC:     c.Gateway().SSRC(),
		Speaking: flags,
	})
}

// canSend reports whether audio can be sent without leaking it unencrypted, see [canSendAudio].
func (c *connImpl) canSend() bool {
	return canSendAudio(c.gateway, c.dave)
}

// canSendAudio reports whether audio can be sent without leaking it unencrypted:
// either the channel doesn't use end-to-end encryption (DAVE protocol version 0) or the DAVE session is ready.
// It's false until the session description of the current connection arrived, as the DAVE session and the transport key
// may still be from the previous connection, and while the DAVE handshake is running, e.g. right after joining or moving channels.
func canSendAudio(gateway Gateway, dave godave.Session) bool {
	switch gateway.DaveProtocolVersion() {
	case -1:
		return false
	case 0:
		return true
	default:
		return dave.Ready()
	}
}

func (c *connImpl) UDP() UDPConn {
	return c.udp
}

func (c *connImpl) DAVE() godave.Session {
	return c.dave
}

func (c *connImpl) SetOpusFrameProvider(provider OpusFrameProvider) {
	if c.audioSender != nil {
		c.audioSender.Close()
	}
	c.audioSender = c.config.AudioSenderCreateFunc(c.config.Logger, provider, c)
	c.audioSender.Open()
}

func (c *connImpl) SetOpusFrameReceiver(handler OpusFrameReceiver) {
	if c.audioReceiver != nil {
		c.audioReceiver.Close()
	}
	c.audioReceiver = c.config.AudioReceiverCreateFunc(c.config.Logger, handler, c)
	c.audioReceiver.Open()
}

func (c *connImpl) HandleVoiceStateUpdate(update botgateway.EventVoiceStateUpdate) {
	if update.GuildID != c.state.GuildID || update.UserID != c.state.UserID {
		return
	}

	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if update.ChannelID == nil {
		// The conn has not joined a channel yet, so this is the leave of a previous conn of the same guild,
		// which can arrive after the new conn was created.
		if c.state.ChannelID == 0 {
			return
		}
		c.state.ChannelID = 0
		c.resetVoiceEventsLocked()
		c.closeAudioLocked()
		_ = c.udp.Close()
		c.gateway.Close()
		_ = c.dave.Close()
		c.removeConnFunc()
	} else {
		c.state.ChannelID = *update.ChannelID
		c.voiceStateReceived = true
	}
	c.state.SessionID = update.SessionID
	c.state.SelfMute = update.SelfMute
	c.state.SelfDeaf = update.SelfDeaf

	c.tryOpenGateway()
}

func (c *connImpl) HandleVoiceServerUpdate(update botgateway.EventVoiceServerUpdate) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if update.GuildID != c.state.GuildID || update.Endpoint == nil {
		return
	}

	c.state.Token = update.Token
	c.state.Endpoint = *update.Endpoint
	c.voiceServerReceived = true
	if c.disconnected && c.state.ChannelID != 0 {
		// The voice server changed while the bot stayed in its channel: no voice state update comes, the current one is still valid.
		c.voiceStateReceived = true
	}
	c.tryOpenGateway()
}

func (c *connImpl) tryOpenGateway() {
	if c.state.SessionID == "" || c.state.Token == "" || c.state.Endpoint == "" || c.state.ChannelID == 0 {
		return
	}
	if !c.voiceStateReceived || !c.voiceServerReceived {
		return
	}
	state := c.state
	c.resetVoiceEventsLocked()
	go func() {
		// When the bot is moved to another channel, Discord hands out a new voice server while the old voice gateway is still open.
		// Close the old connection first, so we can connect to the new one.
		if status := c.gateway.Status(); status != StatusUnconnected && status != StatusDisconnected {
			c.config.Logger.Debug("closing old voice gateway connection to connect to the new voice server")
			c.gateway.Close()
			_ = c.udp.Close()
		}

		ctx, cancel := context.WithTimeout(context.Background(), voiceReconnectTimeout)
		defer cancel()
		if err := c.gateway.Open(ctx, state); err != nil {
			// Discord can end the call again while still connecting, e.g. when the region is changed twice.
			var closeError *websocket.CloseError
			if errors.As(err, &closeError) && (closeError.Code == GatewayCloseEventCodeDisconnected.Code || closeError.Code == GatewayCloseEventCodeCallTerminated.Code) {
				c.handleDisconnected()
				return
			}
			c.config.Logger.Error("error opening voice gateway", slog.Any("err", err))
		}
	}()
}

func (c *connImpl) handleMessage(gateway Gateway, op Opcode, sequenceNumber int, data GatewayMessageData) {
	switch d := data.(type) {
	case GatewayMessageDataReady:
		// a new connection assigns new SSRCs, so the ones from the previous connection (e.g. the previous channel) are stale
		c.ssrcsMu.Lock()
		clear(c.ssrcs)
		c.ssrcsMu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ourAddress, ourPort, err := c.udp.Open(ctx, d.IP, d.Port, d.SSRC)
		if err != nil {
			c.config.Logger.Error("voice: failed to open voiceudp conn", slog.Any("err", err))
			break
		}

		encryptionMode, err := ChooseEncryptionMode(d.Modes)
		if err != nil {
			c.config.Logger.Error("voice: failed to choose encryption mode", slog.Any("err", err))
			break
		}

		if err = c.Gateway().Send(ctx, OpcodeSelectProtocol, GatewayMessageDataSelectProtocol{
			Protocol: ProtocolUDP,
			Data: GatewayMessageDataSelectProtocolData{
				Address: ourAddress,
				Port:    ourPort,
				Mode:    encryptionMode,
			},
		}); err != nil {
			c.config.Logger.Error("voice: failed to send select protocol", slog.Any("err", err))
		}

	case GatewayMessageDataSessionDescription:
		if err := c.udp.SetSecretKey(d.Mode, d.SecretKey); err != nil {
			c.config.Logger.Error("voice: failed to set secret key", slog.Any("err", err))
		}

		// a new connection has a new SSRC, so the speaking state has to be sent again, e.g. after being moved to another channel
		c.stateMu.Lock()
		speakingFlags, speakingSet := c.speakingFlags, c.speakingSet
		c.stateMu.Unlock()
		if speakingSet {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := gateway.Send(ctx, OpcodeSpeaking, GatewayMessageDataSpeaking{
				SSRC:     gateway.SSRC(),
				Speaking: speakingFlags,
			}); err != nil {
				c.config.Logger.Error("voice: failed to restore speaking state", slog.Any("err", err))
			}
			cancel()
		}
		if openedFunc := c.openedFunc; openedFunc != nil {
			openedFunc()
		}

	case GatewayMessageDataSpeaking:
		c.ssrcsMu.Lock()
		c.ssrcs[d.SSRC] = d.UserID
		c.ssrcsMu.Unlock()

	case GatewayMessageDataClientDisconnect:
		c.ssrcsMu.Lock()
		for ssrc, userID := range c.ssrcs {
			if userID == d.UserID {
				delete(c.ssrcs, ssrc)
				break
			}
		}
		c.ssrcsMu.Unlock()
		if c.audioReceiver != nil {
			c.audioReceiver.CleanupUser(d.UserID)
		}
	}
	if c.config.EventHandlerFunc != nil {
		c.config.EventHandlerFunc(gateway, op, sequenceNumber, data)
	}
}

func (c *connImpl) handleGatewayClose(_ Gateway, err error) {
	newConnection := true
	var closeError *websocket.CloseError
	if errors.As(err, &closeError) {
		// Discord sends these when the bot is moved to another channel, see handleDisconnected
		if closeError.Code == GatewayCloseEventCodeDisconnected.Code || closeError.Code == GatewayCloseEventCodeCallTerminated.Code {
			c.handleDisconnected()
			return
		}
		closeCode := GatewayCloseEventCodeByCode(closeError.Code)
		newConnection = closeCode.NewConnection
	}

	if newConnection {
		c.stateMu.Lock()
		channelID := c.state.ChannelID
		selfMute := c.state.SelfMute
		selfDeaf := c.state.SelfDeaf
		c.state.ChannelID = 0
		c.state.SessionID = ""
		c.state.Token = ""
		c.state.Endpoint = ""
		c.stateMu.Unlock()

		_ = c.udp.Close()
		if channelID == 0 {
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), voiceReconnectTimeout)
		defer cancel()
		// Joining the channel the bot is already in doesn't get a new voice server, so leave it first.
		if err = c.voiceStateUpdateFunc(ctx, c.state.GuildID, nil, false, false); err == nil {
			err = c.Open(ctx, channelID, selfMute, selfDeaf)
		}
		if err != nil {
			c.config.Logger.Error("voice: failed to reopen voice conn with a fresh session", slog.Any("err", err))
		} else {
			return
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c.Close(ctx)
}

// handleDisconnected handles the voice gateway being closed with [GatewayCloseEventCodeDisconnected] or [GatewayCloseEventCodeCallTerminated].
// Discord also sends these when the bot is moved to another channel, so the conn is kept and waits for what follows:
//   - moved: a voice state update with the new channel and a voice server update connect to the new voice server
//   - voice server changed (e.g. the channel's region): only a voice server update follows, the voice state stays the same
//   - kicked or channel deleted: a voice state update without a channel closes the conn
//   - main gateway session dropped: the bot client closes the conns of that shard when it gets a new session
func (c *connImpl) handleDisconnected() {
	_ = c.udp.Close()

	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	c.disconnected = true
	if c.voiceServerReceived && c.state.ChannelID != 0 {
		// The voice server update arrived before the close, so nothing else follows.
		c.voiceStateReceived = true
		c.tryOpenGateway()
	}
}

func (c *connImpl) Open(ctx context.Context, channelID snowflake.ID, selfMute bool, selfDeaf bool) error {
	c.config.Logger.Debug("opening voice conn")

	openedCtx, cancel := context.WithCancel(context.Background())
	c.openedFunc = cancel
	defer cancel()

	c.stateMu.Lock()
	c.resetVoiceEventsLocked()
	guildID := c.state.GuildID
	c.stateMu.Unlock()

	if err := c.voiceStateUpdateFunc(ctx, guildID, &channelID, selfMute, selfDeaf); err != nil {
		return err
	}

	select {
	case <-openedCtx.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *connImpl) Close(ctx context.Context) {
	_ = c.voiceStateUpdateFunc(ctx, c.state.GuildID, nil, false, false)

	c.stateMu.Lock()
	c.closeAudioLocked()
	c.stateMu.Unlock()

	c.gateway.Close()
	_ = c.udp.Close()
	_ = c.dave.Close()

	c.removeConnFunc()
}

// closeAudioLocked stops the audio sender and receiver. c.stateMu must be held.
func (c *connImpl) closeAudioLocked() {
	if c.audioSender != nil {
		c.audioSender.Close()
		c.audioSender = nil
	}
	if c.audioReceiver != nil {
		c.audioReceiver.Close()
		c.audioReceiver = nil
	}
}

func (c *connImpl) resetVoiceEventsLocked() {
	c.voiceStateReceived = false
	c.voiceServerReceived = false
	c.disconnected = false
}
