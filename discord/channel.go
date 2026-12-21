package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/flags"
	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ChannelType is the type of a [Channel].
//
// See: https://discord.com/developers/docs/resources/channel#channel-object-channel-types
type ChannelType int

// Constants for [ChannelType].
const (
	// ChannelTypeGuildText is a text channel ([GuildTextChannel]) within a [Guild].
	ChannelTypeGuildText ChannelType = iota
	// ChannelTypeDM is a direct message ([DMChannel]) between users ([User]).
	ChannelTypeDM
	// ChannelTypeGuildVoice is a voice channel ([GuildVoiceChannel]) within a [Guild].
	ChannelTypeGuildVoice
	// ChannelTypeGroupDM is a direct message ([GroupDMChannel]) between multiple users ([User]).
	ChannelTypeGroupDM
	// ChannelTypeGuildCategory is an organizational category ([GuildCategoryChannel]) that contains up to 50 channels.
	ChannelTypeGuildCategory
	// ChannelTypeGuildNews is a channel ([GuildNewsChannel]) that users can follow and crosspost into their own server (announcement channel, formerly news channel).
	ChannelTypeGuildNews
	_
	_
	_
	_
	// ChannelTypeGuildNewsThread is a temporary sub-channel ([GuildThread]) within a [ChannelTypeGuildNews] channel.
	ChannelTypeGuildNewsThread
	// ChannelTypeGuildPublicThread is a temporary sub-channel ([GuildThread]) within a [ChannelTypeGuildText] or [ChannelTypeGuildForum] channel.
	ChannelTypeGuildPublicThread
	// ChannelTypeGuildPrivateThread is a temporary sub-channel ([GuildThread]) within a [ChannelTypeGuildText] channel that is only viewable by
	// those invited and those with the [PermissionManageThreads] permission.
	ChannelTypeGuildPrivateThread
	// ChannelTypeGuildStageVoice is a voice channel ([GuildStageVoiceChannel]) for hosting events with an audience.
	ChannelTypeGuildStageVoice
	// ChannelTypeGuildDirectory is the channel in a hub containing the listed servers.
	ChannelTypeGuildDirectory
	// ChannelTypeGuildForum is a channel ([GuildForumChannel]) that can only contain threads.
	ChannelTypeGuildForum
	// ChannelTypeGuildMedia is a channel ([GuildMediaChannel]) that can only contain threads, similar to [ChannelTypeGuildForum] channels.
	ChannelTypeGuildMedia
)

// ChannelFlags are the flags of a [Channel] combined as a bitfield.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object-channel-flags
type ChannelFlags int

// Constants for [ChannelFlags].
const (
	// ChannelFlagPinned means this thread is pinned to the top of its parent [ChannelTypeGuildForum] or [ChannelTypeGuildMedia] channel.
	ChannelFlagPinned ChannelFlags = 1 << (iota + 1)
	_
	_
	// ChannelFlagRequireTag means a [ChannelTag] is required to be specified when creating a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	// Tags are specified in the applied_tags field ([GuildThread.AppliedTags]).
	ChannelFlagRequireTag
	// ChannelFlagHideMediaDownloadOptions when set hides the embedded media download options. Available only for media channels.
	ChannelFlagHideMediaDownloadOptions ChannelFlags = 1 << 15
	// ChannelFlagSpoiler means this channel is a Spoiler Channel i.e. users must opt in to view its contents.
	// Can be set on all textual guild channels and voice channels (not [ChannelTypeGuildStageVoice]). Can only be set if channel's nsfw is false.
	ChannelFlagSpoiler ChannelFlags = 1 << 21
	// ChannelFlagObfuscated means this channel's metadata has been obfuscated because the current user cannot view it.
	// Only ever set on channels received over the Gateway; the HTTP API never sets this flag.
	//
	// See: https://discord.com/developers/docs/resources/channel#channel-object-obfuscated-channels
	ChannelFlagObfuscated ChannelFlags = 1 << 17
	// ChannelFlagsNone means no flags are set.
	ChannelFlagsNone ChannelFlags = 0
)

// Add allows you to add multiple bits together, producing a new bit.
func (f ChannelFlags) Add(bits ...ChannelFlags) ChannelFlags {
	return flags.Add(f, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (f ChannelFlags) Remove(bits ...ChannelFlags) ChannelFlags {
	return flags.Remove(f, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (f ChannelFlags) Has(bits ...ChannelFlags) bool {
	return flags.Has(f, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (f ChannelFlags) Missing(bits ...ChannelFlags) bool {
	return flags.Missing(f, bits...)
}

// Channel represents a guild or DM channel within Discord.
// Use a type switch or type assertion to access the concrete channel type.
//
// Unmarshalling JSON into a Channel needs [UnmarshalOptions]. disgo types containing a Channel apply them on their own.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type Channel interface {
	json.MarshalerTo
	fmt.Stringer

	// Type returns the [ChannelType] of the [Channel].
	Type() ChannelType

	// ID returns the [snowflake.ID] of the [Channel].
	ID() snowflake.ID

	// Name returns the name of the [Channel].
	Name() string

	// CreatedAt returns the creation time of the [Channel].
	CreatedAt() time.Time

	// Flags returns the [ChannelFlags] of the [Channel].
	Flags() ChannelFlags

	channel()
}

// MessageChannel is a [Channel] which messages ([Message]) can be sent in.
//
// Unmarshalling JSON into a MessageChannel needs [UnmarshalOptions]. disgo types containing a MessageChannel apply them on their own.
type MessageChannel interface {
	Channel

	// LastMessageID returns the ID of the last [Message] sent in this [MessageChannel].
	// This is nil if no [Message] has been sent yet.
	LastMessageID() *snowflake.ID

	// LastPinTimestamp returns when the last [Message] in this [MessageChannel] was pinned.
	// This is nil if no [Message] has been pinned yet.
	LastPinTimestamp() *time.Time

	messageChannel()
}

// GuildChannel is a [Channel] within a [Guild].
//
// Unmarshalling JSON into a GuildChannel needs [UnmarshalOptions]. disgo types containing a GuildChannel apply them on their own.
type GuildChannel interface {
	Channel
	Mentionable

	// GuildID returns the [Guild] ID of the [GuildChannel].
	GuildID() snowflake.ID

	// Position returns the position of the [GuildChannel] in the channel list.
	// This is always 0 for threads ([GuildThread]).
	Position() int

	// ParentID returns the parent [Channel] ID of the [GuildChannel].
	// This is never nil for threads ([GuildThread]).
	ParentID() *snowflake.ID

	// PermissionOverwrites returns the GuildChannel's [PermissionOverwrites] for roles ([Role]) and members ([Member]).
	// This is always nil for threads ([GuildThread]).
	PermissionOverwrites() PermissionOverwrites

	guildChannel()
}

// GuildMessageChannel is a [GuildChannel] which messages ([Message]) can be sent in.
type GuildMessageChannel interface {
	GuildChannel
	MessageChannel

	// Topic returns the topic of a [GuildMessageChannel].
	// This is always nil for threads ([GuildThread]).
	Topic() *string

	// NSFW returns whether the [GuildMessageChannel] is marked as not safe for work.
	// This is always false for threads ([GuildThread]).
	NSFW() bool

	// DefaultAutoArchiveDuration returns the default [AutoArchiveDuration] for threads ([GuildThread]) in this [GuildMessageChannel].
	// This is always 0 for GuildThreads.
	DefaultAutoArchiveDuration() AutoArchiveDuration

	// RateLimitPerUser returns the amount of seconds a [User] has to wait before sending another [Message] (0-21600).
	// Bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser() int

	guildMessageChannel()
}

// GuildAudioChannel is a [GuildChannel] users can connect to with voice, like a voice or stage channel.
type GuildAudioChannel interface {
	GuildChannel

	// Bitrate returns the configured bitrate of the [GuildAudioChannel].
	Bitrate() int

	// RTCRegion returns the configured [VoiceRegion] of the [GuildAudioChannel].
	RTCRegion() string

	guildAudioChannel()
}

// UnmarshalJSONFrom unmarshals the JSON into the concrete [Channel] type matching its [ChannelType].
// Unknown channel types are unmarshalled into an [UnknownChannel].
func unmarshalChannel(dec *jsontext.Decoder) (Channel, error) {
	data, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	var cType ChannelType
	if err := jsonhelper.UnmarshalField(data, "type", &cType); err != nil {
		return nil, err
	}

	var channel Channel

	switch cType {
	case ChannelTypeGuildText:
		var v GuildTextChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeDM:
		var v DMChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildVoice:
		var v GuildVoiceChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGroupDM:
		var v GroupDMChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildCategory:
		var v GuildCategoryChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildNews:
		var v GuildNewsChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildNewsThread, ChannelTypeGuildPublicThread, ChannelTypeGuildPrivateThread:
		var v GuildThread
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildStageVoice:
		var v GuildStageVoiceChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildForum:
		var v GuildForumChannel
		err = json.Unmarshal(data, &v)
		channel = v

	case ChannelTypeGuildMedia:
		var v GuildMediaChannel
		err = json.Unmarshal(data, &v)
		channel = v

	default:
		var v UnknownChannel
		err = json.Unmarshal(data, &v)
		channel = v
	}

	if err != nil {
		return nil, err
	}

	return channel, nil
}

var (
	_ Channel             = (*GuildTextChannel)(nil)
	_ GuildChannel        = (*GuildTextChannel)(nil)
	_ MessageChannel      = (*GuildTextChannel)(nil)
	_ GuildMessageChannel = (*GuildTextChannel)(nil)
)

// GuildTextChannel is a text channel within a [Guild].
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildTextChannel struct {
	id                         snowflake.ID
	guildID                    snowflake.ID
	position                   int
	permissionOverwrites       PermissionOverwrites
	name                       string
	topic                      *string
	nsfw                       bool
	lastMessageID              *snowflake.ID
	rateLimitPerUser           int
	parentID                   *snowflake.ID
	lastPinTimestamp           *time.Time
	defaultAutoArchiveDuration AutoArchiveDuration
	flags                      ChannelFlags
}

// UnmarshalJSONFrom unmarshals the [GuildTextChannel] from JSON.
func (c *GuildTextChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildTextChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.topic = v.Topic
	c.nsfw = v.NSFW
	c.lastMessageID = v.LastMessageID
	c.rateLimitPerUser = v.RateLimitPerUser
	c.parentID = v.ParentID
	c.lastPinTimestamp = v.LastPinTimestamp
	c.defaultAutoArchiveDuration = v.DefaultAutoArchiveDuration
	c.flags = v.Flags
	return nil
}

// MarshalJSONTo marshals the [GuildTextChannel] to JSON.
func (c GuildTextChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildTextChannel{
		ID:                         c.id,
		Type:                       c.Type(),
		GuildID:                    c.guildID,
		Position:                   c.position,
		PermissionOverwrites:       c.permissionOverwrites,
		Name:                       c.name,
		Topic:                      c.topic,
		NSFW:                       c.nsfw,
		LastMessageID:              c.lastMessageID,
		RateLimitPerUser:           c.rateLimitPerUser,
		ParentID:                   c.parentID,
		LastPinTimestamp:           c.lastPinTimestamp,
		DefaultAutoArchiveDuration: c.defaultAutoArchiveDuration,
		Flags:                      c.flags,
	})
}

// String returns a string representation of the [GuildTextChannel].
func (c GuildTextChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildTextChannel] in a [Message].
func (c GuildTextChannel) Mention() string {
	return ChannelMention(c.ID())
}

// ID returns the [snowflake.ID] of the [GuildTextChannel].
func (c GuildTextChannel) ID() snowflake.ID {
	return c.id
}

// Type returns the [ChannelType] of the [GuildTextChannel].
func (GuildTextChannel) Type() ChannelType {
	return ChannelTypeGuildText
}

// Name returns the name of the [GuildTextChannel].
func (c GuildTextChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildTextChannel] belongs to.
func (c GuildTextChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildTextChannel].
func (c GuildTextChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Position returns the sorting position of the [GuildTextChannel] (channels with the same position are sorted by id).
func (c GuildTextChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildTextChannel].
func (c GuildTextChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// LastMessageID returns the ID of the last [Message] sent in the [GuildTextChannel]. It may not point to an existing or valid message.
func (c GuildTextChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// RateLimitPerUser returns the amount of seconds a [User] has to wait before sending another [Message] in the [GuildTextChannel].
func (c GuildTextChannel) RateLimitPerUser() int {
	return c.rateLimitPerUser
}

// LastPinTimestamp returns when the last pinned [Message] in the [GuildTextChannel] was pinned.
func (c GuildTextChannel) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// Topic returns the topic of the [GuildTextChannel].
func (c GuildTextChannel) Topic() *string {
	return c.topic
}

// NSFW returns whether the [GuildTextChannel] is age-restricted.
func (c GuildTextChannel) NSFW() bool {
	return c.nsfw
}

// DefaultAutoArchiveDuration returns the default [AutoArchiveDuration] for newly created threads in the [GuildTextChannel].
func (c GuildTextChannel) DefaultAutoArchiveDuration() AutoArchiveDuration {
	return c.defaultAutoArchiveDuration
}

// CreatedAt returns the creation time of the [GuildTextChannel] derived from its ID.
func (c GuildTextChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildTextChannel].
func (c GuildTextChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildTextChannel) channel()             {}
func (GuildTextChannel) guildChannel()        {}
func (GuildTextChannel) messageChannel()      {}
func (GuildTextChannel) guildMessageChannel() {}

var (
	_ Channel        = (*DMChannel)(nil)
	_ MessageChannel = (*DMChannel)(nil)
)

// DMChannel is a direct message between users ([User]).
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type DMChannel struct {
	id            snowflake.ID
	lastMessageID *snowflake.ID
	// Recipients are the [User] recipients of the DM.
	Recipients       []User
	lastPinTimestamp *time.Time
}

// UnmarshalJSONFrom unmarshals the [DMChannel] from JSON.
func (c *DMChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v dmChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.lastMessageID = v.LastMessageID
	c.Recipients = v.Recipients
	c.lastPinTimestamp = v.LastPinTimestamp
	return nil
}

// MarshalJSONTo marshals the [DMChannel] to JSON.
func (c DMChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, dmChannel{
		ID:               c.id,
		Type:             c.Type(),
		LastMessageID:    c.lastMessageID,
		Recipients:       c.Recipients,
		LastPinTimestamp: c.lastPinTimestamp,
	})
}

// String returns a string representation of the [DMChannel].
func (c DMChannel) String() string {
	return channelString(c)
}

// ID returns the [snowflake.ID] of the [DMChannel].
func (c DMChannel) ID() snowflake.ID {
	return c.id
}

// Type returns the [ChannelType] of the [DMChannel].
func (DMChannel) Type() ChannelType {
	return ChannelTypeDM
}

// Name returns the username of the first recipient of the [DMChannel].
func (c DMChannel) Name() string {
	return c.Recipients[0].Username
}

// LastMessageID returns the ID of the last [Message] sent in the [DMChannel]. It may not point to an existing or valid message.
func (c DMChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// LastPinTimestamp returns when the last pinned [Message] in the [DMChannel] was pinned.
func (c DMChannel) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// CreatedAt returns the creation time of the [DMChannel] derived from its ID.
func (c DMChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags always returns [ChannelFlagsNone] for DMChannels.
func (c DMChannel) Flags() ChannelFlags {
	return ChannelFlagsNone
}

func (DMChannel) channel()        {}
func (DMChannel) messageChannel() {}

var (
	_ Channel        = (*GroupDMChannel)(nil)
	_ MessageChannel = (*GroupDMChannel)(nil)
)

// GroupDMChannel is a direct message between multiple users ([User]).
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GroupDMChannel struct {
	id               snowflake.ID
	ownerID          *snowflake.ID
	name             string
	lastPinTimestamp *time.Time
	lastMessageID    *snowflake.ID
	icon             *string
}

// UnmarshalJSONFrom unmarshals the [GroupDMChannel] from JSON.
func (c *GroupDMChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v groupDMChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.ownerID = v.OwnerID
	c.name = v.Name
	c.lastPinTimestamp = v.LastPinTimestamp
	c.lastMessageID = v.LastMessageID
	c.icon = v.Icon
	return nil
}

// MarshalJSONTo marshals the [GroupDMChannel] to JSON.
func (c GroupDMChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, groupDMChannel{
		ID:               c.id,
		Type:             c.Type(),
		OwnerID:          c.ownerID,
		Name:             c.name,
		LastPinTimestamp: c.lastPinTimestamp,
		LastMessageID:    c.lastMessageID,
		Icon:             c.icon,
	})
}

// String returns a string representation of the [GroupDMChannel].
func (c GroupDMChannel) String() string {
	return channelString(c)
}

// ID returns the [snowflake.ID] of the [GroupDMChannel].
func (c GroupDMChannel) ID() snowflake.ID {
	return c.id
}

// Type returns the [ChannelType] of the [GroupDMChannel].
func (GroupDMChannel) Type() ChannelType {
	return ChannelTypeGroupDM
}

// OwnerID returns the id of the creator of the [GroupDMChannel].
func (c GroupDMChannel) OwnerID() *snowflake.ID {
	return c.ownerID
}

// Name returns the name of the [GroupDMChannel].
func (c GroupDMChannel) Name() string {
	return c.name
}

// LastPinTimestamp returns when the last pinned [Message] in the [GroupDMChannel] was pinned.
func (c GroupDMChannel) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// LastMessageID returns the ID of the last [Message] sent in the [GroupDMChannel]. It may not point to an existing or valid message.
func (c GroupDMChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// CreatedAt returns the creation time of the [GroupDMChannel] derived from its ID.
func (c GroupDMChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// IconURL returns the icon URL of this group DM or nil if not set.
func (c GroupDMChannel) IconURL(opts ...CDNOpt) *string {
	if c.icon == nil {
		return nil
	}
	url := formatAssetURL(ChannelIcon, opts, c.id, *c.icon)
	return &url
}

// Flags always returns [ChannelFlagsNone] for GroupDMChannels.
func (c GroupDMChannel) Flags() ChannelFlags {
	return ChannelFlagsNone
}

func (GroupDMChannel) channel()        {}
func (GroupDMChannel) messageChannel() {}

var (
	_ Channel             = (*GuildVoiceChannel)(nil)
	_ GuildChannel        = (*GuildVoiceChannel)(nil)
	_ GuildAudioChannel   = (*GuildVoiceChannel)(nil)
	_ GuildMessageChannel = (*GuildVoiceChannel)(nil)
)

// GuildVoiceChannel is a voice channel within a [Guild].
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildVoiceChannel struct {
	id                   snowflake.ID
	guildID              snowflake.ID
	position             int
	permissionOverwrites []PermissionOverwrite
	name                 string
	bitrate              int
	// UserLimit is the user limit of the voice channel.
	UserLimit int
	parentID  *snowflake.ID
	rtcRegion string
	// VideoQualityMode is the camera [VideoQualityMode] of the voice channel, 1 when not present.
	VideoQualityMode VideoQualityMode
	lastMessageID    *snowflake.ID
	nsfw             bool
	rateLimitPerUser int
	flags            ChannelFlags
}

// UnmarshalJSONFrom unmarshals the [GuildVoiceChannel] from JSON.
func (c *GuildVoiceChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildVoiceChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.bitrate = v.Bitrate
	c.UserLimit = v.UserLimit
	c.parentID = v.ParentID
	c.rtcRegion = v.RTCRegion
	c.VideoQualityMode = v.VideoQualityMode
	c.lastMessageID = v.LastMessageID
	c.nsfw = v.NSFW
	c.rateLimitPerUser = v.RateLimitPerUser
	c.flags = v.Flags
	return nil
}

// MarshalJSONTo marshals the [GuildVoiceChannel] to JSON.
func (c GuildVoiceChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildVoiceChannel{
		ID:                   c.id,
		Type:                 c.Type(),
		GuildID:              c.guildID,
		Position:             c.position,
		PermissionOverwrites: c.permissionOverwrites,
		Name:                 c.name,
		Bitrate:              c.bitrate,
		UserLimit:            c.UserLimit,
		ParentID:             c.parentID,
		RTCRegion:            c.rtcRegion,
		VideoQualityMode:     c.VideoQualityMode,
		LastMessageID:        c.lastMessageID,
		NSFW:                 c.nsfw,
		RateLimitPerUser:     c.rateLimitPerUser,
		Flags:                c.flags,
	})
}

// String returns a string representation of the [GuildVoiceChannel].
func (c GuildVoiceChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildVoiceChannel] in a [Message].
func (c GuildVoiceChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildVoiceChannel].
func (GuildVoiceChannel) Type() ChannelType {
	return ChannelTypeGuildVoice
}

// ID returns the [snowflake.ID] of the [GuildVoiceChannel].
func (c GuildVoiceChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildVoiceChannel].
func (c GuildVoiceChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildVoiceChannel] belongs to.
func (c GuildVoiceChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildVoiceChannel].
func (c GuildVoiceChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Bitrate returns the bitrate (in bits per second) of the [GuildVoiceChannel].
func (c GuildVoiceChannel) Bitrate() int {
	return c.bitrate
}

// RTCRegion returns the [VoiceRegion] id of the [GuildVoiceChannel].
func (c GuildVoiceChannel) RTCRegion() string {
	return c.rtcRegion
}

// Position returns the sorting position of the [GuildVoiceChannel] (channels with the same position are sorted by id).
func (c GuildVoiceChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildVoiceChannel].
func (c GuildVoiceChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// LastMessageID returns the ID of the last [Message] sent in the [GuildVoiceChannel]. It may not point to an existing or valid message.
func (c GuildVoiceChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// LastPinTimestamp always returns nil for GuildVoiceChannels as they cannot have pinned messages ([Message]).
func (c GuildVoiceChannel) LastPinTimestamp() *time.Time {
	return nil
}

// Topic always returns nil for GuildVoiceChannels as they do not have their own topic.
func (c GuildVoiceChannel) Topic() *string {
	return nil
}

// NSFW returns whether the [GuildVoiceChannel] is age-restricted.
func (c GuildVoiceChannel) NSFW() bool {
	return c.nsfw
}

// DefaultAutoArchiveDuration is always 0 for GuildVoiceChannels as they do not have their own [AutoArchiveDuration].
func (c GuildVoiceChannel) DefaultAutoArchiveDuration() AutoArchiveDuration {
	return 0
}

// RateLimitPerUser returns the amount of seconds a [User] has to wait before sending another [Message] in the [GuildVoiceChannel].
func (c GuildVoiceChannel) RateLimitPerUser() int {
	return c.rateLimitPerUser
}

// CreatedAt returns the creation time of the [GuildVoiceChannel] derived from its ID.
func (c GuildVoiceChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildVoiceChannel].
func (c GuildVoiceChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildVoiceChannel) channel()             {}
func (GuildVoiceChannel) messageChannel()      {}
func (GuildVoiceChannel) guildChannel()        {}
func (GuildVoiceChannel) guildAudioChannel()   {}
func (GuildVoiceChannel) guildMessageChannel() {}

var (
	_ Channel      = (*GuildCategoryChannel)(nil)
	_ GuildChannel = (*GuildCategoryChannel)(nil)
)

// GuildCategoryChannel is an organizational category that contains up to 50 channels.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildCategoryChannel struct {
	id                   snowflake.ID
	guildID              snowflake.ID
	position             int
	permissionOverwrites PermissionOverwrites
	name                 string
	flags                ChannelFlags
}

// UnmarshalJSONFrom unmarshals the [GuildCategoryChannel] from JSON.
func (c *GuildCategoryChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildCategoryChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.flags = v.Flags
	return nil
}

// MarshalJSONTo marshals the [GuildCategoryChannel] to JSON.
func (c GuildCategoryChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildCategoryChannel{
		ID:                   c.id,
		Type:                 c.Type(),
		GuildID:              c.guildID,
		Position:             c.position,
		PermissionOverwrites: c.permissionOverwrites,
		Name:                 c.name,
		Flags:                c.flags,
	})
}

// String returns a string representation of the [GuildCategoryChannel].
func (c GuildCategoryChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildCategoryChannel] in a [Message].
func (c GuildCategoryChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildCategoryChannel].
func (GuildCategoryChannel) Type() ChannelType {
	return ChannelTypeGuildCategory
}

// ID returns the [snowflake.ID] of the [GuildCategoryChannel].
func (c GuildCategoryChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildCategoryChannel].
func (c GuildCategoryChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildCategoryChannel] belongs to.
func (c GuildCategoryChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildCategoryChannel].
func (c GuildCategoryChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Position returns the sorting position of the [GuildCategoryChannel] (channels with the same position are sorted by id).
func (c GuildCategoryChannel) Position() int {
	return c.position
}

// ParentID always returns nil for [GuildCategoryChannel] as they can't be nested.
func (c GuildCategoryChannel) ParentID() *snowflake.ID {
	return nil
}

// CreatedAt returns the creation time of the [GuildCategoryChannel] derived from its ID.
func (c GuildCategoryChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildCategoryChannel].
func (c GuildCategoryChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildCategoryChannel) channel()      {}
func (GuildCategoryChannel) guildChannel() {}

var (
	_ Channel             = (*GuildNewsChannel)(nil)
	_ GuildChannel        = (*GuildNewsChannel)(nil)
	_ MessageChannel      = (*GuildNewsChannel)(nil)
	_ GuildMessageChannel = (*GuildNewsChannel)(nil)
)

// GuildNewsChannel is a channel that users can follow and crosspost into their own server (announcement channel, formerly news channel).
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildNewsChannel struct {
	id                         snowflake.ID
	guildID                    snowflake.ID
	position                   int
	permissionOverwrites       PermissionOverwrites
	name                       string
	topic                      *string
	nsfw                       bool
	lastMessageID              *snowflake.ID
	rateLimitPerUser           int
	parentID                   *snowflake.ID
	lastPinTimestamp           *time.Time
	defaultAutoArchiveDuration AutoArchiveDuration
	flags                      ChannelFlags
}

// UnmarshalJSONFrom unmarshals the [GuildNewsChannel] from JSON.
func (c *GuildNewsChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildNewsChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.topic = v.Topic
	c.nsfw = v.NSFW
	c.lastMessageID = v.LastMessageID
	c.rateLimitPerUser = v.RateLimitPerUser
	c.parentID = v.ParentID
	c.lastPinTimestamp = v.LastPinTimestamp
	c.defaultAutoArchiveDuration = v.DefaultAutoArchiveDuration
	c.flags = v.Flags
	return nil
}

// MarshalJSONTo marshals the [GuildNewsChannel] to JSON.
func (c GuildNewsChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildNewsChannel{
		ID:                         c.id,
		Type:                       c.Type(),
		GuildID:                    c.guildID,
		Position:                   c.position,
		PermissionOverwrites:       c.permissionOverwrites,
		Name:                       c.name,
		Topic:                      c.topic,
		NSFW:                       c.nsfw,
		LastMessageID:              c.lastMessageID,
		RateLimitPerUser:           c.rateLimitPerUser,
		ParentID:                   c.parentID,
		LastPinTimestamp:           c.lastPinTimestamp,
		DefaultAutoArchiveDuration: c.defaultAutoArchiveDuration,
		Flags:                      c.flags,
	})
}

// String returns a string representation of the [GuildNewsChannel].
func (c GuildNewsChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildNewsChannel] in a [Message].
func (c GuildNewsChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildNewsChannel].
func (GuildNewsChannel) Type() ChannelType {
	return ChannelTypeGuildNews
}

// ID returns the [snowflake.ID] of the [GuildNewsChannel].
func (c GuildNewsChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildNewsChannel].
func (c GuildNewsChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildNewsChannel] belongs to.
func (c GuildNewsChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildNewsChannel].
func (c GuildNewsChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Topic returns the topic of the [GuildNewsChannel].
func (c GuildNewsChannel) Topic() *string {
	return c.topic
}

// NSFW returns whether the [GuildNewsChannel] is age-restricted.
func (c GuildNewsChannel) NSFW() bool {
	return c.nsfw
}

// DefaultAutoArchiveDuration returns the default [AutoArchiveDuration] for newly created threads in the [GuildNewsChannel].
func (c GuildNewsChannel) DefaultAutoArchiveDuration() AutoArchiveDuration {
	return c.defaultAutoArchiveDuration
}

// LastMessageID returns the ID of the last [Message] sent in the [GuildNewsChannel]. It may not point to an existing or valid message.
func (c GuildNewsChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// RateLimitPerUser returns the amount of seconds a [User] has to wait before sending another [Message] in the [GuildNewsChannel].
func (c GuildNewsChannel) RateLimitPerUser() int {
	return c.rateLimitPerUser
}

// LastPinTimestamp returns when the last pinned [Message] in the [GuildNewsChannel] was pinned.
func (c GuildNewsChannel) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// Position returns the sorting position of the [GuildNewsChannel] (channels with the same position are sorted by id).
func (c GuildNewsChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildNewsChannel].
func (c GuildNewsChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// CreatedAt returns the creation time of the [GuildNewsChannel] derived from its ID.
func (c GuildNewsChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildNewsChannel].
func (c GuildNewsChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildNewsChannel) channel()             {}
func (GuildNewsChannel) guildChannel()        {}
func (GuildNewsChannel) messageChannel()      {}
func (GuildNewsChannel) guildMessageChannel() {}

var (
	_ Channel             = (*GuildThread)(nil)
	_ GuildChannel        = (*GuildThread)(nil)
	_ MessageChannel      = (*GuildThread)(nil)
	_ GuildMessageChannel = (*GuildThread)(nil)
)

// GuildThread is a temporary sub-channel within a [GuildTextChannel], [GuildNewsChannel], [GuildForumChannel] or [GuildMediaChannel].
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildThread struct {
	id               snowflake.ID
	channelType      ChannelType
	guildID          snowflake.ID
	name             string
	lastMessageID    *snowflake.ID
	lastPinTimestamp *time.Time
	rateLimitPerUser int
	// OwnerID is the id of the creator of the thread.
	OwnerID  snowflake.ID
	parentID snowflake.ID
	// MessageCount is the number of messages (not including the initial [Message] or deleted messages) in a thread.
	// For threads created before July 1, 2022, the message count is inaccurate when it's greater than 50.
	MessageCount int
	// TotalMessageSent is the number of messages ever sent in a thread, it's similar to [GuildThread.MessageCount] on message creation,
	// but will not decrement the number when a [Message] is deleted.
	TotalMessageSent int
	// AppliedTags are the IDs of the set of tags ([ChannelTag]) that have been applied to a thread in a [ChannelTypeGuildForum] or a [ChannelTypeGuildMedia] channel.
	AppliedTags []snowflake.ID
	// MemberCount is an approximate count of users in a thread, stops counting at 50.
	MemberCount int
	// ThreadMetadata are thread-specific fields ([ThreadMetadata]) not needed by other channels.
	ThreadMetadata ThreadMetadata
	flags          ChannelFlags
	// Member is the [ThreadMember] for the current [User], if they have joined the thread,
	// only included on certain API endpoints.
	Member *ThreadMember
}

// UnmarshalJSONFrom unmarshals the [GuildThread] from JSON.
func (c *GuildThread) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildThread
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.channelType = v.Type
	c.guildID = v.GuildID
	c.name = v.Name
	c.lastMessageID = v.LastMessageID
	c.lastPinTimestamp = v.LastPinTimestamp
	c.rateLimitPerUser = v.RateLimitPerUser
	c.OwnerID = v.OwnerID
	c.parentID = v.ParentID
	c.MessageCount = v.MessageCount
	c.TotalMessageSent = v.TotalMessageSent
	c.AppliedTags = v.AppliedTags
	c.MemberCount = v.MemberCount
	c.ThreadMetadata = v.ThreadMetadata
	c.flags = v.Flags
	c.Member = v.Member
	return nil
}

// MarshalJSONTo marshals the [GuildThread] to JSON.
func (c GuildThread) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildThread{
		ID:               c.id,
		Type:             c.channelType,
		GuildID:          c.guildID,
		Name:             c.name,
		LastMessageID:    c.lastMessageID,
		LastPinTimestamp: c.lastPinTimestamp,
		RateLimitPerUser: c.rateLimitPerUser,
		OwnerID:          c.OwnerID,
		ParentID:         c.parentID,
		MessageCount:     c.MessageCount,
		TotalMessageSent: c.TotalMessageSent,
		AppliedTags:      c.AppliedTags,
		MemberCount:      c.MemberCount,
		ThreadMetadata:   c.ThreadMetadata,
		Flags:            c.flags,
		Member:           c.Member,
	})
}

// String returns a string representation of the [GuildThread].
func (c GuildThread) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildThread] in a [Message].
func (c GuildThread) Mention() string {
	return ChannelMention(c.ID())
}

// IsPinned returns whether the [GuildThread] is pinned to the top of its parent [ChannelTypeGuildForum] or [ChannelTypeGuildMedia] channel.
func (c GuildThread) IsPinned() bool {
	return c.flags.Has(ChannelFlagPinned)
}

// Type returns the [ChannelType] of the [GuildThread].
func (c GuildThread) Type() ChannelType {
	return c.channelType
}

// ID returns the [snowflake.ID] of the [GuildThread].
func (c GuildThread) ID() snowflake.ID {
	return c.id
}

// PermissionOverwrites always returns nil for GuildThreads as they do not have their own [PermissionOverwrites].
func (c GuildThread) PermissionOverwrites() PermissionOverwrites {
	return nil
}

// Topic always returns nil for GuildThreads as they do not have their own topic.
func (c GuildThread) Topic() *string {
	return nil
}

// NSFW always returns false for GuildThreads as they do not have their own NSFW flag.
func (c GuildThread) NSFW() bool {
	return false
}

// Name returns the name of the [GuildThread].
func (c GuildThread) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildThread] belongs to.
func (c GuildThread) GuildID() snowflake.ID {
	return c.guildID
}

// LastMessageID returns the ID of the last [Message] sent in the [GuildThread]. It may not point to an existing or valid message.
func (c GuildThread) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// RateLimitPerUser always returns 0 for GuildThreads.
func (c GuildThread) RateLimitPerUser() int {
	return 0
}

// LastPinTimestamp returns when the last pinned [Message] in the [GuildThread] was pinned.
func (c GuildThread) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// Position always returns 0 for GuildThreads as they do not have their own position.
func (c GuildThread) Position() int {
	return 0
}

// ParentID is never nil for GuildThreads.
func (c GuildThread) ParentID() *snowflake.ID {
	return &c.parentID
}

// DefaultAutoArchiveDuration is always 0 for GuildThreads as they do not have their own [AutoArchiveDuration].
func (c GuildThread) DefaultAutoArchiveDuration() AutoArchiveDuration {
	return 0
}

// CreatedAt returns the creation time of the [GuildThread] derived from its ID.
func (c GuildThread) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildThread].
func (c GuildThread) Flags() ChannelFlags {
	return c.flags
}

func (GuildThread) channel()             {}
func (GuildThread) guildChannel()        {}
func (GuildThread) messageChannel()      {}
func (GuildThread) guildMessageChannel() {}

var (
	_ Channel             = (*GuildStageVoiceChannel)(nil)
	_ GuildChannel        = (*GuildStageVoiceChannel)(nil)
	_ GuildAudioChannel   = (*GuildStageVoiceChannel)(nil)
	_ GuildMessageChannel = (*GuildStageVoiceChannel)(nil)
)

// GuildStageVoiceChannel is a voice channel for hosting events with an audience.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildStageVoiceChannel struct {
	id                   snowflake.ID
	guildID              snowflake.ID
	position             int
	permissionOverwrites PermissionOverwrites
	name                 string
	bitrate              int
	parentID             *snowflake.ID
	rtcRegion            string
	// VideoQualityMode is the camera [VideoQualityMode] of the stage channel, 1 when not present.
	VideoQualityMode VideoQualityMode
	lastMessageID    *snowflake.ID
	nsfw             bool
	rateLimitPerUser int
	flags            ChannelFlags
}

// UnmarshalJSONFrom unmarshals the [GuildStageVoiceChannel] from JSON.
func (c *GuildStageVoiceChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildStageVoiceChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.bitrate = v.Bitrate
	c.parentID = v.ParentID
	c.rtcRegion = v.RTCRegion
	c.VideoQualityMode = v.VideoQualityMode
	c.lastMessageID = v.LastMessageID
	c.nsfw = v.NSFW
	c.rateLimitPerUser = v.RateLimitPerUser
	c.flags = v.Flags
	return nil
}

// MarshalJSONTo marshals the [GuildStageVoiceChannel] to JSON.
func (c GuildStageVoiceChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildStageVoiceChannel{
		ID:                   c.id,
		Type:                 c.Type(),
		GuildID:              c.guildID,
		Position:             c.position,
		PermissionOverwrites: c.permissionOverwrites,
		Name:                 c.name,
		Bitrate:              c.bitrate,
		ParentID:             c.parentID,
		RTCRegion:            c.rtcRegion,
		VideoQualityMode:     c.VideoQualityMode,
		LastMessageID:        c.lastMessageID,
		NSFW:                 c.nsfw,
		RateLimitPerUser:     c.rateLimitPerUser,
		Flags:                c.flags,
	})
}

// String returns a string representation of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildStageVoiceChannel] in a [Message].
func (c GuildStageVoiceChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildStageVoiceChannel].
func (GuildStageVoiceChannel) Type() ChannelType {
	return ChannelTypeGuildStageVoice
}

// ID returns the [snowflake.ID] of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildStageVoiceChannel] belongs to.
func (c GuildStageVoiceChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Bitrate returns the bitrate (in bits per second) of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) Bitrate() int {
	return c.bitrate
}

// RTCRegion returns the [VoiceRegion] id of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) RTCRegion() string {
	return c.rtcRegion
}

// Position returns the sorting position of the [GuildStageVoiceChannel] (channels with the same position are sorted by id).
func (c GuildStageVoiceChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// LastMessageID returns the ID of the last [Message] sent in the [GuildStageVoiceChannel]. It may not point to an existing or valid message.
func (c GuildStageVoiceChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// LastPinTimestamp always returns nil for GuildStageVoiceChannels as they cannot have pinned messages ([Message]).
func (c GuildStageVoiceChannel) LastPinTimestamp() *time.Time {
	return nil
}

// Topic always returns nil for GuildStageVoiceChannels as they do not have their own topic.
func (c GuildStageVoiceChannel) Topic() *string {
	return nil
}

// NSFW returns whether the [GuildStageVoiceChannel] is age-restricted.
func (c GuildStageVoiceChannel) NSFW() bool {
	return c.nsfw
}

// DefaultAutoArchiveDuration is always 0 for GuildStageVoiceChannels as they do not have their own [AutoArchiveDuration].
func (c GuildStageVoiceChannel) DefaultAutoArchiveDuration() AutoArchiveDuration {
	return 0
}

// RateLimitPerUser returns the amount of seconds a [User] has to wait before sending another [Message] in the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) RateLimitPerUser() int {
	return c.rateLimitPerUser
}

// CreatedAt returns the creation time of the [GuildStageVoiceChannel] derived from its ID.
func (c GuildStageVoiceChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildStageVoiceChannel].
func (c GuildStageVoiceChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildStageVoiceChannel) channel()             {}
func (GuildStageVoiceChannel) messageChannel()      {}
func (GuildStageVoiceChannel) guildChannel()        {}
func (GuildStageVoiceChannel) guildAudioChannel()   {}
func (GuildStageVoiceChannel) guildMessageChannel() {}

var (
	_ Channel      = (*GuildForumChannel)(nil)
	_ GuildChannel = (*GuildForumChannel)(nil)
)

// GuildForumChannel is a channel that can only contain threads.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildForumChannel struct {
	id                   snowflake.ID
	guildID              snowflake.ID
	position             int
	permissionOverwrites PermissionOverwrites
	name                 string
	parentID             *snowflake.ID
	// LastPostID is the id of the last [GuildThread] created in this channel (may not point to an existing or valid thread).
	LastPostID *snowflake.ID
	// Topic is the channel topic (0-4096 characters).
	Topic *string
	// NSFW is whether the channel is age-restricted.
	NSFW bool
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600), this also applies to thread creation;
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int
	flags            ChannelFlags
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in this channel.
	AvailableTags []ChannelTag
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in this channel.
	DefaultReactionEmoji *DefaultReactionEmoji
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in this channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in this channel.
	// Defaults to nil, which indicates a preferred sort order hasn't been set by a channel admin.
	DefaultSortOrder *DefaultSortOrder
	// DefaultForumLayout is the default forum layout view ([DefaultForumLayout]) used to display posts in this channel.
	// Defaults to [DefaultForumLayoutNotSet], which indicates a layout view has not been set by a channel admin.
	DefaultForumLayout DefaultForumLayout
}

// UnmarshalJSONFrom unmarshals the [GuildForumChannel] from JSON.
func (c *GuildForumChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildForumChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.parentID = v.ParentID
	c.LastPostID = v.LastPostID
	c.Topic = v.Topic
	c.NSFW = v.NSFW
	c.RateLimitPerUser = v.RateLimitPerUser
	c.flags = v.Flags
	c.AvailableTags = v.AvailableTags
	c.DefaultReactionEmoji = v.DefaultReactionEmoji
	c.DefaultThreadRateLimitPerUser = v.DefaultThreadRateLimitPerUser
	c.DefaultSortOrder = v.DefaultSortOrder
	c.DefaultForumLayout = v.DefaultForumLayout
	return nil
}

// MarshalJSONTo marshals the [GuildForumChannel] to JSON.
func (c GuildForumChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildForumChannel{
		ID:                            c.id,
		Type:                          c.Type(),
		GuildID:                       c.guildID,
		Position:                      c.position,
		PermissionOverwrites:          c.permissionOverwrites,
		Name:                          c.name,
		ParentID:                      c.parentID,
		LastPostID:                    c.LastPostID,
		Topic:                         c.Topic,
		NSFW:                          c.NSFW,
		RateLimitPerUser:              c.RateLimitPerUser,
		Flags:                         c.flags,
		AvailableTags:                 c.AvailableTags,
		DefaultReactionEmoji:          c.DefaultReactionEmoji,
		DefaultThreadRateLimitPerUser: c.DefaultThreadRateLimitPerUser,
		DefaultSortOrder:              c.DefaultSortOrder,
		DefaultForumLayout:            c.DefaultForumLayout,
	})
}

// String returns a string representation of the [GuildForumChannel].
func (c GuildForumChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildForumChannel] in a [Message].
func (c GuildForumChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildForumChannel].
func (GuildForumChannel) Type() ChannelType {
	return ChannelTypeGuildForum
}

// ID returns the [snowflake.ID] of the [GuildForumChannel].
func (c GuildForumChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildForumChannel].
func (c GuildForumChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildForumChannel] belongs to.
func (c GuildForumChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildForumChannel].
func (c GuildForumChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Position returns the sorting position of the [GuildForumChannel] (channels with the same position are sorted by id).
func (c GuildForumChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildForumChannel].
func (c GuildForumChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// CreatedAt returns the creation time of the [GuildForumChannel] derived from its ID.
func (c GuildForumChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildForumChannel].
func (c GuildForumChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildForumChannel) channel()      {}
func (GuildForumChannel) guildChannel() {}

var (
	_ Channel      = (*GuildMediaChannel)(nil)
	_ GuildChannel = (*GuildMediaChannel)(nil)
)

// GuildMediaChannel is a channel that can only contain threads, similar to forum channels ([GuildForumChannel]).
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type GuildMediaChannel struct {
	id                   snowflake.ID
	guildID              snowflake.ID
	position             int
	permissionOverwrites PermissionOverwrites
	name                 string
	parentID             *snowflake.ID
	// LastPostID is the id of the last [GuildThread] created in this channel (may not point to an existing or valid thread).
	LastPostID *snowflake.ID
	// Topic is the channel topic (0-4096 characters).
	Topic *string
	// NSFW is whether the channel is age-restricted.
	NSFW bool
	// RateLimitPerUser is the amount of seconds a [User] has to wait before sending another [Message] (0-21600), this also applies to thread creation;
	// bots, as well as users with the permission [PermissionBypassSlowmode], are unaffected.
	RateLimitPerUser int
	flags            ChannelFlags
	// AvailableTags is the set of tags ([ChannelTag]) that can be used in this channel.
	AvailableTags []ChannelTag
	// DefaultReactionEmoji is the emoji ([DefaultReactionEmoji]) to show in the add reaction button on a thread in this channel.
	DefaultReactionEmoji *DefaultReactionEmoji
	// DefaultThreadRateLimitPerUser is the initial rate_limit_per_user to set on newly created threads in this channel.
	// This field is copied to the thread at creation time and does not live update.
	DefaultThreadRateLimitPerUser int
	// DefaultSortOrder is the default sort order type ([DefaultSortOrder]) used to order posts in this channel.
	// Defaults to nil, which indicates a preferred sort order hasn't been set by a channel admin.
	DefaultSortOrder *DefaultSortOrder
}

// UnmarshalJSONFrom unmarshals the [GuildMediaChannel] from JSON.
func (c *GuildMediaChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var v guildMediaChannel
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	c.id = v.ID
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.parentID = v.ParentID
	c.LastPostID = v.LastPostID
	c.Topic = v.Topic
	c.NSFW = v.NSFW
	c.RateLimitPerUser = v.RateLimitPerUser
	c.flags = v.Flags
	c.AvailableTags = v.AvailableTags
	c.DefaultReactionEmoji = v.DefaultReactionEmoji
	c.DefaultThreadRateLimitPerUser = v.DefaultThreadRateLimitPerUser
	c.DefaultSortOrder = v.DefaultSortOrder
	return nil
}

// MarshalJSONTo marshals the [GuildMediaChannel] to JSON.
func (c GuildMediaChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, guildMediaChannel{
		ID:                            c.id,
		Type:                          c.Type(),
		GuildID:                       c.guildID,
		Position:                      c.position,
		PermissionOverwrites:          c.permissionOverwrites,
		Name:                          c.name,
		ParentID:                      c.parentID,
		LastPostID:                    c.LastPostID,
		Topic:                         c.Topic,
		NSFW:                          c.NSFW,
		RateLimitPerUser:              c.RateLimitPerUser,
		Flags:                         c.flags,
		AvailableTags:                 c.AvailableTags,
		DefaultReactionEmoji:          c.DefaultReactionEmoji,
		DefaultThreadRateLimitPerUser: c.DefaultThreadRateLimitPerUser,
		DefaultSortOrder:              c.DefaultSortOrder,
	})
}

// String returns a string representation of the [GuildMediaChannel].
func (c GuildMediaChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [GuildMediaChannel] in a [Message].
func (c GuildMediaChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [GuildMediaChannel].
func (GuildMediaChannel) Type() ChannelType {
	return ChannelTypeGuildMedia
}

// ID returns the [snowflake.ID] of the [GuildMediaChannel].
func (c GuildMediaChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [GuildMediaChannel].
func (c GuildMediaChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [GuildMediaChannel] belongs to.
func (c GuildMediaChannel) GuildID() snowflake.ID {
	return c.guildID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [GuildMediaChannel].
func (c GuildMediaChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// Position returns the sorting position of the [GuildMediaChannel] (channels with the same position are sorted by id).
func (c GuildMediaChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [GuildMediaChannel].
func (c GuildMediaChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// CreatedAt returns the creation time of the [GuildMediaChannel] derived from its ID.
func (c GuildMediaChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [GuildMediaChannel].
func (c GuildMediaChannel) Flags() ChannelFlags {
	return c.flags
}

func (GuildMediaChannel) channel()      {}
func (GuildMediaChannel) guildChannel() {}

var (
	_ Channel        = (*UnknownChannel)(nil)
	_ GuildChannel   = (*UnknownChannel)(nil)
	_ MessageChannel = (*UnknownChannel)(nil)
)

// UnknownChannel is a [Channel] with a type the library does not recognize yet.
// It exposes the fields most channel types share. [UnknownChannel.Data] holds the full payload, and [UnknownChannel.MarshalJSON] returns it.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type UnknownChannel struct {
	id                   snowflake.ID
	channelType          ChannelType
	guildID              snowflake.ID
	position             int
	permissionOverwrites PermissionOverwrites
	name                 string
	parentID             *snowflake.ID
	lastMessageID        *snowflake.ID
	lastPinTimestamp     *time.Time
	flags                ChannelFlags
	// Data is the full raw JSON payload of the channel.
	Data jsontext.Value
}

// UnmarshalJSONFrom unmarshals the [UnknownChannel] from JSON.
func (c *UnknownChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	var v struct {
		ID                   snowflake.ID          `json:"id"`
		Type                 ChannelType           `json:"type"`
		GuildID              snowflake.ID          `json:"guild_id"`
		Position             int                   `json:"position"`
		PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites"`
		Name                 string                `json:"name"`
		ParentID             *snowflake.ID         `json:"parent_id"`
		LastMessageID        *snowflake.ID         `json:"last_message_id"`
		LastPinTimestamp     *time.Time            `json:"last_pin_timestamp"`
		Flags                ChannelFlags          `json:"flags"`
	}
	if err := json.Unmarshal(data, &v, UnmarshalOptions); err != nil {
		return err
	}

	c.id = v.ID
	c.channelType = v.Type
	c.guildID = v.GuildID
	c.position = v.Position
	c.permissionOverwrites = v.PermissionOverwrites
	c.name = v.Name
	c.parentID = v.ParentID
	c.lastMessageID = v.LastMessageID
	c.lastPinTimestamp = v.LastPinTimestamp
	c.flags = v.Flags
	// data is only valid until the next read from dec.
	c.Data = data.Clone()
	return nil
}

// MarshalJSONTo returns Data, with guild_id set when it was applied after decoding.
func (c UnknownChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(c.Data) == 0 {
		return json.MarshalEncode(enc, struct {
			ID      snowflake.ID `json:"id"`
			Type    ChannelType  `json:"type"`
			GuildID snowflake.ID `json:"guild_id,omitzero"`
		}{
			ID:      c.id,
			Type:    c.channelType,
			GuildID: c.guildID,
		})
	}
	if c.guildID == 0 {
		return enc.WriteValue(c.Data)
	}
	return jsonhelper.MarshalMerged(enc, c.Data, struct {
		GuildID snowflake.ID `json:"guild_id"`
	}{
		GuildID: c.guildID,
	})
}

// String returns a string representation of the [UnknownChannel].
func (c UnknownChannel) String() string {
	return channelString(c)
}

// Mention returns the string used to mention the [UnknownChannel] in a [Message].
func (c UnknownChannel) Mention() string {
	return ChannelMention(c.ID())
}

// Type returns the [ChannelType] of the [UnknownChannel].
func (c UnknownChannel) Type() ChannelType {
	return c.channelType
}

// ID returns the [snowflake.ID] of the [UnknownChannel].
func (c UnknownChannel) ID() snowflake.ID {
	return c.id
}

// Name returns the name of the [UnknownChannel].
func (c UnknownChannel) Name() string {
	return c.name
}

// GuildID returns the ID of the [Guild] the [UnknownChannel] belongs to.
func (c UnknownChannel) GuildID() snowflake.ID {
	return c.guildID
}

// Position returns the sorting position of the [UnknownChannel] (channels with the same position are sorted by id).
func (c UnknownChannel) Position() int {
	return c.position
}

// ParentID returns the ID of the parent [GuildCategoryChannel] of the [UnknownChannel].
func (c UnknownChannel) ParentID() *snowflake.ID {
	return c.parentID
}

// PermissionOverwrites returns the explicit [PermissionOverwrite] values for members ([Member]) and roles ([Role]) of the [UnknownChannel].
func (c UnknownChannel) PermissionOverwrites() PermissionOverwrites {
	return c.permissionOverwrites
}

// LastMessageID returns the ID of the last [Message] sent in the [UnknownChannel]. It may not point to an existing or valid message.
func (c UnknownChannel) LastMessageID() *snowflake.ID {
	return c.lastMessageID
}

// LastPinTimestamp returns when the last pinned [Message] in the [UnknownChannel] was pinned.
func (c UnknownChannel) LastPinTimestamp() *time.Time {
	return c.lastPinTimestamp
}

// CreatedAt returns the creation time of the [UnknownChannel] derived from its ID.
func (c UnknownChannel) CreatedAt() time.Time {
	return c.id.Time()
}

// Flags returns the [ChannelFlags] of the [UnknownChannel].
func (c UnknownChannel) Flags() ChannelFlags {
	return c.flags
}

func (UnknownChannel) channel()        {}
func (UnknownChannel) guildChannel()   {}
func (UnknownChannel) messageChannel() {}

// FollowedChannel is returned when following a [GuildNewsChannel].
//
// See: https://discord.com/developers/docs/resources/channel#followed-channel-object
type FollowedChannel struct {
	// ChannelID is the source channel id.
	ChannelID snowflake.ID `json:"channel_id"`
	// WebhookID is the created target [Webhook] id.
	WebhookID snowflake.ID `json:"webhook_id"`
}

// FollowChannel is used to follow a [GuildNewsChannel] to send messages ([Message]) to a target channel.
//
// See: https://discord.com/developers/docs/resources/channel#follow-announcement-channel
type FollowChannel struct {
	// ChannelID is the id of target channel.
	ChannelID snowflake.ID `json:"webhook_channel_id"`
}

// PartialChannel is a partial [Channel] containing only the id and type.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object
type PartialChannel struct {
	// ID is the id of this channel.
	ID snowflake.ID `json:"id"`
	// Type is the [ChannelType] of the channel.
	Type ChannelType `json:"type"`
}

// VideoQualityMode is the camera video quality mode of a voice channel.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object-video-quality-modes
type VideoQualityMode int

// Constants for [VideoQualityMode].
const (
	// VideoQualityModeAuto means Discord chooses the quality for optimal performance.
	VideoQualityModeAuto VideoQualityMode = iota + 1
	// VideoQualityModeFull means 720p.
	VideoQualityModeFull
)

// ThreadMetadata contains a number of [GuildThread]-specific channel fields that are not needed by other channel types.
//
// See: https://discord.com/developers/docs/resources/channel#thread-metadata-object
type ThreadMetadata struct {
	// Archived is whether the thread is archived.
	Archived bool `json:"archived"`
	// AutoArchiveDuration is the duration ([AutoArchiveDuration]) in minutes of inactivity after which the thread will stop showing in the channel list,
	// can be set to: 60, 1440, 4320, 10080.
	AutoArchiveDuration AutoArchiveDuration `json:"auto_archive_duration"`
	// ArchiveTimestamp is the timestamp when the thread's archive status was last changed, used for calculating recent activity.
	ArchiveTimestamp time.Time `json:"archive_timestamp"`
	// Locked is whether the thread is locked; when a thread is locked, only users with [PermissionManageThreads] can unarchive it.
	Locked bool `json:"locked"`
	// Invitable is whether non-moderators can add other non-moderators to a thread; only available on private threads.
	Invitable bool `json:"invitable"`
	// CreateTimestamp is the timestamp when the thread was created; only populated for threads created after 2022-01-09.
	CreateTimestamp time.Time `json:"create_timestamp"`
}

// ChannelTag represents a tag that is able to be applied to a thread in a [ChannelTypeGuildForum] or [ChannelTypeGuildMedia] channel.
//
// See: https://discord.com/developers/docs/resources/channel#forum-tag-object
type ChannelTag struct {
	// ID is the id of the tag.
	ID snowflake.ID `json:"id"`
	// Name is the name of the tag (0-20 characters).
	Name string `json:"name"`
	// Moderated is whether this tag can only be added to or removed from threads by a [Member] with the [PermissionManageThreads] permission.
	Moderated bool `json:"moderated"`
	// EmojiID is the id of a guild's custom [Emoji]. At most one of EmojiID and [ChannelTag.EmojiName] may be set.
	EmojiID *snowflake.ID `json:"emoji_id"`
	// EmojiName is the unicode character of the emoji. At most one of [ChannelTag.EmojiID] and EmojiName may be set.
	EmojiName *string `json:"emoji_name"`
}

// DefaultReactionEmoji specifies the [Emoji] to use as the default way to react to a forum post.
// Exactly one of [DefaultReactionEmoji.EmojiID] and [DefaultReactionEmoji.EmojiName] must be set.
//
// See: https://discord.com/developers/docs/resources/channel#default-reaction-object
type DefaultReactionEmoji struct {
	// EmojiID is the id of a guild's custom [Emoji].
	EmojiID *snowflake.ID `json:"emoji_id"`
	// EmojiName is the unicode character of the emoji.
	EmojiName *string `json:"emoji_name"`
}

// DefaultSortOrder is the default sort order type used to order posts in [ChannelTypeGuildForum] and [ChannelTypeGuildMedia] channels.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object-sort-order-types
type DefaultSortOrder int

// Constants for [DefaultSortOrder].
const (
	// DefaultSortOrderLatestActivity sorts forum posts by activity.
	DefaultSortOrderLatestActivity DefaultSortOrder = iota
	// DefaultSortOrderCreationDate sorts forum posts by creation time (from most recent to oldest).
	DefaultSortOrderCreationDate
)

// DefaultForumLayout is the default forum layout view used to display posts in [ChannelTypeGuildForum] channels.
//
// See: https://discord.com/developers/docs/resources/channel#channel-object-forum-layout-types
type DefaultForumLayout int

// Constants for [DefaultForumLayout].
const (
	// DefaultForumLayoutNotSet means no default has been set for forum channel.
	DefaultForumLayoutNotSet DefaultForumLayout = iota
	// DefaultForumLayoutListView displays posts as a list.
	DefaultForumLayoutListView
	// DefaultForumLayoutGalleryView displays posts as a collection of tiles.
	DefaultForumLayoutGalleryView
)

// AutoArchiveDuration is the duration in minutes of inactivity after which a thread stops showing in the channel list.
//
// See: https://discord.com/developers/docs/resources/channel#thread-metadata-object-thread-metadata-structure
type AutoArchiveDuration int

// Constants for [AutoArchiveDuration].
const (
	// AutoArchiveDuration1h is 60 minutes.
	AutoArchiveDuration1h AutoArchiveDuration = 60
	// AutoArchiveDuration24h is 1440 minutes.
	AutoArchiveDuration24h AutoArchiveDuration = 1440
	// AutoArchiveDuration3d is 4320 minutes.
	AutoArchiveDuration3d AutoArchiveDuration = 4320
	// AutoArchiveDuration1w is 10080 minutes.
	AutoArchiveDuration1w AutoArchiveDuration = 10080
)

func channelString(channel Channel) string {
	if channel.Flags().Has(ChannelFlagObfuscated) {
		return fmt.Sprintf("Obfuscated Channel (%d)", channel.ID())
	}
	return fmt.Sprintf("%d:%s(%s)", channel.Type(), channel.Name(), channel.ID())
}

// ApplyGuildIDToThread returns a copy of the [GuildThread] with its guild ID set to guildID.
// This is used to populate the guild ID which is missing from threads in some gateway payloads.
func ApplyGuildIDToThread(guildThread GuildThread, guildID snowflake.ID) GuildThread {
	guildThread.guildID = guildID
	return guildThread
}

// ApplyGuildIDToChannel returns a copy of the [GuildChannel] with its guild ID set to guildID.
// This is used to populate the guild ID which may be missing from channels received over gateway guild dispatches.
// Unsupported channel types are returned unchanged.
func ApplyGuildIDToChannel(channel GuildChannel, guildID snowflake.ID) GuildChannel {
	switch c := channel.(type) {
	case GuildTextChannel:
		c.guildID = guildID
		return c
	case GuildVoiceChannel:
		c.guildID = guildID
		return c
	case GuildCategoryChannel:
		c.guildID = guildID
		return c
	case GuildNewsChannel:
		c.guildID = guildID
		return c
	case GuildStageVoiceChannel:
		c.guildID = guildID
		return c
	case GuildThread:
		c.guildID = guildID
		return c
	case GuildForumChannel:
		c.guildID = guildID
		return c
	case GuildMediaChannel:
		c.guildID = guildID
		return c
	case UnknownChannel:
		c.guildID = guildID
		return c
	default:
		return channel
	}
}

// ApplyLastMessageIDToChannel returns a copy of the [GuildMessageChannel] with its last [Message] ID set to lastMessageID.
// Unsupported channel types are returned unchanged.
func ApplyLastMessageIDToChannel(channel GuildMessageChannel, lastMessageID snowflake.ID) GuildMessageChannel {
	switch c := channel.(type) {
	case GuildTextChannel:
		c.lastMessageID = &lastMessageID
		return c
	case GuildVoiceChannel:
		c.lastMessageID = &lastMessageID
		return c
	case GuildNewsChannel:
		c.lastMessageID = &lastMessageID
		return c
	case GuildThread:
		c.lastMessageID = &lastMessageID
		return c
	default:
		return channel
	}
}

// ApplyLastPinTimestampToChannel returns a copy of the [GuildMessageChannel] with its last pin timestamp set to lastPinTimestamp.
// Unsupported channel types are returned unchanged.
func ApplyLastPinTimestampToChannel(channel GuildMessageChannel, lastPinTimestamp *time.Time) GuildMessageChannel {
	switch c := channel.(type) {
	case GuildTextChannel:
		c.lastPinTimestamp = lastPinTimestamp
		return c
	case GuildNewsChannel:
		c.lastPinTimestamp = lastPinTimestamp
		return c
	case GuildThread:
		c.lastPinTimestamp = lastPinTimestamp
		return c
	default:
		return channel
	}
}
