package discord

import (
	"fmt"
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

var _ Mentionable = (*Emoji)(nil)

// Emoji represents a custom guild emoji, an application-owned emoji or a standard unicode emoji.
//
// See: https://discord.com/developers/docs/resources/emoji#emoji-object
type Emoji struct {
	// ID is the emoji id.
	ID snowflake.ID `json:"id,omitzero"`
	// GuildID is the id of the [Guild] this emoji belongs to.
	// It is not present in the API and populated by disgo.
	GuildID snowflake.ID `json:"guild_id,omitzero"`
	// Name is the emoji name. It may be empty for deleted emojis.
	Name string `json:"name,omitzero"`
	// Roles are the ids of the [Role] objects allowed to use this emoji.
	Roles []snowflake.ID `json:"roles,omitempty"`
	// Creator is the [User] that created this emoji.
	Creator *User `json:"user,omitzero"`
	// RequireColons is whether this emoji must be wrapped in colons.
	RequireColons bool `json:"require_colons,omitzero"`
	// Managed is whether this emoji is managed.
	Managed bool `json:"managed,omitzero"`
	// Animated is whether this emoji is animated.
	Animated bool `json:"animated,omitzero"`
	// Available is whether this emoji can be used, may be false due to loss of Server Boosts.
	Available bool `json:"available,omitzero"`
}

// Reaction returns the name:id string used for manipulating reactions. It is empty if [Emoji.Name] is empty.
func (e Emoji) Reaction() string {
	if e.Name == "" {
		return ""
	}
	return reaction(e.Name, e.ID)
}

// Mention returns the string used to send the [Emoji] in a message.
func (e Emoji) Mention() string {
	if e.Animated {
		return AnimatedEmojiMention(e.ID, e.Name)
	}
	return EmojiMention(e.ID, e.Name)
}

// String returns the [Emoji] formatted as a mention. See [Emoji.Mention].
func (e Emoji) String() string {
	return e.Mention()
}

// URL returns the CDN URL of the custom [Emoji], formatted with the given [CDNOpt] values.
func (e Emoji) URL(opts ...CDNOpt) string {
	return formatAssetURL(CustomEmoji, opts, e.ID)
}

// CreatedAt returns the creation time of the [Emoji] derived from its ID. It returns the zero time if the ID is 0.
func (e Emoji) CreatedAt() time.Time {
	if e.ID == 0 {
		return time.Time{}
	}
	return e.ID.Time()
}

// EmojiCreate is used to create a new guild [Emoji].
//
// See: https://discord.com/developers/docs/resources/emoji#create-guild-emoji
type EmojiCreate struct {
	// Name is the name of the emoji.
	Name string `json:"name"`
	// Image is the 128x128 emoji image as an [Icon].
	Image Icon `json:"image"`
	// Roles are the ids of the [Role] objects allowed to use this emoji.
	Roles []snowflake.ID `json:"roles,omitempty"`
}

// EmojiUpdate is used to modify a guild [Emoji].
//
// See: https://discord.com/developers/docs/resources/emoji#modify-guild-emoji
type EmojiUpdate struct {
	// Name is the name of the emoji.
	Name *string `json:"name,omitzero"`
	// Roles are the ids of the [Role] objects allowed to use this emoji.
	Roles omit.Omit[[]snowflake.ID] `json:"roles,omitzero"`
}

// PartialEmoji is a partial [Emoji] containing only the id, name and animated fields.
//
// See: https://discord.com/developers/docs/resources/emoji#emoji-object
type PartialEmoji struct {
	// ID is the emoji id. It is nil for standard unicode emojis.
	ID *snowflake.ID `json:"id,omitzero"`
	// Name is the emoji name.
	Name *string `json:"name,omitzero"`
	// Animated is whether this emoji is animated.
	Animated bool `json:"animated,omitzero"`
}

// Reaction returns the string used for manipulating reactions: the name for unicode emojis or name:id for custom emojis.
// It is empty if [PartialEmoji.Name] is nil.
func (e PartialEmoji) Reaction() string {
	if e.Name == nil {
		return ""
	}
	if e.ID == nil {
		return *e.Name
	}
	return reaction(*e.Name, *e.ID)
}

func reaction(name string, id snowflake.ID) string {
	return fmt.Sprintf("%s:%s", name, id)
}
