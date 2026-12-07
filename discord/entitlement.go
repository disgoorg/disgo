package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// Entitlement represents that a [User] or [Guild] has access to a premium offering in your application.
//
// See: https://discord.com/developers/docs/resources/entitlement#entitlement-object
type Entitlement struct {
	// ID is the ID of the entitlement.
	ID snowflake.ID `json:"id"`
	// SkuID is the ID of the [SKU].
	SkuID snowflake.ID `json:"sku_id"`
	// ApplicationID is the ID of the parent [Application].
	ApplicationID snowflake.ID `json:"application_id"`
	// UserID is the ID of the [User] that is granted access to the entitlement's sku.
	UserID *snowflake.ID `json:"user_id"`
	// PromotionID is the ID of the promotion of the entitlement.
	// This field is not documented in the entitlement structure by Discord.
	PromotionID *snowflake.ID `json:"promotion_id"`
	// Type is the [EntitlementType] of the entitlement.
	Type EntitlementType `json:"type"`
	// Deleted is whether the entitlement was deleted.
	Deleted bool `json:"deleted"`
	// GiftCodeFlags are the gift code flags of the entitlement.
	// This field is not documented in the entitlement structure by Discord.
	GiftCodeFlags int `json:"gift_code_flags"`
	// Consumed is, for consumable items, whether or not the entitlement has been consumed.
	Consumed *bool `json:"consumed"`
	// StartsAt is the start date at which the entitlement is valid.
	StartsAt *time.Time `json:"starts_at"`
	// EndsAt is the date at which the entitlement is no longer valid.
	EndsAt *time.Time `json:"ends_at"`
	// GuildID is the ID of the [Guild] that is granted access to the entitlement's sku.
	GuildID *snowflake.ID `json:"guild_id"`
	// SubscriptionID is the ID of the [Subscription] of the entitlement.
	// This field is not documented in the entitlement structure by Discord.
	SubscriptionID *snowflake.ID `json:"subscription_id"`
}

// EntitlementType is the type of [Entitlement].
//
// See: https://discord.com/developers/docs/resources/entitlement#entitlement-object-entitlement-types
type EntitlementType int

const (
	// EntitlementTypePurchase means the entitlement was purchased by user.
	EntitlementTypePurchase EntitlementType = iota + 1
	// EntitlementTypePremiumSubscription means the entitlement is for a Discord Nitro subscription.
	EntitlementTypePremiumSubscription
	// EntitlementTypeDeveloperGift means the entitlement was gifted by developer.
	EntitlementTypeDeveloperGift
	// EntitlementTypeTestModePurchase means the entitlement was purchased by a dev in application test mode.
	EntitlementTypeTestModePurchase
	// EntitlementTypeFreePurchase means the entitlement was granted when the [SKU] was free.
	EntitlementTypeFreePurchase
	// EntitlementTypeUserGift means the entitlement was gifted by another user.
	EntitlementTypeUserGift
	// EntitlementTypePremiumPurchase means the entitlement was claimed by user for free as a Nitro Subscriber.
	EntitlementTypePremiumPurchase
	// EntitlementTypeApplicationSubscription means the entitlement was purchased as an app subscription.
	EntitlementTypeApplicationSubscription
)

// TestEntitlementCreate is used to create a test [Entitlement] to a given [SKU] for a given [Guild] or [User].
//
// See: https://discord.com/developers/docs/resources/entitlement#create-test-entitlement
type TestEntitlementCreate struct {
	// SkuID is the ID of the [SKU] to grant the entitlement to.
	SkuID snowflake.ID `json:"sku_id"`
	// OwnerID is the ID of the [Guild] or [User] to grant the entitlement to.
	OwnerID snowflake.ID `json:"owner_id"`
	// OwnerType is the [EntitlementOwnerType], i.e. whether the entitlement is granted to a guild or a user.
	OwnerType EntitlementOwnerType `json:"owner_type"`
}

// EntitlementOwnerType is the type of owner of a test entitlement created with [TestEntitlementCreate].
//
// See: https://discord.com/developers/docs/resources/entitlement#create-test-entitlement-json-params
type EntitlementOwnerType int

const (
	// EntitlementOwnerTypeGuild is used for a guild subscription.
	EntitlementOwnerTypeGuild EntitlementOwnerType = iota + 1
	// EntitlementOwnerTypeUser is used for a user subscription.
	EntitlementOwnerTypeUser
)
