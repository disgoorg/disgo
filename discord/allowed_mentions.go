package discord

import "github.com/disgoorg/snowflake/v2"

// AllowedMentions lets you determine whether users will receive notifications when you include mentions in the [Message] content,
// or the content of components attached to that message.
//
// See: https://discord.com/developers/docs/resources/message#allowed-mentions-object
type AllowedMentions struct {
	// Parse is an array of [AllowedMentionType] values to parse from the content.
	// A nil slice is not sent, an empty slice is sent as an empty array.
	Parse []AllowedMentionType `json:"parse,omitzero"`
	// Roles is an array of [Role] ids to mention, max 100.
	Roles []snowflake.ID `json:"roles,omitzero"`
	// Users is an array of [User] ids to mention, max 100.
	Users []snowflake.ID `json:"users,omitzero"`
	// RepliedUser is, for replies, whether to mention the author of the message being replied to, defaults to false.
	RepliedUser bool `json:"replied_user"`
}

// AllowedMentionType is a type of mention which can be parsed from the content.
//
// See: https://discord.com/developers/docs/resources/message#allowed-mentions-object-allowed-mention-types
type AllowedMentionType string

// All [AllowedMentionType] values.
const (
	// AllowedMentionTypeRoles controls [Role] mentions.
	AllowedMentionTypeRoles AllowedMentionType = "roles"
	// AllowedMentionTypeUsers controls [User] mentions.
	AllowedMentionTypeUsers AllowedMentionType = "users"
	// AllowedMentionTypeEveryone controls @everyone and @here mentions.
	AllowedMentionTypeEveryone AllowedMentionType = "everyone"
)
