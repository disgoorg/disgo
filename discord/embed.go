package discord

import (
	"fmt"
	"time"

	"github.com/disgoorg/json/v2"

	"github.com/disgoorg/disgo/internal/flags"
)

// EmbedType is the type of [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-types
type EmbedType string

// Constants for [EmbedType].
const (
	// EmbedTypeRich is a generic embed rendered from embed attributes.
	EmbedTypeRich EmbedType = "rich"
	// EmbedTypeImage is an image embed.
	EmbedTypeImage EmbedType = "image"
	// EmbedTypeVideo is a video embed.
	EmbedTypeVideo EmbedType = "video"
	// EmbedTypeAudio is an audio embed rendered with an inline audio player.
	EmbedTypeAudio EmbedType = "audio"
	// EmbedTypeGifV is an animated gif image embed rendered as a video embed.
	EmbedTypeGifV EmbedType = "gifv"
	// EmbedTypeArticle is an article embed.
	EmbedTypeArticle EmbedType = "article"
	// EmbedTypeLink is a link embed.
	EmbedTypeLink EmbedType = "link"
	// EmbedTypeAutoModerationMessage is the embed type used in auto moderation alert [Message] objects.
	// It is not documented by Discord.
	EmbedTypeAutoModerationMessage EmbedType = "auto_moderation_message"
	// EmbedTypePollResult is a [Poll] result embed.
	//
	// See: https://discord.com/developers/docs/resources/message#embed-fields-by-embed-type-poll-result-embed-fields
	EmbedTypePollResult EmbedType = "poll_result"
	// EmbedTypeComponents is a link preview built from Discord components ([LayoutComponent]).
	//
	// See: https://discord.com/developers/docs/link-previews/component-embeds
	EmbedTypeComponents EmbedType = "components"
)

// NewEmbed returns a new [Embed] with no fields set.
func NewEmbed() Embed {
	return Embed{}
}

// Embed is an embed attached to a [Message].
//
// See: https://discord.com/developers/docs/resources/message#embed-object
type Embed struct {
	// Title is the title of embed.
	Title string `json:"title,omitempty"`
	// Type is the [EmbedType] of the embed (always "rich" for webhook embeds).
	Type EmbedType `json:"type,omitempty"`
	// Description is the description of embed.
	Description string `json:"description,omitempty"`
	// URL is the url of embed.
	URL string `json:"url,omitempty"`
	// Timestamp is the timestamp of embed content.
	Timestamp *time.Time `json:"timestamp,omitempty"`
	// Color is the color code of the embed.
	Color int `json:"color,omitempty"`
	// Footer is the footer information as an [EmbedFooter].
	Footer *EmbedFooter `json:"footer,omitempty"`
	// Image is the image information as an [EmbedResource].
	Image *EmbedResource `json:"image,omitempty"`
	// Thumbnail is the thumbnail information.
	Thumbnail *EmbedResource `json:"thumbnail,omitempty"`
	// Video is the video information.
	Video *EmbedResource `json:"video,omitempty"`
	// Audio is the audio information as an [EmbedAudio].
	Audio *EmbedAudio `json:"audio,omitempty"`
	// Provider is the provider information as an [EmbedProvider].
	Provider *EmbedProvider `json:"provider,omitempty"`
	// Author is the author information as an [EmbedAuthor].
	Author *EmbedAuthor `json:"author,omitempty"`
	// Fields is the fields information as [EmbedField] values, max of 25.
	Fields []EmbedField `json:"fields,omitempty"`
	// Flags are the [EmbedFlags] combined as a bitfield.
	Flags EmbedFlags `json:"flags,omitempty"`
	// Components are the [LayoutComponent] values that make up the embed, only present on [EmbedTypeComponents] embeds.
	Components []LayoutComponent `json:"components,omitempty"`
}

// UnmarshalJSON unmarshals the [Embed] from JSON. [Embed.Components] are only present on [EmbedTypeComponents] embeds.
//
// See: https://discord.com/developers/docs/link-previews/component-embeds
func (e *Embed) UnmarshalJSON(data []byte) error {
	type embed Embed
	var v struct {
		Components []UnmarshalComponent `json:"components"`
		embed
	}

	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*e = Embed(v.embed)

	if len(v.Components) > 0 {
		e.Components = unmarshalComponents(v.Components)
	}

	return nil
}

// EmbedFlags are the flags of an [Embed] combined as a bitfield.
//
// Content scanning can run after the [Message] is sent, so the EmbedFlagContains* flags (e.g. [EmbedFlagContainsExplicitContent]) may not be present
// on the initial message and can be added later in a Message Update event ([github.com/disgoorg/disgo/gateway.EventTypeMessageUpdate]).
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-flags
type EmbedFlags int

// Constants for [EmbedFlags].
const (
	// EmbedFlagsNone means no flags are set.
	EmbedFlagsNone EmbedFlags = 0
	// EmbedFlagContainsExplicitContent means this embed's media was flagged as explicit by Discord's content scanning.
	EmbedFlagContainsExplicitContent EmbedFlags = 1 << 4
	// EmbedFlagIsContentInventoryEntry means this embed is a fallback for a reply to an activity card.
	EmbedFlagIsContentInventoryEntry EmbedFlags = 1 << 5
	// EmbedFlagContainsGoreContent means this embed's media was flagged as gore by Discord's content scanning.
	EmbedFlagContainsGoreContent EmbedFlags = 1 << 6
	// EmbedFlagContainsSelfHarmContent means this embed's media was flagged as self-harm by Discord's content scanning.
	EmbedFlagContainsSelfHarmContent EmbedFlags = 1 << 7
)

// WithTitle sets the title of the [Embed].
func (e Embed) WithTitle(title string) Embed {
	e.Title = title
	return e
}

// WithTitlef sets the title of the [Embed] with format.
func (e Embed) WithTitlef(title string, a ...any) Embed {
	return e.WithTitle(fmt.Sprintf(title, a...))
}

// WithDescription sets the description of the [Embed].
func (e Embed) WithDescription(description string) Embed {
	e.Description = description
	return e
}

// WithDescriptionf sets the description of the [Embed] with format.
func (e Embed) WithDescriptionf(description string, a ...any) Embed {
	return e.WithDescription(fmt.Sprintf(description, a...))
}

// WithEmbedAuthor sets the author of the [Embed] using an [EmbedAuthor].
func (e Embed) WithEmbedAuthor(author *EmbedAuthor) Embed {
	e.Author = author
	return e
}

// WithAuthor sets the author of the [Embed] with all properties.
func (e Embed) WithAuthor(name string, url string, iconURL string) Embed {
	if e.Author == nil {
		e.Author = &EmbedAuthor{}
	}
	e.Author.Name = name
	e.Author.URL = url
	e.Author.IconURL = iconURL
	return e
}

// WithAuthorName sets the author name of the [Embed].
func (e Embed) WithAuthorName(name string) Embed {
	if e.Author == nil {
		e.Author = &EmbedAuthor{}
	}
	e.Author.Name = name
	return e
}

// WithAuthorNamef sets the author name of the [Embed] with format.
func (e Embed) WithAuthorNamef(name string, a ...any) Embed {
	return e.WithAuthorName(fmt.Sprintf(name, a...))
}

// WithAuthorURL sets the author URL of the [Embed].
func (e Embed) WithAuthorURL(url string) Embed {
	if e.Author == nil {
		e.Author = &EmbedAuthor{}
	}
	e.Author.URL = url
	return e
}

// WithAuthorURLf sets the author URL of the [Embed] with format.
func (e Embed) WithAuthorURLf(url string, a ...any) Embed {
	return e.WithAuthorURL(fmt.Sprintf(url, a...))
}

// WithAuthorIcon sets the author icon of the [Embed].
func (e Embed) WithAuthorIcon(iconURL string) Embed {
	if e.Author == nil {
		e.Author = &EmbedAuthor{}
	}
	e.Author.IconURL = iconURL
	return e
}

// WithAuthorIconf sets the author icon of the [Embed] with format.
func (e Embed) WithAuthorIconf(iconURL string, a ...any) Embed {
	return e.WithAuthorIcon(fmt.Sprintf(iconURL, a...))
}

// WithColor sets the color of the [Embed].
// The color should be an integer representation of a hexadecimal color code (e.g. 0xFF0000 for red).
func (e Embed) WithColor(color int) Embed {
	e.Color = color
	return e
}

// WithEmbedFooter sets the footer of the [Embed] using an [EmbedFooter].
func (e Embed) WithEmbedFooter(footer *EmbedFooter) Embed {
	e.Footer = footer
	return e
}

// WithFooter sets the footer text and icon of the [Embed].
func (e Embed) WithFooter(text string, iconURL string) Embed {
	if e.Footer == nil {
		e.Footer = &EmbedFooter{}
	}
	e.Footer.Text = text
	e.Footer.IconURL = iconURL
	return e
}

// WithFooterText sets the footer text of the [Embed].
func (e Embed) WithFooterText(text string) Embed {
	if e.Footer == nil {
		e.Footer = &EmbedFooter{}
	}
	e.Footer.Text = text
	return e
}

// WithFooterTextf sets the footer text of the [Embed] with format.
func (e Embed) WithFooterTextf(text string, a ...any) Embed {
	return e.WithFooterText(fmt.Sprintf(text, a...))
}

// WithFooterIcon sets the footer icon of the [Embed].
func (e Embed) WithFooterIcon(iconURL string) Embed {
	if e.Footer == nil {
		e.Footer = &EmbedFooter{}
	}
	e.Footer.IconURL = iconURL
	return e
}

// WithFooterIconf sets the footer icon of the [Embed] with format.
func (e Embed) WithFooterIconf(iconURL string, a ...any) Embed {
	return e.WithFooterIcon(fmt.Sprintf(iconURL, a...))
}

// WithImage sets the image of the [Embed].
func (e Embed) WithImage(url string) Embed {
	if e.Image == nil {
		e.Image = &EmbedResource{}
	}
	e.Image.URL = url
	return e
}

// WithImagef sets the image of the [Embed] with format.
func (e Embed) WithImagef(url string, a ...any) Embed {
	return e.WithImage(fmt.Sprintf(url, a...))
}

// WithThumbnail sets the thumbnail of the [Embed].
func (e Embed) WithThumbnail(url string) Embed {
	if e.Thumbnail == nil {
		e.Thumbnail = &EmbedResource{}
	}
	e.Thumbnail.URL = url
	return e
}

// WithThumbnailf sets the thumbnail of the [Embed] with format.
func (e Embed) WithThumbnailf(url string, a ...any) Embed {
	return e.WithThumbnail(fmt.Sprintf(url, a...))
}

// WithURL sets the URL of the [Embed].
func (e Embed) WithURL(url string) Embed {
	e.URL = url
	return e
}

// WithURLf sets the URL of the [Embed] with format.
func (e Embed) WithURLf(url string, a ...any) Embed {
	return e.WithURL(fmt.Sprintf(url, a...))
}

// WithTimestamp sets the timestamp of the [Embed].
func (e Embed) WithTimestamp(time time.Time) Embed {
	e.Timestamp = &time
	return e
}

// AddField adds an [EmbedField] to the [Embed] by name and value.
func (e Embed) AddField(name string, value string, inline bool) Embed {
	e.Fields = append(e.Fields, EmbedField{Name: name, Value: value, Inline: &inline})
	return e
}

// WithField replaces the [EmbedField] at index i of the [Embed] with the given name, value and inline.
// It does nothing if there is no field at index i.
func (e Embed) WithField(i int, name string, value string, inline bool) Embed {
	if len(e.Fields) > i {
		e.Fields[i] = EmbedField{Name: name, Value: value, Inline: &inline}
	}
	return e
}

// AddFields adds multiple [EmbedField] values to the [Embed].
func (e Embed) AddFields(fields ...EmbedField) Embed {
	e.Fields = append(e.Fields, fields...)
	return e
}

// WithFields sets the [EmbedField] values of the [Embed].
func (e Embed) WithFields(fields ...EmbedField) Embed {
	e.Fields = fields
	return e
}

// ClearFields removes all the fields from the [Embed].
func (e Embed) ClearFields() Embed {
	e.Fields = []EmbedField{}
	return e
}

// RemoveField removes a field from the [Embed].
func (e Embed) RemoveField(i int) Embed {
	if len(e.Fields) > i {
		e.Fields = append(e.Fields[:i], e.Fields[i+1:]...)
	}
	return e
}

// FindField returns the first [EmbedField] for which fieldFindFunc returns true and whether one was found.
func (e Embed) FindField(fieldFindFunc func(field EmbedField) bool) (EmbedField, bool) {
	for _, field := range e.Fields {
		if fieldFindFunc(field) {
			return field, true
		}
	}
	return EmbedField{}, false
}

// FindAllFields returns all [EmbedField] values for which fieldFindFunc returns true.
func (e Embed) FindAllFields(fieldFindFunc func(field EmbedField) bool) []EmbedField {
	var fields []EmbedField
	for _, field := range e.Fields {
		if fieldFindFunc(field) {
			fields = append(fields, field)
		}
	}
	return fields
}

// EmbedResourceFlags are the embed media flags of an [EmbedResource] combined as a bitfield.
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-media-flags
type EmbedResourceFlags int

// Constants for [EmbedResourceFlags].
const (
	// EmbedResourceFlagsNone means no flags are set.
	EmbedResourceFlagsNone EmbedResourceFlags = 0
	// EmbedResourceFlagIsAnimated means this image is animated.
	EmbedResourceFlagIsAnimated EmbedResourceFlags = 1 << 5
)

// Add allows you to add multiple bits together, producing a new bit.
func (f EmbedResourceFlags) Add(bits ...EmbedResourceFlags) EmbedResourceFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f EmbedResourceFlags) Remove(bits ...EmbedResourceFlags) EmbedResourceFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f EmbedResourceFlags) Has(bits ...EmbedResourceFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f EmbedResourceFlags) Missing(bits ...EmbedResourceFlags) bool {
	return flags.Missing(f, bits...)
}

// EmbedResource is the image, thumbnail or video of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-image-structure
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-video-structure
type EmbedResource struct {
	// URL is the source url of the image or video (images only support http, https and attachments).
	URL string `json:"url,omitempty"`
	// ProxyURL is a proxied url of the image or video.
	ProxyURL string `json:"proxy_url,omitempty"`
	// Height is the height of the image or video.
	Height int `json:"height,omitempty"`
	// Width is the width of the image or video.
	Width int `json:"width,omitempty"`
	// ContentType is the media type of the image or video.
	ContentType string `json:"content_type,omitempty"`
	// Placeholder is the thumbhash placeholder of the image or video.
	Placeholder string `json:"placeholder,omitempty"`
	// PlaceholderVersion is the version of the placeholder.
	PlaceholderVersion int `json:"placeholder_version,omitempty"`
	// Description is the description (alt text) for the image or video.
	Description string `json:"description,omitempty"`
	// Flags are the [EmbedResourceFlags] combined as a bitfield.
	Flags EmbedResourceFlags `json:"flags,omitempty"`
}

// EmbedAudio is the audio of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-audio-structure
type EmbedAudio struct {
	// URL is the source url of audio.
	URL string `json:"url,omitempty"`
	// ProxyURL is a proxied url of the audio.
	ProxyURL string `json:"proxy_url,omitempty"`
	// ContentType is the audio's media type.
	ContentType string `json:"content_type,omitempty"`
	// Description is the description of the audio.
	Description string `json:"description,omitempty"`
}

// EmbedProvider is the provider of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-provider-structure
type EmbedProvider struct {
	// Name is the name of provider.
	Name string `json:"name,omitempty"`
	// URL is the url of provider.
	URL string `json:"url,omitempty"`
}

// EmbedAuthor is the author of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-author-structure
type EmbedAuthor struct {
	// Name is the name of author.
	Name string `json:"name,omitempty"`
	// URL is the url of author (only supports http and https).
	URL string `json:"url,omitempty"`
	// IconURL is the url of author icon (only supports http, https and attachments).
	IconURL string `json:"icon_url,omitempty"`
	// ProxyIconURL is a proxied url of author icon.
	ProxyIconURL string `json:"proxy_icon_url,omitempty"`
}

// EmbedFooter is the footer of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-footer-structure
type EmbedFooter struct {
	// Text is the footer text.
	Text string `json:"text"`
	// IconURL is the url of footer icon (only supports http, https and attachments).
	IconURL string `json:"icon_url,omitempty"`
	// ProxyIconURL is a proxied url of footer icon.
	ProxyIconURL string `json:"proxy_icon_url,omitempty"`
}

// EmbedField is a field of an [Embed].
//
// See: https://discord.com/developers/docs/resources/message#embed-object-embed-field-structure
type EmbedField struct {
	// Name is the name of the field.
	Name string `json:"name"`
	// Value is the value of the field.
	Value string `json:"value"`
	// Inline is whether or not this field should display inline.
	Inline *bool `json:"inline,omitempty"`
}

// EmbedFieldPollResult is the name of an [EmbedField] in an [EmbedTypePollResult] embed.
//
// See: https://discord.com/developers/docs/resources/message#embed-fields-by-embed-type-poll-result-embed-fields
type EmbedFieldPollResult string

// Constants for [EmbedFieldPollResult].
const (
	// EmbedFieldPollResultQuestionText is the question text from the original [Poll].
	EmbedFieldPollResultQuestionText EmbedFieldPollResult = "poll_question_text"
	// EmbedFieldPollResultVictorAnswerVotes is the number of votes for the answers ([PollAnswer]) with the most votes.
	EmbedFieldPollResultVictorAnswerVotes EmbedFieldPollResult = "victor_answer_votes"
	// EmbedFieldPollResultTotalVotes is the total number of votes in the poll.
	EmbedFieldPollResultTotalVotes EmbedFieldPollResult = "total_votes"
	// EmbedFieldPollResultVictorAnswerID is the id for the winning answer.
	EmbedFieldPollResultVictorAnswerID EmbedFieldPollResult = "victor_answer_id"
	// EmbedFieldPollResultVictorAnswerText is the text for the winning answer.
	EmbedFieldPollResultVictorAnswerText EmbedFieldPollResult = "victor_answer_text"
	// EmbedFieldPollResultVictorAnswerEmojiID is the id for an [Emoji] associated with the winning answer.
	EmbedFieldPollResultVictorAnswerEmojiID EmbedFieldPollResult = "victor_answer_emoji_id"
	// EmbedFieldPollResultVictorAnswerEmojiName is the name of an emoji associated with the winning answer.
	EmbedFieldPollResultVictorAnswerEmojiName EmbedFieldPollResult = "victor_answer_emoji_name"
	// EmbedFieldPollResultVictorAnswerEmojiAnimated is whether an emoji associated with the winning answer is animated.
	EmbedFieldPollResultVictorAnswerEmojiAnimated EmbedFieldPollResult = "victor_answer_emoji_animated"
)
