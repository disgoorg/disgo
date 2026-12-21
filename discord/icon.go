package discord

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"slices"
)

// IconType represents the mimetype of icons discord supports.
//
// See: https://discord.com/developers/docs/reference#image-data
type IconType string

// IconTypes is a list of [IconType] values supported by discord.
var IconTypes = []IconType{
	IconTypeJPEG,
	IconTypePNG,
	IconTypeWEBP,
	IconTypeAVIF,
	IconTypeGIF,
}

const (
	// IconTypeJPEG is the image/jpeg mimetype.
	IconTypeJPEG IconType = "image/jpeg"
	// IconTypePNG is the image/png mimetype.
	IconTypePNG IconType = "image/png"
	// IconTypeWEBP is the image/webp mimetype.
	IconTypeWEBP IconType = "image/webp"
	// IconTypeAVIF is the image/avif mimetype.
	IconTypeAVIF IconType = "image/avif"
	// IconTypeGIF is the image/gif mimetype.
	IconTypeGIF IconType = "image/gif"
	// IconTypeUnknown is the fallback [IconType] and equals [IconTypeJPEG].
	IconTypeUnknown = IconTypeJPEG
)

// MIME returns the mimetype string of the [IconType].
func (t IconType) MIME() string {
	return string(t)
}

// Header returns the data URI header for the [IconType] (e.g. "data:image/png;base64").
func (t IconType) Header() string {
	return "data:" + string(t) + ";base64"
}

// NewIcon reads the image data from the provided reader and creates a new [Icon] with the specified mime type.
// The image data will be base64 encoded.
func NewIcon(iconType IconType, r io.Reader) (*Icon, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return NewIconRaw(iconType, data), nil
}

// NewIconRaw creates a new [Icon] with the specified mime type and raw image data.
// The image data will be base64 encoded.
func NewIconRaw(iconType IconType, src []byte) *Icon {
	data := make([]byte, base64.StdEncoding.EncodedLen(len(src)))
	base64.StdEncoding.Encode(data, src)
	return &Icon{
		Type: iconType,
		Data: data,
	}
}

// ParseIcon reads the image data from the provided reader, detects the mime type, and creates a new [Icon].
// The image data will be base64 encoded.
// [http.DetectContentType] does not seem to support [IconTypeAVIF].
func ParseIcon(r io.Reader) (*Icon, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseIconRaw(data)
}

// ParseIconRaw detects the mime type of the provided image data and creates a new [Icon].
// The image data will be base64 encoded.
// [http.DetectContentType] does not seem to support [IconTypeAVIF].
func ParseIconRaw(src []byte) (*Icon, error) {
	mime := IconType(http.DetectContentType(src))
	if slices.Index(IconTypes, mime) == -1 {
		return nil, fmt.Errorf("unsupported icon type: %s", mime)
	}
	return NewIconRaw(mime, src), nil
}

var (
	_ json.MarshalerTo = (*Icon)(nil)
	_ fmt.Stringer     = (*Icon)(nil)
)

// Icon represents a base64 encoded image with its mimetype, used for icons in discord.
// Use [NewIcon], [NewIconRaw], [ParseIcon], or [ParseIconRaw] to create a new [Icon].
//
// See: https://discord.com/developers/docs/reference#image-data
type Icon struct {
	// Type is the mimetype of the image as an [IconType].
	Type IconType
	// Data is the base64 encoded image data.
	Data []byte
}

// MarshalJSONTo marshals the [Icon] into its data URI string representation.
func (i Icon) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, i.String())
}

// String formats the icon into the correct data URI format for discord.
// It returns an empty string if the [Icon] has no data.
//
// See: https://discord.com/developers/docs/reference#image-data
func (i Icon) String() string {
	if len(i.Data) == 0 {
		return ""
	}
	return i.Type.Header() + "," + string(i.Data)
}
