package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/disgoorg/godave"
	"github.com/disgoorg/snowflake/v2"
	"github.com/gorilla/websocket"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/ctxhelper"
)

// GatewayVersion is the version of the voice gateway disgo uses.
//
// See: https://discord.com/developers/docs/topics/voice-connections#voice-gateway-versioning-gateway-versions
const GatewayVersion = 8

const (
	maximumConnectDelay      = 10 * time.Second
	maximumReconnectAttempts = 5
)

// ErrGatewayNotConnected is returned when the gateway is not connected and a message is attempted to be sent.
var ErrGatewayNotConnected = fmt.Errorf("voice gateway not connected")

// Status is the current status of the voice [Gateway].
type Status int

const (
	// StatusUnconnected is the initial [Status] of the [Gateway].
	StatusUnconnected Status = iota
	// StatusConnecting is the [Status] while the websocket connection is being established.
	StatusConnecting
	// StatusWaitingForHello is the [Status] while waiting for an [OpcodeHello] message.
	StatusWaitingForHello
	// StatusIdentifying is the [Status] while sending an [OpcodeIdentify] message.
	StatusIdentifying
	// StatusResuming is the [Status] after sending an [OpcodeResume] message while waiting for an [OpcodeResumed] message.
	StatusResuming
	// StatusWaitingForReady is the [Status] after identifying while waiting for an [OpcodeReady] message.
	StatusWaitingForReady
	// StatusReady is the [Status] after receiving an [OpcodeReady] or [OpcodeResumed] message.
	StatusReady
	// StatusDisconnected is the [Status] after the [Gateway] has been disconnected.
	StatusDisconnected
)

type (
	// EventHandlerFunc is a function that handles a voice gateway event.
	EventHandlerFunc func(gateway Gateway, opCode Opcode, sequenceNumber int, data GatewayMessageData)

	// GatewayCreateFunc is a function that creates a new voice [Gateway].
	GatewayCreateFunc func(daveManager godave.Session, eventHandlerFunc EventHandlerFunc, closeHandlerFunc CloseHandlerFunc, opts ...GatewayConfigOpt) Gateway

	// CloseHandlerFunc is a function that handles a voice gateway close.
	CloseHandlerFunc func(gateway Gateway, err error)

	// StateProviderFunc is a function that provides the current conn [State] of the voice gateway.
	StateProviderFunc func() State

	// CloseObserver is a function that observes the close of the voice gateway and can be used for monitoring.
	// It is called with the error that caused the close and is called in its own goroutine.
	CloseObserver func(err error)
)

// State is the current state of the voice conn.
type State struct {
	// GuildID is the ID of the guild of the voice connection.
	GuildID snowflake.ID
	// UserID is the ID of the user of the voice connection.
	UserID snowflake.ID

	// ChannelID is the ID of the voice channel of the voice connection.
	ChannelID snowflake.ID
	// SessionID is the session ID received from the gateway Voice State Update ([gateway.EventVoiceStateUpdate]).
	SessionID string
	// Token is the voice token received from the gateway Voice Server Update ([gateway.EventVoiceServerUpdate]).
	Token string
	// Endpoint is the voice server host received from the gateway Voice Server Update ([gateway.EventVoiceServerUpdate]).
	Endpoint string

	// SelfMute is whether the user is self-muted.
	SelfMute bool
	// SelfDeaf is whether the user is self-deafened.
	SelfDeaf bool
}

// Gateway is a websocket connection to the Discord voice gateway.
//
// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-websocket-connection
type Gateway interface {
	// SSRC returns the SSRC of the current voice connection.
	SSRC() uint32

	// Open opens a new websocket connection to the voice gateway using the given [State].
	// It retries with backoff until it succeeds, ctx is done or the gateway is closed.
	Open(ctx context.Context, state State) error

	// Close closes the websocket connection to the voice gateway.
	// It also stops a running reconnect.
	Close()

	// CloseWithCode closes the websocket connection to the voice gateway with a specific close code.
	// It also stops a running reconnect.
	CloseWithCode(code int, message string)

	// Status returns the [Status] of the [Gateway].
	Status() Status

	// Send sends a message with the given [Opcode] and [GatewayMessageData] to the voice gateway.
	Send(ctx context.Context, opCode Opcode, data GatewayMessageData) error

	// Latency returns the current latency of the voice gateway connection.
	Latency() time.Duration

	// DaveProtocolVersion returns the DAVE protocol version of the current voice connection.
	// 0 means the channel doesn't use end-to-end encryption, -1 means it isn't known yet.
	DaveProtocolVersion() int
}

// NewGateway creates a new voice [Gateway].
func NewGateway(daveSession godave.Session, eventHandlerFunc EventHandlerFunc, closeHandlerFunc CloseHandlerFunc, opts ...GatewayConfigOpt) Gateway {
	cfg := defaultGatewayConfig()
	cfg.apply(opts)

	g := &gatewayImpl{
		config:           cfg,
		daveSession:      daveSession,
		eventHandlerFunc: eventHandlerFunc,
		closeHandlerFunc: closeHandlerFunc,
	}
	g.daveProtocolVersion.Store(-1)
	// the gateway isn't open yet, so its lifetime starts out done
	g.lifetimeCtx, g.lifetimeCancel = context.WithCancel(context.Background())
	g.lifetimeCancel()
	return g
}

type gatewayImpl struct {
	config           gatewayConfig
	eventHandlerFunc EventHandlerFunc
	closeHandlerFunc CloseHandlerFunc

	seqMu sync.Mutex
	ssrc  uint32
	state State
	seq   int

	// daveProtocolVersion is announced with the session description and changes with DAVE transitions. It survives resumes.
	daveProtocolVersion atomic.Int32

	daveSession godave.Session
	conn        *websocket.Conn
	connMu      sync.Mutex
	status      Status
	statusMu    sync.Mutex

	heartbeatMu           sync.Mutex
	heartbeatCancel       context.CancelFunc
	lastHeartbeatSent     time.Time
	lastHeartbeatReceived time.Time
	lastNonce             int64

	// lifetimeCtx lives from Open until Close. Connecting and reconnecting stop when it's done.
	lifetimeMu     sync.Mutex
	lifetimeCtx    context.Context
	lifetimeCancel context.CancelFunc
}

// startHeartbeat creates the heartbeat context before spawning the goroutine,
// so a close that races with it always finds a cancel func to call.
func (g *gatewayImpl) startHeartbeat(interval time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	g.heartbeatMu.Lock()
	prevCancel := g.heartbeatCancel
	g.heartbeatCancel = cancel
	g.lastHeartbeatReceived = time.Now()
	g.heartbeatMu.Unlock()
	if prevCancel != nil {
		prevCancel()
	}
	go g.heartbeat(ctx, interval)
}

func (g *gatewayImpl) cancelHeartbeat() {
	g.heartbeatMu.Lock()
	cancel := g.heartbeatCancel
	g.heartbeatMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (g *gatewayImpl) setLastHeartbeatSent(t time.Time) {
	g.heartbeatMu.Lock()
	g.lastHeartbeatSent = t
	g.heartbeatMu.Unlock()
}

func (g *gatewayImpl) setLastHeartbeatReceived(t time.Time) {
	g.heartbeatMu.Lock()
	g.lastHeartbeatReceived = t
	g.heartbeatMu.Unlock()
}

func (g *gatewayImpl) heartbeatTimes() (sent, received time.Time) {
	g.heartbeatMu.Lock()
	defer g.heartbeatMu.Unlock()
	return g.lastHeartbeatSent, g.lastHeartbeatReceived
}

func (g *gatewayImpl) setLastNonce(nonce int64) {
	g.heartbeatMu.Lock()
	g.lastNonce = nonce
	g.heartbeatMu.Unlock()
}

func (g *gatewayImpl) getLastNonce() int64 {
	g.heartbeatMu.Lock()
	defer g.heartbeatMu.Unlock()
	return g.lastNonce
}

func (g *gatewayImpl) SSRC() uint32 {
	g.seqMu.Lock()
	defer g.seqMu.Unlock()
	return g.ssrc
}

func (g *gatewayImpl) setSeq(seq int) {
	g.seqMu.Lock()
	g.seq = seq
	g.seqMu.Unlock()
}

func (g *gatewayImpl) getSeq() int {
	g.seqMu.Lock()
	defer g.seqMu.Unlock()
	return g.seq
}

func (g *gatewayImpl) setSSRC(ssrc uint32) {
	g.seqMu.Lock()
	g.ssrc = ssrc
	g.seqMu.Unlock()
}

func (g *gatewayImpl) resetSeqSSRC() {
	g.seqMu.Lock()
	g.ssrc = 0
	g.seq = 0
	g.seqMu.Unlock()
	// the next connection identifies and gets a new session description
	g.daveProtocolVersion.Store(-1)
}

func (g *gatewayImpl) DaveProtocolVersion() int {
	return int(g.daveProtocolVersion.Load())
}

func (g *gatewayImpl) ssrcAndSeq() (uint32, int) {
	g.seqMu.Lock()
	defer g.seqMu.Unlock()
	return g.ssrc, g.seq
}

func (g *gatewayImpl) Open(ctx context.Context, state State) error {
	g.lifetimeMu.Lock()
	if g.lifetimeCtx.Err() != nil {
		g.lifetimeCtx, g.lifetimeCancel = context.WithCancel(context.Background())
	}
	lifetimeCtx := g.lifetimeCtx
	g.lifetimeMu.Unlock()

	// stop opening when the gateway is closed meanwhile
	ctx, cancel := ctxhelper.Merge(ctx, lifetimeCtx)
	defer cancel()

	return g.doReconnect(ctx, state, 0)
}

// lifetime returns the context that lives from Open until Close. It's done while the gateway isn't open.
func (g *gatewayImpl) lifetime() context.Context {
	g.lifetimeMu.Lock()
	defer g.lifetimeMu.Unlock()

	return g.lifetimeCtx
}

func (g *gatewayImpl) open(ctx context.Context, state State) error {
	g.config.Logger.Debug("opening voice gateway connection")

	g.connMu.Lock()
	if g.conn != nil {
		g.connMu.Unlock()
		return discord.ErrGatewayAlreadyConnected
	}

	// a session can only be resumed on the same voice server, e.g. moving channels keeps the session ID but hands out a new token & endpoint
	if state.SessionID != g.state.SessionID || state.Token != g.state.Token || state.Endpoint != g.state.Endpoint {
		g.resetSeqSSRC()
	}
	g.state = state
	g.statusMu.Lock()
	g.status = StatusConnecting
	g.statusMu.Unlock()

	gatewayURL := fmt.Sprintf("wss://%s?v=%d", state.Endpoint, GatewayVersion)
	g.setLastHeartbeatSent(time.Now())
	conn, rs, err := g.config.Dialer.DialContext(ctx, gatewayURL, nil)
	if err != nil {
		var body []byte
		if rs != nil {
			defer func() { _ = rs.Body.Close() }()
			data, readErr := io.ReadAll(rs.Body)
			if readErr != nil {
				g.config.Logger.ErrorContext(ctx, "error while reading response body", slog.Any("err", readErr))
			}
			body = data
		}

		g.config.Logger.ErrorContext(ctx, "error connecting to the voice gateway",
			slog.Any("err", err),
			slog.String("url", gatewayURL),
			slog.String("body", string(body)),
		)
		g.connMu.Unlock()
		return err
	}

	conn.SetCloseHandler(func(code int, text string) error {
		return nil
	})

	g.daveSession.SetChannelID(godave.ChannelID(state.ChannelID))
	g.conn = conn
	g.connMu.Unlock()

	g.statusMu.Lock()
	g.status = StatusWaitingForHello
	g.statusMu.Unlock()

	var readyOnce sync.Once
	readyChan := make(chan error, 1)
	go g.listen(g.conn, func(err error) {
		readyOnce.Do(func() {
			readyChan <- err
			close(readyChan)
		})
	})

	select {
	case <-ctx.Done():
		g.closeWithCode(websocket.CloseNormalClosure, "Shutting down")
		return ctx.Err()
	case err = <-readyChan:
		if err != nil {
			g.closeWithCode(websocket.CloseNormalClosure, "Shutting down")
			return fmt.Errorf("failed to open voice gateway connection: %w", err)
		}
	}

	return nil
}

func (g *gatewayImpl) Close() {
	g.CloseWithCode(websocket.CloseNormalClosure, "Shutting down")
}

func (g *gatewayImpl) CloseWithCode(code int, message string) {
	g.lifetimeMu.Lock()
	g.lifetimeCancel()
	g.lifetimeMu.Unlock()

	g.closeWithCode(code, message)
}

// closeWithCode closes the connection without stopping a reconnect, for closing the connection before reconnecting.
func (g *gatewayImpl) closeWithCode(code int, message string) {
	g.config.Logger.Debug("closing heartbeat goroutine")
	g.cancelHeartbeat()

	g.connMu.Lock()
	defer g.connMu.Unlock()
	if g.conn != nil {
		g.config.Logger.Debug("closing voice gateway connection", slog.Int("code", code), slog.String("message", message))
		if err := g.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, message)); err != nil && !errors.Is(err, websocket.ErrCloseSent) {
			g.config.Logger.Debug("error writing close code", slog.Any("err", err))
		}
		_ = g.conn.Close()
		g.conn = nil

		// clear resume data as we closed gracefully
		if code == websocket.CloseNormalClosure || code == websocket.CloseGoingAway {
			g.resetSeqSSRC()
		}
	}
	g.statusMu.Lock()
	g.status = StatusDisconnected
	g.statusMu.Unlock()
}

func (g *gatewayImpl) Status() Status {
	g.statusMu.Lock()
	defer g.statusMu.Unlock()
	return g.status
}

func (g *gatewayImpl) Send(ctx context.Context, op Opcode, d GatewayMessageData) error {
	g.statusMu.Lock()
	ready := g.status == StatusReady
	g.statusMu.Unlock()
	if !ready {
		return discord.ErrShardNotReady
	}

	g.connMu.Lock()
	defer g.connMu.Unlock()

	g.statusMu.Lock()
	defer g.statusMu.Unlock()
	if g.status != StatusReady {
		return discord.ErrShardNotReady
	}

	return g.sendInternalLocked(ctx, op, d)
}

func (g *gatewayImpl) sendInternal(ctx context.Context, op Opcode, d GatewayMessageData) error {
	g.connMu.Lock()
	defer g.connMu.Unlock()
	return g.sendInternalLocked(ctx, op, d)
}

func (g *gatewayImpl) sendInternalLocked(ctx context.Context, op Opcode, d GatewayMessageData) error {
	if op.IsBinary() {
		// We are basically writing the following struct here:
		// {
		// 	 op uint8
		//   rest of the data
		// }
		//
		buf := new(bytes.Buffer)
		if err := binary.Write(buf, binary.BigEndian, uint8(op)); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.BigEndian, d); err != nil {
			return err
		}

		return g.sendLocked(ctx, websocket.BinaryMessage, buf.Bytes())
	}

	data, err := json.Marshal(GatewayMessage{
		Op: op,
		D:  d,
	})
	if err != nil {
		return err
	}
	return g.sendLocked(ctx, websocket.TextMessage, data)
}

func (g *gatewayImpl) sendLocked(ctx context.Context, messageType int, data []byte) error {
	if g.conn == nil {
		return ErrGatewayNotConnected
	}

	if g.config.Logger.Enabled(ctx, slog.LevelDebug) {
		g.config.Logger.DebugContext(ctx, "sending voice gateway command", slog.String("data", string(data)))
	}
	return g.conn.WriteMessage(messageType, data)
}

func (g *gatewayImpl) Latency() time.Duration {
	sent, received := g.heartbeatTimes()
	return received.Sub(sent)
}

func (g *gatewayImpl) doReconnect(ctx context.Context, state State, maximumAttempts int) error {
	var err error
	attempt := 0
	delay := time.Duration(0)
	for {
		if maximumAttempts > 0 && attempt >= maximumAttempts {
			return fmt.Errorf("failed to reconnect voice gateway after %d attempts: %w", maximumAttempts, err)
		}
		attempt++

		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}

		err = g.open(ctx, state)
		if err == nil {
			// Successfully connected, our job here is done
			return nil
		}

		if errors.Is(err, discord.ErrGatewayAlreadyConnected) || errors.Is(err, discord.ErrGatewayPayload) {
			return err
		}

		var closeError *websocket.CloseError
		if errors.As(err, &closeError) {
			closeCode := GatewayCloseEventCodeByCode(closeError.Code)
			if !closeCode.Reconnect {
				return err
			}
		}

		g.config.Logger.Error("failed to reconnect voice gateway", slog.Any("err", err), slog.Int("attempt", attempt), slog.Duration("delay", delay))
		g.statusMu.Lock()
		g.status = StatusDisconnected
		g.statusMu.Unlock()

		delay = nextReconnectDelay(delay)
	}
}

func nextReconnectDelay(delay time.Duration) time.Duration {
	if delay == 0 {
		return time.Second
	}
	return min(delay*2, maximumConnectDelay)
}

func (g *gatewayImpl) reconnect() {
	if err := g.doReconnect(g.lifetime(), g.state, maximumReconnectAttempts); err != nil {
		// the gateway was closed meanwhile, nothing to report
		if errors.Is(err, context.Canceled) {
			return
		}
		g.config.Logger.Error("failed to reopen voice gateway", slog.Any("err", err))

		g.closeHandlerFunc(g, err)
	}
}

func (g *gatewayImpl) heartbeat(ctx context.Context, interval time.Duration) {
	defer g.config.Logger.Debug("exiting voice heartbeat goroutine")

	// Send heartbeats periodically every `heartbeat_interval`
	heartbeatTicker := time.NewTicker(interval)
	for {
		select {
		case <-ctx.Done():
			return

		case <-heartbeatTicker.C:
			lastHeartbeatSent, lastHeartbeatReceived := g.heartbeatTimes()
			if lastHeartbeatSent.After(lastHeartbeatReceived) {
				lastHeartbeatAgo := time.Since(lastHeartbeatReceived)
				g.config.Logger.Warn("ACK of last heartbeat not received, connection went zombie", slog.Duration("last_heartbeat_ago", lastHeartbeatAgo))
				g.closeAndReconnect("heartbeat ACK not received")
				return
			}

			g.sendHeartbeat(interval)
		}
	}
}

func (g *gatewayImpl) closeAndReconnect(reason string) {
	g.closeWithCode(websocket.CloseServiceRestart, reason)
	go g.reconnect()
}

func (g *gatewayImpl) sendHeartbeat(timeout time.Duration) {
	g.config.Logger.Debug("sending heartbeat")

	nonce := time.Now().UnixMilli()
	g.setLastNonce(nonce)
	g.setLastHeartbeatSent(time.Now())
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := g.sendInternal(ctx, OpcodeHeartbeat, GatewayMessageDataHeartbeat{
		T:      nonce,
		SeqAck: g.getSeq(),
	}); err != nil {
		if errors.Is(err, ErrGatewayNotConnected) || errors.Is(err, syscall.EPIPE) {
			return
		}
		g.config.Logger.Error("failed to send heartbeat", slog.Any("err", err))
		g.closeAndReconnect("heartbeat timeout")
		return
	}
}

func (g *gatewayImpl) identify() error {
	g.statusMu.Lock()
	g.status = StatusIdentifying
	g.statusMu.Unlock()
	g.config.Logger.Debug("sending Identify command")

	identify := GatewayMessageDataIdentify{
		GuildID:                g.state.GuildID,
		UserID:                 g.state.UserID,
		SessionID:              g.state.SessionID,
		Token:                  g.state.Token,
		MaxDaveProtocolVersion: g.daveSession.MaxSupportedProtocolVersion(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.sendInternal(ctx, OpcodeIdentify, identify); err != nil {
		return err
	}

	g.statusMu.Lock()
	g.status = StatusWaitingForReady
	g.statusMu.Unlock()
	return nil
}

func (g *gatewayImpl) resume() error {
	g.statusMu.Lock()
	g.status = StatusResuming
	g.statusMu.Unlock()

	resume := GatewayMessageDataResume{
		GuildID:   g.state.GuildID,
		SessionID: g.state.SessionID,
		Token:     g.state.Token,
		SeqAck:    g.getSeq(),
	}
	g.config.Logger.Debug("sending Resume command")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.sendInternal(ctx, OpcodeResume, resume); err != nil {
		return err
	}
	return nil
}

func (g *gatewayImpl) listen(conn *websocket.Conn, ready func(error)) {
	defer g.config.Logger.Debug("exiting listen goroutine")

	// Ensure that we never leave this function without calling ready
	defer ready(nil)

	for {
		mt, reader, err := conn.NextReader()
		if err != nil {
			g.statusMu.Lock()
			if g.status != StatusReady {
				g.statusMu.Unlock()
				ready(err)
				return
			}
			g.statusMu.Unlock()
			g.connMu.Lock()
			sameConn := g.conn == conn
			g.connMu.Unlock()

			// if sameConn is false, it means the connection has been closed by the user, and we can just exit
			if !sameConn {
				return
			}

			reconnect := true
			var closeError *websocket.CloseError
			if errors.As(err, &closeError) {
				closeCode := GatewayCloseEventCodeByCode(closeError.Code)
				reconnect = closeCode.Reconnect

				msg := "voice gateway close received"
				args := []any{
					slog.Bool("reconnect", reconnect),
					slog.Int("code", closeError.Code),
					slog.String("error", closeError.Text),
				}
				switch {
				// sent when moving channels or being disconnected, the voice conn handles these
				case closeError.Code == GatewayCloseEventCodeDisconnected.Code || closeError.Code == GatewayCloseEventCodeCallTerminated.Code:
					g.config.Logger.Debug(msg, args...)
				case reconnect:
					g.config.Logger.Warn(msg, args...)
				default:
					g.config.Logger.Error(msg, args...)
				}
			} else if errors.Is(err, net.ErrClosed) {
				// we closed the connection ourselves. Don't try to reconnect here
				reconnect = false
			} else {
				g.config.Logger.Warn("failed to read next message from voice gateway", slog.Any("err", err))
			}

			if g.config.Observer != nil {
				go g.config.Observer(err)
			}

			// make sure the connection is properly closed
			g.closeWithCode(websocket.CloseServiceRestart, "reconnecting")
			if reconnect {
				go g.reconnect()
				return
			}
			go g.closeHandlerFunc(g, err)

			return
		}

		message, err := g.parseMessage(mt, reader)
		if err != nil {
			g.config.Logger.Error("error while parsing voice gateway event", slog.Any("err", err))
			g.statusMu.Lock()
			status := g.status
			g.statusMu.Unlock()
			// A decode failure while waiting for HELLO, READY, or RESUMED cannot be skipped.
			// Reconnecting would receive the same payload, so return the error and stop.
			if status == StatusWaitingForHello || status == StatusWaitingForReady || status == StatusResuming {
				ready(discord.ErrGatewayPayload)
				return
			}
			continue
		}

		if message.Seq > 0 {
			g.setSeq(message.Seq)
		}

		switch message.Op {
		case OpcodeHello:
			d := message.D.(GatewayMessageDataHello)
			g.startHeartbeat(time.Duration(d.HeartbeatInterval) * time.Millisecond)

			if ssrc, seq := g.ssrcAndSeq(); ssrc == 0 || seq == 0 {
				err = g.identify()
			} else {
				err = g.resume()
			}
			if err != nil {
				ready(err)
				return
			}

		case OpcodeReady:
			g.statusMu.Lock()
			g.status = StatusReady
			g.statusMu.Unlock()
			d := message.D.(GatewayMessageDataReady)
			g.setSSRC(d.SSRC)
			ready(nil)

		case OpcodeResumed:
			g.statusMu.Lock()
			g.status = StatusReady
			g.statusMu.Unlock()
			ready(nil)

		case OpcodeHeartbeatACK:
			d := message.D.(GatewayMessageDataHeartbeatACK)
			if lastNonce := g.getLastNonce(); d.T != lastNonce {
				g.config.Logger.Error("received heartbeat ack with nonce", slog.Int64("nonce", d.T), slog.Int64("last_nonce", lastNonce))
				g.closeWithCode(websocket.CloseServiceRestart, "heartbeat ACK nonce mismatch")
				go g.reconnect()
				return
			}
			g.setLastHeartbeatReceived(time.Now())

		case OpcodeSessionDescription:
			d := message.D.(GatewayMessageDataSessionDescription)
			g.daveProtocolVersion.Store(int32(d.DaveProtocolVersion))
			g.daveSession.OnSelectProtocolAck(uint16(d.DaveProtocolVersion))

		case OpcodeClientsConnect:
			d := message.D.(GatewayMessageDataClientsConnect)

			for _, userID := range d.UserIDs {
				g.daveSession.AddUser(godave.UserID(userID.String()))
			}

		case OpcodeClientDisconnect:
			d := message.D.(GatewayMessageDataClientDisconnect)
			g.daveSession.RemoveUser(godave.UserID(d.UserID.String()))

		case OpcodeDavePrepareTransition:
			d := message.D.(GatewayMessageDataDaveProtocolPrepareTransition)
			// a downgrade to passthrough, upgrades are announced by a prepare epoch
			if d.ProtocolVersion == 0 {
				g.daveProtocolVersion.Store(0)
			}
			g.daveSession.OnDavePrepareTransition(d.TransitionID, d.ProtocolVersion)

		case OpcodeDaveExecuteTransition:
			d := message.D.(GatewayMessageDataDaveProtocolExecuteTransition)
			g.daveSession.OnDaveExecuteTransition(d.TransitionID)

		case OpcodeDavePrepareEpoch:
			d := message.D.(GatewayMessageDataDaveProtocolPrepareEpoch)
			g.daveProtocolVersion.Store(int32(d.ProtocolVersion))
			g.daveSession.OnDavePrepareEpoch(d.Epoch, d.ProtocolVersion)

		case OpcodeDaveMLSExternalSenderPackage:
			g.daveSession.OnDaveMLSExternalSenderPackage(message.D.(GatewayMessageDataDaveMLSExternalSenderPackage))

		case OpcodeDaveMLSProposals:
			g.daveSession.OnDaveMLSProposals(message.D.(GatewayMessageDataDaveMLSProposals))

		case OpcodeDaveMLSPrepareCommitTransition:
			d := message.D.(GatewayMessageDataDaveMLSAnnounceCommitTransition)
			g.daveSession.OnDaveMLSPrepareCommitTransition(d.TransitionID, d.CommitMessage)

		case OpcodeDaveMLSWelcome:
			d := message.D.(GatewayMessageDataDaveMLSWelcome)
			g.daveSession.OnDaveMLSWelcome(d.TransitionID, d.WelcomeMessage)
		}

		g.eventHandlerFunc(g, message.Op, message.Seq, message.D)
	}
}

func (g *gatewayImpl) parseMessage(mt int, r io.Reader) (GatewayMessage, error) {
	if g.config.Logger.Enabled(context.Background(), slog.LevelDebug) {
		buff := new(bytes.Buffer)
		tr := io.TeeReader(r, buff)
		data, err := io.ReadAll(tr)
		if err != nil {
			return GatewayMessage{}, fmt.Errorf("failed to read message: %w", err)
		}
		g.config.Logger.Debug("received voice gateway message", slog.String("data", string(data)))
		r = buff
	}

	var message GatewayMessage
	switch mt {
	case websocket.TextMessage:
		return message, message.unmarshalFrom(jsontext.NewDecoder(r), false)
	case websocket.BinaryMessage:
		return message, message.UnmarshalBinary(r)
	default:
		return GatewayMessage{}, fmt.Errorf("unsupported message type: %d", mt)
	}
}
