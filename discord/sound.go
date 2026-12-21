package discord

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
)

// SoundType is the MIME type of a [Sound].
type SoundType string

const (
	// SoundTypeMP3 is the MIME type of MP3 sound data.
	SoundTypeMP3 SoundType = "audio/mpeg"
	// SoundTypeOGG is the MIME type of Ogg sound data.
	SoundTypeOGG SoundType = "audio/ogg"
	// SoundTypeWAV is the MIME type of WAV sound data.
	SoundTypeWAV SoundType = "audio/wav"
	// SoundTypeUnknown is the [SoundType] used for unknown sound data, it defaults to [SoundTypeMP3].
	SoundTypeUnknown = SoundTypeMP3
)

// MIME returns the MIME type of the [SoundType].
func (t SoundType) MIME() string {
	return string(t)
}

// Header returns the data URI header of the [SoundType] (e.g. "data:audio/mpeg;base64").
func (t SoundType) Header() string {
	return "data:" + string(t) + ";base64"
}

var (
	_ json.MarshalerTo = (*Sound)(nil)
	_ fmt.Stringer     = (*Sound)(nil)
)

// NewSound reads all data from the given reader and returns a new base64 encoded [Sound] of the given [SoundType].
func NewSound(soundType SoundType, reader io.Reader) (*Sound, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	return NewSoundRaw(soundType, data), nil
}

// NewSoundRaw base64 encodes the given data and returns a new [Sound] of the given [SoundType].
func NewSoundRaw(soundType SoundType, src []byte) *Sound {
	data := make([]byte, base64.StdEncoding.EncodedLen(len(src)))
	base64.StdEncoding.Encode(data, src)
	return &Sound{Type: soundType, Data: data}
}

// Sound is base64 encoded sound data, which is sent as a data URI similar to image data.
//
// See: https://discord.com/developers/docs/reference#image-data
type Sound struct {
	// Type is the [SoundType] of the sound data.
	Type SoundType
	// Data is the base64 encoded sound data.
	Data []byte
}

// MarshalJSONTo marshals the [Sound] as a data URI string.
func (s Sound) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, s.String())
}

// String returns the [Sound] as a data URI string, or an empty string if no data is set.
func (s Sound) String() string {
	if len(s.Data) == 0 {
		return ""
	}
	return s.Type.Header() + "," + string(s.Data)
}
