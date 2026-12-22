package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ThreadCreateFromMessage is used to create a new thread ([GuildThread]) from an existing [Message].
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-from-message
type ThreadCreateFromMessage struct {
	// Name is the 1-100 character channel name.
	Name string `json:"name"`
	// AutoArchiveDuration is the duration in minutes after which the thread will stop showing in the channel list after inactivity,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
}

// ThreadChannelPostCreate is used to create a new thread in a forum ([GuildForumChannel]) or a media channel ([GuildMediaChannel]),
// and send a message within the created thread.
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-in-forum-or-media-channel
type ThreadChannelPostCreate struct {
	// Name is the 1-100 character channel name.
	Name string `json:"name"`
	// AutoArchiveDuration is the duration in minutes to automatically archive the thread after recent activity,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
	// Message is the contents ([MessageCreate]) of the first message in the forum/media thread.
	Message MessageCreate `json:"message"`
	// AppliedTags are the ids of the set of tags ([ChannelTag]) that have been applied to a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	AppliedTags []snowflake.ID `json:"applied_tags,omitempty"`
}

// ToBody returns the [ThreadChannelPostCreate] ready for body.
func (c ThreadChannelPostCreate) ToBody() (any, error) {
	if len(c.Message.Files) > 0 {
		c.Message.Attachments = parseAttachments(c.Message.Files)
		return PayloadWithFiles(c, c.Message.Files...)
	}
	return c, nil
}

// ThreadChannelPost is a thread ([GuildThread]) created in a forum or a media channel, with a nested [Message] object.
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-in-forum-or-media-channel
type ThreadChannelPost struct {
	GuildThread
	// Message is the first [Message] in the forum/media thread.
	Message Message `json:"message"`
}

// UnmarshalJSONFrom unmarshals the [ThreadChannelPost] into its [GuildThread] and [Message].
func (c *ThreadChannelPost) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var thread GuildThread
	if err := json.Unmarshal(data, &thread); err != nil {
		return err
	}

	c.GuildThread = thread

	var v Message
	if err := jsonhelper.UnmarshalField(data, "message", &v); err != nil {
		return err
	}

	c.GuildThread = thread
	c.Message = v
	return nil
}

// MarshalJSONTo marshals the [ThreadChannelPost] by merging its [GuildThread] and [Message].
func (c ThreadChannelPost) MarshalJSONTo(enc *jsontext.Encoder) error {
	return jsonhelper.MarshalMerged(enc, c.GuildThread, struct {
		Message Message `json:"message"`
	}{
		Message: c.Message,
	})
}

// ThreadCreate is used to create a new thread ([GuildThread]) that is not connected to an existing [Message].
// It is implemented by [GuildNewsThreadCreate], [GuildPublicThreadCreate] and [GuildPrivateThreadCreate].
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
type ThreadCreate interface {
	json.MarshalerTo
	// Type returns the [ChannelType] of thread to create.
	Type() ChannelType
}

// unmarshalThreadCreate unmarshals the next value of dec into the concrete [ThreadCreate] type depending on its [ChannelType].
func unmarshalThreadCreate(dec *jsontext.Decoder) (ThreadCreate, error) {
	var t ChannelType
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case ChannelTypeGuildNewsThread:
		return unmarshalTo[GuildNewsThreadCreate](dec)
	case ChannelTypeGuildPublicThread:
		return unmarshalTo[GuildPublicThreadCreate](dec)
	case ChannelTypeGuildPrivateThread:
		return unmarshalTo[GuildPrivateThreadCreate](dec)
	default:
		return nil, fmt.Errorf("unknown thread type %d", t)
	}
}

// GuildNewsThreadCreate is used to create a new [ChannelTypeGuildNewsThread] that is not connected to an existing message.
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
type GuildNewsThreadCreate struct {
	// Name is the 1-100 character channel name.
	Name string `json:"name"`
	// AutoArchiveDuration is the duration in minutes after which the thread will stop showing in the channel list after inactivity,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
}

// MarshalJSONTo marshals the [GuildNewsThreadCreate] including its type.
func (c GuildNewsThreadCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildNewsThreadCreate GuildNewsThreadCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildNewsThreadCreate
	}{
		Type:                  c.Type(),
		guildNewsThreadCreate: guildNewsThreadCreate(c),
	})
}

// Type returns [ChannelTypeGuildNewsThread].
func (GuildNewsThreadCreate) Type() ChannelType {
	return ChannelTypeGuildNewsThread
}

// GuildPublicThreadCreate is used to create a new [ChannelTypeGuildPublicThread] that is not connected to an existing message.
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
type GuildPublicThreadCreate struct {
	// Name is the 1-100 character channel name.
	Name string `json:"name"`
	// AutoArchiveDuration is the duration in minutes after which the thread will stop showing in the channel list after inactivity,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
}

// MarshalJSONTo marshals the [GuildPublicThreadCreate] including its type.
func (c GuildPublicThreadCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildPublicThreadCreate GuildPublicThreadCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildPublicThreadCreate
	}{
		Type:                    c.Type(),
		guildPublicThreadCreate: guildPublicThreadCreate(c),
	})
}

// Type returns [ChannelTypeGuildPublicThread].
func (GuildPublicThreadCreate) Type() ChannelType {
	return ChannelTypeGuildPublicThread
}

// GuildPrivateThreadCreate is used to create a new [ChannelTypeGuildPrivateThread] that is not connected to an existing message.
//
// See: https://discord.com/developers/docs/resources/channel#start-thread-without-message
type GuildPrivateThreadCreate struct {
	// Name is the 1-100 character channel name.
	Name string `json:"name"`
	// AutoArchiveDuration is the duration in minutes after which the thread will stop showing in the channel list after inactivity,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration,omitzero"`
	// Invitable is whether non-moderators can add other non-moderators to the thread.
	Invitable *bool `json:"invitable,omitzero"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitzero"`
}

// MarshalJSONTo marshals the [GuildPrivateThreadCreate] including its type.
func (c GuildPrivateThreadCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type guildPrivateThreadCreate GuildPrivateThreadCreate
	return json.MarshalEncode(enc, struct {
		Type ChannelType `json:"type"`
		guildPrivateThreadCreate
	}{
		Type:                     c.Type(),
		guildPrivateThreadCreate: guildPrivateThreadCreate(c),
	})
}

// Type returns [ChannelTypeGuildPrivateThread].
func (GuildPrivateThreadCreate) Type() ChannelType {
	return ChannelTypeGuildPrivateThread
}

// GetThreads is the response of the List Public Archived Threads, List Private Archived Threads and List Joined Private Archived Threads endpoints
// ([github.com/disgoorg/disgo/rest.Threads.GetPublicArchivedThreads], [github.com/disgoorg/disgo/rest.Threads.GetPrivateArchivedThreads]
// and [github.com/disgoorg/disgo/rest.Threads.GetJoinedPrivateArchivedThreads]).
//
// See: https://discord.com/developers/docs/resources/channel#list-public-archived-threads-response-body
type GetThreads struct {
	// Threads are the archived threads ([GuildThread]).
	Threads []GuildThread `json:"threads"`
	// Members are a [ThreadMember] object for each returned thread the current user has joined.
	Members []ThreadMember `json:"members"`
	// HasMore is whether there are potentially additional threads that could be returned on a subsequent call.
	HasMore bool `json:"has_more"`
}

// GetAllThreads is the response of the List Active Guild Threads endpoint.
//
// See: https://discord.com/developers/docs/resources/guild#list-active-guild-threads-response-body
type GetAllThreads struct {
	// Threads are the active threads ([GuildThread]).
	Threads []GuildThread `json:"threads"`
	// Members are a [ThreadMember] object for each returned thread the current user has joined.
	Members []ThreadMember `json:"members"`
}
