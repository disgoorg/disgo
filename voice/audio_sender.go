package voice

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"
)

// SilenceAudioFrame is a 20ms opus frame of silence.
var SilenceAudioFrame = []byte{0xF8, 0xFF, 0xFE}

const (
	// OpusFrameSizeMs is the size of an opus frame in milliseconds.
	OpusFrameSizeMs = 20

	// OpusFrameSize is the number of samples per channel in a 20ms opus frame at 48kHz.
	OpusFrameSize = 960

	// OpusFrameSizeBytes is the size in bytes of a 20ms frame of 16-bit stereo PCM audio. It is used as the maximum opus frame buffer size.
	OpusFrameSizeBytes = OpusFrameSize * 2 * 2
)

type (
	// AudioSenderCreateFunc is used to create a new [AudioSender] sending audio to the given [Conn].
	AudioSenderCreateFunc func(logger *slog.Logger, provider OpusFrameProvider, conn Conn) AudioSender

	// AudioSender is used to send audio to a [Conn].
	AudioSender interface {
		// Open starts sending audio in a new goroutine.
		Open()
		// Close stops sending audio and closes the [OpusFrameProvider].
		Close()
	}

	// OpusFrameProvider is used to provide opus frames to an [AudioSender].
	OpusFrameProvider interface {
		// ProvideOpusFrame provides an opus frame to the [AudioSender].
		ProvideOpusFrame() ([]byte, error)

		// Close closes the [OpusFrameProvider].
		Close()
	}
)

// NewAudioSender creates a new [AudioSender] sending audio from the given [OpusFrameProvider] to the given [Conn].
func NewAudioSender(logger *slog.Logger, opusProvider OpusFrameProvider, conn Conn) AudioSender {
	return &defaultAudioSender{
		logger:       logger,
		opusProvider: opusProvider,
		conn:         conn,
		silentFrames: 5,
	}
}

type defaultAudioSender struct {
	logger       *slog.Logger
	opusProvider OpusFrameProvider
	conn         Conn

	// mu guards cancelFunc and closed, Open and Close can be called from different goroutines
	mu         sync.Mutex
	cancelFunc context.CancelFunc
	closed     bool

	silentFrames      int
	sentSpeakingStop  bool
	sentSpeakingStart bool
}

func (s *defaultAudioSender) Open() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.cancelFunc != nil {
		return
	}

	// create the cancel func before starting the goroutine, so a Close right after Open always finds it
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelFunc = cancel
	go s.open(ctx)
}

func (s *defaultAudioSender) open(ctx context.Context) {
	defer s.logger.Debug("closing audio sender")
	lastFrameSent := time.Now().UnixMilli()
loop:
	for {
		select {
		case <-ctx.Done():
			break loop

		default:
			s.send()
			sleepTime := time.Duration(int64(OpusFrameSizeMs) - (time.Now().UnixMilli() - lastFrameSent))
			if sleepTime > 0 {
				time.Sleep(sleepTime * time.Millisecond)
			}
			if time.Now().UnixMilli() < lastFrameSent+int64(OpusFrameSizeMs)*3 {
				lastFrameSent += int64(OpusFrameSizeMs)
			} else {
				lastFrameSent = time.Now().UnixMilli()
			}
		}
	}
}

func (s *defaultAudioSender) send() {
	if s.opusProvider == nil {
		return
	}
	// pause while (re)connecting, e.g. after being moved to another channel. The new connection needs a new speaking event.
	if s.conn.Gateway().Status() != StatusReady {
		s.sentSpeakingStart = false
		return
	}
	// we only pull frames when they can be sent encrypted, see canSendAudio
	if !canSendAudio(s.conn.Gateway(), s.conn.DAVE()) {
		return
	}

	opus, err := s.opusProvider.ProvideOpusFrame()
	if err != nil && err != io.EOF {
		s.logger.Error("error while reading opus frame", slog.Any("err", err))
		return
	}
	if len(opus) == 0 {
		if s.silentFrames > 0 {
			if _, err = s.conn.UDP().Write(SilenceAudioFrame); err != nil {
				s.handleErr(err)
			}
			s.silentFrames--
		} else if !s.sentSpeakingStop {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err = s.conn.SetSpeaking(ctx, SpeakingFlagNone); err != nil {
				s.handleErr(err)
			}
			s.sentSpeakingStop = true
			s.sentSpeakingStart = false
		}
		return
	}

	if !s.sentSpeakingStart {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err = s.conn.SetSpeaking(ctx, SpeakingFlagMicrophone); err != nil {
			s.handleErr(err)
		}
		s.sentSpeakingStart = true
		s.sentSpeakingStop = false
	}
	// every pause in the audio needs its own silence frames
	s.silentFrames = 5

	if _, err = s.conn.UDP().Write(opus); err != nil {
		s.handleErr(err)
	}
}

func (s *defaultAudioSender) handleErr(err error) {
	// the connection is being reopened, the conn closes the sender when it's closed for good
	if errors.Is(err, net.ErrClosed) || errors.Is(err, ErrGatewayNotConnected) {
		s.sentSpeakingStart = false
		return
	}
	s.logger.Error("failed to send audio", slog.Any("err", err))
}

func (s *defaultAudioSender) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	cancel := s.cancelFunc
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if s.opusProvider != nil {
		s.opusProvider.Close()
	}
}
