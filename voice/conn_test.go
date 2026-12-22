package voice

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/disgoorg/godave"
	"github.com/disgoorg/snowflake/v2"
	"github.com/gorilla/websocket"

	"github.com/disgoorg/disgo/discord"
	botgateway "github.com/disgoorg/disgo/gateway"
)

func testConnConfig() connConfig {
	cfg := defaultConnConfig()
	cfg.apply(nil)
	return cfg
}

func TestHandleGatewayCloseStartsFreshConnection(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "invalid session",
			err:  &websocket.CloseError{Code: GatewayCloseEventCodeSessionNoLongerValid.Code},
		},
		{
			name: "resume attempts exhausted",
			err:  errors.New("voice endpoint is unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gateway := &gatewayStub{}
			udp := &udpConnStub{}
			var updates []*snowflake.ID
			var stateAtUpdate State
			var removed bool
			var conn *connImpl

			conn = &connImpl{
				config: testConnConfig(),
				state: State{
					GuildID:   1,
					UserID:    2,
					ChannelID: 3,
					SessionID: "old-session",
					Token:     "old-token",
					Endpoint:  "old.discord.media",
				},
				gateway: gateway,
				udp:     udp,
				voiceStateUpdateFunc: func(_ context.Context, _ snowflake.ID, channelID *snowflake.ID, _ bool, _ bool) error {
					updates = append(updates, channelID)
					if channelID != nil {
						stateAtUpdate = conn.state
						conn.openedFunc()
					}
					return nil
				},
				removeConnFunc: func() {
					removed = true
				},
			}

			conn.handleGatewayClose(gateway, tt.err)

			if len(updates) != 2 || updates[0] != nil || updates[1] == nil || *updates[1] != 3 {
				t.Fatalf("expected a leave and a join to channel 3, got %v", updates)
			}
			if stateAtUpdate.SessionID != "" || stateAtUpdate.Token != "" || stateAtUpdate.Endpoint != "" {
				t.Fatalf("expected cached voice credentials to be cleared, got %+v", stateAtUpdate)
			}
			if gateway.closeCalls != 0 {
				t.Errorf("expected reopened gateway to remain open, got %d close calls", gateway.closeCalls)
			}
			if udp.closeCalls != 1 {
				t.Errorf("expected stale UDP connection to be closed once, got %d close calls", udp.closeCalls)
			}
			if removed {
				t.Error("expected connection to remain registered")
			}
		})
	}
}

// Discord only sends a voice server update if the join changes the channel the bot is in.
func TestFreshSessionLeavesToGetANewVoiceServer(t *testing.T) {
	opened := make(chan State, 1)
	removed := false
	inChannel := snowflake.ID(3)
	endpoint := "new.discord.media"
	conn := &connImpl{
		config: testConnConfig(),
		state: State{
			GuildID:   1,
			UserID:    2,
			ChannelID: 3,
			SessionID: "old-session",
			Token:     "old-token",
			Endpoint:  "old.discord.media",
		},
		gateway:        &gatewayStub{opened: opened},
		udp:            &udpConnStub{},
		dave:           godave.NewNoopSession(slog.New(slog.DiscardHandler), "2", nil),
		removeConnFunc: func() { removed = true },
	}
	conn.voiceStateUpdateFunc = func(_ context.Context, _ snowflake.ID, channelID *snowflake.ID, _ bool, _ bool) error {
		conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
			GuildID:   1,
			UserID:    2,
			ChannelID: channelID,
			SessionID: "new-session",
		}})
		if channelID == nil {
			inChannel = 0
		} else if *channelID != inChannel {
			inChannel = *channelID
			conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{GuildID: 1, Token: "new-token", Endpoint: &endpoint})
		}
		return nil
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		conn.handleGatewayClose(conn.gateway, &websocket.CloseError{Code: GatewayCloseEventCodeSessionNoLongerValid.Code})
	}()

	select {
	case state := <-opened:
		if state.ChannelID != 3 || state.Endpoint != endpoint || state.SessionID != "new-session" {
			t.Fatalf("opened with the wrong state: %+v", state)
		}
	case <-time.After(time.Second):
		t.Fatal("did not connect to a new voice server")
	}
	conn.handleMessage(conn.gateway, OpcodeSessionDescription, 0, GatewayMessageDataSessionDescription{})
	<-done
	if removed {
		t.Error("the conn was removed")
	}
}

func TestVoiceGatewayWaitsForFreshStateAndServerUpdates(t *testing.T) {
	opened := make(chan State, 1)
	conn := &connImpl{
		config: testConnConfig(),
		state: State{
			GuildID:   1,
			UserID:    2,
			ChannelID: 3,
		},
		gateway: &gatewayStub{opened: opened},
	}
	endpoint := "new.discord.media"

	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{
		GuildID:  1,
		Token:    "new-token",
		Endpoint: &endpoint,
	})

	select {
	case state := <-opened:
		t.Fatalf("gateway opened before fresh voice state update: %+v", state)
	case <-time.After(20 * time.Millisecond):
	}

	channelID := snowflake.ID(3)
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID:   1,
		UserID:    2,
		ChannelID: &channelID,
		SessionID: "new-session",
	}})

	select {
	case state := <-opened:
		if state.SessionID != "new-session" || state.Token != "new-token" || state.Endpoint != endpoint {
			t.Fatalf("gateway opened with incomplete fresh state: %+v", state)
		}
	case <-time.After(time.Second):
		t.Fatal("gateway did not open after both fresh updates arrived")
	}
}

func TestVoiceServerChangeReconnectsWithoutVoiceStateUpdate(t *testing.T) {
	opened := make(chan State, 2)
	conn := &connImpl{
		config:         testConnConfig(),
		state:          State{GuildID: 1, UserID: 2},
		gateway:        &gatewayStub{opened: opened},
		udp:            &udpConnStub{},
		dave:           godave.NewNoopSession(slog.New(slog.DiscardHandler), "2", nil),
		removeConnFunc: func() {},
	}

	channelID := snowflake.ID(3)
	endpoint := "eze.discord.media"
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID:   1,
		UserID:    2,
		ChannelID: &channelID,
		SessionID: "session",
	}})
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{GuildID: 1, Token: "token", Endpoint: &endpoint})
	<-opened

	// Changing the channel's region: Discord ends the call with 4022 and only
	// sends a voice server update for the new server, the voice state stays.
	conn.handleGatewayClose(nil, &websocket.CloseError{Code: GatewayCloseEventCodeCallTerminated.Code})
	newEndpoint := "hkg.discord.media"
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{GuildID: 1, Token: "new-token", Endpoint: &newEndpoint})

	select {
	case state := <-opened:
		if state.Endpoint != newEndpoint || state.Token != "new-token" || state.ChannelID != channelID || state.SessionID != "session" {
			t.Fatalf("reconnected with the wrong state: %+v", state)
		}
	case <-time.After(time.Second):
		t.Fatal("did not reconnect to the new voice server")
	}
}

func TestVoiceServerUpdateAloneDoesNotReopenWithoutDisconnect(t *testing.T) {
	opened := make(chan State, 2)
	conn := &connImpl{
		config:         testConnConfig(),
		state:          State{GuildID: 1, UserID: 2},
		gateway:        &gatewayStub{opened: opened},
		udp:            &udpConnStub{},
		dave:           godave.NewNoopSession(slog.New(slog.DiscardHandler), "2", nil),
		removeConnFunc: func() {},
	}

	channelID := snowflake.ID(3)
	endpoint := "eze.discord.media"
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID:   1,
		UserID:    2,
		ChannelID: &channelID,
		SessionID: "session",
	}})
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{GuildID: 1, Token: "token", Endpoint: &endpoint})
	<-opened

	// The voice connection is still up, so another server update alone must not reopen it.
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{GuildID: 1, Token: "token", Endpoint: &endpoint})

	select {
	case state := <-opened:
		t.Fatalf("reopened on a repeated server update: %+v", state)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestStaleLeaveDoesNotTearDownJoiningConn(t *testing.T) {
	opened := make(chan State, 1)
	removed := false
	conn := &connImpl{
		config:         testConnConfig(),
		state:          State{GuildID: 1, UserID: 2},
		gateway:        &gatewayStub{opened: opened},
		udp:            &udpConnStub{},
		dave:           godave.NewNoopSession(slog.New(slog.DiscardHandler), "2", nil),
		removeConnFunc: func() { removed = true },
	}

	// The leave a previous conn of this guild sent on Close arrives first.
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID: 1,
		UserID:  2,
	}})
	if removed {
		t.Fatal("a stale leave removed the conn that is still joining")
	}

	channelID := snowflake.ID(3)
	endpoint := "new.discord.media"
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID:   1,
		UserID:    2,
		ChannelID: &channelID,
		SessionID: "new-session",
	}})
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{
		GuildID:  1,
		Token:    "new-token",
		Endpoint: &endpoint,
	})

	select {
	case <-opened:
	case <-time.After(time.Second):
		t.Fatal("gateway did not open after the stale leave")
	}
}

func TestLeaveAfterJoinTearsDownConn(t *testing.T) {
	opened := make(chan State, 1)
	removed := false
	gw := &gatewayStub{opened: opened}
	udp := &udpConnStub{}
	conn := &connImpl{
		config:         testConnConfig(),
		state:          State{GuildID: 1, UserID: 2},
		gateway:        gw,
		udp:            udp,
		dave:           godave.NewNoopSession(slog.New(slog.DiscardHandler), "2", nil),
		removeConnFunc: func() { removed = true },
	}

	channelID := snowflake.ID(3)
	endpoint := "new.discord.media"
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID:   1,
		UserID:    2,
		ChannelID: &channelID,
		SessionID: "session",
	}})
	conn.HandleVoiceServerUpdate(botgateway.EventVoiceServerUpdate{
		GuildID:  1,
		Token:    "token",
		Endpoint: &endpoint,
	})
	<-opened

	// Kicked once the gateway is open: the conn must close and unregister.
	conn.HandleVoiceStateUpdate(botgateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{
		GuildID: 1,
		UserID:  2,
	}})
	if !removed || gw.closeCalls == 0 || udp.closeCalls == 0 {
		t.Fatalf("a leave after joining did not tear down the conn: removed=%v gateway=%d udp=%d", removed, gw.closeCalls, udp.closeCalls)
	}
}

type gatewayStub struct {
	closeCalls int
	opened     chan State
}

func (*gatewayStub) SSRC() uint32 { return 0 }

func (*gatewayStub) DaveProtocolVersion() int { return -1 }

func (g *gatewayStub) Open(_ context.Context, state State) error {
	if g.opened != nil {
		g.opened <- state
	}
	return nil
}

func (g *gatewayStub) Close() { g.closeCalls++ }

func (*gatewayStub) CloseWithCode(int, string) {}

func (*gatewayStub) Status() Status { return StatusDisconnected }

func (*gatewayStub) Send(context.Context, Opcode, GatewayMessageData) error { return nil }

func (*gatewayStub) Latency() time.Duration { return 0 }

type udpConnStub struct {
	closeCalls int
}

func (*udpConnStub) LocalAddr() net.Addr { return nil }

func (*udpConnStub) RemoteAddr() net.Addr { return nil }

func (*udpConnStub) SetSecretKey(EncryptionMode, []byte) error { return nil }

func (*udpConnStub) SetDeadline(time.Time) error { return nil }

func (*udpConnStub) SetReadDeadline(time.Time) error { return nil }

func (*udpConnStub) SetWriteDeadline(time.Time) error { return nil }

func (*udpConnStub) Open(context.Context, string, int, uint32) (string, int, error) {
	return "", 0, nil
}

func (u *udpConnStub) Close() error {
	u.closeCalls++
	return nil
}

func (*udpConnStub) Read([]byte) (int, error) { return 0, nil }

func (*udpConnStub) ReadPacket() (*Packet, error) { return nil, nil }

func (*udpConnStub) Write([]byte) (int, error) { return 0, nil }
