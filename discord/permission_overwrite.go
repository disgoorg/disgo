package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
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
// Unmarshalling JSON into a PermissionOverwrite needs [UnmarshalOptions]. disgo types containing a PermissionOverwrite apply them on their own.
//
// See: https://discord.com/developers/docs/resources/channel#overwrite-object
type PermissionOverwrite interface {
	// Type returns the [PermissionOverwriteType] of the overwrite.
	Type() PermissionOverwriteType
	// ID returns the role or user id of the overwrite.
	ID() snowflake.ID
}

// unmarshalPermissionOverwrite unmarshals the next value of dec into [RolePermissionOverwrite], [MemberPermissionOverwrite] or [UnknownPermissionOverwrite] depending on its type.
func unmarshalPermissionOverwrite(dec *jsontext.Decoder) (PermissionOverwrite, error) {
	// All overwrite types share the same fields, so decode them once and pick the type afterwards.
	var v UnknownPermissionOverwrite
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return nil, err
	}

	switch v.OverwriteType {
	case PermissionOverwriteTypeRole:
		return RolePermissionOverwrite{RoleID: v.OverwriteID, Allow: v.Allow, Deny: v.Deny}, nil
	case PermissionOverwriteTypeMember:
		return MemberPermissionOverwrite{UserID: v.OverwriteID, Allow: v.Allow, Deny: v.Deny}, nil
	default:
		return v, nil
	}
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

// MarshalJSONTo marshals the [RolePermissionOverwrite] including its type.
func (o RolePermissionOverwrite) MarshalJSONTo(enc *jsontext.Encoder) error {
	type rolePermissionOverwrite RolePermissionOverwrite
	return json.MarshalEncode(enc, struct {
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

// MarshalJSONTo marshals the [MemberPermissionOverwrite] including its type.
func (o MemberPermissionOverwrite) MarshalJSONTo(enc *jsontext.Encoder) error {
	type memberPermissionOverwrite MemberPermissionOverwrite
	return json.MarshalEncode(enc, struct {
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

// unmarshalPermissionOverwriteUpdate unmarshals the next value of dec into the concrete [PermissionOverwriteUpdate] type depending on its [PermissionOverwriteType].
func unmarshalPermissionOverwriteUpdate(dec *jsontext.Decoder) (PermissionOverwriteUpdate, error) {
	var t PermissionOverwriteType
	dec, err := jsonhelper.PeekField(dec, "type", &t)
	if err != nil {
		return nil, err
	}

	switch t {
	case PermissionOverwriteTypeRole:
		return unmarshalTo[RolePermissionOverwriteUpdate](dec)
	case PermissionOverwriteTypeMember:
		return unmarshalTo[MemberPermissionOverwriteUpdate](dec)
	default:
		return nil, fmt.Errorf("unknown permission overwrite type %d", t)
	}
}

// RolePermissionOverwriteUpdate is used to edit the channel permission overwrites for a [Role] in a [Channel].
//
// See: https://discord.com/developers/docs/resources/channel#edit-channel-permissions
type RolePermissionOverwriteUpdate struct {
	// Allow is the bitwise value of all allowed [Permissions] (default "0").
	Allow *Permissions `json:"allow,omitzero"`
	// Deny is the bitwise value of all disallowed [Permissions] (default "0").
	Deny *Permissions `json:"deny,omitzero"`
}

// MarshalJSONTo marshals the [RolePermissionOverwriteUpdate] including its type.
func (u RolePermissionOverwriteUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type rolePermissionOverwriteUpdate RolePermissionOverwriteUpdate
	return json.MarshalEncode(enc, struct {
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
	Allow *Permissions `json:"allow,omitzero"`
	// Deny is the bitwise value of all disallowed [Permissions] (default "0").
	Deny *Permissions `json:"deny,omitzero"`
}

// MarshalJSONTo marshals the [MemberPermissionOverwriteUpdate] including its type.
func (u MemberPermissionOverwriteUpdate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type memberPermissionOverwriteUpdate MemberPermissionOverwriteUpdate
	return json.MarshalEncode(enc, struct {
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
