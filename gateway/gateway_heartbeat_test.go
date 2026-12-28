package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type ackOnWriteTransport struct {
	g *gatewayImpl
}

func (t *ackOnWriteTransport) ReceiveMessage() (*Message, error) { return nil, nil }
func (t *ackOnWriteTransport) WriteClose(int, string) error      { return nil }
func (t *ackOnWriteTransport) Close() error                      { return nil }
func (t *ackOnWriteTransport) WriteMessage(Message) error {
	t.g.setLastHeartbeatReceived(time.Now())
	time.Sleep(2 * time.Millisecond)
	return nil
}

func TestSendHeartbeatSetsSentBeforeWrite(t *testing.T) {
	g := New("token", nil, nil).(*gatewayImpl)
	g.status = StatusReady
	g.heartbeatInterval = time.Second
	g.conn = &ackOnWriteTransport{g: g}
	g.rateLimiter = NewRateLimiter()

	g.sendHeartbeat(g.conn)

	sent, received := g.heartbeatTimes()
	if sent.IsZero() || received.IsZero() {
		t.Fatalf("expected non-zero heartbeat times, got sent=%v received=%v", sent, received)
	}
	if sent.After(received) {
		t.Fatalf("expected lastHeartbeatSent (%v) not to be after lastHeartbeatReceived (%v)", sent, received)
	}
}

// The heartbeat and Discord close the connection at about the same moment, which must lead to a single reconnect.
func TestZombieAndCloseReconnectOnce(t *testing.T) {
	const (
		drops    = 20
		interval = 20 * time.Millisecond
	)

	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := connections.Add(1)
		conn, err := new(websocket.Upgrader).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_ = conn.WriteMessage(websocket.TextMessage, fmt.Appendf(nil, `{"op":10,"d":{"heartbeat_interval":%d}}`, interval.Milliseconds()))
		for {
			var message struct {
				Op Opcode `json:"op"`
			}
			if err = conn.ReadJSON(&message); err != nil {
				return
			}
			switch message.Op {
			case OpcodeIdentify:
				_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"READY","s":1,"d":{"session_id":"session"}}`))
			case OpcodeResume:
				_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"RESUMED","s":2,"d":{}}`))
			case OpcodeHeartbeat:
				if n > drops {
					_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":11}`))
					continue
				}
				// without an ACK the connection is a zombie one interval later, close it slightly before, at or after that
				time.Sleep(interval + time.Duration(n%11-5)*200*time.Microsecond)
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
		}
	}))
	t.Cleanup(server.Close)

	g := New("token", func(Gateway, EventType, int, EventData) {}, func(_ Gateway, err error) {
		t.Errorf("close handler called: %v", err)
	},
		WithURL("ws"+strings.TrimPrefix(server.URL, "http")),
		WithLogger(slog.New(slog.DiscardHandler)),
		WithCompression(CompressionNone),
		WithIdentifyRateLimiter(NewIdentifyRateLimiter(WithIdentifyWait(0))),
	)
	if err := g.Open(t.Context()); err != nil {
		t.Fatalf("failed to open gateway: %v", err)
	}
	t.Cleanup(func() { g.Close(context.Background()) })

	for deadline := time.Now().Add(10 * time.Second); connections.Load() <= drops && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	// a second reconnect loop retries after a second, give it time to show up
	time.Sleep(1500 * time.Millisecond)

	if got := connections.Load(); got != drops+1 || g.Status() != StatusReady {
		t.Errorf("got %d connections and status %s, want %d and %s", got, g.Status(), drops+1, StatusReady)
	}
}
