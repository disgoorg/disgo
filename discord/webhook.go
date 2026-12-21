package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// WebhookType is the type of [Webhook].
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object-webhook-types
type WebhookType int

// All [WebhookType] values.
const (
	// WebhookTypeIncoming is the type of Incoming Webhooks ([IncomingWebhook]) which can post messages to channels with a generated token.
	WebhookTypeIncoming WebhookType = iota + 1
	// WebhookTypeChannelFollower is the type of Channel Follower Webhooks ([ChannelFollowerWebhook]) which are internal webhooks used with Channel Following to post new messages into channels.
	WebhookTypeChannelFollower
	// WebhookTypeApplication is the type of Application Webhooks ([ApplicationWebhook]) which are webhooks used with Interactions ([Interaction]).
	WebhookTypeApplication
)

// Webhook is a low-effort way to post messages ([Message]) to channels in Discord. They do not require a bot user or authentication to use.
// It is implemented by [IncomingWebhook], [ChannelFollowerWebhook], [ApplicationWebhook] and [UnknownWebhook].
//
// Unmarshalling JSON into a Webhook needs [UnmarshalOptions]. disgo types containing a Webhook apply them on their own.
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object
type Webhook interface {
	json.MarshalerTo
	// Type returns the [WebhookType] of the webhook.
	Type() WebhookType
	// ID returns the id of the webhook.
	ID() snowflake.ID
	// Name returns the default name of the webhook.
	Name() string
	// Avatar returns the default user avatar hash of the webhook.
	Avatar() *string
	// AvatarURL returns the avatar URL of the webhook if set or nil.
	AvatarURL(opts ...CDNOpt) *string
	// CreatedAt returns the creation time of the webhook, derived from its ID.
	CreatedAt() time.Time
	webhook()
}

// UnmarshalJSONFrom unmarshals the [unmarshalWebhook].
func unmarshalWebhook(dec *jsontext.Decoder) (Webhook, error) {
	data, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	var wType WebhookType
	if err := jsonhelper.UnmarshalField(data, "type", &wType); err != nil {
		return nil, err
	}

	var webhook Webhook

	switch wType {
	case WebhookTypeIncoming:
		var v IncomingWebhook
		err = json.Unmarshal(data, &v)
		webhook = v

	case WebhookTypeChannelFollower:
		var v ChannelFollowerWebhook
		err = json.Unmarshal(data, &v)
		webhook = v

	case WebhookTypeApplication:
		var v ApplicationWebhook
		err = json.Unmarshal(data, &v)
		webhook = v

	default:
		var v UnknownWebhook
		err = json.Unmarshal(data, &v)
		webhook = v
	}

	if err != nil {
		return nil, err
	}

	return webhook, nil
}

var _ Webhook = (*IncomingWebhook)(nil)

// IncomingWebhook is a [Webhook] of [WebhookTypeIncoming] which can post messages to channels with a generated token.
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object
type IncomingWebhook struct {
	id     snowflake.ID
	name   string
	avatar *string
	// ChannelID is the [Channel] id this webhook is for.
	ChannelID snowflake.ID `json:"channel_id,omitzero"`
	// GuildID is the [Guild] id this webhook is for.
	GuildID snowflake.ID `json:"guild_id,omitzero"`
	// Token is the secure token of the webhook.
	Token string `json:"token"`
	// ApplicationID is the bot/OAuth2 [Application] that created this webhook.
	ApplicationID snowflake.ID `json:"application_id,omitzero"`
	// User is the [User] this webhook was created by (not returned when getting a webhook with its token).
	User *User `json:"user,omitzero"`
	// RawURL is the url used for executing the webhook (returned by the webhooks OAuth2 flow).
	RawURL *string `json:"url,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [IncomingWebhook].
func (w *IncomingWebhook) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type incomingWebhook IncomingWebhook
	var v struct {
		ID     snowflake.ID `json:"id"`
		Name   string       `json:"name"`
		Avatar *string      `json:"avatar"`
		incomingWebhook
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*w = IncomingWebhook(v.incomingWebhook)
	w.id = v.ID
	w.name = v.Name
	w.avatar = v.Avatar
	return nil
}

// MarshalJSONTo marshals the [IncomingWebhook] including its type.
func (w IncomingWebhook) MarshalJSONTo(enc *jsontext.Encoder) error {
	type incomingWebhook IncomingWebhook
	return json.MarshalEncode(enc, struct {
		Type WebhookType `json:"type"`
		incomingWebhook
	}{
		Type:            w.Type(),
		incomingWebhook: incomingWebhook(w),
	})
}

// Type returns [WebhookTypeIncoming].
func (IncomingWebhook) Type() WebhookType {
	return WebhookTypeIncoming
}

// ID returns the id of the webhook.
func (w IncomingWebhook) ID() snowflake.ID {
	return w.id
}

// Name returns the default name of the webhook.
func (w IncomingWebhook) Name() string {
	return w.name
}

// Avatar returns the default user avatar hash of the webhook.
func (w IncomingWebhook) Avatar() *string {
	return w.avatar
}

// EffectiveAvatarURL returns the avatar URL of the webhook if set, falling back to the default avatar URL ([IncomingWebhook.DefaultAvatarURL]).
func (w IncomingWebhook) EffectiveAvatarURL(opts ...CDNOpt) string {
	if avatarURL := w.AvatarURL(opts...); avatarURL != nil {
		return *avatarURL
	}
	return w.DefaultAvatarURL(opts...)
}

// AvatarURL returns the avatar URL of the webhook if set or nil.
func (w IncomingWebhook) AvatarURL(opts ...CDNOpt) *string {
	if w.Avatar() == nil {
		return nil
	}
	url := formatAssetURL(UserAvatar, opts, w.ID(), *w.Avatar())
	return &url
}

// DefaultAvatarURL returns the default avatar URL of the webhook.
func (w IncomingWebhook) DefaultAvatarURL(opts ...CDNOpt) string {
	return formatAssetURL(DefaultUserAvatar, opts, 0)
}

// URL returns the url used for executing the webhook.
func (w IncomingWebhook) URL() string {
	return WebhookURL(w.ID(), w.Token)
}

// CreatedAt returns the creation time of the webhook, derived from its ID.
func (w IncomingWebhook) CreatedAt() time.Time {
	return w.id.Time()
}

func (IncomingWebhook) webhook() {}

var _ Webhook = (*ChannelFollowerWebhook)(nil)

// ChannelFollowerWebhook is a [Webhook] of [WebhookTypeChannelFollower] which is an internal webhook used with Channel Following to post new messages into channels.
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object
type ChannelFollowerWebhook struct {
	id     snowflake.ID
	name   string
	avatar *string
	// ChannelID is the [Channel] id this webhook is for.
	ChannelID snowflake.ID `json:"channel_id,omitzero"`
	// GuildID is the [Guild] id this webhook is for.
	GuildID snowflake.ID `json:"guild_id,omitzero"`
	// SourceGuild is the guild ([WebhookSourceGuild]) of the channel that this webhook is following.
	// It will be absent if the webhook creator has since lost access to the guild where the followed channel resides.
	SourceGuild *WebhookSourceGuild `json:"source_guild,omitzero"`
	// SourceChannel is the channel ([WebhookSourceChannel]) that this webhook is following.
	// It will be absent if the webhook creator has since lost access to the guild where the followed channel resides.
	SourceChannel *WebhookSourceChannel `json:"source_channel,omitzero"`
	// User is the [User] this webhook was created by (not returned when getting a webhook with its token).
	User *User `json:"user,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [ChannelFollowerWebhook].
func (w *ChannelFollowerWebhook) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type channelFollowerWebhook ChannelFollowerWebhook
	var v struct {
		ID     snowflake.ID `json:"id"`
		Name   string       `json:"name"`
		Avatar *string      `json:"avatar"`
		channelFollowerWebhook
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*w = ChannelFollowerWebhook(v.channelFollowerWebhook)
	w.id = v.ID
	w.name = v.Name
	w.avatar = v.Avatar
	return nil
}

// MarshalJSONTo marshals the [ChannelFollowerWebhook] including its type.
func (w ChannelFollowerWebhook) MarshalJSONTo(enc *jsontext.Encoder) error {
	type channelFollowerWebhook ChannelFollowerWebhook
	return json.MarshalEncode(enc, struct {
		Type WebhookType `json:"type"`
		channelFollowerWebhook
	}{
		Type:                   w.Type(),
		channelFollowerWebhook: channelFollowerWebhook(w),
	})
}

// Type returns [WebhookTypeChannelFollower].
func (ChannelFollowerWebhook) Type() WebhookType {
	return WebhookTypeChannelFollower
}

// ID returns the id of the webhook.
func (w ChannelFollowerWebhook) ID() snowflake.ID {
	return w.id
}

// Name returns the default name of the webhook.
func (w ChannelFollowerWebhook) Name() string {
	return w.name
}

// Avatar returns the default user avatar hash of the webhook.
func (w ChannelFollowerWebhook) Avatar() *string {
	return w.avatar
}

// EffectiveAvatarURL returns the avatar URL of the webhook if set, falling back to the default avatar URL ([ChannelFollowerWebhook.DefaultAvatarURL]).
func (w ChannelFollowerWebhook) EffectiveAvatarURL(opts ...CDNOpt) string {
	if w.Avatar() == nil {
		return w.DefaultAvatarURL(opts...)
	}
	if avatar := w.AvatarURL(opts...); avatar != nil {
		return *avatar
	}
	return ""
}

// AvatarURL returns the avatar URL of the webhook if set or nil.
func (w ChannelFollowerWebhook) AvatarURL(opts ...CDNOpt) *string {
	if w.Avatar() == nil {
		return nil
	}
	url := formatAssetURL(UserAvatar, opts, w.ID(), *w.Avatar())
	return &url
}

// DefaultAvatarURL returns the default avatar URL of the webhook.
func (w ChannelFollowerWebhook) DefaultAvatarURL(opts ...CDNOpt) string {
	return formatAssetURL(DefaultUserAvatar, opts, 0)
}

// CreatedAt returns the creation time of the webhook, derived from its ID.
func (w ChannelFollowerWebhook) CreatedAt() time.Time {
	return w.id.Time()
}

func (ChannelFollowerWebhook) webhook() {}

var _ Webhook = (*ApplicationWebhook)(nil)

// ApplicationWebhook is a [Webhook] of [WebhookTypeApplication] which is used with Interactions ([Interaction]).
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object
type ApplicationWebhook struct {
	id     snowflake.ID
	name   string
	avatar *string
	// ApplicationID is the bot/OAuth2 [Application] that created this webhook.
	ApplicationID snowflake.ID `json:"application_id,omitzero"`
	// ChannelID is the [Channel] id this webhook is for, if any.
	ChannelID snowflake.ID `json:"channel_id,omitzero"`
	// GuildID is the [Guild] id this webhook is for, if any.
	GuildID snowflake.ID `json:"guild_id,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [ApplicationWebhook].
func (w *ApplicationWebhook) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type applicationWebhook ApplicationWebhook
	var v struct {
		ID     snowflake.ID `json:"id"`
		Name   string       `json:"name"`
		Avatar *string      `json:"avatar"`
		applicationWebhook
	}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}
	*w = ApplicationWebhook(v.applicationWebhook)
	w.id = v.ID
	w.name = v.Name
	w.avatar = v.Avatar
	return nil
}

// MarshalJSONTo marshals the [ApplicationWebhook] including its type.
func (w ApplicationWebhook) MarshalJSONTo(enc *jsontext.Encoder) error {
	type applicationWebhook ApplicationWebhook
	return json.MarshalEncode(enc, struct {
		Type WebhookType `json:"type"`
		applicationWebhook
	}{
		Type:               w.Type(),
		applicationWebhook: applicationWebhook(w),
	})
}

// Type returns [WebhookTypeApplication].
func (ApplicationWebhook) Type() WebhookType {
	return WebhookTypeApplication
}

// ID returns the id of the webhook.
func (w ApplicationWebhook) ID() snowflake.ID {
	return w.id
}

// Name returns the default name of the webhook.
func (w ApplicationWebhook) Name() string {
	return w.name
}

// Avatar returns the default user avatar hash of the webhook.
func (w ApplicationWebhook) Avatar() *string {
	return w.avatar
}

// EffectiveAvatarURL returns the avatar URL of the webhook if set, falling back to the default avatar URL ([ApplicationWebhook.DefaultAvatarURL]).
func (w ApplicationWebhook) EffectiveAvatarURL(opts ...CDNOpt) string {
	if w.Avatar() == nil {
		return w.DefaultAvatarURL(opts...)
	}
	if avatar := w.AvatarURL(opts...); avatar != nil {
		return *avatar
	}
	return ""
}

// AvatarURL returns the avatar URL of the webhook if set or nil.
func (w ApplicationWebhook) AvatarURL(opts ...CDNOpt) *string {
	if w.Avatar() == nil {
		return nil
	}
	url := formatAssetURL(UserAvatar, opts, w.ID(), *w.Avatar())
	return &url
}

// DefaultAvatarURL returns the default avatar URL of the webhook.
func (w ApplicationWebhook) DefaultAvatarURL(opts ...CDNOpt) string {
	return formatAssetURL(DefaultUserAvatar, opts, 0)
}

// CreatedAt returns the creation time of the webhook, derived from its ID.
func (w ApplicationWebhook) CreatedAt() time.Time {
	return w.id.Time()
}

func (ApplicationWebhook) webhook() {}

var _ Webhook = (*UnknownWebhook)(nil)

// UnknownWebhook is a [Webhook] with a type the library does not recognize yet.
// Data holds the full payload, and [UnknownWebhook.MarshalJSON] returns it when set.
type UnknownWebhook struct {
	id          snowflake.ID
	webhookType WebhookType
	name        string
	avatar      *string
	// ChannelID is the [Channel] id this webhook is for, if any.
	ChannelID snowflake.ID `json:"channel_id,omitzero"`
	// GuildID is the [Guild] id this webhook is for, if any.
	GuildID snowflake.ID `json:"guild_id,omitzero"`
	// Data is the full raw JSON payload of the webhook.
	Data jsontext.Value `json:"-"`
}

// UnmarshalJSONFrom unmarshals the [UnknownWebhook].
func (w *UnknownWebhook) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	data, err := dec.ReadValue()
	if err != nil {
		return err
	}
	type unknownWebhook UnknownWebhook
	var v struct {
		ID     snowflake.ID `json:"id"`
		Type   WebhookType  `json:"type"`
		Name   string       `json:"name"`
		Avatar *string      `json:"avatar"`
		unknownWebhook
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*w = UnknownWebhook(v.unknownWebhook)
	w.id = v.ID
	w.webhookType = v.Type
	w.name = v.Name
	w.avatar = v.Avatar
	w.Data = data.Clone()
	return nil
}

// MarshalJSONTo returns [UnknownWebhook.Data] if set, otherwise it marshals the [UnknownWebhook].
func (w UnknownWebhook) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(w.Data) > 0 {
		return enc.WriteValue(w.Data)
	}
	type unknownWebhook UnknownWebhook
	return json.MarshalEncode(enc, struct {
		ID     snowflake.ID `json:"id"`
		Type   WebhookType  `json:"type"`
		Name   string       `json:"name"`
		Avatar *string      `json:"avatar"`
		unknownWebhook
	}{
		ID:             w.id,
		Type:           w.webhookType,
		Name:           w.name,
		Avatar:         w.avatar,
		unknownWebhook: unknownWebhook(w),
	})
}

// Type returns the type of the webhook.
func (w UnknownWebhook) Type() WebhookType {
	return w.webhookType
}

// ID returns the id of the webhook.
func (w UnknownWebhook) ID() snowflake.ID {
	return w.id
}

// Name returns the default name of the webhook.
func (w UnknownWebhook) Name() string {
	return w.name
}

// Avatar returns the default user avatar hash of the webhook.
func (w UnknownWebhook) Avatar() *string {
	return w.avatar
}

// EffectiveAvatarURL returns the avatar URL of the webhook if set, falling back to the default avatar URL ([UnknownWebhook.DefaultAvatarURL]).
func (w UnknownWebhook) EffectiveAvatarURL(opts ...CDNOpt) string {
	if avatar := w.AvatarURL(opts...); avatar != nil {
		return *avatar
	}
	return w.DefaultAvatarURL(opts...)
}

// AvatarURL returns the avatar URL of the webhook if set or nil.
func (w UnknownWebhook) AvatarURL(opts ...CDNOpt) *string {
	if w.Avatar() == nil {
		return nil
	}
	url := formatAssetURL(UserAvatar, opts, w.ID(), *w.Avatar())
	return &url
}

// DefaultAvatarURL returns the default avatar URL of the webhook.
func (w UnknownWebhook) DefaultAvatarURL(opts ...CDNOpt) string {
	return formatAssetURL(DefaultUserAvatar, opts, 0)
}

// CreatedAt returns the creation time of the webhook, derived from its ID.
func (w UnknownWebhook) CreatedAt() time.Time {
	return w.id.Time()
}

func (UnknownWebhook) webhook() {}

// WebhookSourceGuild is the partial [Guild] of the channel that a [ChannelFollowerWebhook] is following.
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object-webhook-structure
type WebhookSourceGuild struct {
	// ID is the id of the [Guild].
	ID snowflake.ID `json:"id"`
	// Name is the name of the guild.
	Name string `json:"name"`
	// Icon is the icon hash of the guild.
	Icon *string `json:"icon"`
}

// WebhookSourceChannel is the partial [Channel] that a [ChannelFollowerWebhook] is following.
//
// See: https://discord.com/developers/docs/resources/webhook#webhook-object-webhook-structure
type WebhookSourceChannel struct {
	// ID is the id of the [Channel].
	ID snowflake.ID `json:"id"`
	// Name is the name of the channel.
	Name string `json:"name"`
}

// WebhookCreate is used to create a new [Webhook].
//
// See: https://discord.com/developers/docs/resources/webhook#create-webhook
type WebhookCreate struct {
	// Name is the name of the webhook (1-80 characters).
	// It must not contain the substrings clyde or discord (case-insensitive).
	Name string `json:"name"`
	// Avatar is the image ([Icon]) for the default webhook avatar.
	Avatar *Icon `json:"avatar,omitzero"`
}

// WebhookUpdate is used to modify a [Webhook].
//
// See: https://discord.com/developers/docs/resources/webhook#modify-webhook
type WebhookUpdate struct {
	// Name is the default name of the webhook.
	Name *string `json:"name,omitzero"`
	// Avatar is the image ([Icon]) for the default webhook avatar.
	Avatar omit.Omit[*Icon] `json:"avatar,omitzero"`
	// ChannelID is the new [Channel] id this webhook should be moved to.
	ChannelID *snowflake.ID `json:"channel_id,omitzero"`
}

// WebhookUpdateWithToken is used to modify a [Webhook] with its token.
// It does not accept a channel_id parameter in the body.
//
// See: https://discord.com/developers/docs/resources/webhook#modify-webhook-with-token
type WebhookUpdateWithToken struct {
	// Name is the default name of the webhook.
	Name *string `json:"name,omitzero"`
	// Avatar is the image ([Icon]) for the default webhook avatar.
	Avatar omit.Omit[*Icon] `json:"avatar,omitzero"`
}
