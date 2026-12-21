package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"slices"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// NewMessageUpdate returns a new [MessageUpdate] with no fields set.
func NewMessageUpdate() MessageUpdate {
	return MessageUpdate{}
}

// NewMessageUpdateV2 returns a new [MessageUpdate] with [MessageFlagIsComponentsV2] set and no other fields set.
func NewMessageUpdateV2(components ...LayoutComponent) MessageUpdate {
	flags := MessageFlagIsComponentsV2
	return MessageUpdate{
		Flags:      &flags,
		Components: omit.New(components),
	}
}

// MessageUpdate is used to edit a [Message].
// It is also used as the data of an [InteractionResponse].
//
// See: https://discord.com/developers/docs/resources/message#edit-message
type MessageUpdate struct {
	// Content is the message contents (up to 2000 characters).
	Content *string `json:"content,omitzero"`
	// Embeds are up to 10 rich embeds ([Embed]) (up to 6000 characters).
	Embeds omit.Omit[[]Embed] `json:"embeds,omitzero"`
	// Components are the components ([LayoutComponent]) to include with the message.
	Components omit.Omit[[]LayoutComponent] `json:"components,omitzero"`
	// Attachments are the attached files to keep and their metadata ([AttachmentUpdate]).
	Attachments omit.Omit[[]AttachmentUpdate] `json:"attachments,omitzero"`
	// Files are the files ([File]) to upload with the message. They are sent as multipart/form-data and not part of the JSON body.
	Files []*File `json:"-"`
	// AllowedMentions are the [AllowedMentions] for the message.
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitzero"`
	// Flags are the [MessageFlags] of the message (only [MessageFlagSuppressEmbeds] and [MessageFlagIsComponentsV2] can be edited).
	// Be careful not to override the current flags when editing messages from other users - this will result in a permission error.
	// Use [MessageFlags.Add] for flags like discord.MessageFlagSuppressEmbeds.
	Flags *MessageFlags `json:"flags,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [MessageUpdate], decoding its components.
func (m *MessageUpdate) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type messageUpdate MessageUpdate
	*m = MessageUpdate{}
	return json.UnmarshalDecode(dec, (*messageUpdate)(m), UnmarshalOptions)
}

func (MessageUpdate) interactionCallbackData() {}

// ToBody returns the [MessageUpdate] ready for body.
func (m MessageUpdate) ToBody() (any, error) {
	if len(m.Files) > 0 {
		for _, attachmentCreate := range parseAttachments(m.Files) {
			if !m.Attachments.OK {
				m.Attachments = omit.New([]AttachmentUpdate(nil))
			}
			m.Attachments.Value = append(m.Attachments.Value, attachmentCreate)
		}
		return PayloadWithFiles(m, m.Files...)
	}
	return m, nil
}

// ToResponseBody returns the [InteractionResponse] with this [MessageUpdate] as data, ready for body.
func (m MessageUpdate) ToResponseBody(response InteractionResponse) (any, error) {
	if len(m.Files) > 0 {
		for _, attachmentCreate := range parseAttachments(m.Files) {
			if !m.Attachments.OK {
				m.Attachments = omit.New([]AttachmentUpdate{})
			}
			m.Attachments.Value = append(m.Attachments.Value, attachmentCreate)
		}
		response.Data = m
		return PayloadWithFiles(response, m.Files...)
	}
	return response, nil
}

// WithContent returns a new [MessageUpdate] with the provided content.
func (m MessageUpdate) WithContent(content string) MessageUpdate {
	m.Content = &content
	return m
}

// WithContentf returns a new [MessageUpdate] with the formatted content.
func (m MessageUpdate) WithContentf(content string, a ...any) MessageUpdate {
	return m.WithContent(fmt.Sprintf(content, a...))
}

// ClearContent returns a new [MessageUpdate] with no content.
func (m MessageUpdate) ClearContent() MessageUpdate {
	return m.WithContent("")
}

// WithEmbeds returns a new [MessageUpdate] with the provided [Embed] values.
func (m MessageUpdate) WithEmbeds(embeds ...Embed) MessageUpdate {
	m.Embeds = omit.New(embeds)
	return m
}

// WithEmbed returns a new [MessageUpdate] with the provided [Embed] at the index.
func (m MessageUpdate) WithEmbed(i int, embed Embed) MessageUpdate {
	if !m.Embeds.OK {
		m.Embeds = omit.New([]Embed{})
	}
	if len(m.Embeds.Value) > i {
		newEmbeds := slices.Insert(m.Embeds.Value, i, embed)
		m.Embeds = omit.New(newEmbeds)
	}
	return m
}

// AddEmbeds returns a new [MessageUpdate] with the provided embeds added.
func (m MessageUpdate) AddEmbeds(embeds ...Embed) MessageUpdate {
	if !m.Embeds.OK {
		m.Embeds = omit.New([]Embed{})
	}
	newEmbeds := append(slices.Clone(m.Embeds.Value), embeds...)
	m.Embeds = omit.New(newEmbeds)
	return m
}

// ClearEmbeds returns a new [MessageUpdate] with no embeds.
func (m MessageUpdate) ClearEmbeds() MessageUpdate {
	m.Embeds = omit.New([]Embed{})
	return m
}

// RemoveEmbed returns a new [MessageUpdate] with the embed at the index removed.
func (m MessageUpdate) RemoveEmbed(i int) MessageUpdate {
	if !m.Embeds.OK {
		m.Embeds = omit.New([]Embed{})
	}
	if len(m.Embeds.Value) > i {
		newEmbeds := slices.Delete(slices.Clone(m.Embeds.Value), i, i+1)
		m.Embeds = omit.New(newEmbeds)
	}
	return m
}

// WithComponents returns a new [MessageUpdate] with the provided [LayoutComponent] values.
func (m MessageUpdate) WithComponents(components ...LayoutComponent) MessageUpdate {
	m.Components = omit.New(components)
	return m
}

// UpdateComponent returns a new [MessageUpdate] with the provided [LayoutComponent] at the index.
func (m MessageUpdate) UpdateComponent(id int, component LayoutComponent) MessageUpdate {
	if !m.Components.OK {
		return m
	}
	for i, cc := range m.Components.Value {
		if cc.GetID() == id {
			newComponents := slices.Clone(m.Components.Value)
			newComponents[i] = component
			m.Components = omit.New(newComponents)
			return m
		}
	}
	return m
}

// AddActionRow returns a new [MessageUpdate] with a new [ActionRowComponent] containing the provided [ActionRowSubComponent] values added.
func (m MessageUpdate) AddActionRow(components ...ActionRowSubComponent) MessageUpdate {
	if !m.Components.OK {
		m.Components = omit.New([]LayoutComponent{})
	}
	newComponents := append(slices.Clone(m.Components.Value), NewActionRow(components...))
	m.Components = omit.New(newComponents)
	return m
}

// AddComponents returns a new [MessageUpdate] with the provided [LayoutComponent] values added.
func (m MessageUpdate) AddComponents(containers ...LayoutComponent) MessageUpdate {
	if !m.Components.OK {
		m.Components = omit.New([]LayoutComponent{})
	}
	newComponents := append(slices.Clone(m.Components.Value), containers...)
	m.Components = omit.New(newComponents)
	return m
}

// RemoveComponent returns a new [MessageUpdate] with the [LayoutComponent] with the provided ID removed.
func (m MessageUpdate) RemoveComponent(id int) MessageUpdate {
	if !m.Components.OK {
		return m
	}
	for i, cc := range m.Components.Value {
		if cc.GetID() == id {
			newComponents := slices.Delete(slices.Clone(m.Components.Value), i, i+1)
			m.Components = omit.New(newComponents)
			return m
		}
	}
	return m
}

// ClearComponents returns a new [MessageUpdate] with no [LayoutComponent] values.
func (m MessageUpdate) ClearComponents() MessageUpdate {
	m.Components = omit.New([]LayoutComponent{})
	return m
}

// WithFiles returns a new [MessageUpdate] with the provided [File] values.
func (m MessageUpdate) WithFiles(files ...*File) MessageUpdate {
	m.Files = files
	return m
}

// UpdateFile returns a new [MessageUpdate] with the [File] at the index.
func (m MessageUpdate) UpdateFile(i int, file *File) MessageUpdate {
	if len(m.Files) > i {
		m.Files = slices.Clone(m.Files)
		m.Files[i] = file
	}
	return m
}

// AddFiles returns a new [MessageUpdate] with the [File] values added.
func (m MessageUpdate) AddFiles(files ...*File) MessageUpdate {
	m.Files = append(m.Files, files...)
	return m
}

// AddFile returns a new [MessageUpdate] with a [File] added.
func (m MessageUpdate) AddFile(name string, description string, reader io.Reader, flags ...FileFlags) MessageUpdate {
	m.Files = append(m.Files, NewFile(name, description, reader, flags...))
	return m
}

// ClearFiles returns a new [MessageUpdate] with no [File] values.
func (m MessageUpdate) ClearFiles() MessageUpdate {
	m.Files = []*File{}
	return m
}

// RemoveFile returns a new [MessageUpdate] with the [File] at the index removed.
func (m MessageUpdate) RemoveFile(i int) MessageUpdate {
	if len(m.Files) > i {
		m.Files = slices.Delete(slices.Clone(m.Files), i, i+1)
	}
	return m
}

// RetainAttachments returns a new [MessageUpdate] that retains the provided [Attachment] values.
func (m MessageUpdate) RetainAttachments(attachments ...Attachment) MessageUpdate {
	if !m.Attachments.OK {
		m.Attachments = omit.New([]AttachmentUpdate{})
	}
	newAttachments := slices.Clone(m.Attachments.Value)
	for _, attachment := range attachments {
		newAttachments = append(newAttachments, AttachmentKeep{
			ID: attachment.ID,
		})
	}
	m.Attachments = omit.New(newAttachments)
	return m
}

// RetainAttachmentsByID returns a new [MessageUpdate] that retains the [Attachment] values with the provided IDs.
func (m MessageUpdate) RetainAttachmentsByID(attachmentIDs ...snowflake.ID) MessageUpdate {
	if !m.Attachments.OK {
		m.Attachments = omit.New([]AttachmentUpdate{})
	}
	newAttachments := slices.Clone(m.Attachments.Value)
	for _, attachmentID := range attachmentIDs {
		newAttachments = append(newAttachments, AttachmentKeep{
			ID: attachmentID,
		})
	}
	m.Attachments = omit.New(newAttachments)
	return m
}

// UpdateAttachment returns a new [MessageUpdate] that retains the existing [Attachment] with the provided ID, using the given [AttachmentKeep] to
// optionally update its description and/or spoiler status. Use [NewAttachmentKeep] together with [AttachmentKeep.WithDescription] and/or
// [AttachmentKeep.WithSpoiler] to build the update.
func (m MessageUpdate) UpdateAttachment(attachment AttachmentKeep) MessageUpdate {
	if !m.Attachments.OK {
		m.Attachments = omit.New([]AttachmentUpdate{})
	}
	newAttachments := append(slices.Clone(m.Attachments.Value), attachment)
	m.Attachments = omit.New(newAttachments)
	return m
}

// WithAllowedMentions returns a new [MessageUpdate] with the provided [AllowedMentions].
func (m MessageUpdate) WithAllowedMentions(allowedMentions *AllowedMentions) MessageUpdate {
	m.AllowedMentions = allowedMentions
	return m
}

// ClearAllowedMentions returns a new [MessageUpdate] with no [AllowedMentions].
func (m MessageUpdate) ClearAllowedMentions() MessageUpdate {
	return m.WithAllowedMentions(nil)
}

// WithFlags returns a new [MessageUpdate] with the provided [MessageFlags].
// Be careful not to override the current flags when editing messages from other users - this will result in a permission error.
// Use [MessageUpdate.WithSuppressEmbeds] or [MessageUpdate.AddFlags] for flags like [MessageFlagSuppressEmbeds].
func (m MessageUpdate) WithFlags(flags MessageFlags) MessageUpdate {
	m.Flags = &flags
	return m
}

// AddFlags returns a new [MessageUpdate] with the provided [MessageFlags] added.
func (m MessageUpdate) AddFlags(flags ...MessageFlags) MessageUpdate {
	if m.Flags == nil {
		m.Flags = new(MessageFlags)
	}
	newFlags := (*m.Flags).Add(flags...)
	m.Flags = &newFlags
	return m
}

// RemoveFlags returns a new [MessageUpdate] with the provided [MessageFlags] removed.
func (m MessageUpdate) RemoveFlags(flags ...MessageFlags) MessageUpdate {
	if m.Flags == nil {
		m.Flags = new(MessageFlags)
	}
	newFlags := (*m.Flags).Remove(flags...)
	m.Flags = &newFlags
	return m
}

// ClearFlags returns a new [MessageUpdate] with no [MessageFlags].
func (m MessageUpdate) ClearFlags() MessageUpdate {
	return m.WithFlags(MessageFlagsNone)
}

// WithSuppressEmbeds returns a new [MessageUpdate] with [MessageFlagSuppressEmbeds] added/removed.
func (m MessageUpdate) WithSuppressEmbeds(suppressEmbeds bool) MessageUpdate {
	if m.Flags == nil {
		m.Flags = new(MessageFlags)
	}
	flags := *m.Flags
	if suppressEmbeds {
		flags = m.Flags.Add(MessageFlagSuppressEmbeds)
	} else {
		flags = m.Flags.Remove(MessageFlagSuppressEmbeds)
	}
	m.Flags = &flags
	return m
}

// WithIsComponentsV2 returns a new [MessageUpdate] with [MessageFlagIsComponentsV2] added/removed.
// Once a message with the flag has been sent, it cannot be removed by editing the message.
func (m MessageUpdate) WithIsComponentsV2(isComponentV2 bool) MessageUpdate {
	if m.Flags == nil {
		m.Flags = new(MessageFlags)
	}
	flags := *m.Flags
	if isComponentV2 {
		flags = m.Flags.Add(MessageFlagIsComponentsV2)
	} else {
		flags = m.Flags.Remove(MessageFlagIsComponentsV2)
	}
	m.Flags = &flags
	return m
}
