package discord

import (
	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// PermissionOverwriteType is the type of [PermissionOverwrite], either 0 (role) or 1 (member).
//
// See: https://discord.com/developers/docs/resources/channel#overwrite-object-overwrite-structure
type PermissionOverwriteType int

// Constants for [PermissionOverwriteType].
const (
	// PermissionOverwriteTypeRole is the type of a [PermissionOverwrite] for a [Role].
	PermissionOverwriteTypeRole PermissionOverwriteType = iota
	// PermissionOverwriteTypeMember is the type of a [PermissionOverwrite] for a [Member].
	PermissionOverwriteTypeMember
)

// PermissionOverwrites is a list of [PermissionOverwrite] values of a [GuildChannel].
type PermissionOverwrites []PermissionOverwrite

// Get returns the [PermissionOverwrite] with the given [PermissionOverwriteType] and id, and whether it was found.
func (p PermissionOverwrites) Get(overwriteType PermissionOverwriteType, id snowflake.ID) (PermissionOverwrite, bool) {
	for _, v := range p {
		if v.Type() == overwriteType && v.ID() == id {
			return v, true
		}
	}
	return nil, false
}

// Role returns the [RolePermissionOverwrite] for the given [Role] id, and whether it was found.
func (p PermissionOverwrites) Role(id snowflake.ID) (RolePermissionOverwrite, bool) {
	if overwrite, ok := p.Get(PermissionOverwriteTypeRole, id); ok {
		return overwrite.(RolePermissionOverwrite), true
	}
	return RolePermissionOverwrite{}, false
}

// Member returns the [MemberPermissionOverwrite] for the given [User] id, and whether it was found.
func (p PermissionOverwrites) Member(id snowflake.ID) (MemberPermissionOverwrite, bool) {
	if overwrite, ok := p.Get(PermissionOverwriteTypeMember, id); ok {
		return overwrite.(MemberPermissionOverwrite), true
	}
	return MemberPermissionOverwrite{}, false
}

// PermissionOverwrite is an explicit permission overwrite for a [Role] or [Member] in a [GuildChannel].
// It is implemented by [RolePermissionOverwrite], [MemberPermissionOverwrite] and [UnknownPermissionOverwrite].
//
// See: https://discord.com/developers/docs/resources/channel#overwrite-object
type PermissionOverwrite interface {
	// Type returns the [PermissionOverwriteType] of the overwrite.
	Type() PermissionOverwriteType
	// ID returns the role or user id of the overwrite.
	ID() snowflake.ID
}

// UnmarshalPermissionOverwrite is used to unmarshal a [PermissionOverwrite] into its concrete type based on its [PermissionOverwriteType].
type UnmarshalPermissionOverwrite struct {
	PermissionOverwrite
}

// UnmarshalJSON unmarshals the [PermissionOverwrite] into [RolePermissionOverwrite], [MemberPermissionOverwrite] or [UnknownPermissionOverwrite] depending on its type.
func (o *UnmarshalPermissionOverwrite) UnmarshalJSON(data []byte) error {
	var oType struct {
		Type PermissionOverwriteType `json:"type"`
	}

	if err := json.Unmarshal(data, &oType); err != nil {
		return err
	}

	var (
		overwrite PermissionOverwrite
		err       error
	)

	switch oType.Type {
	case PermissionOverwriteTypeRole:
		var v RolePermissionOverwrite
		err = json.Unmarshal(data, &v)
		overwrite = v

	case PermissionOverwriteTypeMember:
		var v MemberPermissionOverwrite
		err = json.Unmarshal(data, &v)
		overwrite = v

	default:
		var v UnknownPermissionOverwrite
		err = json.Unmarshal(data, &v)
		overwrite = v
	}

	if err != nil {
		return err
	}

	o.PermissionOverwrite = overwrite
	return nil
}

// RolePermissionOverwrite is a [PermissionOverwrite] for a [Role].
//
// See: https://discord.com/developers/docs/resources/channel#overwrite-object
type RolePermissionOverwrite struct {
	// RoleID is the [Role] id.
	RoleID snowflake.ID `json:"id"`
	// Allow is the permission bit set of allowed [Permissions].
	Allow Permissions `json:"allow"`
	// Deny is the permission bit set of denied [Permissions].
	Deny Permissions `json:"deny"`
}

// ID returns the role id of the overwrite.
func (o RolePermissionOverwrite) ID() snowflake.ID {
	return o.RoleID
}

// MarshalJSON marshals the [RolePermissionOverwrite] including its type.
func (o RolePermissionOverwrite) MarshalJSON() ([]byte, error) {
	type rolePermissionOverwrite RolePermissionOverwrite
	return json.Marshal(struct {
		Type PermissionOverwriteType `json:"type"`
		rolePermissionOverwrite
	}{
		Type:                    o.Type(),
		rolePermissionOverwrite: rolePermissionOverwrite(o),
	})
}

// Type returns [PermissionOverwriteTypeRole].
func (o RolePermissionOverwrite) Type() PermissionOverwriteType {
	return PermissionOverwriteTypeRole
}

// MemberPermissionOverwrite is a [PermissionOverwrite] for a [Member].
//
// See: https://discord.com/developers/docs/resources/channel#overwrite-object
type MemberPermissionOverwrite struct {
	// UserID is the [User] id.
	UserID snowflake.ID `json:"id"`
	// Allow is the permission bit set of allowed [Permissions].
	Allow Permissions `json:"allow"`
	// Deny is the permission bit set of denied [Permissions].
	Deny Permissions `json:"deny"`
}

// ID returns the user id of the overwrite.
func (o MemberPermissionOverwrite) ID() snowflake.ID {
	return o.UserID
}

// MarshalJSON marshals the [MemberPermissionOverwrite] including its type.
func (o MemberPermissionOverwrite) MarshalJSON() ([]byte, error) {
	type memberPermissionOverwrite MemberPermissionOverwrite
	return json.Marshal(struct {
		Type PermissionOverwriteType `json:"type"`
		memberPermissionOverwrite
	}{
		Type:                      o.Type(),
		memberPermissionOverwrite: memberPermissionOverwrite(o),
	})
}

// Type returns [PermissionOverwriteTypeMember].
func (o MemberPermissionOverwrite) Type() PermissionOverwriteType {
	return PermissionOverwriteTypeMember
}

// UnknownPermissionOverwrite is a [PermissionOverwrite] with a type the library does not recognize yet.
type UnknownPermissionOverwrite struct {
	// OverwriteType is the [PermissionOverwriteType] of the overwrite.
	OverwriteType PermissionOverwriteType `json:"type"`
	// OverwriteID is the [Role] or [User] id.
	OverwriteID snowflake.ID `json:"id"`
	// Allow is the permission bit set of allowed [Permissions].
	Allow Permissions `json:"allow"`
	// Deny is the permission bit set of denied [Permissions].
	Deny Permissions `json:"deny"`
}

// ID returns the id of the overwrite.
func (o UnknownPermissionOverwrite) ID() snowflake.ID {
	return o.OverwriteID
}

// Type returns the type of the overwrite.
func (o UnknownPermissionOverwrite) Type() PermissionOverwriteType {
	return o.OverwriteType
}

// PermissionOverwriteUpdate is used to edit the channel permission overwrites for a [User] or [Role] in a [Channel].
// It is implemented by [RolePermissionOverwriteUpdate] and [MemberPermissionOverwriteUpdate].
//
// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
type PermissionOverwriteUpdate interface {
	// Type returns the [PermissionOverwriteType] of the overwrite.
	Type() PermissionOverwriteType
}

// RolePermissionOverwriteUpdate is used to edit the channel permission overwrites for a [Role] in a [Channel].
//
// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
type RolePermissionOverwriteUpdate struct {
	// Allow is the bitwise value of all allowed [Permissions] (default "0").
	Allow *Permissions `json:"allow,omitempty"`
	// Deny is the bitwise value of all disallowed [Permissions] (default "0").
	Deny *Permissions `json:"deny,omitempty"`
}

// MarshalJSON marshals the [RolePermissionOverwriteUpdate] including its type.
func (u RolePermissionOverwriteUpdate) MarshalJSON() ([]byte, error) {
	type rolePermissionOverwriteUpdate RolePermissionOverwriteUpdate
	return json.Marshal(struct {
		Type PermissionOverwriteType `json:"type"`
		rolePermissionOverwriteUpdate
	}{
		Type:                          u.Type(),
		rolePermissionOverwriteUpdate: rolePermissionOverwriteUpdate(u),
	})
}

// Type returns [PermissionOverwriteTypeRole].
func (RolePermissionOverwriteUpdate) Type() PermissionOverwriteType {
	return PermissionOverwriteTypeRole
}

// MemberPermissionOverwriteUpdate is used to edit the channel permission overwrites for a [Member] in a [Channel].
//
// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
type MemberPermissionOverwriteUpdate struct {
	// Allow is the bitwise value of all allowed [Permissions] (default "0").
	Allow *Permissions `json:"allow,omitempty"`
	// Deny is the bitwise value of all disallowed [Permissions] (default "0").
	Deny *Permissions `json:"deny,omitempty"`
}

// MarshalJSON marshals the [MemberPermissionOverwriteUpdate] including its type.
func (u MemberPermissionOverwriteUpdate) MarshalJSON() ([]byte, error) {
	type memberPermissionOverwriteUpdate MemberPermissionOverwriteUpdate
	return json.Marshal(struct {
		Type PermissionOverwriteType `json:"type"`
		memberPermissionOverwriteUpdate
	}{
		Type:                            u.Type(),
		memberPermissionOverwriteUpdate: memberPermissionOverwriteUpdate(u),
	})
}

// Type returns [PermissionOverwriteTypeMember].
func (MemberPermissionOverwriteUpdate) Type() PermissionOverwriteType {
	return PermissionOverwriteTypeMember
}
