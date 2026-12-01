package discord

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"

	"github.com/disgoorg/json/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// Payload is a request body which may need to be sent as multipart/form-data, for example when it contains a [File].
type Payload interface {
	// ToBody returns the body to send, either the payload itself or a [MultipartBuffer] containing it and its files.
	ToBody() (any, error)
}

// MultipartBuffer holds the Buffer & ContentType of the multipart body.
type MultipartBuffer struct {
	// Buffer is the encoded multipart body.
	Buffer *bytes.Buffer
	// ContentType is the multipart/form-data content type including the boundary.
	ContentType string
}

// PayloadWithFiles returns the given payload as a [MultipartBuffer] with all files in it.
// The payload is sent as JSON in the payload_json form field and each file as files[n].
//
// See: https://discord.com/developers/docs/reference#uploading-files
func PayloadWithFiles(v any, files ...*File) (*MultipartBuffer, error) {
	buffer := &bytes.Buffer{}
	writer := multipart.NewWriter(buffer)
	writer.FormDataContentType()
	defer func() {
		_ = writer.Close()
	}()

	payload, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	part, err := writer.CreatePart(partHeader(`form-data; name="payload_json"`, "application/json"))
	if err != nil {
		return nil, err
	}

	if _, err = part.Write(payload); err != nil {
		return nil, err
	}

	for i, file := range files {
		var name string
		if file.Flags.Has(FileFlagSpoiler) {
			name = "SPOILER_" + file.Name
		} else {
			name = file.Name
		}
		part, err = writer.CreatePart(partHeader(fmt.Sprintf(`form-data; name="files[%d]"; filename="%s"`, i, name), "application/octet-stream"))
		if err != nil {
			return nil, err
		}

		if _, err = io.Copy(part, file.Reader); err != nil {
			return nil, err
		}
	}

	return &MultipartBuffer{
		Buffer:      buffer,
		ContentType: writer.FormDataContentType(),
	}, nil
}

func partHeader(contentDisposition string, contentType string) textproto.MIMEHeader {
	return textproto.MIMEHeader{
		"Content-Disposition": []string{contentDisposition},
		"Content-Type":        []string{contentType},
	}
}

func parseAttachments(files []*File) []AttachmentCreate {
	var attachments []AttachmentCreate
	for i, file := range files {
		isSpoiler := file.Flags.Has(FileFlagSpoiler)
		if file.Description == "" && !isSpoiler {
			continue
		}
		attachment := AttachmentCreate{
			ID:          i,
			Description: file.Description,
		}
		if isSpoiler {
			attachment.IsSpoiler = &isSpoiler
		}
		attachments = append(attachments, attachment)
	}
	return attachments
}

// NewFile returns a new [File] with the given name, description, [io.Reader] and [FileFlags].
func NewFile(name string, description string, reader io.Reader, flags ...FileFlags) *File {
	return &File{
		Name:        name,
		Description: description,
		Reader:      reader,
		Flags:       FileFlagsNone.Add(flags...),
	}
}

// File holds all information about a given [io.Reader] to upload.
type File struct {
	// Name is the file name of the file.
	Name string
	// Description is the description (alt text) for the file.
	Description string
	// Reader is the reader the file content is read from.
	Reader io.Reader
	// Flags are the [FileFlags] of the file.
	Flags FileFlags
}

// FileFlags are used to mark an [Attachment] as spoiler.
type FileFlags int

// All [FileFlags].
const (
	// FileFlagSpoiler marks the file as spoiler.
	FileFlagSpoiler FileFlags = 1 << iota
	// FileFlagsNone means no flags are set.
	FileFlagsNone FileFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f FileFlags) Add(bits ...FileFlags) FileFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f FileFlags) Remove(bits ...FileFlags) FileFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f FileFlags) Has(bits ...FileFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f FileFlags) Missing(bits ...FileFlags) bool {
	return flags.Missing(f, bits...)
}
