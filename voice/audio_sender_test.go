package voice

import (
	"context"
	"log/slog"
	"reflect"
	"testing"

	"github.com/disgoorg/godave"
)

type senderConnStub struct {
	Conn
	gateway Gateway
	udp     UDPConn
	dave    godave.Session
}

func (c *senderConnStub) Gateway() Gateway                                 { return c.gateway }
func (c *senderConnStub) UDP() UDPConn                                     { return c.udp }
func (c *senderConnStub) DAVE() godave.Session                             { return c.dave }
func (c *senderConnStub) SetSpeaking(context.Context, SpeakingFlags) error { return nil }

type readyGatewayStub struct{ gatewayStub }

func (*readyGatewayStub) Status() Status           { return StatusReady }
func (*readyGatewayStub) DaveProtocolVersion() int { return 0 }

type recordingUDPStub struct {
	udpConnStub
	written [][]byte
}

func (u *recordingUDPStub) Write(p []byte) (int, error) {
	u.written = append(u.written, p)
	return len(p), nil
}

type framesProvider struct{ frames [][]byte }

func (p *framesProvider) ProvideOpusFrame() ([]byte, error) {
	frame := p.frames[0]
	p.frames = p.frames[1:]
	return frame, nil
}

func (*framesProvider) Close() {}

func TestAudioSenderSendsSilenceAfterEveryPause(t *testing.T) {
	audio := []byte{1}
	// two pauses of 3 frames, then one longer than the 5 silence frames
	frames := [][]byte{audio, nil, nil, nil, audio, nil, nil, nil, audio, nil, nil, nil, nil, nil, nil}

	udp := &recordingUDPStub{}
	conn := &senderConnStub{gateway: &readyGatewayStub{}, udp: udp}
	sender := NewAudioSender(slog.Default(), &framesProvider{frames: frames}, conn).(*defaultAudioSender)
	for range frames {
		sender.send()
	}

	s := SilenceAudioFrame
	want := [][]byte{audio, s, s, s, audio, s, s, s, audio, s, s, s, s, s}
	if !reflect.DeepEqual(udp.written, want) {
		t.Fatalf("written frames = %v, want %v", udp.written, want)
	}
}
