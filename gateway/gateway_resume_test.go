package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

// A resume that fails before Resumed keeps the session, so the next connection resumes too.
func TestInterruptedResumeKeepsSession(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		interrupt func(conn *websocket.Conn)
		want      Opcode
	}{
		"connection lost":       {func(conn *websocket.Conn) { _ = conn.NetConn().Close() }, OpcodeResume},
		"reconnect":             {func(conn *websocket.Conn) { send(conn, `{"op":7,"d":null}`) }, OpcodeResume},
		"resumable session":     {func(conn *websocket.Conn) { send(conn, `{"op":9,"d":true}`) }, OpcodeResume},
		"unknown error":         {func(conn *websocket.Conn) { closeWith(conn, 4000) }, OpcodeResume},
		"session not resumable": {func(conn *websocket.Conn) { send(conn, `{"op":9,"d":false}`) }, OpcodeIdentify},
		"invalid sequence":      {func(conn *websocket.Conn) { closeWith(conn, 4007) }, OpcodeIdentify},
		"session timed out":     {func(conn *websocket.Conn) { closeWith(conn, 4009) }, OpcodeIdentify},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opcodes := make(chan Opcode, 10)
			var upgrader websocket.Upgrader
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()

				send(conn, `{"op":10,"d":{"heartbeat_interval":45000}}`)
				var message struct {
					Op Opcode `json:"op"`
				}
				if err = conn.ReadJSON(&message); err != nil {
					return
				}
				opcodes <- message.Op
				tt.interrupt(conn)
				_, _, _ = conn.ReadMessage()
			}))
			t.Cleanup(server.Close)

			url := "ws" + strings.TrimPrefix(server.URL, "http")
			openInBackground(t, WithURL(url), WithResumeURL(url), WithSessionID("session"), WithSequence(1))

			if op := <-opcodes; op != OpcodeResume {
				t.Fatalf("first connection sent opcode %d, want resume", op)
			}
			if got := <-opcodes; got != tt.want {
				t.Fatalf("second connection sent opcode %d, want %d", got, tt.want)
			}
		})
	}
}

func send(conn *websocket.Conn, message string) {
	_ = conn.WriteMessage(websocket.TextMessage, []byte(message))
}

func closeWith(conn *websocket.Conn, code int) {
	_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, ""))
}
