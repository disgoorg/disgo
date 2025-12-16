package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/ctxhelper"
)

// Version defines which Discord API version disgo should use to connect to the gateway.
//
// See: https://discord.com/developers/docs/reference#api-versioning-api-versions
const Version = 10

// URL is the default URL used to connect to the Discord gateway.
//
// See: https://discord.com/developers/docs/events/gateway#connecting
const URL = "wss://gateway.discord.gg"

const maximumConnectDelay = 60 * time.Second

// Status is the state that the client is currently in.
type Status int

// IsConnected returns whether the [Gateway] is connected.
func (s Status) IsConnected() bool {
	switch s {
	case StatusWaitingForHello, StatusIdentifying, StatusWaitingForReady, StatusReady:
		return true
	default:
		return false
	}
}

// String returns the string representation of the [Status].
func (s Status) String() string {
	switch s {
	case StatusUnconnected:
		return "Unconnected"
	case StatusConnecting:
		return "Connecting"
	case StatusWaitingForHello:
		return "WaitingForHello"
	case StatusIdentifying:
		return "Identifying"
	case StatusResuming:
		return "Resuming"
	case StatusWaitingForReady:
		return "WaitingForReady"
	case StatusReady:
		return "Ready"
	case StatusDisconnected:
		return "Disconnected"
	default:
		return "Unknown"
	}
}

// Status values indicating how far along the client is in connecting.
const (
	// StatusUnconnected is the initial state when a new [Gateway] is created.
	StatusUnconnected Status = iota

	// StatusConnecting is the state when the client is connecting to the Discord gateway.
	StatusConnecting

	// StatusWaitingForHello is the state when the [Gateway] is waiting for the first [OpcodeHello] packet.
	StatusWaitingForHello

	// StatusIdentifying is the state when the [Gateway] received its first [OpcodeHello] packet and now sends a [OpcodeIdentify] packet.
	StatusIdentifying

	// StatusResuming is the state when the [Gateway] received its first [OpcodeHello] packet and now sends a [OpcodeResume] packet.
	StatusResuming

	// StatusWaitingForReady is the state when the [Gateway] sent a [OpcodeIdentify] or [OpcodeResume] packet and now waits for a [OpcodeDispatch] with [EventTypeReady] packet.
	StatusWaitingForReady

	// StatusReady is the state when the [Gateway] received a [OpcodeDispatch] with [EventTypeReady] packet.
	StatusReady

	// StatusDisconnected is the state when the [Gateway] is disconnected.
	// Either due to an error or because the [Gateway] was closed gracefully.
	StatusDisconnected
)

type (
	// EventHandlerFunc is a function that is called when an event is received.
	EventHandlerFunc func(gateway Gateway, eventType EventType, sequenceNumber int, event EventData)

	// CreateFunc is a type that is used to create new [Gateway] instances.
	CreateFunc func(token string, eventHandlerFunc EventHandlerFunc, closeHandlerFunc CloseHandlerFunc, opts ...ConfigOpt) Gateway

	// CloseHandlerFunc is a function that is called when the [Gateway] is closed.
	CloseHandlerFunc func(gateway Gateway, err error)

	// CloseObserver is a function that observes the close of the [Gateway] and can be used for monitoring.
	// It is called with the error that caused the close and is called in its own goroutine.
	CloseObserver func(gateway Gateway, err error)
)

// Gateway is a single connection to the Discord Gateway, which is used to receive events and send gateway commands.
//
// See: https://discord.com/developers/docs/events/gateway
type Gateway interface {
	// ShardID returns the shard ID that this [Gateway] is configured to use.
	ShardID() int

	// ShardCount returns the total number of shards that this [Gateway] is configured to use.
	ShardCount() int

	// SessionID returns the session ID that is used by this [Gateway].
	// This may be nil if the [Gateway] was never connected to Discord, was gracefully closed with [websocket.CloseNormalClosure] or [websocket.CloseGoingAway].
	SessionID() *string

	// LastSequenceReceived returns the last sequence number that was received by the [Gateway].
	// This may be nil if the [Gateway] was never connected to Discord, was gracefully closed with [websocket.CloseNormalClosure] or [websocket.CloseGoingAway].
	LastSequenceReceived() *int

	// ResumeURL returns the resume_gateway_url that was received by the [Gateway] in the [EventReady] event.
	ResumeURL() *string

	// Intents returns the [Intents] that are used by this [Gateway].
	Intents() Intents

	// Open connects this [Gateway] to the Discord API.
	// It retries with backoff until it succeeds, ctx is done or the [Gateway] is closed.
	Open(ctx context.Context) error

	// Close gracefully closes the [Gateway] with the [websocket.CloseNormalClosure] code.
	// If the context is done, the Gateway connection will be killed.
	// It also stops a running reconnect.
	Close(ctx context.Context)

	// CloseWithCode closes the [Gateway] with the given code & message.
	// If the context is done, the Gateway connection will be killed.
	// It also stops a running reconnect.
	CloseWithCode(ctx context.Context, code int, message string)

	// Status returns the [Status] of the [Gateway].
	Status() Status

	// Send sends a message to the Discord gateway with the opCode and data.
	// If context is deadline exceeds, the message sending will be aborted.
	Send(ctx context.Context, op Opcode, data MessageData) error

	// Latency returns the latency of the [Gateway].
	// This is calculated by the time it takes to send a heartbeat and receive a heartbeat ack by discord.
	Latency() time.Duration

	// Presence returns the current presence ([MessageDataPresenceUpdate]) of the [Gateway].
	Presence() *MessageDataPresenceUpdate
}

var _ Gateway = (*gatewayImpl)(nil)

// New creates a new [Gateway] instance with the provided token, eventHandlerFunc, closeHandlerFunc and [ConfigOpt] options.
func New(token string, eventHandlerFunc EventHandlerFunc, closeHandlerFunc CloseHandlerFunc, opts ...ConfigOpt) Gateway {
	cfg := defaultConfig()
	cfg.apply(opts)

	g := &gatewayImpl{
		config:           cfg,
		eventHandlerFunc: eventHandlerFunc,
		closeHandlerFunc: closeHandlerFunc,
		token:            token,
		status:           StatusUnconnected,
		session: session{
			id:        cfg.SessionID,
			sequence:  cfg.LastSequenceReceived,
			resumeURL: cfg.ResumeURL,
		},
	}
	// the Gateway isn't open yet, so its lifetime starts out done
	g.lifetimeCtx, g.lifetimeCancel = context.WithCancel(context.Background())
	g.lifetimeCancel()
	return g
}

// session holds the state required to resume a gateway session. Empty values mean there is nothing to resume.
type session struct {
	id        string
	sequence  int
	resumeURL string
}

func (s session) canResume() bool {
	return s.id != "" && s.sequence != 0
}

type gatewayImpl struct {
	config           config
	eventHandlerFunc EventHandlerFunc
	closeHandlerFunc CloseHandlerFunc
	token            string

	conn            transport
	rateLimiter     RateLimiter
	connMu          sync.Mutex
	status          Status
	statusMu        sync.Mutex
	session         session
	sessionMu       sync.Mutex
	heartbeatMu     sync.Mutex
	heartbeatCancel context.CancelFunc
	dispatchMu      sync.Mutex
	dispatchCancel  context.CancelFunc

	heartbeatInterval     time.Duration
	lastHeartbeatSent     time.Time
	lastHeartbeatReceived time.Time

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
	g.heartbeatInterval = interval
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

// startDispatcher spawns the goroutine dispatching events of the current connection and returns its context,
// cancelling the dispatcher of a previous connection.
func (g *gatewayImpl) startDispatcher(events <-chan event) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	g.dispatchMu.Lock()
	prevCancel := g.dispatchCancel
	g.dispatchCancel = cancel
	g.dispatchMu.Unlock()
	if prevCancel != nil {
		prevCancel()
	}
	go g.dispatcher(ctx, events)
	return ctx
}

func (g *gatewayImpl) cancelDispatcher() {
	g.dispatchMu.Lock()
	cancel := g.dispatchCancel
	g.dispatchCancel = nil
	g.dispatchMu.Unlock()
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

func (g *gatewayImpl) ShardID() int {
	return g.config.ShardID
}

func (g *gatewayImpl) ShardCount() int {
	return g.config.ShardCount
}

func (g *gatewayImpl) SessionID() *string {
	s := g.getSession()
	if s.id == "" {
		return nil
	}
	return &s.id
}

func (g *gatewayImpl) LastSequenceReceived() *int {
	s := g.getSession()
	if s.sequence == 0 {
		return nil
	}
	return &s.sequence
}

func (g *gatewayImpl) ResumeURL() *string {
	s := g.getSession()
	if s.resumeURL == "" {
		return nil
	}
	return &s.resumeURL
}

func (g *gatewayImpl) getSession() session {
	g.sessionMu.Lock()
	defer g.sessionMu.Unlock()
	return g.session
}

func (g *gatewayImpl) clearSession() {
	g.sessionMu.Lock()
	defer g.sessionMu.Unlock()
	g.session = session{}
}

func (g *gatewayImpl) Intents() Intents {
	return g.config.Intents
}

func (g *gatewayImpl) Open(ctx context.Context) error {
	g.lifetimeMu.Lock()
	if g.lifetimeCtx.Err() != nil {
		g.lifetimeCtx, g.lifetimeCancel = context.WithCancel(context.Background())
	}
	lifetimeCtx := g.lifetimeCtx
	g.lifetimeMu.Unlock()

	// stop opening when the Gateway is closed meanwhile
	ctx, cancel := ctxhelper.Merge(ctx, lifetimeCtx)
	defer cancel()

	return g.doReconnect(ctx)
}

// lifetime returns the context that lives from Open until Close. It's done while the [Gateway] isn't open.
func (g *gatewayImpl) lifetime() context.Context {
	g.lifetimeMu.Lock()
	defer g.lifetimeMu.Unlock()

	return g.lifetimeCtx
}

func (g *gatewayImpl) open(ctx context.Context) error {
	g.config.Logger.DebugContext(ctx, "opening gateway connection", slog.String("compression", g.config.Compression.String()))

	g.connMu.Lock()
	if g.conn != nil {
		g.connMu.Unlock()
		return discord.ErrGatewayAlreadyConnected
	}
	g.statusMu.Lock()
	g.status = StatusConnecting
	g.statusMu.Unlock()

	s := g.getSession()
	if !s.canResume() {
		if err := g.config.IdentifyRateLimiter.Wait(ctx, g.config.ShardID); err != nil {
			g.config.Logger.ErrorContext(ctx, "failed to wait for identify rate limiter", slog.Any("err", err))
			g.connMu.Unlock()
			return fmt.Errorf("failed to wait for identify rate limiter: %w", err)
		}
		defer g.config.IdentifyRateLimiter.Unlock(g.config.ShardID)
	}

	wsURL := g.config.URL
	if s.resumeURL != "" && g.config.EnableResumeURL {
		wsURL = s.resumeURL
	}

	values := url.Values{}
	values.Set("v", strconv.Itoa(Version))
	values.Set("encoding", "json")

	if g.config.Compression.IsStreamCompression() {
		values.Set("compress", string(g.config.Compression))
	}

	gatewayURL := wsURL + "?" + values.Encode()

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

		g.config.Logger.ErrorContext(ctx, "error connecting to the gateway",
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

	t := newTransport(g.config.Compression, conn, g.config.Logger)
	g.conn = t
	// A new connection gets a fresh command budget.
	g.rateLimiter = g.config.RateLimiterFunc()
	g.connMu.Unlock()

	g.statusMu.Lock()
	g.status = StatusWaitingForHello
	g.statusMu.Unlock()

	events := make(chan event, g.config.MessageBufferSize)
	dispatchCtx := g.startDispatcher(events)

	var readyOnce sync.Once
	readyChan := make(chan error, 1)
	go g.listen(dispatchCtx, t, events, func(err error) { // nolint:gosec
		readyOnce.Do(func() {
			readyChan <- err
			close(readyChan)
		})
	})

	select {
	case <-ctx.Done():
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		g.closeWithCode(closeCtx, websocket.CloseNormalClosure, "Shutting down")
		return ctx.Err()
	case err = <-readyChan:
		if err != nil {
			closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			g.closeWithCode(closeCtx, websocket.CloseNormalClosure, "Shutting down")
			return fmt.Errorf("failed to open gateway connection: %w", err)
		}
	}

	return nil
}

func (g *gatewayImpl) Close(ctx context.Context) {
	g.CloseWithCode(ctx, websocket.CloseNormalClosure, "Shutting down")
}

func (g *gatewayImpl) CloseWithCode(ctx context.Context, code int, message string) {
	g.lifetimeMu.Lock()
	g.lifetimeCancel()
	g.lifetimeMu.Unlock()

	g.closeWithCode(ctx, code, message)
}

// closeWithCode closes the connection without stopping a reconnect, for closing the connection before reconnecting.
func (g *gatewayImpl) closeWithCode(ctx context.Context, code int, message string) {
	g.config.Logger.DebugContext(ctx, "closing heartbeat and dispatcher goroutines")
	g.cancelHeartbeat()
	g.cancelDispatcher()

	g.connMu.Lock()
	defer g.connMu.Unlock()
	if g.conn != nil {
		g.rateLimiter.Close(ctx)
		g.config.Logger.DebugContext(ctx, "closing gateway connection", slog.Int("code", code), slog.String("message", message))
		if err := g.conn.WriteClose(code, message); err != nil && !errors.Is(err, websocket.ErrCloseSent) {
			g.config.Logger.DebugContext(ctx, "error writing close code", slog.Any("err", err))
		}
		_ = g.conn.Close()
		g.conn = nil

		// clear resume data as we closed gracefully
		if code == websocket.CloseNormalClosure || code == websocket.CloseGoingAway {
			g.clearSession()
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

func (g *gatewayImpl) Send(ctx context.Context, op Opcode, d MessageData) error {
	// don't hold statusMu into sendInternal: it takes connMu, and CloseWithCode
	// and open take connMu before statusMu.
	if g.Status() != StatusReady {
		return discord.ErrShardNotReady
	}

	return g.sendInternal(ctx, NormalCommandType, op, d)
}

func (g *gatewayImpl) sendInternal(ctx context.Context, commandType RateLimiterCommandType, op Opcode, d MessageData) error {
	data := Message{
		Op: op,
		D:  d,
	}

	g.connMu.Lock()
	defer g.connMu.Unlock()
	if g.conn == nil {
		return discord.ErrShardNotConnected
	}
	// Check the status again now that connMu is held: the connection may have
	// been replaced since Send checked it, and the new one isn't identified yet.
	// Taking statusMu inside connMu keeps the lock order of open and closeWithCode.
	if commandType == NormalCommandType && g.Status() != StatusReady {
		return discord.ErrShardNotReady
	}

	if err := g.rateLimiter.Wait(ctx, commandType); err != nil {
		return err
	}

	defer g.rateLimiter.Unlock()
	return g.conn.WriteMessage(data)
}

func (g *gatewayImpl) Latency() time.Duration {
	sent, received := g.heartbeatTimes()
	return received.Sub(sent)
}

func (g *gatewayImpl) Presence() *MessageDataPresenceUpdate {
	return g.config.Presence
}

func (g *gatewayImpl) doReconnect(ctx context.Context) error {
	var (
		try   int
		delay = time.Second
	)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := g.open(ctx)
		if err == nil {
			// Successfully connected, our job here is done
			return nil
		}

		var closeError *websocket.CloseError
		if errors.As(err, &closeError) {
			closeCode := CloseEventCodeByCode(closeError.Code)
			if !closeCode.Reconnect {
				return err
			}
		}
		if errors.Is(err, discord.ErrGatewayAlreadyConnected) || errors.Is(err, discord.ErrGatewayPayload) {
			return err
		}

		g.statusMu.Lock()
		g.status = StatusDisconnected
		g.statusMu.Unlock()

		if ctx.Err() != nil {
			return ctx.Err()
		}
		g.config.Logger.ErrorContext(ctx, "failed to reconnect gateway", slog.Any("err", err), slog.Int("try", try), slog.Duration("delay", delay))

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		try++
		// Exponentially backoff up to a limit of maximumConnectDelay
		delay = min(delay*2, maximumConnectDelay)
	}
}

func (g *gatewayImpl) reconnect() {
	if err := g.doReconnect(g.lifetime()); err != nil {
		// the Gateway was closed meanwhile, nothing to report
		if errors.Is(err, context.Canceled) {
			return
		}
		g.config.Logger.Error("failed to reopen gateway", slog.Any("err", err))

		if g.closeHandlerFunc != nil {
			g.closeHandlerFunc(g, err)
		}
	}
}

func (g *gatewayImpl) heartbeat(ctx context.Context, interval time.Duration) {
	defer g.config.Logger.Debug("exiting heartbeat goroutine")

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

			g.sendHeartbeat()
		}
	}
}

func (g *gatewayImpl) closeAndReconnect(reason string) {
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer closeCancel()
	g.closeWithCode(closeCtx, websocket.CloseServiceRestart, reason)
	go g.reconnect()
}

func (g *gatewayImpl) sendHeartbeat() {
	g.config.Logger.Debug("sending heartbeat")

	sequence := g.getSession().sequence

	g.heartbeatMu.Lock()
	timeout := g.heartbeatInterval
	g.heartbeatMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := g.sendInternal(ctx, InternalCommandType, OpcodeHeartbeat, MessageDataHeartbeat(sequence)); err != nil {
		if errors.Is(err, discord.ErrShardNotConnected) || errors.Is(err, syscall.EPIPE) {
			return
		}
		g.config.Logger.Error("failed to send heartbeat", slog.Any("err", err))
		g.closeAndReconnect("heartbeat timeout")
		return
	}
	g.setLastHeartbeatSent(time.Now())
}

func (g *gatewayImpl) identify() error {
	g.statusMu.Lock()
	g.status = StatusIdentifying
	g.statusMu.Unlock()
	g.config.Logger.Debug("sending Identify command")

	identify := MessageDataIdentify{
		Token: g.token,
		Properties: IdentifyCommandDataProperties{
			OS:      g.config.OS,
			Browser: g.config.Browser,
			Device:  g.config.Device,
		},
		Compress:       g.config.Compression.IsPayloadCompression(),
		LargeThreshold: g.config.LargeThreshold,
		Intents:        g.config.Intents,
		Presence:       g.config.Presence,
		Shard:          &[2]int{g.ShardID(), g.ShardCount()},
		Capabilities:   g.config.Capabilities,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.sendInternal(ctx, InternalCommandType, OpcodeIdentify, identify); err != nil {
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
	s := g.getSession()
	resume := MessageDataResume{
		Token:     g.token,
		SessionID: s.id,
		Seq:       s.sequence,
	}
	g.config.Logger.Debug("sending Resume command")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := g.sendInternal(ctx, InternalCommandType, OpcodeResume, resume); err != nil {
		return err
	}
	return nil
}

type event struct {
	Type     EventType
	Sequence int
	Event    EventData
	// Dispatch is whether the event is a gateway dispatch whose sequence should be tracked.
	Dispatch bool
	// SequenceOnly is whether the event only marks its sequence as received without being handled.
	SequenceOnly bool
}

func (g *gatewayImpl) dispatcher(ctx context.Context, events <-chan event) {
	defer g.config.Logger.Debug("exiting dispatcher goroutine")

	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-events:
			if ok {
				if !e.SequenceOnly {
					g.eventHandlerFunc(g, e.Type, e.Sequence, e.Event)
				}
				if e.Dispatch {
					// only mark the sequence as received once the event was handled
					g.sessionMu.Lock()
					g.session.sequence = e.Sequence
					g.sessionMu.Unlock()
				}
			}
		}
	}
}

func (g *gatewayImpl) listen(ctx context.Context, conn transport, events chan<- event, ready func(error)) {
	defer g.config.Logger.Debug("exiting listen goroutine")

	// Ensure that we never leave this function without calling ready
	defer ready(nil)
	defer close(events)

	enqueue := func(e event) {
		if len(events) == cap(events) {
			g.config.Logger.Warn("Gateway event queue reached max capacity, further events may block the gateway from receiving messages." +
				"Make sure you don't block the event goroutine or caches for long periods of time. Consider increasing the MessageBufferSize in the Gateway config else the gateway might go into zombie state.")
		}
		select {
		case <-ctx.Done():
		case events <- e:
		}
	}
	dispatch := func(eventType EventType, sequence int, eventData EventData, isDispatch bool) {
		enqueue(event{
			Type:     eventType,
			Sequence: sequence,
			Event:    eventData,
			Dispatch: isDispatch,
		})
	}

	for {
		message, err := conn.ReceiveMessage()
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

			// if sameConnection is false, it means the connection has been closed by the user, and we can just exit
			if !sameConn {
				return
			}

			if g.config.CloseObserver != nil {
				go g.config.CloseObserver(g, err)
			}

			reconnect := true
			var closeError *websocket.CloseError
			if errors.As(err, &closeError) {
				closeCode := CloseEventCodeByCode(closeError.Code)
				reconnect = closeCode.Reconnect

				if closeCode == CloseEventCodeInvalidSeq {
					g.clearSession()
				}
				msg := "gateway close received"
				args := []any{
					slog.Bool("reconnect", reconnect),
					slog.Int("code", closeError.Code),
					slog.String("error", closeError.Text),
				}
				if reconnect {
					g.config.Logger.Warn(msg, args...)
				} else {
					g.config.Logger.Error(msg, args...)
				}
			} else if errors.Is(err, net.ErrClosed) {
				// we closed the connection ourselves. Don't try to reconnect here
				reconnect = false
			} else {
				g.config.Logger.Warn("failed to read next message from gateway", slog.Any("err", err))
			}

			// make sure the connection is properly closed
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			g.closeWithCode(ctx, websocket.CloseServiceRestart, "reconnecting")
			cancel()
			if reconnect {
				go g.reconnect()
				return
			}
			if g.closeHandlerFunc != nil {
				go g.closeHandlerFunc(g, err)
			}

			return
		}
		if message == nil {
			g.statusMu.Lock()
			status := g.status
			g.statusMu.Unlock()
			// A decode failure while waiting for HELLO, READY, or RESUMED cannot be skipped.
			// Reconnecting would receive the same payload, so return the error and stop.
			if status == StatusWaitingForHello || status == StatusWaitingForReady || status == StatusResuming {
				ready(discord.ErrGatewayPayload)
				return
			}

			// No message (probably parsing error), just continue as the transport already logged it
			continue
		}

		switch message.Op {
		case OpcodeHello:
			g.startHeartbeat(time.Duration(message.D.(MessageDataHello).HeartbeatInterval) * time.Millisecond)

			if g.getSession().canResume() {
				err = g.resume()
			} else {
				err = g.identify()
			}
			if err != nil {
				ready(err)
				return
			}

		case OpcodeDispatch:
			eventData, ok := message.D.(EventData)
			if !ok && message.D != nil {
				g.config.Logger.Error("invalid message data received", slog.String("data", fmt.Sprintf("%T", message.D)))
				enqueue(event{Sequence: message.S, Dispatch: true, SequenceOnly: true})
				continue
			}

			if readyEvent, ok := eventData.(EventReady); ok {
				g.sessionMu.Lock()
				g.session.id = readyEvent.SessionID
				g.session.resumeURL = readyEvent.ResumeGatewayURL
				g.sessionMu.Unlock()
				g.config.Logger.Debug("successfully identified", slog.String("session_id", readyEvent.SessionID))
				g.statusMu.Lock()
				g.status = StatusReady
				g.statusMu.Unlock()
				ready(nil)
			} else if _, ok = eventData.(EventResumed); ok {
				g.config.Logger.Debug("successfully resumed", slog.String("session_id", g.getSession().id))
				g.statusMu.Lock()
				g.status = StatusReady
				g.statusMu.Unlock()
				ready(nil)
			}

			// push message to the command manager
			if g.config.EnableRawEvents {
				dispatch(EventTypeRaw, message.S, EventRaw{
					EventType: message.T,
					Payload:   bytes.NewReader(message.RawD),
				}, false)
			}

			if unknownEvent, ok := eventData.(EventUnknown); ok {
				if g.config.Logger.Enabled(context.Background(), slog.LevelDebug) {
					g.config.Logger.Debug("unknown event received", slog.String("event", string(message.T)), slog.String("data", string(unknownEvent)))
				}
				enqueue(event{Sequence: message.S, Dispatch: true, SequenceOnly: true})
				continue
			}
			dispatch(message.T, message.S, eventData, true)

		case OpcodeHeartbeat:
			g.sendHeartbeat()

		case OpcodeReconnect:
			g.config.Logger.Debug("received reconnect")

			// We might receive a reconnect as the first opcode (even before HELLO)
			g.statusMu.Lock()
			if g.status != StatusReady {
				g.statusMu.Unlock()
				ready(errors.New("received reconnect"))
				return
			}
			g.statusMu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			g.closeWithCode(ctx, websocket.CloseServiceRestart, "received reconnect")
			cancel()
			go g.reconnect()
			return

		case OpcodeInvalidSession:
			canResume := message.D.(MessageDataInvalidSession)
			g.config.Logger.Warn("received invalid session", slog.Bool("can_resume", bool(canResume)))

			code := websocket.CloseNormalClosure
			if canResume {
				code = websocket.CloseServiceRestart
			} else {
				g.clearSession()
			}

			g.statusMu.Lock()
			if g.status != StatusReady {
				g.statusMu.Unlock()
				ready(errors.New("invalid session"))
				return
			}
			g.statusMu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			g.closeWithCode(ctx, code, "invalid session")
			cancel()
			go g.reconnect()
			return

		case OpcodeHeartbeatACK:
			newHeartbeat := time.Now()
			g.setLastHeartbeatReceived(newHeartbeat)
			dispatch(EventTypeHeartbeatAck, message.S, EventHeartbeatAck{
				LastHeartbeat: newHeartbeat,
				NewHeartbeat:  newHeartbeat,
			}, false)

		default:
			g.config.Logger.Debug("unknown opcode received", slog.Int("opcode", int(message.Op)), slog.String("data", fmt.Sprintf("%s", message.D)))
		}
	}
}
