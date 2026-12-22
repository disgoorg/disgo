package discord

import (
	"encoding/json/jsontext"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// Attachment is a file attached to a [Message].
//
// See: https://discord.com/developers/docs/resources/message#attachment-object-attachment-structure
type Attachment struct {
	// ID is the attachment id.
	ID snowflake.ID `json:"id,omitzero"`
	// Filename is the name of file attached.
	Filename string `json:"filename,omitzero"`
	// Title is the title of the file.
	Title *string `json:"title,omitzero"`
	// Description is the description (alt text) for the file (max 1024 characters).
	Description *string `json:"description,omitzero"`
	// ContentType is the attachment's media type.
	ContentType *string `json:"content_type,omitzero"`
	// Size is the size of file in bytes.
	Size int `json:"size,omitzero"`
	// URL is the source url of file.
	URL string `json:"url,omitzero"`
	// ProxyURL is a proxied url of file.
	// The proxy url supports images and videos as well as audio files, which are passed through unmodified.
	ProxyURL string `json:"proxy_url,omitzero"`
	// Height is the height of file (if image or video).
	Height *int `json:"height,omitzero"`
	// Width is the width of file (if image or video).
	Width *int `json:"width,omitzero"`
	// Placeholder is the thumbhash placeholder (if image or video).
	Placeholder string `json:"placeholder,omitzero"`
	// PlaceholderVersion is the version of the placeholder (if image or video).
	PlaceholderVersion int `json:"placeholder_version,omitzero"`
	// Ephemeral is whether this attachment is ephemeral.
	// Ephemeral attachments will automatically be removed after a set period of time.
	Ephemeral bool `json:"ephemeral,omitzero"`
	// DurationSecs is the duration of the audio or video file.
	DurationSecs *float64 `json:"duration_secs,omitzero"`
	// Waveform is the base64 encoded bytearray representing a sampled waveform (currently for voice messages).
	Waveform *string `json:"waveform,omitzero"`
	// Flags are the [AttachmentFlags] combined as a bitfield.
	Flags AttachmentFlags `json:"flags"`
	// ClipParticipants is, for Clips, the array of users ([User]) who were in the stream.
	ClipParticipants []User `json:"clip_participants,omitempty"`
	// ClipCreatedAt is, for Clips, when the clip was created.
	ClipCreatedAt time.Time `json:"clip_created_at,omitzero"`
	// Application is, for Clips, the [Application] in the stream, if recognized.
	Application *Application `json:"application,omitzero"`
}

// CreatedAt returns the creation time of the [Attachment], derived from its ID.
func (a Attachment) CreatedAt() time.Time {
	return a.ID.Time()
}

// AttachmentFlags are the flags of an [Attachment] combined as a bitfield.
// Content scanning can run after the [Message] is sent, so the AttachmentFlagContains* flags may not be present on the initial message
// and can be added later in a Message Update event ([github.com/disgoorg/disgo/gateway.EventTypeMessageUpdate]).
//
// See: https://discord.com/developers/docs/resources/message#attachment-object-attachment-flags
type AttachmentFlags int

// All [AttachmentFlags].
const (
	// AttachmentFlagIsClip means this attachment is a Clip from a stream.
	AttachmentFlagIsClip AttachmentFlags = 1 << iota
	// AttachmentFlagIsThumbnail means this attachment is the thumbnail of a thread in a media channel ([GuildMediaChannel]), displayed in the grid but not on the message.
	AttachmentFlagIsThumbnail
	// AttachmentFlagIsRemix means this attachment has been edited using the remix feature on mobile.
	//
	// Deprecated: Discord has deprecated this flag.
	AttachmentFlagIsRemix
	// AttachmentFlagIsSpoiler means this attachment was marked as a spoiler and is blurred until clicked.
	AttachmentFlagIsSpoiler
	// AttachmentFlagContainsExplicitContent means this attachment was flagged as explicit by Discord's content scanning.
	AttachmentFlagContainsExplicitContent
	// AttachmentFlagIsAnimated means this attachment is an animated image.
	AttachmentFlagIsAnimated
	// AttachmentFlagContainsGoreContent means this attachment was flagged as gore by Discord's content scanning.
	AttachmentFlagContainsGoreContent
	// AttachmentFlagContainsSelfHarmContent means this attachment was flagged as self-harm by Discord's content scanning.
	AttachmentFlagContainsSelfHarmContent
	// AttachmentFlagsNone is the zero value of [AttachmentFlags].
	AttachmentFlagsNone AttachmentFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f AttachmentFlags) Add(bits ...AttachmentFlags) AttachmentFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f AttachmentFlags) Remove(bits ...AttachmentFlags) AttachmentFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f AttachmentFlags) Has(bits ...AttachmentFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f AttachmentFlags) Missing(bits ...AttachmentFlags) bool {
	return flags.Missing(f, bits...)
}

// AttachmentUpdate is used in Message Create ([MessageCreate]) and Edit ([MessageUpdate]) requests to set which attachments ([Attachment]) are in the message and provide their metadata.
//
//   - [AttachmentKeep] to retain (and optionally edit) an existing Attachment
//   - [AttachmentCreate] to describe a newly uploaded file
//
// See: https://discord.com/developers/docs/resources/message#attachment-object-attachment-request-structure
type AttachmentUpdate interface {
	attachmentUpdate()
}

// unmarshalAttachmentUpdate unmarshals the next value of dec into an [AttachmentKeep] if its id is a snowflake string, or an [AttachmentCreate] if it is a number.
func unmarshalAttachmentUpdate(dec *jsontext.Decoder) (AttachmentUpdate, error) {
	var id jsontext.Value
	dec, err := jsonhelper.PeekField(dec, "id", &id)
	if err != nil {
		return nil, err
	}
	if id.Kind() == '"' {
		return unmarshalTo[AttachmentKeep](dec)
	}
	return unmarshalTo[AttachmentCreate](dec)
}

// NewAttachmentKeep returns a new [AttachmentKeep] with the provided ID and no other fields set.
func NewAttachmentKeep(id snowflake.ID) AttachmentKeep {
	return AttachmentKeep{ID: id}
}

// AttachmentKeep is used to retain an existing [Attachment] when editing a [Message].
//
// When editing, you must provide the ID of each file to keep, and you can optionally update the [AttachmentKeep.Description] and [AttachmentKeep.IsSpoiler] fields of existing attachments.
//
// See: https://discord.com/developers/docs/resources/message#attachment-object-attachment-request-structure
type AttachmentKeep struct {
	// ID is the ID of the existing [Attachment] to keep.
	ID snowflake.ID `json:"id"`
	// Description is the description (alt text) for the file (max 1024 characters).
	Description *string `json:"description,omitzero"`
	// IsSpoiler is whether the attachment should be marked as a spoiler and blurred until clicked,
	// this sets the [AttachmentFlagIsSpoiler] flag.
	IsSpoiler *bool `json:"is_spoiler,omitzero"`
}

func (AttachmentKeep) attachmentUpdate() {}

// WithDescription returns a new [AttachmentKeep] with the provided description.
func (a AttachmentKeep) WithDescription(description string) AttachmentKeep {
	a.Description = &description
	return a
}

// WithSpoiler returns a new [AttachmentKeep] with the provided spoiler setting.
func (a AttachmentKeep) WithSpoiler(spoiler bool) AttachmentKeep {
	a.IsSpoiler = &spoiler
	return a
}

// NewAttachmentCreate returns a new [AttachmentCreate] with the provided ID and no other fields set.
//
// ID must match the n in files[n] of the file this [AttachmentCreate] describes.
func NewAttachmentCreate(id int) AttachmentCreate {
	return AttachmentCreate{ID: id}
}

// AttachmentCreate is used to describe the metadata of a newly uploaded file when creating or editing a [Message].
//
// See: https://discord.com/developers/docs/resources/message#attachment-object-attachment-request-structure
type AttachmentCreate struct {
	// ID must match the n in files[n] of the file this [AttachmentCreate] describes.
	ID int `json:"id"`
	// Description is the description (alt text) for the file (max 1024 characters).
	Description string `json:"description,omitzero"`
	// IsSpoiler is whether the attachment should be marked as a spoiler and blurred until clicked,
	// this sets the [AttachmentFlagIsSpoiler] flag.
	IsSpoiler *bool `json:"is_spoiler,omitzero"`
}

func (AttachmentCreate) attachmentUpdate() {}

// WithDescription returns a new [AttachmentCreate] with the provided description.
func (a AttachmentCreate) WithDescription(description string) AttachmentCreate {
	a.Description = description
	return a
}

// WithSpoiler returns a new [AttachmentCreate] with the provided spoiler setting.
func (a AttachmentCreate) WithSpoiler(spoiler bool) AttachmentCreate {
	a.IsSpoiler = &spoiler
	return a
}
