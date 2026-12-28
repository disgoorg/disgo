package gateway

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// newInvalidSessionServer refuses the first refused connections and answers every later one with an invalid session.
// It reports when each connection was made and which opcode it sent.
func newInvalidSessionServer(t *testing.T, refused int) (string, <-chan attempt) {
	t.Helper()

	attempts := make(chan attempt, 10)
	var upgrader websocket.Upgrader
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if refused > 0 {
			refused--
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		at := time.Now()
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":10,"d":{"heartbeat_interval":45000}}`))
		var message struct {
			Op Opcode `json:"op"`
		}
		if err = conn.ReadJSON(&message); err != nil {
			return
		}
		attempts <- attempt{at: at, op: message.Op}
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"op":9,"d":false}`))
		_, _, _ = conn.ReadMessage()
	}))
	t.Cleanup(server.Close)

	return "ws" + strings.TrimPrefix(server.URL, "http"), attempts
}

type attempt struct {
	at time.Time
	op Opcode
}

func openInBackground(t *testing.T, opts ...ConfigOpt) {
	t.Helper()

	opts = append(opts,
		WithLogger(slog.New(slog.DiscardHandler)),
		WithCompression(CompressionNone),
		WithIdentifyRateLimiter(NewIdentifyRateLimiter(WithIdentifyWait(0))),
	)
	g := New("token", func(Gateway, EventType, int, EventData) {}, nil, opts...)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = g.Open(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
}

func nextAttempt(t *testing.T, attempts <-chan attempt, op Opcode) time.Time {
	t.Helper()

	select {
	case a := <-attempts:
		if a.op != op {
			t.Fatalf("got opcode %d, want %d", a.op, op)
		}
		return a.at
	case <-time.After(10 * time.Second):
		t.Fatalf("no connection with opcode %d", op)
		return time.Time{}
	}
}

func TestExpiredSessionResetsReconnectDelay(t *testing.T) {
	t.Parallel()

	// two refused connections bring the next delay to 4s
	url, attempts := newInvalidSessionServer(t, 2)
	openInBackground(t, WithURL(url), WithResumeURL(url), WithSessionID("session"), WithSequence(1))

	resumed := nextAttempt(t, attempts, OpcodeResume)
	identified := nextAttempt(t, attempts, OpcodeIdentify)
	if wait := identified.Sub(resumed); wait > 3*time.Second {
		t.Fatalf("identified %s after the session expired, want about 1s", wait)
	}
}

func TestInvalidIdentifyKeepsBackingOff(t *testing.T) {
	t.Parallel()

	url, attempts := newInvalidSessionServer(t, 0)
	openInBackground(t, WithURL(url))

	nextAttempt(t, attempts, OpcodeIdentify)
	second := nextAttempt(t, attempts, OpcodeIdentify)
	third := nextAttempt(t, attempts, OpcodeIdentify)
	if wait := third.Sub(second); wait < 2*time.Second {
		t.Fatalf("identified again after %s, want at least 2s", wait)
	}
}
