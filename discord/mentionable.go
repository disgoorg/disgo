package discord

import (
	"fmt"
	"regexp"

	"github.com/disgoorg/snowflake/v2"
)

// MentionType is a [regexp.Regexp] matching one of the message formatting formats Discord uses to mention users, channels, roles and more.
//
// See: https://discord.com/developers/docs/reference#message-formatting-formats
type MentionType struct {
	*regexp.Regexp
}

var (
	// MentionTypeUser matches a [User] mention (<@USER_ID> or the deprecated <@!USER_ID>).
	MentionTypeUser = MentionType{regexp.MustCompile(`<@!?(\d+)>`)}
	// MentionTypeRole matches a [Role] mention (<@&ROLE_ID>).
	MentionTypeRole = MentionType{regexp.MustCompile(`<@&(\d+)>`)}
	// MentionTypeChannel matches a [Channel] mention (<#CHANNEL_ID>).
	MentionTypeChannel = MentionType{regexp.MustCompile(`<#(\d+)>`)}
	// MentionTypeEmoji matches a custom [Emoji] (<:NAME:ID>) or an animated custom emoji (<a:NAME:ID>).
	MentionTypeEmoji = MentionType{regexp.MustCompile(`<a?:(\w+):(\d+)>`)}
	// MentionTypeTimestamp matches a unix timestamp (<t:TIMESTAMP>) or a styled unix timestamp (<t:TIMESTAMP:STYLE>).
	MentionTypeTimestamp = MentionType{regexp.MustCompile(`<t:(?P<time>-?\d{1,17})(?::(?P<format>[tTdDfFsSR]))?>`)}
	// MentionTypeGameProfile matches a game profile mention (<@$GAME_ID>).
	MentionTypeGameProfile = MentionType{regexp.MustCompile(`<@\$(\d+)>`)}
	// MentionTypeSlashCommand matches a [SlashCommand] mention (</NAME:COMMAND_ID>), optionally with a subcommand group and/or subcommand.
	MentionTypeSlashCommand = MentionType{regexp.MustCompile(`</(\w+) ?((\w+)|(\w+ \w+)):(\d+)>`)}
	// MentionTypeHere matches the @here mention.
	MentionTypeHere = MentionType{regexp.MustCompile(`@here`)}
	// MentionTypeEveryone matches the @everyone mention.
	MentionTypeEveryone = MentionType{regexp.MustCompile(`@everyone`)}
	// MentionTypeGuildNavigation matches a guild navigation mention (<id:TYPE>).
	MentionTypeGuildNavigation = MentionType{regexp.MustCompile("<id:(browse|customize|guide|linked-roles)>")}
	// MentionTypeLinkedRole matches a specific linked role guild navigation mention (<id:linked-roles:ROLE_ID>).
	MentionTypeLinkedRole = MentionType{regexp.MustCompile(`<id:linked-roles:(\d+)>`)}
	// MentionTypeEmail matches an email mention (<EMAIL>).
	MentionTypeEmail = MentionType{regexp.MustCompile(`<.+@.+>`)}
	// MentionTypePhoneNumber matches a phone number mention (<+NUMBER>).
	MentionTypePhoneNumber = MentionType{regexp.MustCompile(`<\+.+>`)}
)

// Mentionable is implemented by entities which can be mentioned in a [Message].
type Mentionable interface {
	fmt.Stringer
	// Mention returns the mention string of the entity.
	Mention() string
}

// ChannelMention returns a channel mention (<#CHANNEL_ID>) for the given [Channel] id.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func ChannelMention(id snowflake.ID) string {
	return fmt.Sprintf("<#%s>", id)
}

// UserTag returns a formatted string of "Username#Discriminator", falling back to the username if discriminator is "0".
func UserTag(username string, discriminator string) string {
	if discriminator == "0" {
		return username
	}
	return fmt.Sprintf("%s#%s", username, discriminator)
}

// UserMention returns a user mention (<@USER_ID>) for the given [User] id.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func UserMention(id snowflake.ID) string {
	return fmt.Sprintf("<@%s>", id)
}

// RoleMention returns a role mention (<@&ROLE_ID>) for the given [Role] id.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func RoleMention(id snowflake.ID) string {
	return fmt.Sprintf("<@&%s>", id)
}

// EmojiMention returns a custom emoji mention (<:NAME:ID>) for the given [Emoji] id and name.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func EmojiMention(id snowflake.ID, name string) string {
	return fmt.Sprintf("<:%s:%s>", name, id)
}

// AnimatedEmojiMention returns an animated custom emoji mention (<a:NAME:ID>) for the given [Emoji] id and name.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func AnimatedEmojiMention(id snowflake.ID, name string) string {
	return fmt.Sprintf("<a:%s:%s>", name, id)
}

// TimestampMention returns a unix timestamp mention (<t:TIMESTAMP>) for the given unix timestamp in seconds.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func TimestampMention(timestamp int64) string {
	return fmt.Sprintf("<t:%d>", timestamp)
}

// FormattedTimestampMention returns a styled unix timestamp mention (<t:TIMESTAMP:STYLE>) for the given unix timestamp in seconds and [TimestampStyle].
//
// See: https://discord.com/developers/docs/reference#message-formatting-timestamp-styles
func FormattedTimestampMention(timestamp int64, style TimestampStyle) string {
	return fmt.Sprintf("<t:%d:%s>", timestamp, style)
}

// GameProfileMention returns a game profile mention (<@$GAME_ID>) for the given game id.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func GameProfileMention(id snowflake.ID) string {
	return fmt.Sprintf("<@$%s>", id)
}

// SlashCommandMention creates a [SlashCommand] mention.
// You can also pass a subcommand (and/or a subcommand group respectively) to the path.
//
//	mention := SlashCommandMention(id, "command group subcommand")
//
// See: https://discord.com/developers/docs/reference#message-formatting
func SlashCommandMention(id snowflake.ID, path string) string {
	return fmt.Sprintf("</%s:%d>", path, id)
}

// NavigationBrowseMention returns the guild navigation mention (<id:browse>) linking to the Browse Channels tab.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func NavigationBrowseMention() string {
	return "<id:browse>"
}

// NavigationCustomizeMention returns the guild navigation mention (<id:customize>) linking to the [Channel] & Roles tab with Onboarding prompts.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func NavigationCustomizeMention() string {
	return "<id:customize>"
}

// NavigationGuideMention returns the guild navigation mention (<id:guide>) linking to the Server Guide tab.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func NavigationGuideMention() string {
	return "<id:guide>"
}

// NavigationLinkedRoles returns the guild navigation mention (<id:linked-roles>) linking to the Linked Roles tab.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func NavigationLinkedRoles() string {
	return "<id:linked-roles>"
}

// NavigationLinkedRole returns the guild navigation mention (<id:linked-roles:ROLE_ID>) linking to a specific linked [Role],
// opening the connection modal on click.
//
// See: https://discord.com/developers/docs/reference#message-formatting
func NavigationLinkedRole(id snowflake.ID) string {
	return fmt.Sprintf("<id:linked-roles:%d>", id)
}

// EmailMention returns an email mention (<EMAIL>) for the given email address.
func EmailMention(email string) string {
	return fmt.Sprintf("<%s>", email)
}

// PhoneNumberMention returns a phone number mention (<NUMBER>) for the given phone number.
func PhoneNumberMention(number string) string {
	return fmt.Sprintf("<%s>", number)
}
