package gateway

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/gorilla/websocket"
	"github.com/klauspost/compress/zlib"
	"github.com/klauspost/compress/zstd"
)

// CompressionType defines the compression mechanism to use for a gateway connection.
//
// See: https://discord.com/developers/docs/events/gateway#encoding-and-compression
type CompressionType string

// Compression types.
const (
	// CompressionNone disables compression.
	CompressionNone CompressionType = ""
	// CompressionZlibPayload enables payload compression, which compresses some events sent by Discord using zlib.
	//
	// See: https://discord.com/developers/docs/events/gateway#payload-compression
	CompressionZlibPayload CompressionType = "zlib-payload"
	// CompressionZlibStream enables zlib-stream transport compression, which compresses all packets sent by Discord.
	//
	// See: https://discord.com/developers/docs/events/gateway#zlib-stream
	CompressionZlibStream CompressionType = "zlib-stream"
	// CompressionZstdStream enables zstd-stream transport compression, which compresses all packets sent by Discord.
	//
	// See: https://discord.com/developers/docs/events/gateway#zstd-stream
	CompressionZstdStream CompressionType = "zstd-stream"
)

// IsStreamCompression returns whether the compression affects the whole stream.
func (t CompressionType) IsStreamCompression() bool {
	return t == CompressionZstdStream || t == CompressionZlibStream
}

// IsPayloadCompression returns whether the compression affects only payloads.
func (t CompressionType) IsPayloadCompression() bool {
	return t == CompressionZlibPayload
}

// String returns the [CompressionType] as a string, or "none" for [CompressionNone].
func (t CompressionType) String() string {
	if t == CompressionNone {
		return "none"
	}
	return string(t)
}

func newTransport(typ CompressionType, conn *websocket.Conn, logger *slog.Logger, keepRawD bool) transport {
	switch typ {
	case CompressionZlibStream:
		t := newZlibStreamTransport(conn, logger)
		t.keepRawD = keepRawD
		return t
	case CompressionZstdStream:
		t := newZstdStreamTransport(conn, logger)
		t.keepRawD = keepRawD
		return t
	default:
		// zlibPayloadTransport supports both compressed (using zlib)
		// and uncompressed payloads
		//
		// The identify payload will state whether (some) payloads
		// will be compressed or not
		t := newZlibPayloadTransport(conn, logger)
		t.keepRawD = keepRawD
		return t
	}
}

var syncFlush = []byte{0x00, 0x00, 0xff, 0xff}

// transport is an abstraction over the underlying websocket connection to handle payload decompression.
//
//   - [zstdStreamTransport]: for connections using zstd-stream compression.
//   - [zlibStreamTransport]: for connections using zlib-stream compression.
//   - [zlibPayloadTransport]: for connections using zlib payload compression or no compression.
type transport interface {
	// ReceiveMessage returns the complete received [Message]. [Message] will be nil if it failed to parse it
	ReceiveMessage() (*Message, error)
	// WriteMessage writes a byte message to the underlying connection
	WriteMessage(message Message) error
	// WriteClose writes a close message to the underlying connection
	WriteClose(code int, message string) error
	// Close will free all resources and close the underlying connection
	Close() error
}

type baseTransport struct {
	conn   *websocket.Conn
	logger *slog.Logger
	closed atomic.Bool
	// keepRawD is whether received messages keep [Message.RawD], which is only needed for [EventRaw].
	keepRawD bool
	// decoder is reused for messages, so its buffer is not allocated for every message.
	// It is dropped after large messages, so the buffer of a large GUILD_CREATE is not kept around.
	decoder *jsontext.Decoder
	counter countingReader
}

// closeConn closes the underlying connection. websocket.Conn keeps returning frames it already
// buffered after being closed, so ReceiveMessage has to check closed to stop delivering them.
func (t *baseTransport) closeConn() error {
	t.closed.Store(true)
	return t.conn.Close()
}

// maxReusedDecoderSize is the size of a message after which the decoder of a transport is not reused.
const maxReusedDecoderSize = 1 << 20

// countingReader counts the bytes read from r.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

func (t *baseTransport) parseMessage(r io.Reader) (*Message, error) {
	if t.logger.Enabled(context.Background(), slog.LevelDebug) {
		buff := new(bytes.Buffer)
		r = io.TeeReader(r, buff)
		// This might seem a bit weird, but it's done such that it will print the
		// same data that the json decoder used, as not all data will end with an EOF
		defer func() {
			if buff.Len() > 0 {
				t.logger.Debug("received gateway message", slog.String("data", buff.String()))
			}
		}()
	}

	// A jsontext.Decoder reads exactly one JSON value. The stream transports never return io.EOF
	// at the end of a message, so reading until io.EOF (like json.UnmarshalRead) would fail.
	t.counter = countingReader{r: r}
	if t.decoder == nil {
		t.decoder = jsontext.NewDecoder(&t.counter)
	} else {
		t.decoder.Reset(&t.counter)
	}
	var message Message
	err := message.unmarshalFrom(t.decoder, t.keepRawD)
	t.counter.r = nil
	if t.counter.n > maxReusedDecoderSize {
		t.decoder = nil
	}
	if err != nil {
		t.logger.Error("error while parsing gateway message", slog.Any("err", err))
		return nil, nil
	}

	return &message, nil
}

func (t *baseTransport) WriteMessage(message Message) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	if t.logger.Enabled(context.Background(), slog.LevelDebug) {
		t.logger.Debug("sending gateway message", slog.String("data", string(data)))
	}
	return t.conn.WriteMessage(websocket.TextMessage, data)
}

func (t *baseTransport) WriteClose(code int, message string) error {
	return t.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, message))
}

// pipeBuffer acts like a buffered pipe: it will return all the stored information, but
// avoid sending an EOF, as there can be more information still to come.
//
// It is important we don't embed bytes.Buffer, otherwise certain libs (ie, compress/zstd)
// will try to optimize the decompression using the .Bytes() and .Len() methods available
// in bytes.Buffer, making it impossible for us to prevent reporting an EOF.
type pipeBuffer struct{ buffer bytes.Buffer }

// Read reads the next len(p) bytes from the buffer or until the buffer
// is drained. The return value n is the number of bytes read; err is always nil.
func (r *pipeBuffer) Read(p []byte) (int, error) {
	n, err := r.buffer.Read(p)
	if err == io.EOF {
		return n, nil
	}
	return n, err
}

// Write appends the contents of p to the buffer, growing the buffer as
// needed. If the buffer becomes too large, Write will panic with [ErrTooLarge].
func (r *pipeBuffer) Write(p []byte) {
	_, _ = r.buffer.Write(p)
}

// Reset resets the buffer to be empty, but it retains the underlying
// storage for use by future writes.
func (r *pipeBuffer) Reset() {
	r.buffer.Reset()
}

// zstdStreamTransport implements zstd-stream compression.
// See: https://discord.com/developers/docs/events/gateway#zstd-stream
type zstdStreamTransport struct {
	baseTransport

	inflator *zstd.Decoder
	buffer   *pipeBuffer
}

func newZstdStreamTransport(conn *websocket.Conn, logger *slog.Logger) *zstdStreamTransport {
	return &zstdStreamTransport{
		baseTransport: baseTransport{
			conn:   conn,
			logger: logger,
		},
		buffer: new(pipeBuffer),
	}
}

func (t *zstdStreamTransport) ReceiveMessage() (*Message, error) {
	mt, data, err := t.conn.ReadMessage()
	if err != nil {
		return nil, err
	}
	if t.closed.Load() {
		return nil, net.ErrClosed
	}

	if mt != websocket.BinaryMessage {
		return nil, fmt.Errorf("expected binary message, received %d", mt)
	}

	t.buffer.Write(data)

	if t.inflator == nil {
		t.inflator, err = zstd.NewReader(t.buffer, zstd.WithDecoderConcurrency(1))
		if err != nil {
			return nil, err
		}
	}

	defer t.buffer.Reset()
	return t.parseMessage(t.inflator)
}

func (t *zstdStreamTransport) Close() error {
	connClose := t.closeConn()
	t.buffer.Reset()
	// Dropped rather than closed. Close tears down decoder state that the read loop may be in
	// the middle of using, which is a nil dereference inside the decoder rather than an error.
	// Nothing leaks: WithDecoderConcurrency(1) above means the decoder runs synchronously with
	// no goroutines of its own, so it is ordinary garbage once the transport lets go of it.
	t.inflator = nil
	return connClose
}

// zlibStreamTransport implements zlib-stream compression.
// See: https://discord.com/developers/docs/events/gateway#zlib-stream
type zlibStreamTransport struct {
	baseTransport

	inflator io.ReadCloser
	buffer   *pipeBuffer
}

func newZlibStreamTransport(conn *websocket.Conn, logger *slog.Logger) *zlibStreamTransport {
	return &zlibStreamTransport{
		baseTransport: baseTransport{
			conn:   conn,
			logger: logger,
		},
		buffer: new(pipeBuffer),
	}
}

func isFrameEnd(data []byte) bool {
	if len(data) < 4 {
		return false
	}

	return bytes.Equal(data[len(data)-4:], syncFlush)
}

func (t *zlibStreamTransport) ReceiveMessage() (*Message, error) {
	for {
		mt, data, err := t.conn.ReadMessage()
		if err != nil {
			return nil, err
		}
		if t.closed.Load() {
			return nil, net.ErrClosed
		}
		if mt != websocket.BinaryMessage {
			return nil, fmt.Errorf("expected binary message, received %d", mt)
		}

		t.buffer.Write(data)

		if isFrameEnd(data) {
			break
		}
	}

	if t.inflator == nil {
		var err error

		t.inflator, err = zlib.NewReader(t.buffer)
		if err != nil {
			return nil, err
		}
	}

	defer t.buffer.Reset()
	return t.parseMessage(t.inflator)
}

func (t *zlibStreamTransport) Close() error {
	connClose := t.closeConn()
	t.buffer.Reset()
	// Same as the zstd transport: dropped rather than closed, so nothing tears down state the
	// read loop may still be using. zlib's reader holds no goroutines either.
	t.inflator = nil
	return connClose
}

// zlibPayloadTransport implements both no compression and payload zlib compression.
// See: https://discord.com/developers/docs/events/gateway#payload-compression
type zlibPayloadTransport struct {
	baseTransport
}

func newZlibPayloadTransport(conn *websocket.Conn, logger *slog.Logger) *zlibPayloadTransport {
	return &zlibPayloadTransport{
		baseTransport: baseTransport{
			conn:   conn,
			logger: logger,
		},
	}
}

func (t *zlibPayloadTransport) ReceiveMessage() (*Message, error) {
	mt, r, err := t.conn.NextReader()
	if err != nil {
		return nil, err
	}
	if t.closed.Load() {
		return nil, net.ErrClosed
	}

	if mt == websocket.BinaryMessage {
		reader, err := zlib.NewReader(r)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress zlib: %w", err)
		}
		defer func() {
			_ = reader.Close()
		}()
		r = reader
	}

	return t.parseMessage(r)
}

func (t *zlibPayloadTransport) Close() error {
	return t.closeConn()
}
