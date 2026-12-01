package discord

import "github.com/disgoorg/snowflake/v2"

// Ban represents a banned [User] from a [Guild].
//
// See: https://discord.com/developers/docs/resources/guild#ban-object
type Ban struct {
	// Reason is the reason for the ban.
	Reason *string `json:"reason,omitempty"`
	// User is the banned [User].
	User User `json:"user"`
}

// AddBan is used to create a [Guild] ban, and optionally delete previous messages sent by the banned user.
//
// See: https://discord.com/developers/docs/resources/guild#create-guild-ban-json-params
type AddBan struct {
	// DeleteMessageSeconds is the number of seconds to delete messages for, between 0 and 604800 (7 days).
	DeleteMessageSeconds int `json:"delete_message_seconds,omitempty"`
}

// BulkBan is used to ban up to 200 users from a [Guild], and optionally delete previous messages sent by the banned users.
//
// See: https://discord.com/developers/docs/resources/guild#bulk-guild-ban-json-params
type BulkBan struct {
	// UserIDs is the list of [User] ids to ban (max 200).
	UserIDs []snowflake.ID `json:"user_ids"`
	// DeleteMessageSeconds is the number of seconds to delete messages for, between 0 and 604800 (7 days).
	DeleteMessageSeconds int `json:"delete_message_seconds,omitempty"`
}

// BulkBanResult is the result of a [BulkBan] request.
//
// See: https://discord.com/developers/docs/resources/guild#bulk-guild-ban-bulk-ban-response
type BulkBanResult struct {
	// BannedUsers is the list of [User] ids, that were successfully banned.
	BannedUsers []snowflake.ID `json:"banned_users"`
	// FailedUsers is the list of [User] ids, that were not banned.
	FailedUsers []snowflake.ID `json:"failed_users"`
}
