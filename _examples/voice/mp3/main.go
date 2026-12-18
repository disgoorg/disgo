package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/snowflake/v2"
	"github.com/hajimehoshi/go-mp3"
	"github.com/kazzmir/opus-go/opus"
	"github.com/thomas-vilte/dave-go/session"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/voice"

	"github.com/disgoorg/disgo/_examples/voice/assets"
)

const (
	SampleRate = 48000
	Channels   = 2
)

var (
	token     = os.Getenv("disgo_token")
	guildID   = snowflake.GetEnv("disgo_guild_id")
	channelID = snowflake.GetEnv("disgo_channel_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithIntents(gateway.IntentGuildVoiceStates)),
		bot.WithEventListenerFunc(func(e *events.Ready) {
			go play(e.Client())
		}),
		bot.WithVoiceManagerConfigOpts(
			voice.WithDaveSessionCreateFunc(session.CreateFunc()),
		),
	)
	if err != nil {
		slog.Error("error creating client", slog.Any("err", err))
		return
	}

	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client.Close(closeCtx)
	}()

	if err = client.OpenGateway(ctx); err != nil {
		slog.Error("error while connecting to gateway", slog.Any("err", err))
		return
	}

	slog.Info("example is now running. Press CTRL-C to exit.")
	<-ctx.Done()
}

func play(client *bot.Client) {
	conn := client.VoiceManager.CreateConn(guildID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := conn.Open(ctx, channelID, false, false); err != nil {
		slog.Error("error while connecting to voice channel", slog.Any("err", err))
		return
	}

	if err := conn.SetSpeaking(ctx, voice.SpeakingFlagMicrophone); err != nil {
		slog.Error("error while setting speaking flag", slog.Any("err", err))
		return
	}

	provider, err := newOpusFrameProvider(assets.TestMP3)
	if err != nil {
		slog.Error("error while creating opus frame provider", slog.Any("err", err))
		return
	}

	conn.SetOpusFrameProvider(provider)
}

// newOpusFrameProvider returns a [voice.OpusFrameProvider] which plays the mp3 data on repeat.
func newOpusFrameProvider(data []byte) (voice.OpusFrameProvider, error) {
	rc := newReadCanceller(bytes.NewReader(data))

	decoder, err := mp3.NewDecoder(rc)
	if err != nil {
		return nil, err
	}

	encoder, err := opus.NewEncoder(SampleRate, Channels, opus.ApplicationVoIP)
	if err != nil {
		return nil, err
	}

	return &mp3Reader{
		data:    data,
		rc:      rc,
		decoder: decoder,
		encoder: encoder,
		opusBuf: make([]byte, 4000),
	}, nil
}

var _ voice.OpusFrameProvider = (*mp3Reader)(nil)

type mp3Reader struct {
	data    []byte
	rc      *readCanceller
	decoder *mp3.Decoder
	encoder *opus.Encoder
	opusBuf []byte
}

func (m *mp3Reader) ProvideOpusFrame() ([]byte, error) {
	neededBytes := voice.OpusFrameSize * Channels * 2

	pcmBytes := make([]byte, neededBytes)
	n, err := io.ReadFull(m.decoder, pcmBytes)
	if n == 0 && errors.Is(err, io.EOF) {
		slog.Info("reached end of mp3 data, starting over")
		if err = m.restart(); err != nil {
			return nil, err
		}
		n, err = io.ReadFull(m.decoder, pcmBytes)
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		if n == 0 {
			return nil, io.EOF
		}
		// zero-pad the last frame, the next call starts over
		clear(pcmBytes[n:])
	} else if err != nil {
		return nil, err
	}

	pcm := bytesToInt16LE(pcmBytes)

	nn, err := m.encoder.Encode(pcm, voice.OpusFrameSize, m.opusBuf)
	if err != nil {
		return nil, err
	}

	return m.opusBuf[:nn], nil
}

// restart decodes the mp3 data from the beginning again.
func (m *mp3Reader) restart() error {
	m.rc.r = bytes.NewReader(m.data)
	decoder, err := mp3.NewDecoder(m.rc)
	if err != nil {
		return err
	}
	m.decoder = decoder
	return nil
}

func (m *mp3Reader) Close() {
	m.rc.Close()
	m.encoder.Close()
}

func bytesToInt16LE(b []byte) []int16 {
	ints := make([]int16, len(b)/2)
	for i := range ints {
		ints[i] = int16(binary.LittleEndian.Uint16(b[i*2:]))
	}
	return ints
}

type readCanceller struct {
	r      io.Reader
	ctx    context.Context
	cancel context.CancelFunc
}

func newReadCanceller(r io.Reader) *readCanceller {
	ctx, cancel := context.WithCancel(context.Background())
	return &readCanceller{
		r:      r,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (rc *readCanceller) Read(p []byte) (n int, err error) {
	select {
	case <-rc.ctx.Done():
		return 0, io.EOF
	default:
		return rc.r.Read(p)
	}
}

func (rc *readCanceller) Close() {
	rc.cancel()
}
