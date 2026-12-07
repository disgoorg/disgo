package discord

import (
	"fmt"
	"regexp"
)

// MaxFileTypes is the maximum number of file types that can be filtered for at once.
//
// See: https://discord.com/developers/docs/reference#file-type-filtering
const MaxFileTypes = 10

var fileTypeExtensionPattern = regexp.MustCompile(`^\.[\w](?:[\w.-]*[\w])?$`)

// NewFileType creates a new [FileType] for a custom file extension, e.g. NewFileType(".pdf").
// The extension must be dot-prefixed and only contain latin letters, digits, dashes or dots.
// Use the [FileTypeGroupImage], [FileTypeGroupVideo] or [FileTypeGroupAudio] constants for the preset file groups.
func NewFileType(extension string) (FileType, error) {
	if !fileTypeExtensionPattern.MatchString(extension) {
		return "", fmt.Errorf(`file type extension %q must be dot-prefixed (e.g. ".pdf") and only contain latin letters, digits, dashes or dots`, extension)
	}
	return FileType(extension), nil
}

// MustNewFileType creates a new [FileType], panicking instead of returning an error if the extension is invalid.
func MustNewFileType(extension string) FileType {
	fileType, err := NewFileType(extension)
	if err != nil {
		panic(err)
	}
	return fileType
}

// FileType represents a type of file to filter for in a [FileUploadComponent] and [ApplicationCommandOptionAttachment].
// It can be a preset group like [FileTypeGroupImage], [FileTypeGroupVideo] or [FileTypeGroupAudio], or a custom file extension like ".pdf".
// File types only match against the file extension, Discord does not validate the actual content of the file.
// Up to [MaxFileTypes] file types can be specified.
//
// See: https://discord.com/developers/docs/reference#file-type-filtering
type FileType string

// Preset [FileType] groups.
//
// See: https://discord.com/developers/docs/reference#file-type-filtering
const (
	// FileTypeGroupImage matches common image file extensions such as .png, .gif, .jpg, .jpeg, .jfif, .webp and .avif.
	FileTypeGroupImage FileType = "image"
	// FileTypeGroupVideo matches common video file extensions such as .mp4, .mov, .qt and .webm.
	FileTypeGroupVideo FileType = "video"
	// FileTypeGroupAudio matches common audio file extensions such as .mp3, .m4a, .wav, .ogg, .opus and .flac.
	FileTypeGroupAudio FileType = "audio"
)

// String returns the string representation of the [FileType].
func (t FileType) String() string {
	return string(t)
}
