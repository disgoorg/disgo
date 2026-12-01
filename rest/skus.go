package rest

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

var _ SKUs = (*skusImpl)(nil)

// NewSKUs returns a new [SKUs] which uses the given [Client] to make requests.
func NewSKUs(client Client) SKUs {
	return &skusImpl{client: client}
}

// SKUs provides access to Discord's SKU and subscription endpoints.
//
// See: https://discord.com/developers/docs/resources/sku
type SKUs interface {
	// GetSKUs returns all [discord.SKU] objects for a given application.
	//
	// See: https://discord.com/developers/docs/resources/sku#list-skus
	GetSKUs(applicationID snowflake.ID, opts ...RequestOpt) ([]discord.SKU, error)

	// GetSKUSubscriptions returns all subscriptions containing the [discord.SKU], filtered by user. Returns a list of [discord.Subscription] objects.
	//
	// before lists subscriptions before this ID.
	// after lists subscriptions after this ID.
	// limit is the number of results to return (1-100).
	// userID is the user ID for which to return subscriptions. Required except for OAuth queries.
	//
	// See: https://discord.com/developers/docs/resources/subscription#list-sku-subscriptions
	GetSKUSubscriptions(skuID snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, userID snowflake.ID, opts ...RequestOpt) ([]discord.Subscription, error)
	// GetSKUSubscriptionsPage returns a [Page] which pages through the subscriptions of a SKU using [SKUs.GetSKUSubscriptions], starting at startID.
	// limit is the number of results to return per page (1-100).
	//
	// See: https://discord.com/developers/docs/resources/subscription#list-sku-subscriptions
	GetSKUSubscriptionsPage(skuID snowflake.ID, userID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Subscription]
	// GetSKUSubscription gets a subscription by its ID. Returns a [discord.Subscription].
	//
	// See: https://discord.com/developers/docs/resources/subscription#get-sku-subscription
	GetSKUSubscription(skuID snowflake.ID, subscriptionID snowflake.ID, opts ...RequestOpt) (*discord.Subscription, error)
}

type skusImpl struct {
	client Client
}

func (s *skusImpl) GetSKUs(applicationID snowflake.ID, opts ...RequestOpt) (skus []discord.SKU, err error) {
	err = s.client.Do(GetSKUs.Compile(nil, applicationID), nil, &skus, opts...)
	return
}

func (s *skusImpl) GetSKUSubscriptions(skuID snowflake.ID, before snowflake.ID, after snowflake.ID, limit int, userID snowflake.ID, opts ...RequestOpt) (subscriptions []discord.Subscription, err error) {
	values := discord.QueryValues{}
	if before != 0 {
		values["before"] = before
	}
	if after != 0 {
		values["after"] = after
	}
	if limit != 0 {
		values["limit"] = limit
	}
	if userID != 0 {
		values["user_id"] = userID
	}
	err = s.client.Do(GetSKUSubscriptions.Compile(values, skuID), nil, &subscriptions, opts...)
	return
}

func (s *skusImpl) GetSKUSubscriptionsPage(skuID snowflake.ID, userID snowflake.ID, startID snowflake.ID, limit int, opts ...RequestOpt) Page[discord.Subscription] {
	return Page[discord.Subscription]{
		getItemsFunc: func(before snowflake.ID, after snowflake.ID) ([]discord.Subscription, error) {
			return s.GetSKUSubscriptions(skuID, before, after, limit, userID, opts...)
		},
		getIDFunc: func(subscription discord.Subscription) snowflake.ID {
			return subscription.ID
		},
		ID: startID,
	}
}

func (s *skusImpl) GetSKUSubscription(skuID snowflake.ID, subscriptionID snowflake.ID, opts ...RequestOpt) (subscription *discord.Subscription, err error) {
	err = s.client.Do(GetSKUSubscription.Compile(nil, skuID, subscriptionID), nil, &subscription, opts...)
	return
}
