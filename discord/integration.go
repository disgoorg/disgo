package discord

import (
	"slices"
	"time"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// IntegrationType is the type of [Integration].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object-integration-structure
type IntegrationType string

// All [IntegrationType] values.
const (
	// IntegrationTypeTwitch is the type of a [TwitchIntegration].
	IntegrationTypeTwitch IntegrationType = "twitch"
	// IntegrationTypeYouTube is the type of a [YouTubeIntegration].
	IntegrationTypeYouTube IntegrationType = "youtube"
	// IntegrationTypeBot is the type of a [BotIntegration].
	IntegrationTypeBot IntegrationType = "discord"
	// IntegrationTypeGuildSubscription is the type of a [GuildSubscriptionIntegration].
	IntegrationTypeGuildSubscription IntegrationType = "guild_subscription"
)

// IntegrationAccount represents the account information of an [Integration].
//
// See: https://discord.com/developers/docs/resources/guild#integration-account-object
type IntegrationAccount struct {
	// ID is the id of the account.
	ID string `json:"id"`
	// Name is the name of the account.
	Name string `json:"name"`
}

// IntegrationApplication represents the bot/OAuth2 application of a discord [Integration].
//
// See: https://discord.com/developers/docs/resources/guild#integration-application-object
type IntegrationApplication struct {
	// ID is the id of the app.
	ID snowflake.ID `json:"id"`
	// Name is the name of the app.
	Name string `json:"name"`
	// Icon is the icon hash of the app.
	Icon string `json:"icon"`
	// Description is the description of the app.
	Description string `json:"description"`
	// Summary is the summary of the app. This field is not documented by Discord.
	Summary string `json:"summary"`
	// Client is the bot [User] associated with this application.
	Client User `json:"bot"`
}

// Integration represents a guild integration.
// It is implemented by [TwitchIntegration], [YouTubeIntegration], [BotIntegration], [GuildSubscriptionIntegration] and [UnknownIntegration].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object
type Integration interface {
	json.Marshaler
	// Type returns the [IntegrationType] of the [Integration].
	Type() IntegrationType
	// ID returns the id of the [Integration].
	ID() snowflake.ID
	// CreatedAt returns the creation time of the [Integration], derived from its ID.
	CreatedAt() time.Time
}

// UnmarshalIntegration is a helper struct to unmarshal an [Integration] into its concrete type based on its [IntegrationType].
type UnmarshalIntegration struct {
	Integration
}

// UnmarshalJSON unmarshals the [Integration] into its concrete type based on its [IntegrationType].
// Unknown types are unmarshalled into an [UnknownIntegration].
func (i *UnmarshalIntegration) UnmarshalJSON(data []byte) error {
	var cType struct {
		Type IntegrationType `json:"type"`
	}

	if err := json.Unmarshal(data, &cType); err != nil {
		return err
	}

	var (
		integration Integration
		err         error
	)

	switch cType.Type {
	case IntegrationTypeTwitch:
		var v TwitchIntegration
		err = json.Unmarshal(data, &v)
		integration = v

	case IntegrationTypeYouTube:
		var v YouTubeIntegration
		err = json.Unmarshal(data, &v)
		integration = v

	case IntegrationTypeBot:
		var v BotIntegration
		err = json.Unmarshal(data, &v)
		integration = v

	case IntegrationTypeGuildSubscription:
		var v GuildSubscriptionIntegration
		err = json.Unmarshal(data, &v)
		integration = v

	default:
		var v UnknownIntegration
		err = json.Unmarshal(data, &v)
		integration = v
	}

	if err != nil {
		return err
	}

	i.Integration = integration
	return nil
}

// TwitchIntegration is an [Integration] of type [IntegrationTypeTwitch].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object
type TwitchIntegration struct {
	// IntegrationID is the integration id.
	IntegrationID snowflake.ID `json:"id"`
	// Name is the integration name.
	Name string `json:"name"`
	// Enabled is whether this integration is enabled.
	Enabled bool `json:"enabled"`
	// Syncing is whether this integration is syncing.
	Syncing bool `json:"syncing"`
	// RoleID is the id that this integration uses for "subscribers".
	RoleID snowflake.ID `json:"role_id"`
	// EnableEmoticons is whether emoticons should be synced for this integration.
	EnableEmoticons bool `json:"enable_emoticons"`
	// ExpireBehavior is the [IntegrationExpireBehavior] of expiring subscribers.
	ExpireBehavior IntegrationExpireBehavior `json:"expire_behavior"`
	// ExpireGracePeriod is the grace period (in days) before expiring subscribers.
	ExpireGracePeriod int `json:"expire_grace_period"`
	// User is the [User] for this integration.
	User User `json:"user"`
	// Account is the integration account information.
	Account IntegrationAccount `json:"account"`
	// SyncedAt is when this integration was last synced.
	SyncedAt string `json:"synced_at"`
	// SubscriberCount is how many subscribers this integration has.
	SubscriberCount int `json:"subscriber_account"`
	// Revoked is whether this integration has been revoked.
	Revoked bool `json:"revoked"`
}

// MarshalJSON marshals the [TwitchIntegration] including its type field.
func (i TwitchIntegration) MarshalJSON() ([]byte, error) {
	type twitchIntegration TwitchIntegration
	return json.Marshal(struct {
		Type IntegrationType `json:"type"`
		twitchIntegration
	}{
		Type:              i.Type(),
		twitchIntegration: twitchIntegration(i),
	})
}

// Type returns [IntegrationTypeTwitch].
func (TwitchIntegration) Type() IntegrationType {
	return IntegrationTypeTwitch
}

// ID returns the id of the [TwitchIntegration].
func (i TwitchIntegration) ID() snowflake.ID {
	return i.IntegrationID
}

// CreatedAt returns the creation time of the [TwitchIntegration], derived from its ID.
func (i TwitchIntegration) CreatedAt() time.Time {
	return i.IntegrationID.Time()
}

// YouTubeIntegration is an [Integration] of type [IntegrationTypeYouTube].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object
type YouTubeIntegration struct {
	// IntegrationID is the integration id.
	IntegrationID snowflake.ID `json:"id"`
	// Name is the integration name.
	Name string `json:"name"`
	// Enabled is whether this integration is enabled.
	Enabled bool `json:"enabled"`
	// Syncing is whether this integration is syncing.
	Syncing bool `json:"syncing"`
	// RoleID is the id that this integration uses for "subscribers".
	RoleID snowflake.ID `json:"role_id"`
	// ExpireBehavior is the [IntegrationExpireBehavior] of expiring subscribers.
	ExpireBehavior IntegrationExpireBehavior `json:"expire_behavior"`
	// ExpireGracePeriod is the grace period (in days) before expiring subscribers.
	ExpireGracePeriod int `json:"expire_grace_period"`
	// User is the [User] for this integration.
	User User `json:"user"`
	// Account is the integration account information.
	Account IntegrationAccount `json:"account"`
	// SyncedAt is when this integration was last synced.
	SyncedAt string `json:"synced_at"`
	// SubscriberCount is how many subscribers this integration has.
	SubscriberCount int `json:"subscriber_account"`
	// Revoked is whether this integration has been revoked.
	Revoked bool `json:"revoked"`
}

// MarshalJSON marshals the [YouTubeIntegration] including its type field.
func (i YouTubeIntegration) MarshalJSON() ([]byte, error) {
	type youTubeIntegration YouTubeIntegration
	return json.Marshal(struct {
		Type IntegrationType `json:"type"`
		youTubeIntegration
	}{
		Type:               i.Type(),
		youTubeIntegration: youTubeIntegration(i),
	})
}

// Type returns [IntegrationTypeYouTube].
func (YouTubeIntegration) Type() IntegrationType {
	return IntegrationTypeYouTube
}

// ID returns the id of the [YouTubeIntegration].
func (i YouTubeIntegration) ID() snowflake.ID {
	return i.IntegrationID
}

// CreatedAt returns the creation time of the [YouTubeIntegration], derived from its ID.
func (i YouTubeIntegration) CreatedAt() time.Time {
	return i.IntegrationID.Time()
}

// IntegrationExpireBehavior is the behavior of expiring subscribers of an [Integration].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object-integration-expire-behaviors
type IntegrationExpireBehavior int

const (
	// IntegrationExpireBehaviorRemoveRole removes the role from expiring subscribers.
	IntegrationExpireBehaviorRemoveRole IntegrationExpireBehavior = iota
	// IntegrationExpireBehaviorKick kicks expiring subscribers.
	IntegrationExpireBehaviorKick
)

// BotIntegration is an [Integration] of type [IntegrationTypeBot].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object
type BotIntegration struct {
	// IntegrationID is the integration id.
	IntegrationID snowflake.ID `json:"id"`
	// Name is the integration name.
	Name string `json:"name"`
	// Enabled is whether this integration is enabled.
	Enabled bool `json:"enabled"`
	// Account is the integration account information.
	Account IntegrationAccount `json:"account"`
	// Application is the bot/OAuth2 [IntegrationApplication] for discord integrations.
	Application IntegrationApplication `json:"application"`
	// Scopes are the scopes the application has been authorized for.
	Scopes []OAuth2Scope `json:"scopes"`
}

// MarshalJSON marshals the [BotIntegration] including its type field.
func (i BotIntegration) MarshalJSON() ([]byte, error) {
	type botIntegration BotIntegration
	return json.Marshal(struct {
		Type IntegrationType `json:"type"`
		botIntegration
	}{
		Type:           i.Type(),
		botIntegration: botIntegration(i),
	})
}

// Type returns [IntegrationTypeBot].
func (BotIntegration) Type() IntegrationType {
	return IntegrationTypeBot
}

// ID returns the id of the [BotIntegration].
func (i BotIntegration) ID() snowflake.ID {
	return i.IntegrationID
}

// CreatedAt returns the creation time of the [BotIntegration], derived from its ID.
func (i BotIntegration) CreatedAt() time.Time {
	return i.IntegrationID.Time()
}

// GuildSubscriptionIntegration is an [Integration] of type [IntegrationTypeGuildSubscription].
//
// See: https://discord.com/developers/docs/resources/guild#integration-object
type GuildSubscriptionIntegration struct {
	// IntegrationID is the integration id.
	IntegrationID snowflake.ID `json:"id"`
	// Name is the integration name.
	Name string `json:"name"`
	// Enabled is whether this integration is enabled.
	Enabled bool `json:"enabled"`
	// Account is the integration account information.
	Account IntegrationAccount `json:"account"`
}

// MarshalJSON marshals the [GuildSubscriptionIntegration] including its type field.
func (i GuildSubscriptionIntegration) MarshalJSON() ([]byte, error) {
	type subscriptionIntegration GuildSubscriptionIntegration
	return json.Marshal(struct {
		Type IntegrationType `json:"type"`
		subscriptionIntegration
	}{
		Type:                    i.Type(),
		subscriptionIntegration: subscriptionIntegration(i),
	})
}

// Type returns [IntegrationTypeGuildSubscription].
func (GuildSubscriptionIntegration) Type() IntegrationType {
	return IntegrationTypeGuildSubscription
}

// ID returns the id of the [GuildSubscriptionIntegration].
func (i GuildSubscriptionIntegration) ID() snowflake.ID {
	return i.IntegrationID
}

// CreatedAt returns the creation time of the [GuildSubscriptionIntegration], derived from its ID.
func (i GuildSubscriptionIntegration) CreatedAt() time.Time {
	return i.IntegrationID.Time()
}

// UnknownIntegration is an [Integration] with a type the library does not recognize yet.
// [UnknownIntegration.Data] holds the full payload, and [UnknownIntegration.MarshalJSON] returns it when set.
type UnknownIntegration struct {
	// IntegrationType is the raw [IntegrationType].
	IntegrationType IntegrationType `json:"type"`
	// IntegrationID is the integration id.
	IntegrationID snowflake.ID `json:"id"`
	// Name is the integration name.
	Name string `json:"name"`
	// Enabled is whether this integration is enabled.
	Enabled bool `json:"enabled"`
	// Account is the integration account information.
	Account IntegrationAccount `json:"account"`
	// Data is the full raw JSON payload of the integration.
	Data json.RawMessage `json:"-"`
}

// UnmarshalJSON unmarshals the [UnknownIntegration] and keeps a copy of the raw payload in [UnknownIntegration.Data].
func (i *UnknownIntegration) UnmarshalJSON(data []byte) error {
	type unknownIntegration UnknownIntegration
	var v unknownIntegration
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*i = UnknownIntegration(v)
	i.Data = slices.Clone(data)
	return nil
}

// MarshalJSON returns [UnknownIntegration.Data] if set, otherwise it marshals the known fields.
func (i UnknownIntegration) MarshalJSON() ([]byte, error) {
	if len(i.Data) > 0 {
		return i.Data, nil
	}
	type unknownIntegration UnknownIntegration
	return json.Marshal(unknownIntegration(i))
}

// Type returns the raw [IntegrationType] of the [UnknownIntegration].
func (i UnknownIntegration) Type() IntegrationType {
	return i.IntegrationType
}

// ID returns the id of the [UnknownIntegration].
func (i UnknownIntegration) ID() snowflake.ID {
	return i.IntegrationID
}

// CreatedAt returns the creation time of the [UnknownIntegration], derived from its ID.
func (i UnknownIntegration) CreatedAt() time.Time {
	return i.IntegrationID.Time()
}
