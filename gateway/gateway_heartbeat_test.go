package gateway

import (
	"testing"
	"time"
)

type ackOnWriteTransport struct {
	g *gatewayImpl
}

func (t *ackOnWriteTransport) ReceiveMessage() (*rawMessage, error) { return nil, nil }
func (t *ackOnWriteTransport) WriteClose(int, string) error         { return nil }
func (t *ackOnWriteTransport) Close() error                         { return nil }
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

	g.sendHeartbeat()

	sent, received := g.heartbeatTimes()
	if sent.IsZero() || received.IsZero() {
		t.Fatalf("expected non-zero heartbeat times, got sent=%v received=%v", sent, received)
	}
	if sent.After(received) {
		t.Fatalf("expected lastHeartbeatSent (%v) not to be after lastHeartbeatReceived (%v)", sent, received)
	}
}
