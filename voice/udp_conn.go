package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/disgoorg/godave"
	"github.com/disgoorg/snowflake/v2"
)

const (
	// RTPHeaderSize is the size of the RTP header of a voice packet.
	//
	// See: https://discord.com/developers/docs/topics/voice-connections#transport-encryption-modes-voice-packet-structure
	RTPHeaderSize = 12

	// RTPVersionPadExtend is the first byte of the RTP header.
	// Bit index 0 and 1 represent the RTP Protocol version used. Discord uses the latest RTP protocol version, 2.
	// Bit index 2 represents whether we pad.
	// Bit index 3 represents if we use extensions.
	// Bit index 4 to 7 represent the CC or CSRC count. CSRC is Combined SSRC.
	RTPVersionPadExtend = 0x80

	// Masks for the bits described above, counted from the most significant bit
	// as RFC 3550 section 5.1 numbers them.
	rtpPaddingBit    = 0x20 // bit index 2
	rtpExtensionBit  = 0x10 // bit index 3
	rtpCSRCCountMask = 0x0F // bit index 4 to 7

	// RTPPayloadType is the payload type byte of the RTP header of a voice packet (0x78).
	//
	// See: https://discord.com/developers/docs/topics/voice-connections#transport-encryption-modes-voice-packet-structure
	RTPPayloadType = 0x78

	// MaxOpusFrameSize is the max size of an opus frame in bytes.
	MaxOpusFrameSize = 1400

	// UDPTimeout is the timeout for UDP connections.
	UDPTimeout = 30 * time.Second
)

// ErrDecryptionFailed is returned when the packet decryption fails.
var ErrDecryptionFailed = errors.New("decryption failed")

var (
	_ io.Reader      = UDPConn(nil)
	_ io.ReadCloser  = UDPConn(nil)
	_ io.Writer      = UDPConn(nil)
	_ io.WriteCloser = UDPConn(nil)
	_ net.Conn       = UDPConn(nil)
)

type (
	// UDPConnCreateFunc is a function that creates a [UDPConn].
	UDPConnCreateFunc func(daveSession godave.Session, ssrcLookup SsrcLookupFunc, opts ...UDPConnConfigOpt) UDPConn

	// SsrcLookupFunc is a function that returns the ID of the user for the given SSRC.
	SsrcLookupFunc func(ssrc uint32) snowflake.ID

	// UDPConn represents a UDP connection to Discord voice servers. It is used to send/receive voice packets to/from Discord.
	// It implements the [io.Reader], [io.Writer] and [io.Closer] interface.
	//
	// See: https://discord.com/developers/docs/topics/voice-connections#establishing-a-voice-udp-connection
	UDPConn interface {
		// LocalAddr returns the local network address, if known.
		LocalAddr() net.Addr

		// RemoteAddr returns the remote network address, if known.
		RemoteAddr() net.Addr

		// SetSecretKey sets the transport [EncryptionMode] and secret key used to encrypt and decrypt packets.
		SetSecretKey(encryptionMode EncryptionMode, secretKey []byte) error

		// SetDeadline sets the read and write deadlines for the [UDPConn] connection.
		SetDeadline(t time.Time) error

		// SetReadDeadline sets the read deadline for the [UDPConn] connection.
		SetReadDeadline(t time.Time) error

		// SetWriteDeadline sets the write deadline for the [UDPConn] connection.
		SetWriteDeadline(t time.Time) error

		// Open opens the [UDPConn] connection and performs IP discovery. It returns our external IP address and port.
		//
		// See: https://discord.com/developers/docs/topics/voice-connections#ip-discovery
		Open(ctx context.Context, ip string, port int, ssrc uint32) (string, int, error)

		// Close closes the [UDPConn] connection.
		Close() error

		// Read reads the opus data of a packet from the [UDPConn] connection into p. This implements the [io.Reader] interface.
		Read(p []byte) (int, error)

		// ReadPacket reads and decrypts the next voice [Packet] from the [UDPConn] connection.
		ReadPacket() (*Packet, error)

		// Write encrypts the given opus data and writes it as a voice packet to the [UDPConn] connection. This implements the [io.Writer] interface.
		Write(p []byte) (int, error)
	}

	// Packet is a voice packet received from Discord.
	//
	// See: https://discord.com/developers/docs/topics/voice-connections#transport-encryption-modes-voice-packet-structure
	Packet struct {
		// Type is the payload type of the packet.
		Type byte
		// Sequence is the sequence number of the packet.
		Sequence uint16
		// Timestamp is the timestamp of the packet.
		Timestamp uint32
		// SSRC is the SSRC of the user who sent the packet.
		SSRC uint32
		// HasExtension is whether the RTP header has an extension.
		HasExtension bool
		// ExtensionID is the profile-specific ID of the RTP header extension.
		ExtensionID int
		// Extension is the decrypted RTP header extension data.
		Extension []byte
		// CSRC are the contributing source identifiers of the packet.
		CSRC []uint32
		// HeaderSize is the size of the unencrypted RTP header including CSRCs and the extension preamble.
		HeaderSize int
		// Opus is the actual opus data of the packet.
		Opus []byte
	}
)

// NewUDPConn creates a new voice [UDPConn] with the given configuration.
func NewUDPConn(daveSession godave.Session, ssrcLookup SsrcLookupFunc, opts ...UDPConnConfigOpt) UDPConn {
	cfg := defaultUDPConnConfig()
	cfg.apply(opts)

	return &udpConnImpl{
		daveSession:   daveSession,
		ssrcLookup:    ssrcLookup,
		config:        cfg,
		receiveBuffer: make([]byte, 1400),
		decryptBuffer: make([]byte, 512),
		encryptBuffer: make([]byte, 512),
	}
}

type udpConnImpl struct {
	config udpConnConfig

	conn   net.Conn
	connMu sync.Mutex

	encrypter   Encrypter
	daveSession godave.Session
	ssrcLookup  SsrcLookupFunc

	header    [12]byte
	ssrc      uint32
	sequence  uint16
	timestamp uint32

	receiveBuffer []byte
	decryptBuffer []byte
	encryptBuffer []byte
}

func (u *udpConnImpl) LocalAddr() net.Addr {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	return u.conn.LocalAddr()
}

func (u *udpConnImpl) RemoteAddr() net.Addr {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	return u.conn.RemoteAddr()
}

func (u *udpConnImpl) SetSecretKey(encryptionMode EncryptionMode, secretKey []byte) error {
	e, err := NewEncrypter(encryptionMode, secretKey)
	if err != nil {
		return fmt.Errorf("failed to create encrypter: %w", err)
	}

	u.encrypter = e
	return nil
}

func (u *udpConnImpl) SetDeadline(t time.Time) error {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	return u.conn.SetDeadline(t)
}

func (u *udpConnImpl) SetReadDeadline(t time.Time) error {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	return u.conn.SetReadDeadline(t)
}

func (u *udpConnImpl) SetWriteDeadline(t time.Time) error {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	return u.conn.SetWriteDeadline(t)
}

func (u *udpConnImpl) Open(ctx context.Context, ip string, port int, ssrc uint32) (string, int, error) {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	host := net.JoinHostPort(ip, strconv.Itoa(port))
	u.config.Logger.Debug("Opening UDPConn connection", slog.String("host", host))
	var err error
	u.conn, err = u.config.Dialer.DialContext(ctx, "udp", host)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open UDPConn connection: %w", err)
	}

	// Build the IP discovery request payload.
	// See: https://discord.com/developers/docs/topics/voice-connections#ip-discovery
	sb := make([]byte, 74)
	binary.BigEndian.PutUint16(sb[:2], 1)      // 1 = send
	binary.BigEndian.PutUint16(sb[2:4], 70)    // 70 = length
	binary.BigEndian.PutUint32(sb[4:74], ssrc) // ssrc

	if err = u.conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", 0, fmt.Errorf("failed to set write deadline on UDPConn connection: %w", err)
	}
	defer func() {
		_ = u.conn.SetWriteDeadline(time.Time{})
	}()
	if _, err = u.conn.Write(sb); err != nil {
		return "", 0, fmt.Errorf("failed to write ssrc to UDPConn connection: %w", err)
	}

	rb := make([]byte, 74)
	if err = u.conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", 0, fmt.Errorf("failed to set read deadline on UDPConn connection: %w", err)
	}
	defer func() {
		_ = u.conn.SetReadDeadline(time.Time{})
	}()
	if _, err = u.conn.Read(rb); err != nil {
		return "", 0, fmt.Errorf("failed to read ip discovery from UDPConn connection: %w", err)
	}

	if binary.BigEndian.Uint16(rb[0:2]) != 2 {
		return "", 0, fmt.Errorf("invalid ip discovery response")
	}

	size := binary.BigEndian.Uint16(rb[2:4])
	if size != 70 {
		return "", 0, fmt.Errorf("invalid ip discovery response size")
	}

	returnedSSRC := binary.BigEndian.Uint32(rb[4:8])   // ssrc
	ourAddress := string(bytes.Trim(rb[8:72], "\x00")) // our ip (null-padded)
	ourPort := int(binary.BigEndian.Uint16(rb[72:74])) // our port

	if returnedSSRC != ssrc {
		return "", 0, fmt.Errorf("invalid ssrc in ip discovery response")
	}

	u.header[0] = RTPVersionPadExtend // Version + Flags
	u.header[1] = RTPPayloadType      // Payload Type
	// [2:4]  // Sequence
	// [4:8]  // Timestamp
	// [8:12] // SSRC

	binary.BigEndian.PutUint32(u.header[8:], ssrc) // SSRC

	u.ssrc = ssrc
	u.daveSession.AssignSsrcToCodec(ssrc, godave.CodecOpus)

	return ourAddress, ourPort, nil
}

func (u *udpConnImpl) Write(p []byte) (int, error) {
	// end-to-end encryption is expected but not established yet, drop the frame instead of sending it unencrypted
	if u.config.canSendFunc != nil && !u.config.canSendFunc() {
		return len(p), nil
	}

	u.connMu.Lock()
	conn := u.conn
	u.connMu.Unlock()

	binary.BigEndian.PutUint16(u.header[2:4], u.sequence)
	u.sequence++

	binary.BigEndian.PutUint32(u.header[4:8], u.timestamp)
	u.timestamp += OpusFrameSize

	bufferCap := u.daveSession.MaxEncryptedFrameSize(len(p))
	if cap(u.encryptBuffer) < bufferCap {
		u.encryptBuffer = slices.Grow(u.encryptBuffer[:0], bufferCap)
	}

	n, err := u.daveSession.Encrypt(u.ssrc, p, u.encryptBuffer[:bufferCap])
	if err != nil {
		return 0, fmt.Errorf("failed to encrypt packet: %w", err)
	}

	if _, err = conn.Write(u.encrypter.Encrypt(u.header, u.encryptBuffer[:n])); err != nil {
		return 0, fmt.Errorf("failed to write packet: %w", err)
	}

	return len(p), nil
}

func (u *udpConnImpl) Read(p []byte) (n int, err error) {
	packet, err := u.ReadPacket()
	if err != nil {
		return 0, err
	}
	return copy(p, packet.Opus), nil
}

func (u *udpConnImpl) ReadPacket() (*Packet, error) {
	u.connMu.Lock()
	conn := u.conn
	u.connMu.Unlock()

	for {
		n, err := conn.Read(u.receiveBuffer)
		if err != nil {
			return nil, fmt.Errorf("failed to read packet: %w", err)
		}

		if n < RTPHeaderSize {
			continue
		}

		packetType := u.receiveBuffer[1]
		if packetType != RTPPayloadType {
			// ignore non-voice packets
			continue
		}

		// RTP padding lives at the end of the payload, which is encrypted, so it
		// cannot be measured until after decryption. It is removed further down.
		hasPadding := (u.receiveBuffer[0] & rtpPaddingBit) != 0

		p := Packet{
			Type:         packetType,
			Sequence:     binary.BigEndian.Uint16(u.receiveBuffer[2:4]),
			Timestamp:    binary.BigEndian.Uint32(u.receiveBuffer[4:8]),
			SSRC:         binary.BigEndian.Uint32(u.receiveBuffer[8:RTPHeaderSize]),
			HasExtension: (u.receiveBuffer[0] & rtpExtensionBit) != 0,
			ExtensionID:  0,
			Extension:    nil,
			CSRC:         nil,
			HeaderSize:   0,
			Opus:         nil,
		}

		cc := int(u.receiveBuffer[0] & rtpCSRCCountMask)
		headerLen := RTPHeaderSize + (4 * cc)
		if n < headerLen {
			continue
		}

		p.CSRC = make([]uint32, cc)
		for i := range cc {
			p.CSRC[i] = binary.BigEndian.Uint32(u.receiveBuffer[RTPHeaderSize+i*4 : RTPHeaderSize+i*4+4])
		}

		var extensionLenWords uint16
		if p.HasExtension {
			if n < headerLen+4 {
				continue
			}
			p.ExtensionID = int(binary.BigEndian.Uint16(u.receiveBuffer[headerLen : headerLen+2]))
			extensionLenWords = binary.BigEndian.Uint16(u.receiveBuffer[headerLen+2 : headerLen+4])
			headerLen += 4
		}

		p.HeaderSize = headerLen
		if n < p.HeaderSize+4 {
			continue
		}

		decrypted, err := u.encrypter.Decrypt(p.HeaderSize, u.receiveBuffer[:n])
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt packet: %w", err)
		}

		var decryptedOffset int
		if p.HasExtension {
			extensionLen := int(extensionLenWords) * 4
			if decryptedOffset+extensionLen > len(decrypted) {
				continue
			}
			p.Extension = decrypted[decryptedOffset : decryptedOffset+extensionLen]
			decryptedOffset += extensionLen
		}

		decrypted = decrypted[decryptedOffset:]

		if hasPadding {
			decrypted = stripRTPPadding(decrypted)
		}

		// A padding-only packet carries no media: it advances the sequence number
		// without advancing the timestamp, and has nothing to decrypt.
		if len(decrypted) == 0 {
			continue
		}

		userID := godave.UserID(u.ssrcLookup(p.SSRC).String())
		bufferCap := u.daveSession.MaxDecryptedFrameSize(userID, len(decrypted))
		if cap(u.decryptBuffer) < bufferCap {
			u.decryptBuffer = slices.Grow(u.decryptBuffer[:0], bufferCap)
		}

		n, err = u.daveSession.Decrypt(userID, decrypted, u.decryptBuffer[:bufferCap])
		if err != nil {
			return nil, fmt.Errorf("failed to DAVE decrypt packet: %w", err)
		}

		p.Opus = u.decryptBuffer[:n]

		return &p, nil
	}
}

// stripRTPPadding removes RTP padding from a decrypted payload. Per RFC 3550
// section 5.1 the final octet holds the number of padding octets, itself
// included. A payload whose count is missing or implausible is returned
// unchanged rather than truncated, so a malformed packet degrades to a decrypt
// failure instead of silent corruption.
func stripRTPPadding(payload []byte) []byte {
	if len(payload) == 0 {
		return payload
	}
	paddingLen := int(payload[len(payload)-1])
	if paddingLen == 0 || paddingLen > len(payload) {
		return payload
	}
	return payload[:len(payload)-paddingLen]
}

func (u *udpConnImpl) Close() error {
	u.connMu.Lock()
	defer u.connMu.Unlock()
	if u.conn == nil {
		return nil
	}
	return u.conn.Close()
}
