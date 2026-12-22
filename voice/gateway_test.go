package voice

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNextReconnectDelay(t *testing.T) {
	tests := []struct {
		delay time.Duration
		want  time.Duration
	}{
		{delay: 0, want: time.Second},
		{delay: time.Second, want: 2 * time.Second},
		{delay: 2 * time.Second, want: 4 * time.Second},
		{delay: 4 * time.Second, want: 8 * time.Second},
		{delay: 8 * time.Second, want: maximumConnectDelay},
		{delay: maximumConnectDelay, want: maximumConnectDelay},
	}

	for _, tt := range tests {
		if got := nextReconnectDelay(tt.delay); got != tt.want {
			t.Errorf("nextReconnectDelay(%v) = %v, want %v", tt.delay, got, tt.want)
		}
	}
}

func TestNonReconnectableCloseCodesDoNotStartNewConnection(t *testing.T) {
	for _, closeCode := range []GatewayCloseEventCode{
		GatewayCloseEventCodeDisconnected,
		GatewayCloseEventCodeRateLimited,
		GatewayCloseEventCodeCallTerminated,
	} {
		if closeCode.Reconnect || closeCode.NewConnection {
			t.Errorf("close code %d must not reconnect: %+v", closeCode.Code, closeCode)
		}
	}
}

func TestSendDoesNotBlockStatusWhileWaitingForConnection(t *testing.T) {
	gateway := &gatewayImpl{status: StatusReady}
	gateway.connMu.Lock()

	sendStarted := make(chan struct{})
	sendDone := make(chan error, 1)
	go func() {
		close(sendStarted)
		sendDone <- gateway.Send(context.Background(), OpcodeHeartbeat, GatewayMessageDataHeartbeat{})
	}()
	<-sendStarted

	// Give Send time to reach the connection lock held by this test.
	time.Sleep(10 * time.Millisecond)

	statusDone := make(chan Status, 1)
	go func() {
		statusDone <- gateway.Status()
	}()

	statusBlocked := false
	select {
	case status := <-statusDone:
		if status != StatusReady {
			t.Errorf("unexpected gateway status: %v", status)
		}
	case <-time.After(100 * time.Millisecond):
		statusBlocked = true
	}

	gateway.connMu.Unlock()

	if err := <-sendDone; !errors.Is(err, ErrGatewayNotConnected) {
		t.Errorf("expected ErrGatewayNotConnected, got %v", err)
	}
	if statusBlocked {
		<-statusDone
		t.Fatal("Status was blocked by Send while Send was waiting for the connection lock")
	}
}

func newTestVoiceGateway(cfg gatewayConfig) (*gatewayImpl, context.CancelFunc) {
	cfg.apply(nil)
	ctx, cancel := context.WithCancel(context.Background())
	return &gatewayImpl{
		config:           cfg,
		status:           StatusReady,
		closeHandlerFunc: func(Gateway, error) {},
		lifetimeCtx:      ctx,
		lifetimeCancel:   cancel,
	}, cancel
}

func dialTestWebSocket(t *testing.T, handler func(*websocket.Conn)) (*httptest.Server, *websocket.Conn) {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade failed: %v", err)
			return
		}
		defer func() {
			if closeErr := conn.Close(); closeErr != nil {
				t.Logf("server websocket close error: %v", closeErr)
			}
		}()
		handler(conn)
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	return srv, conn
}

func TestSendHeartbeatErrorHandling(t *testing.T) {
	t.Run("not connected does not reconnect", func(t *testing.T) {
		g, cancel := newTestVoiceGateway(defaultGatewayConfig())
		defer cancel()

		g.sendHeartbeat(time.Second)

		if got := g.Status(); got != StatusReady {
			t.Fatalf("expected status %v when not connected, got %v", StatusReady, got)
		}
	})

	t.Run("write error triggers reconnect", func(t *testing.T) {
		done := make(chan struct{})
		_, conn := dialTestWebSocket(t, func(*websocket.Conn) {
			<-done
		})
		t.Cleanup(func() { close(done) })
		if err := conn.Close(); err != nil {
			t.Fatalf("close client conn: %v", err)
		}

		g, cancel := newTestVoiceGateway(defaultGatewayConfig())
		cancel()
		g.conn = conn

		g.sendHeartbeat(time.Second)

		if got := g.Status(); got != StatusDisconnected {
			t.Fatalf("expected status %v after write error, got %v", StatusDisconnected, got)
		}
	})
}

func TestSendHeartbeatBeforeReadyRecordsSentTime(t *testing.T) {
	receivedOp := make(chan Opcode, 1)
	done := make(chan struct{})
	_, conn := dialTestWebSocket(t, func(serverConn *websocket.Conn) {
		defer close(done)
		var msg GatewayMessage
		if err := serverConn.ReadJSON(&msg); err != nil {
			t.Errorf("read heartbeat: %v", err)
			return
		}
		receivedOp <- msg.Op
		hb, ok := msg.D.(GatewayMessageDataHeartbeat)
		if !ok {
			t.Errorf("unexpected heartbeat data type: %T", msg.D)
			return
		}
		if err := serverConn.WriteJSON(GatewayMessage{
			Op: OpcodeHeartbeatACK,
			D:  GatewayMessageDataHeartbeatACK{T: hb.T},
		}); err != nil {
			t.Errorf("write heartbeat ack: %v", err)
		}
	})
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Logf("client websocket close error: %v", err)
		}
		<-done
	})

	g, cancel := newTestVoiceGateway(defaultGatewayConfig())
	defer cancel()
	g.conn = conn
	g.status = StatusWaitingForReady

	g.sendHeartbeat(time.Second)

	select {
	case op := <-receivedOp:
		if op != OpcodeHeartbeat {
			t.Fatalf("expected opcode %v, got %v", OpcodeHeartbeat, op)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for heartbeat message")
	}

	sent, _ := g.heartbeatTimes()
	if sent.IsZero() {
		t.Fatal("expected lastHeartbeatSent to be recorded")
	}
}
