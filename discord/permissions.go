package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"

	"github.com/disgoorg/disgo/internal/flags"
)

// Permissions are a way to limit and grant certain abilities to users in Discord.
// They are stored in a variable-length integer serialized into a string, and are used within roles ([Role]) and channels ([Channel]).
//
// See: https://discord.com/developers/docs/topics/permissions#permissions-bitwise-permission-flags
type Permissions int64

const (
	// PermissionCreateInstantInvite allows creation of instant invites ([Invite]).
	PermissionCreateInstantInvite Permissions = 1 << iota
	// PermissionKickMembers allows kicking members.
	PermissionKickMembers
	// PermissionBanMembers allows banning members.
	PermissionBanMembers
	// PermissionAdministrator allows all permissions and bypasses channel permission overwrites ([PermissionOverwrite]).
	PermissionAdministrator
	// PermissionManageChannels allows management and editing of channels.
	PermissionManageChannels
	// PermissionManageGuild allows management and editing of the [Guild].
	PermissionManageGuild
	// PermissionAddReactions allows for adding new reactions to messages. This permission does not apply to reacting with an existing reaction on a message.
	PermissionAddReactions
	// PermissionViewAuditLog allows for viewing of audit logs ([AuditLog]).
	PermissionViewAuditLog
	// PermissionPrioritySpeaker allows for using priority speaker in a voice channel.
	PermissionPrioritySpeaker
	// PermissionStream allows the user to go live.
	PermissionStream
	// PermissionViewChannel allows guild members to view a channel, which includes reading messages in text channels and joining voice channels.
	PermissionViewChannel
	// PermissionSendMessages allows for sending messages in a channel and creating threads in a forum (does not allow sending messages in threads).
	PermissionSendMessages
	// PermissionSendTTSMessages allows for sending of /tts messages.
	PermissionSendTTSMessages
	// PermissionManageMessages allows for deletion of other users messages.
	PermissionManageMessages
	// PermissionEmbedLinks means links sent by users with this permission will be auto-embedded.
	PermissionEmbedLinks
	// PermissionAttachFiles allows for uploading images and files.
	PermissionAttachFiles
	// PermissionReadMessageHistory allows for reading of message history.
	PermissionReadMessageHistory
	// PermissionMentionEveryone allows for using the @everyone tag to notify all users in a channel, and the @here tag to notify all online users in a channel.
	PermissionMentionEveryone
	// PermissionUseExternalEmojis allows the usage of custom emojis from other servers.
	PermissionUseExternalEmojis
	// PermissionViewGuildInsights allows for viewing guild insights.
	PermissionViewGuildInsights
	// PermissionConnect allows for joining of a voice channel.
	PermissionConnect
	// PermissionSpeak allows for speaking in a voice channel.
	PermissionSpeak
	// PermissionMuteMembers allows for muting members in a voice channel.
	PermissionMuteMembers
	// PermissionDeafenMembers allows for deafening of members in a voice channel.
	PermissionDeafenMembers
	// PermissionMoveMembers allows for moving of members between voice channels.
	PermissionMoveMembers
	// PermissionUseVAD allows for using voice-activity-detection in a voice channel.
	PermissionUseVAD
	// PermissionChangeNickname allows for modification of own nickname.
	PermissionChangeNickname
	// PermissionManageNicknames allows for modification of other users nicknames.
	PermissionManageNicknames
	// PermissionManageRoles allows management and editing of roles ([Role]).
	PermissionManageRoles
	// PermissionManageWebhooks allows management and editing of webhooks ([Webhook]).
	PermissionManageWebhooks
	// PermissionManageGuildExpressions allows for editing and deleting emojis, stickers, and soundboard sounds created by all users.
	PermissionManageGuildExpressions
	// PermissionUseApplicationCommands allows members to use application commands ([ApplicationCommand]), including slash commands and context menu commands.
	PermissionUseApplicationCommands
	// PermissionRequestToSpeak allows for requesting to speak in stage channels.
	PermissionRequestToSpeak
	// PermissionManageEvents allows for editing and deleting scheduled events ([GuildScheduledEvent]) created by all users.
	PermissionManageEvents
	// PermissionManageThreads allows for deleting and archiving threads, and viewing all private threads.
	PermissionManageThreads
	// PermissionCreatePublicThreads allows for creating public and announcement threads.
	PermissionCreatePublicThreads
	// PermissionCreatePrivateThreads allows for creating private threads.
	PermissionCreatePrivateThreads
	// PermissionUseExternalStickers allows the usage of custom stickers from other servers.
	PermissionUseExternalStickers
	// PermissionSendMessagesInThreads allows for sending messages in threads.
	PermissionSendMessagesInThreads
	// PermissionUseEmbeddedActivities allows for using Activities (applications with the EMBEDDED flag).
	PermissionUseEmbeddedActivities
	// PermissionModerateMembers allows for timing out users to prevent them from sending or reacting to messages in chat and threads, and from speaking in voice and stage channels.
	PermissionModerateMembers
	// PermissionViewCreatorMonetizationAnalytics allows for viewing role subscription insights.
	PermissionViewCreatorMonetizationAnalytics
	// PermissionUseSoundboard allows for using soundboard in a voice channel.
	PermissionUseSoundboard
	// PermissionCreateGuildExpressions allows for creating emojis, stickers, and soundboard sounds, and editing and deleting those created by the current user.
	PermissionCreateGuildExpressions
	// PermissionCreateEvents allows for creating scheduled events ([GuildScheduledEvent]), and editing and deleting those created by the current user.
	PermissionCreateEvents
	// PermissionUseExternalSounds allows the usage of custom soundboard sounds from other servers.
	PermissionUseExternalSounds
	// PermissionSendVoiceMessages allows sending voice messages.
	PermissionSendVoiceMessages
	_
	// PermissionSetVoiceChannelStatus allows setting voice channel status.
	PermissionSetVoiceChannelStatus
	// PermissionSendPolls allows sending polls ([Poll]).
	PermissionSendPolls
	// PermissionUseExternalApps allows user-installed apps to send public responses. When disabled, users will still be allowed to use their apps but the responses will be ephemeral. This only applies to apps not also installed to the server.
	PermissionUseExternalApps
	// PermissionPinMessages allows pinning and unpinning messages.
	PermissionPinMessages
	// PermissionBypassSlowmode allows bypassing slowmode restrictions.
	PermissionBypassSlowmode

	// PermissionsAllText contains all text channel related permissions.
	PermissionsAllText = PermissionViewChannel |
		PermissionSendMessages |
		PermissionSendTTSMessages |
		PermissionManageMessages |
		PermissionEmbedLinks |
		PermissionAttachFiles |
		PermissionReadMessageHistory |
		PermissionMentionEveryone |
		PermissionSendVoiceMessages |
		PermissionSendPolls |
		PermissionUseExternalApps |
		PermissionPinMessages |
		PermissionBypassSlowmode

	// PermissionsAllThread contains all thread related permissions.
	PermissionsAllThread = PermissionManageThreads |
		PermissionCreatePublicThreads |
		PermissionCreatePrivateThreads |
		PermissionSendMessagesInThreads

	// PermissionsAllVoice contains all voice channel related permissions.
	PermissionsAllVoice = PermissionViewChannel |
		PermissionConnect |
		PermissionSpeak |
		PermissionStream |
		PermissionMuteMembers |
		PermissionDeafenMembers |
		PermissionMoveMembers |
		PermissionUseVAD |
		PermissionPrioritySpeaker |
		PermissionUseSoundboard |
		PermissionUseExternalSounds |
		PermissionRequestToSpeak |
		PermissionUseEmbeddedActivities |
		PermissionCreateGuildExpressions |
		PermissionCreateEvents |
		PermissionManageEvents |
		PermissionSetVoiceChannelStatus

	// PermissionsAllChannel contains all channel related permissions.
	PermissionsAllChannel = PermissionsAllText |
		PermissionsAllThread |
		PermissionsAllVoice |
		PermissionCreateInstantInvite |
		PermissionManageChannels |
		PermissionAddReactions |
		PermissionUseExternalEmojis |
		PermissionUseApplicationCommands |
		PermissionUseExternalStickers

	// PermissionsAll contains all permissions.
	PermissionsAll = PermissionsAllChannel |
		PermissionKickMembers |
		PermissionBanMembers |
		PermissionManageGuild |
		PermissionAdministrator |
		PermissionManageWebhooks |
		PermissionManageGuildExpressions |
		PermissionViewCreatorMonetizationAnalytics |
		PermissionViewGuildInsights |
		PermissionViewAuditLog |
		PermissionManageRoles |
		PermissionChangeNickname |
		PermissionManageNicknames |
		PermissionModerateMembers

	// PermissionsNone is the zero value of [Permissions].
	PermissionsNone Permissions = 0
)

var permissions = map[Permissions]string{
	PermissionCreateInstantInvite:              "Create Instant Invite",
	PermissionKickMembers:                      "Kick Members",
	PermissionBanMembers:                       "Ban Members",
	PermissionAdministrator:                    "Administrator",
	PermissionManageChannels:                   "Manage Channels",
	PermissionManageGuild:                      "Manage Server",
	PermissionAddReactions:                     "Add Reactions",
	PermissionViewAuditLog:                     "View Audit Logs",
	PermissionViewChannel:                      "View Channel",
	PermissionSendMessages:                     "Send Messages",
	PermissionSendTTSMessages:                  "Send TTS Messages",
	PermissionManageMessages:                   "Manage Messages",
	PermissionEmbedLinks:                       "Embed Links",
	PermissionAttachFiles:                      "Attach Files",
	PermissionReadMessageHistory:               "Read Message History",
	PermissionMentionEveryone:                  "Mention Everyone",
	PermissionUseExternalEmojis:                "Use External Emojis",
	PermissionConnect:                          "Connect",
	PermissionSpeak:                            "Speak",
	PermissionMuteMembers:                      "Mute Members",
	PermissionDeafenMembers:                    "Deafen Members",
	PermissionMoveMembers:                      "Move Members",
	PermissionUseVAD:                           "Use Voice Activity",
	PermissionPrioritySpeaker:                  "Priority Speaker",
	PermissionChangeNickname:                   "Change Nickname",
	PermissionManageNicknames:                  "Manage Nicknames",
	PermissionManageRoles:                      "Manage Roles",
	PermissionManageWebhooks:                   "Manage Webhooks",
	PermissionManageGuildExpressions:           "Manage Expressions",
	PermissionUseApplicationCommands:           "Use Application Commands",
	PermissionRequestToSpeak:                   "Request to Speak",
	PermissionManageEvents:                     "Manage Events",
	PermissionManageThreads:                    "Manage Threads",
	PermissionCreatePublicThreads:              "Create Public Threads",
	PermissionCreatePrivateThreads:             "Create Private Threads",
	PermissionUseExternalStickers:              "Use External Stickers",
	PermissionSendMessagesInThreads:            "Send Messages in Threads",
	PermissionUseEmbeddedActivities:            "Use Activities",
	PermissionModerateMembers:                  "Moderate Members",
	PermissionViewCreatorMonetizationAnalytics: "View Creator Monetization Analytics",
	PermissionUseSoundboard:                    "Use Soundboard",
	PermissionUseExternalSounds:                "Use External Sounds",
	PermissionStream:                           "Video",
	PermissionViewGuildInsights:                "View Server Insights",
	PermissionSendVoiceMessages:                "Send Voice Messages",
	PermissionSetVoiceChannelStatus:            "Set Voice Channel Status",
	PermissionSendPolls:                        "Create Polls",
	PermissionUseExternalApps:                  "Use External Apps",
	PermissionPinMessages:                      "Pin Messages",
	PermissionBypassSlowmode:                   "Bypass Slowmode",
}

// String returns the human-readable names of all permissions set, separated by a comma, or "None" if no permissions are set.
func (p Permissions) String() string {
	if p == PermissionsNone {
		return "None"
	}
	perms := new(strings.Builder)
	for permission, name := range permissions {
		if p.Has(permission) {
			perms.WriteString(name)
			perms.WriteString(", ")
		}
	}
	return perms.String()[:perms.Len()-2] // remove trailing comma and space
}

// MarshalJSONTo marshals permissions into a string.
func (p Permissions) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, strconv.FormatInt(int64(p), 10))
}

// UnmarshalJSONFrom unmarshalls permissions into an int64.
func (p *Permissions) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	switch tok.Kind() {
	case 'n':
		return nil
	case '"':
		perms, err := strconv.ParseInt(tok.String(), 10, 64)
		if err != nil {
			return err
		}
		*p = Permissions(perms)
		return nil
	default:
		return fmt.Errorf("cannot unmarshal JSON %s into Permissions", tok.Kind())
	}
}

// Add allows you to add multiple bits together, producing a new bit.
func (p Permissions) Add(bits ...Permissions) Permissions {
	return flags.Add(p, bits...)
}

// Remove allows you to subtract multiple bits from the first, producing a new bit.
func (p Permissions) Remove(bits ...Permissions) Permissions {
	return flags.Remove(p, bits...)
}

// Has will ensure that the bit includes all the bits entered.
func (p Permissions) Has(bits ...Permissions) bool {
	return flags.Has(p, bits...)
}

// Missing will check whether the bit is missing any one of the bits.
func (p Permissions) Missing(bits ...Permissions) bool {
	return flags.Missing(p, bits...)
}
