package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// SKU (stock-keeping unit) represents a premium offering that can be made available to your [Application]'s users or guilds.
//
// See: https://discord.com/developers/docs/resources/sku#sku-object
type SKU struct {
	// ID is the id of the [SKU].
	ID snowflake.ID `json:"id"`
	// Type is the [SKUType] of the [SKU].
	Type SKUType `json:"type"`
	// ApplicationID is the id of the parent [Application].
	ApplicationID snowflake.ID `json:"application_id"`
	// Name is the customer-facing name of your premium offering.
	Name string `json:"name"`
	// Slug is the system-generated URL slug based on the [SKU]'s name.
	Slug string `json:"slug"`
	// DependentSkuID is not documented by Discord.
	DependentSkuID *snowflake.ID `json:"dependent_sku_id"`
	// AccessType is not documented by Discord.
	AccessType int `json:"access_type"`
	// Features is not documented by Discord.
	Features []string `json:"features"`
	// ReleaseDate is not documented by Discord.
	ReleaseDate *time.Time `json:"release_date"`
	// Premium is not documented by Discord.
	Premium bool `json:"premium"`
	// Flags are the [SKUFlags] combined as a bitfield.
	Flags SKUFlags `json:"flags"`
	// ShowAgeGate is not documented by Discord.
	ShowAgeGate bool `json:"show_age_gate"`
}

// SKUType is the type of [SKU].
//
// See: https://discord.com/developers/docs/resources/sku#sku-object-sku-types
type SKUType int

const (
	// SKUTypeDurable is a durable one-time purchase.
	SKUTypeDurable SKUType = iota + 2
	// SKUTypeConsumable is a consumable one-time purchase.
	SKUTypeConsumable
	_
	// SKUTypeSubscription represents a recurring subscription.
	SKUTypeSubscription
	// SKUTypeSubscriptionGroup is a system-generated group for each [SKUTypeSubscription] [SKU] created.
	SKUTypeSubscriptionGroup
)

// SKUFlags are the flags of a [SKU] combined as a bitfield.
// They can be used to differentiate user and server subscriptions.
//
// See: https://discord.com/developers/docs/resources/sku#sku-object-sku-flags
type SKUFlags int

const (
	// SKUFlagAvailable means the [SKU] is available for purchase.
	SKUFlagAvailable SKUFlags = 1 << (iota + 2)
	_
	_
	_
	_
	// SKUFlagGuildSubscription is a recurring [SKU] that can be purchased by a user and applied to a single server.
	// It grants access to every user in that server.
	SKUFlagGuildSubscription
	// SKUFlagUserSubscription is a recurring [SKU] purchased by a user for themselves.
	// It grants access to the purchasing user in every server.
	SKUFlagUserSubscription
)
