package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// ApplicationCommandPermissionType is the type of an [ApplicationCommandPermission].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permission-type
type ApplicationCommandPermissionType int

// All [ApplicationCommandPermissionType] values.
const (
	ApplicationCommandPermissionTypeRole ApplicationCommandPermissionType = iota + 1
	ApplicationCommandPermissionTypeUser
	ApplicationCommandPermissionTypeChannel
)

// ApplicationCommandPermissionsSet is used to overwrite all permissions ([ApplicationCommandPermission]) of a command in a [Guild].
//
// See: https://discord.com/developers/docs/interactions/application-commands#edit-application-command-permissions-json-params
type ApplicationCommandPermissionsSet struct {
	// ID is the ID of the command, omitted when zero.
	ID snowflake.ID `json:"id,omitzero"`
	// Permissions are the permissions ([ApplicationCommandPermission]) for the command in the guild.
	Permissions []ApplicationCommandPermission `json:"permissions"`
}

// ApplicationCommandPermissions holds all permissions for an app's commands in a [Guild].
// When [ApplicationCommandPermissions.ID] is the [Application] ID instead of a command ID, the permissions apply to all commands that do not contain explicit overwrites.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-guild-application-command-permissions-structure
type ApplicationCommandPermissions struct {
	// ID is the ID of the command or the [Application] ID.
	ID snowflake.ID `json:"id"`
	// ApplicationID is the ID of the [Application] the command belongs to.
	ApplicationID snowflake.ID `json:"application_id"`
	// GuildID is the ID of the [Guild].
	GuildID snowflake.ID `json:"guild_id"`
	// Permissions are the permissions ([ApplicationCommandPermission]) for the command in the guild, max of 100.
	Permissions []ApplicationCommandPermission `json:"permissions"`
}

// UnmarshalJSONFrom implements [json.UnmarshalerFrom].
func (p *ApplicationCommandPermissions) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type applicationCommandPermissions ApplicationCommandPermissions
	*p = ApplicationCommandPermissions{}
	return json.UnmarshalDecode(dec, (*applicationCommandPermissions)(p), UnmarshalOptions)
}

// unmarshalApplicationCommandPermission unmarshals the next value of dec into the concrete [ApplicationCommandPermission] type.
func unmarshalApplicationCommandPermission(dec *jsontext.Decoder) (ApplicationCommandPermission, error) {
	data, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	var pType ApplicationCommandPermissionType
	if err := jsonhelper.UnmarshalField(data, "type", &pType); err != nil {
		return nil, err
	}

	var applicationCommandPermission ApplicationCommandPermission

	switch pType {
	case ApplicationCommandPermissionTypeRole:
		var v ApplicationCommandPermissionRole
		err = json.Unmarshal(data, &v)
		applicationCommandPermission = v

	case ApplicationCommandPermissionTypeUser:
		var v ApplicationCommandPermissionUser
		err = json.Unmarshal(data, &v)
		applicationCommandPermission = v

	case ApplicationCommandPermissionTypeChannel:
		var v ApplicationCommandPermissionChannel
		err = json.Unmarshal(data, &v)
		applicationCommandPermission = v

	default:
		var v UnknownApplicationCommandPermission
		err = json.Unmarshal(data, &v)
		applicationCommandPermission = v
	}

	if err != nil {
		return nil, err
	}

	return applicationCommandPermission, nil
}

// ApplicationCommandPermission allows you to enable or disable commands for specific users ([User]), roles ([Role]), or channels ([Channel]) within a [Guild].
//
// Unmarshalling JSON into an ApplicationCommandPermission needs [UnmarshalOptions]. disgo types containing an ApplicationCommandPermission apply them on their own.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permissions-structure
type ApplicationCommandPermission interface {
	json.MarshalerTo
	// Type returns the [ApplicationCommandPermissionType] of the permission.
	Type() ApplicationCommandPermissionType
	// ID returns the ID of the [Role], [User], or [Channel]. It can also be a permission constant
	// (the [Guild] ID for @everyone, or [AllGuildChannels] for all channels).
	ID() snowflake.ID
	applicationCommandPermission()
}

// ApplicationCommandPermissionRole is an [ApplicationCommandPermission] for a [Role].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permissions-structure
type ApplicationCommandPermissionRole struct {
	// RoleID is the ID of the [Role]. It can also be the [Guild] ID to target @everyone.
	RoleID snowflake.ID `json:"id"`
	// Permission is true to allow, false to disallow.
	Permission bool `json:"permission"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (p ApplicationCommandPermissionRole) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandPermissionRole ApplicationCommandPermissionRole
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandPermissionType `json:"type"`
		applicationCommandPermissionRole
	}{
		Type:                             p.Type(),
		applicationCommandPermissionRole: applicationCommandPermissionRole(p),
	})
}

// Type returns [ApplicationCommandPermissionTypeRole].
func (ApplicationCommandPermissionRole) Type() ApplicationCommandPermissionType {
	return ApplicationCommandPermissionTypeRole
}

// ID returns the [ApplicationCommandPermissionRole.RoleID].
func (p ApplicationCommandPermissionRole) ID() snowflake.ID            { return p.RoleID }
func (ApplicationCommandPermissionRole) applicationCommandPermission() {}

// ApplicationCommandPermissionUser is an [ApplicationCommandPermission] for a [User].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permissions-structure
type ApplicationCommandPermissionUser struct {
	// UserID is the ID of the [User].
	UserID snowflake.ID `json:"id"`
	// Permission is true to allow, false to disallow.
	Permission bool `json:"permission"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (p ApplicationCommandPermissionUser) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandPermissionUser ApplicationCommandPermissionUser
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandPermissionType `json:"type"`
		applicationCommandPermissionUser
	}{
		Type:                             p.Type(),
		applicationCommandPermissionUser: applicationCommandPermissionUser(p),
	})
}

// Type returns [ApplicationCommandPermissionTypeUser].
func (ApplicationCommandPermissionUser) Type() ApplicationCommandPermissionType {
	return ApplicationCommandPermissionTypeUser
}

// ID returns the [ApplicationCommandPermissionUser.UserID].
func (p ApplicationCommandPermissionUser) ID() snowflake.ID            { return p.UserID }
func (ApplicationCommandPermissionUser) applicationCommandPermission() {}

// AllGuildChannels returns the permission constant representing all channels in the [Guild] (guild_id - 1),
// which can be used as the ID of an [ApplicationCommandPermissionChannel].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permissions-constants
func AllGuildChannels(guildID snowflake.ID) snowflake.ID {
	return snowflake.ID(uint64(guildID) - 1)
}

// ApplicationCommandPermissionChannel is an [ApplicationCommandPermission] for a [Channel].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-permissions-object-application-command-permissions-structure
type ApplicationCommandPermissionChannel struct {
	// ChannelID is the ID of the [Channel]. It can also be [AllGuildChannels] to target all channels.
	ChannelID snowflake.ID `json:"id"`
	// Permission is true to allow, false to disallow.
	Permission bool `json:"permission"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (p ApplicationCommandPermissionChannel) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationCommandPermissionChannel ApplicationCommandPermissionChannel
	return json.MarshalEncode(enc, struct {
		Type ApplicationCommandPermissionType `json:"type"`
		applicationCommandPermissionChannel
	}{
		Type:                                p.Type(),
		applicationCommandPermissionChannel: applicationCommandPermissionChannel(p),
	})
}

// Type returns [ApplicationCommandPermissionTypeChannel].
func (ApplicationCommandPermissionChannel) Type() ApplicationCommandPermissionType {
	return ApplicationCommandPermissionTypeChannel
}

// ID returns the [ApplicationCommandPermissionChannel.ChannelID].
func (p ApplicationCommandPermissionChannel) ID() snowflake.ID            { return p.ChannelID }
func (ApplicationCommandPermissionChannel) applicationCommandPermission() {}

// UnknownApplicationCommandPermission is an [ApplicationCommandPermission] with a type the library does not recognize yet.
type UnknownApplicationCommandPermission struct {
	// PermissionType is the [ApplicationCommandPermissionType] of the permission.
	PermissionType ApplicationCommandPermissionType `json:"type"`
	// PermissionID is the ID of the [Role], [User], or [Channel].
	PermissionID snowflake.ID `json:"id"`
	// Permission is true to allow, false to disallow.
	Permission bool `json:"permission"`
}

// MarshalJSONTo implements [json.MarshalerTo].
func (p UnknownApplicationCommandPermission) MarshalJSONTo(enc *jsontext.Encoder) error {
	type unknownApplicationCommandPermission UnknownApplicationCommandPermission
	return json.MarshalEncode(enc, unknownApplicationCommandPermission(p))
}

// Type returns the [UnknownApplicationCommandPermission.PermissionType].
func (p UnknownApplicationCommandPermission) Type() ApplicationCommandPermissionType {
	return p.PermissionType
}

// ID returns the [UnknownApplicationCommandPermission.PermissionID].
func (p UnknownApplicationCommandPermission) ID() snowflake.ID            { return p.PermissionID }
func (UnknownApplicationCommandPermission) applicationCommandPermission() {}
