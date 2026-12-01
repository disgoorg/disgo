package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ Emojis = (*emojiImpl)(nil)

// NewEmojis returns a new [Emojis] which uses the given [Client] to make requests.
func NewEmojis(client Client) Emojis {
	return &emojiImpl{client: client}
}

// Emojis provides access to Discord's guild emoji endpoints.
//
// See: https://discord.com/developers/docs/resources/emoji
type Emojis interface {
	// GetEmojis returns a list of [discord.Emoji] objects for the given guild.
	// Includes user fields if the bot has the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	//
	// See: https://discord.com/developers/docs/resources/emoji#list-guild-emojis
	GetEmojis(guildID snowflake.ID, opts ...RequestOpt) ([]discord.Emoji, error)
	// GetEmoji returns a [discord.Emoji] for the given guild and emoji IDs.
	// Includes the user field if the bot has the [discord.PermissionManageGuildExpressions] permission,
	// or if the bot created the emoji and has the [discord.PermissionCreateGuildExpressions] permission.
	//
	// See: https://discord.com/developers/docs/resources/emoji#get-guild-emoji
	GetEmoji(guildID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) (*discord.Emoji, error)
	// CreateEmoji creates a new emoji for the guild. Requires the [discord.PermissionCreateGuildExpressions] permission.
	// Returns the new [discord.Emoji] on success. Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildEmojisUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/emoji#create-guild-emoji
	CreateEmoji(guildID snowflake.ID, emojiCreate discord.EmojiCreate, opts ...RequestOpt) (*discord.Emoji, error)
	// UpdateEmoji modifies the given emoji. For emojis created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other emojis, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns the updated [discord.Emoji] on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildEmojisUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/emoji#modify-guild-emoji
	UpdateEmoji(guildID snowflake.ID, emojiID snowflake.ID, emojiUpdate discord.EmojiUpdate, opts ...RequestOpt) (*discord.Emoji, error)
	// DeleteEmoji deletes the given emoji. For emojis created by the current user, requires either the [discord.PermissionCreateGuildExpressions] or [discord.PermissionManageGuildExpressions] permission.
	// For other emojis, requires the MANAGE_GUILD_EXPRESSIONS permission. Returns 204 No Content on success.
	// Fires a [github.com/disgoorg/disgo/gateway.EventTypeGuildEmojisUpdate] Gateway event.
	//
	// See: https://discord.com/developers/docs/resources/emoji#delete-guild-emoji
	DeleteEmoji(guildID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) error
}

type emojiImpl struct {
	client Client
}

func (s *emojiImpl) GetEmojis(guildID snowflake.ID, opts ...RequestOpt) (emojis []discord.Emoji, err error) {
	err = s.client.Do(GetEmojis.Compile(nil, guildID), nil, &emojis, opts...)
	for i := range emojis {
		emojis[i].GuildID = guildID
	}
	return
}

func (s *emojiImpl) GetEmoji(guildID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(GetEmoji.Compile(nil, guildID, emojiID), nil, &emoji, opts...)
	if emoji != nil {
		emoji.GuildID = guildID
	}
	return
}

func (s *emojiImpl) CreateEmoji(guildID snowflake.ID, emojiCreate discord.EmojiCreate, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(CreateEmoji.Compile(nil, guildID), emojiCreate, &emoji, opts...)
	if emoji != nil {
		emoji.GuildID = guildID
	}
	return
}

func (s *emojiImpl) UpdateEmoji(guildID snowflake.ID, emojiID snowflake.ID, emojiUpdate discord.EmojiUpdate, opts ...RequestOpt) (emoji *discord.Emoji, err error) {
	err = s.client.Do(UpdateEmoji.Compile(nil, guildID, emojiID), emojiUpdate, &emoji, opts...)
	if emoji != nil {
		emoji.GuildID = guildID
	}
	return
}

func (s *emojiImpl) DeleteEmoji(guildID snowflake.ID, emojiID snowflake.ID, opts ...RequestOpt) error {
	return s.client.Do(DeleteEmoji.Compile(nil, guildID, emojiID), nil, nil, opts...)
}
