package discord

import (
	"fmt"
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// InteractionType is the type of [Interaction].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-interaction-type
type InteractionType int

// Supported [InteractionType] values.
const (
	// InteractionTypePing is the type of a [PingInteraction].
	InteractionTypePing InteractionType = iota + 1
	// InteractionTypeApplicationCommand is the type of an [ApplicationCommandInteraction].
	InteractionTypeApplicationCommand
	// InteractionTypeComponent is the type of a [ComponentInteraction].
	InteractionTypeComponent
	// InteractionTypeAutocomplete is the type of an [AutocompleteInteraction].
	InteractionTypeAutocomplete
	// InteractionTypeModalSubmit is the type of a [ModalSubmitInteraction].
	InteractionTypeModalSubmit
)

// InteractionContextType is the context in Discord where an [Interaction] can be used, or where it was triggered from.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-interaction-context-types
type InteractionContextType int

const (
	// InteractionContextTypeGuild means the interaction can be used within servers.
	InteractionContextTypeGuild InteractionContextType = iota
	// InteractionContextTypeBotDM means the interaction can be used within DMs with the app's bot user.
	InteractionContextTypeBotDM
	// InteractionContextTypePrivateChannel means the interaction can be used within Group DMs and DMs other than the app's bot user.
	InteractionContextTypePrivateChannel
)

type rawInteraction struct {
	ID                           snowflake.ID                                `json:"id"`
	Type                         InteractionType                             `json:"type"`
	ApplicationID                snowflake.ID                                `json:"application_id"`
	Token                        string                                      `json:"token"`
	Version                      int                                         `json:"version"`
	Guild                        *InteractionGuild                           `json:"guild,omitempty"`
	GuildID                      *snowflake.ID                               `json:"guild_id,omitempty"`
	Channel                      InteractionChannel                          `json:"channel,omitempty"`
	Locale                       Locale                                      `json:"locale,omitempty"`
	GuildLocale                  *Locale                                     `json:"guild_locale,omitempty"`
	Member                       *ResolvedMember                             `json:"member,omitempty"`
	User                         *User                                       `json:"user,omitempty"`
	AppPermissions               *Permissions                                `json:"app_permissions,omitempty"`
	Entitlements                 []Entitlement                               `json:"entitlements"`
	AuthorizingIntegrationOwners map[ApplicationIntegrationType]snowflake.ID `json:"authorizing_integration_owners"`
	Context                      InteractionContextType                      `json:"context"`
	AttachmentSizeLimit          int                                         `json:"attachment_size_limit"`
}

// Interaction is the message that your application receives when a user uses an [ApplicationCommand] or a message [Component].
// It is implemented by [PingInteraction], [ApplicationCommandInteraction], [ComponentInteraction], [AutocompleteInteraction] and [ModalSubmitInteraction].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object
type Interaction interface {
	// Type returns the [InteractionType] of the interaction.
	Type() InteractionType
	// ID returns the ID of the interaction.
	ID() snowflake.ID
	// ApplicationID returns the ID of the [Application] this interaction is for.
	ApplicationID() snowflake.ID
	// Token returns the continuation token for responding to the interaction.
	Token() string
	// Version returns the version of the interaction, which is always 1.
	Version() int
	// PartialGuild returns the partial guild ([InteractionGuild]) that the interaction was sent from, if any.
	PartialGuild() *InteractionGuild
	// GuildID returns the ID of the [Guild] that the interaction was sent from, if any.
	GuildID() *snowflake.ID
	// Channel returns the [InteractionChannel] that the interaction was sent from.
	Channel() InteractionChannel
	// Locale returns the selected [Locale] of the invoking user.
	// It is available on all interaction types except [InteractionTypePing].
	Locale() Locale
	// GuildLocale returns the guild's preferred locale, if invoked in a guild.
	GuildLocale() *Locale
	// Member returns the guild member data ([ResolvedMember]) for the invoking user, including permissions.
	// It is only sent when the interaction is invoked in a guild.
	Member() *ResolvedMember
	// User returns the invoking [User]. If the interaction was invoked in a guild, the user of the [Member] is returned.
	User() User
	// AppPermissions returns the bitwise set of [Permissions] the app has in the source location of the interaction.
	AppPermissions() *Permissions
	// Entitlements returns, for monetized apps, any [Entitlement] values for the invoking user, representing access to premium SKUs.
	Entitlements() []Entitlement
	// AuthorizingIntegrationOwners returns the mapping of installation contexts ([ApplicationIntegrationType]) that the interaction was authorized for to related user or guild IDs.
	//
	// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-authorizing-integration-owners-object
	AuthorizingIntegrationOwners() map[ApplicationIntegrationType]snowflake.ID
	// Context returns the [InteractionContextType] where the interaction was triggered from.
	Context() InteractionContextType
	// AttachmentSizeLimit returns the attachment size limit in bytes.
	AttachmentSizeLimit() int
	// CreatedAt returns the creation time of the interaction, derived from its ID.
	CreatedAt() time.Time

	interaction()
}

// UnmarshalInteraction unmarshals the given JSON data into the concrete [Interaction] type based on its [InteractionType].
// An error is returned for unknown interaction types.
func UnmarshalInteraction(data []byte) (Interaction, error) {
	var iType struct {
		Type InteractionType `json:"type"`
	}

	if err := json.Unmarshal(data, &iType); err != nil {
		return nil, err
	}

	var (
		interaction Interaction
		err         error
	)

	switch iType.Type {
	case InteractionTypePing:
		v := PingInteraction{}
		err = json.Unmarshal(data, &v)
		interaction = v

	case InteractionTypeApplicationCommand:
		v := ApplicationCommandInteraction{}
		err = json.Unmarshal(data, &v)
		interaction = v

	case InteractionTypeComponent:
		v := ComponentInteraction{}
		err = json.Unmarshal(data, &v)
		interaction = v

	case InteractionTypeAutocomplete:
		v := AutocompleteInteraction{}
		err = json.Unmarshal(data, &v)
		interaction = v

	case InteractionTypeModalSubmit:
		v := ModalSubmitInteraction{}
		err = json.Unmarshal(data, &v)
		interaction = v

	default:
		err = fmt.Errorf("unknown rawInteraction with type %d received", iType.Type)
	}
	if err != nil {
		return nil, err
	}

	return interaction, nil
}

// ResolvedData contains the converted users, roles, channels and attachments of an [Interaction].
// If data for a member is included, data for its corresponding user will also be included.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type ResolvedData struct {
	// Users are the IDs and [User] objects.
	Users map[snowflake.ID]User `json:"users,omitempty"`
	// Members are the IDs and partial [Member] objects.
	Members map[snowflake.ID]ResolvedMember `json:"members,omitempty"`
	// Roles are the IDs and [Role] objects.
	Roles map[snowflake.ID]Role `json:"roles,omitempty"`
	// Channels are the IDs and partial [Channel] objects.
	Channels map[snowflake.ID]ResolvedChannel `json:"channels,omitempty"`
	// Attachments are the IDs and [Attachment] objects.
	Attachments map[snowflake.ID]Attachment `json:"attachments,omitempty"`
}

// UnmarshalJSON unmarshals the [ResolvedData] and populates the [User] of each [ResolvedMember] from [ResolvedData.Users].
func (r *ResolvedData) UnmarshalJSON(data []byte) error {
	type resolvedData ResolvedData
	var v resolvedData
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*r = ResolvedData(v)
	for id, member := range r.Members {
		if user, ok := r.Users[id]; ok {
			member.User = user
			r.Members[id] = member
		}
	}
	return nil
}

// ResolvedMember is a guild [Member] sent in interactions, including the member's permissions.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-interaction-structure
type ResolvedMember struct {
	Member
	// Permissions are the total [Permissions] of the member in the channel, including overwrites.
	Permissions Permissions `json:"permissions,omitempty"`
}

func (ResolvedMember) isMentionableValue() {}

// ResolvedChannel is a partial [Channel] sent in the [ResolvedData] of an [Interaction].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-resolved-data-structure
type ResolvedChannel struct {
	// ID is the id of this channel.
	ID snowflake.ID `json:"id"`
	// Name is the name of the channel.
	Name string `json:"name"`
	// Type is the [ChannelType] of the channel.
	Type ChannelType `json:"type"`
	// Permissions are the computed [Permissions] for the invoking user in the channel, including overwrites.
	Permissions Permissions `json:"permissions"`
	// AppPermissions are the computed permissions of the app in the channel.
	AppPermissions Permissions `json:"app_permissions"`
	// LastMessageID is the id of the last [Message] sent in this channel (or thread for forum and media channels).
	LastMessageID *snowflake.ID `json:"last_message_id,omitempty"`
	// LastPinTimestamp is when the last pinned message was pinned.
	LastPinTimestamp *time.Time `json:"last_pin_timestamp,omitempty"`
	// NSFW is whether the channel is age-restricted.
	NSFW bool `json:"nsfw,omitempty"`
	// GuildID is the id of the [Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Flags are the [ChannelFlags] combined as a bitfield.
	Flags ChannelFlags `json:"flags,omitempty"`
	// RateLimitPerUser is the amount of seconds a user has to wait before sending another message (0-21600).
	RateLimitPerUser int `json:"rate_limit_per_user,omitempty"`
	// Topic is the channel topic.
	Topic *string `json:"topic,omitempty"`
	// Position is the sorting position of the channel.
	Position int `json:"position,omitempty"`
	// ThreadMetadata are the thread-specific fields ([ThreadMetadata]). It is only present for threads.
	ThreadMetadata *ThreadMetadata `json:"thread_metadata,omitempty"`
	// ParentID is the id of the parent category for a guild channel, or the id of the text channel a thread was created in.
	ParentID *snowflake.ID `json:"parent_id,omitempty"`
}

func (ResolvedChannel) isMentionableValue() {}

// InteractionChannel is the partial channel that an [Interaction] was sent from.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-interaction-structure
type InteractionChannel struct {
	MessageChannel
	// Permissions are the computed [Permissions] for the invoking user in the channel, including overwrites.
	Permissions Permissions `json:"permissions"`
}

// UnmarshalJSON unmarshals the [InteractionChannel] into its concrete [MessageChannel] and its [Permissions].
func (c *InteractionChannel) UnmarshalJSON(data []byte) error {
	var v struct {
		Permissions Permissions `json:"permissions"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	var vc UnmarshalChannel
	if err := json.Unmarshal(data, &vc); err != nil {
		return err
	}
	msgChannel, ok := vc.Channel.(MessageChannel)
	if !ok {
		return fmt.Errorf("unknown channel type: %T", vc.Channel)
	}
	c.MessageChannel = msgChannel
	c.Permissions = v.Permissions

	return nil
}

// MarshalJSON marshals the [MessageChannel] and merges its [Permissions] into the result.
func (c InteractionChannel) MarshalJSON() ([]byte, error) {
	mData, err := json.Marshal(c.MessageChannel)
	if err != nil {
		return nil, err
	}

	pData, err := json.Marshal(struct {
		Permissions Permissions `json:"permissions"`
	}{
		Permissions: c.Permissions,
	})
	if err != nil {
		return nil, err
	}

	return json.Merge(mData, pData)
}

// InteractionGuild is the partial [Guild] that an [Interaction] was sent from.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-interaction-structure
type InteractionGuild struct {
	// ID is the guild id.
	ID snowflake.ID `json:"id"`
	// Locale is the preferred [Locale] of the guild.
	Locale Locale `json:"locale"`
	// Features are the enabled [GuildFeature] values.
	Features []GuildFeature `json:"features"`
}
