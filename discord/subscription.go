package discord

import (
	"time"

	"github.com/disgoorg/snowflake/v2"
)

// Subscription represents a user making recurring payments for at least one [SKU] over an ongoing period.
// Successful payments grant the user access to entitlements ([Entitlement]) associated with the [SKU].
//
// See: https://discord.com/developers/docs/resources/subscription#subscription-object
type Subscription struct {
	// ID is the id of the subscription.
	ID snowflake.ID `json:"id"`
	// UserID is the id of the [User] who is subscribed.
	UserID snowflake.ID `json:"user_id"`
	// SkuIDs is the list of SKUs ([SKU]) subscribed to.
	SkuIDs []snowflake.ID `json:"sku_ids"`
	// EntitlementIDs is the list of entitlements ([Entitlement]) granted for this subscription.
	EntitlementIDs []snowflake.ID `json:"entitlement_ids"`
	// RenewalSkuIDs is the list of SKUs ([SKU]) that this user will be subscribed to at renewal.
	RenewalSkuIDs []snowflake.ID `json:"renewal_sku_ids"`
	// CurrentPeriodStart is the start of the current subscription period.
	CurrentPeriodStart time.Time `json:"current_period_start"`
	// CurrentPeriodEnd is the end of the current subscription period.
	CurrentPeriodEnd time.Time `json:"current_period_end"`
	// Status is the current [SubscriptionStatus] of the subscription.
	Status SubscriptionStatus `json:"status"`
	// CanceledAt is when the subscription was canceled.
	CanceledAt *time.Time `json:"canceled_at"`
	// Country is the ISO3166-1 alpha-2 country code of the payment source used to purchase the subscription.
	// Missing unless queried with a private OAuth scope.
	Country *string `json:"country"`
}

// SubscriptionStatus is the status of a [Subscription].
//
// See: https://discord.com/developers/docs/resources/subscription#subscription-statuses
type SubscriptionStatus int

const (
	// SubscriptionStatusActive means the subscription is active and scheduled to renew.
	SubscriptionStatusActive SubscriptionStatus = iota
	// SubscriptionStatusInactive means the subscription is inactive and not being charged.
	SubscriptionStatusInactive
	// SubscriptionStatusEnding means the subscription is active but will not renew.
	SubscriptionStatusEnding
)
