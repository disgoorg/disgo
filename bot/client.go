package bot

import (
	"context"
	"log/slog"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/httpserver"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/disgo/sharding"
	"github.com/disgoorg/disgo/voice"
)

// Client is a high level struct for interacting with Discord's API.
// It combines the functionality of the [rest], [gateway]/[sharding], [httpserver] and [cache] packages into one easy to use package.
// Create a new client with [github.com/disgoorg/disgo.New].
type Client struct {
	// Token is the bot token used to authenticate with Discord.
	Token string
	// ApplicationID is the ID of the application, parsed from the token.
	ApplicationID snowflake.ID
	// Logger is the logger used by the [Client].
	Logger *slog.Logger
	// Rest is the [rest.Rest] client used to make requests to Discord's HTTP API.
	Rest rest.Rest
	// EventManager dispatches gateway & http events to the registered [EventListener] values.
	EventManager EventManager
	// ShardManager is the [sharding.ShardManager] used when connecting with multiple shards. Nil if not configured.
	ShardManager sharding.ShardManager
	// Gateway is the [gateway.Gateway] used when connecting with a single gateway connection. Nil if not configured.
	Gateway gateway.Gateway
	// HTTPServer is the [httpserver.Server] used to receive interactions & webhook events via HTTP. Nil if not configured.
	HTTPServer httpserver.Server
	// VoiceManager manages voice connections via a [voice.Manager].
	VoiceManager voice.Manager
	// Caches holds the cached Discord entities in a [cache.Caches].
	Caches cache.Caches
	// MemberChunkingManager handles requesting guild members via the gateway.
	MemberChunkingManager MemberChunkingManager
}

// Close closes the [Client.VoiceManager], [Client.Gateway], [Client.Rest] client, [Client.ShardManager], [Client.MemberChunkingManager] and [Client.HTTPServer] if they are configured.
func (c *Client) Close(ctx context.Context) {
	if c.VoiceManager != nil {
		c.VoiceManager.Close(ctx)
	}
	if c.Gateway != nil {
		c.Gateway.Close(ctx)
	}
	if c.Rest != nil {
		c.Rest.Close(ctx)
	}
	if c.ShardManager != nil {
		c.ShardManager.Close(ctx)
	}
	// after the gateways, so they can't add new requests
	if c.MemberChunkingManager != nil {
		c.MemberChunkingManager.Close()
	}
	if c.HTTPServer != nil {
		c.HTTPServer.Close(ctx)
	}
}

// ID returns the user ID of the bot from the cached self user, or 0 if it is not cached.
func (c *Client) ID() snowflake.ID {
	if selfUser, ok := c.Caches.SelfUser(); ok {
		return selfUser.ID
	}
	return 0
}

// AddEventListeners adds one or more [EventListener] values to the [EventManager].
func (c *Client) AddEventListeners(listeners ...EventListener) {
	c.EventManager.AddEventListeners(listeners...)
}

// RemoveEventListeners removes one or more [EventListener] values from the [EventManager].
func (c *Client) RemoveEventListeners(listeners ...EventListener) {
	c.EventManager.RemoveEventListeners(listeners...)
}

// OpenGateway connects to the Discord gateway. Returns [discord.ErrNoGateway] if no [gateway.Gateway] is configured.
func (c *Client) OpenGateway(ctx context.Context) error {
	if c.Gateway == nil {
		return discord.ErrNoGateway
	}
	return c.Gateway.Open(ctx)
}

// HasGateway returns whether the [Client] has a configured [gateway.Gateway].
func (c *Client) HasGateway() bool {
	return c.Gateway != nil
}

// OpenShardManager opens all shards of the [Client.ShardManager]. Returns [discord.ErrNoShardManager] if no [sharding.ShardManager] is configured.
func (c *Client) OpenShardManager(ctx context.Context) error {
	if c.ShardManager == nil {
		return discord.ErrNoShardManager
	}
	c.ShardManager.Open(ctx)
	return nil
}

// HasShardManager returns whether the [Client] has a configured [sharding.ShardManager].
func (c *Client) HasShardManager() bool {
	return c.ShardManager != nil
}

// Shard returns the [gateway.Gateway] responsible for the given guild.
// If a single Gateway is configured it is returned, otherwise the shard is looked up via the [Client.ShardManager].
func (c *Client) Shard(guildID snowflake.ID) (gateway.Gateway, error) {
	if c.HasGateway() {
		return c.Gateway, nil
	} else if c.HasShardManager() {
		if shard := c.ShardManager.ShardByGuildID(guildID); shard != nil {
			return shard, nil
		}
		return nil, discord.ErrShardNotFound
	}
	return nil, discord.ErrNoGatewayOrShardManager
}

// UpdateVoiceState sends an Update Voice State gateway event ([gateway.MessageDataVoiceStateUpdate]), used when a client wants to join, move, or disconnect from a voice channel.
// channelID is the ID of the voice channel the client wants to join (nil if disconnecting).
// selfMute is whether the client is muted, and selfDeaf is whether the client is deafened.
//
// See: https://discord.com/developers/docs/events/gateway-events#update-voice-state
func (c *Client) UpdateVoiceState(ctx context.Context, guildID snowflake.ID, channelID *snowflake.ID, selfMute bool, selfDeaf bool) error {
	shard, err := c.Shard(guildID)
	if err != nil {
		return err
	}
	return shard.Send(ctx, gateway.OpcodeVoiceStateUpdate, gateway.MessageDataVoiceStateUpdate{
		GuildID:   guildID,
		ChannelID: channelID,
		SelfMute:  selfMute,
		SelfDeaf:  selfDeaf,
	})
}

// RequestMembers sends a Request Guild Members gateway event ([gateway.MessageDataRequestGuildMembers]) for the given userIDs.
// presence is used to specify if we want the presences of the matched members, and nonce is used to identify the Guild Members Chunk response.
// Discord will respond with Guild Members Chunk events ([gateway.EventGuildMembersChunk]).
//
// See: https://discord.com/developers/docs/events/gateway-events#request-guild-members
func (c *Client) RequestMembers(ctx context.Context, guildID snowflake.ID, presence bool, nonce string, userIDs ...snowflake.ID) error {
	shard, err := c.Shard(guildID)
	if err != nil {
		return err
	}
	return shard.Send(ctx, gateway.OpcodeRequestGuildMembers, gateway.MessageDataRequestGuildMembers{
		GuildID:   guildID,
		Presences: presence,
		UserIDs:   userIDs,
		Nonce:     nonce,
	})
}

// RequestMembersWithQuery sends a Request Guild Members gateway event ([gateway.MessageDataRequestGuildMembers]) for members whose username starts with query.
// An empty query with a limit of 0 can be used to return all members.
// limit is the maximum number of members to send matching the query,
// presence is used to specify if we want the presences of the matched members, and nonce is used to identify the Guild Members Chunk response.
// Discord will respond with Guild Members Chunk events ([gateway.EventGuildMembersChunk]).
//
// See: https://discord.com/developers/docs/events/gateway-events#request-guild-members
func (c *Client) RequestMembersWithQuery(ctx context.Context, guildID snowflake.ID, presence bool, nonce string, query string, limit int) error {
	shard, err := c.Shard(guildID)
	if err != nil {
		return err
	}
	return shard.Send(ctx, gateway.OpcodeRequestGuildMembers, gateway.MessageDataRequestGuildMembers{
		GuildID:   guildID,
		Query:     &query,
		Limit:     &limit,
		Presences: presence,
		Nonce:     nonce,
	})
}

// RequestSoundboardSounds sends a Request Soundboard Sounds gateway event ([gateway.MessageDataRequestSoundboardSounds]), used to request soundboard sounds for a list of guilds.
// Discord will respond with a Soundboard Sounds event ([gateway.EventSoundboardSounds]) for each guild.
// This requires a single [Client.Gateway] to be configured.
//
// See: https://discord.com/developers/docs/events/gateway-events#request-soundboard-sounds
func (c *Client) RequestSoundboardSounds(ctx context.Context, guildIDs ...snowflake.ID) error {
	if !c.HasGateway() {
		return discord.ErrNoGateway
	}
	return c.Gateway.Send(ctx, gateway.OpcodeRequestSoundboardSounds, gateway.MessageDataRequestSoundboardSounds{
		GuildIDs: guildIDs,
	})
}

// RequestChannelInfo sends a Request Channel Info gateway event ([gateway.MessageDataRequestChannelInfo]), which requests ephemeral channel data for channels in a guild.
// fields are the fields to request (currently "status" and "voice_start_time").
// Discord will respond with a Channel Info event ([gateway.EventChannelInfo]).
//
// See: https://discord.com/developers/docs/events/gateway-events#request-channel-info
func (c *Client) RequestChannelInfo(ctx context.Context, guildID snowflake.ID, fields ...string) error {
	shard, err := c.Shard(guildID)
	if err != nil {
		return err
	}
	return shard.Send(ctx, gateway.OpcodeRequestChannelInfo, gateway.MessageDataRequestChannelInfo{
		GuildID: guildID,
		Fields:  fields,
	})
}

// SetPresence sends an Update Presence gateway event ([gateway.MessageDataPresenceUpdate]) to indicate a presence or status update.
// The given [gateway.PresenceOpt] values are applied on top of the current presence of the [Client.Gateway].
// This requires a single Gateway to be configured.
//
// See: https://discord.com/developers/docs/events/gateway-events#update-presence
func (c *Client) SetPresence(ctx context.Context, opts ...gateway.PresenceOpt) error {
	if !c.HasGateway() {
		return discord.ErrNoGateway
	}
	g := c.Gateway
	return g.Send(ctx, gateway.OpcodePresenceUpdate, applyPresenceFromOpts(g, opts...))
}

// SetPresenceForShard sends an Update Presence gateway event ([gateway.MessageDataPresenceUpdate]) on the given shard to indicate a presence or status update.
// The given [gateway.PresenceOpt] values are applied on top of the current presence of the shard.
// This requires a [Client.ShardManager] to be configured.
//
// See: https://discord.com/developers/docs/events/gateway-events#update-presence
func (c *Client) SetPresenceForShard(ctx context.Context, shardId int, opts ...gateway.PresenceOpt) error {
	if !c.HasShardManager() {
		return discord.ErrNoShardManager
	}
	shard := c.ShardManager.Shard(shardId)
	if shard == nil {
		return discord.ErrShardNotFound
	}
	return shard.Send(ctx, gateway.OpcodePresenceUpdate, applyPresenceFromOpts(shard, opts...))
}

// OpenHTTPServer starts the [Client.HTTPServer]. Returns [discord.ErrNoHTTPServer] if no [httpserver.Server] is configured.
func (c *Client) OpenHTTPServer() error {
	if c.HTTPServer == nil {
		return discord.ErrNoHTTPServer
	}
	c.HTTPServer.Start()
	return nil
}

// HasHTTPServer returns whether the [Client] has a configured [httpserver.Server].
func (c *Client) HasHTTPServer() bool {
	return c.HTTPServer != nil
}

func applyPresenceFromOpts(g gateway.Gateway, opts ...gateway.PresenceOpt) gateway.MessageDataPresenceUpdate {
	presenceUpdate := g.Presence()
	if presenceUpdate == nil {
		presenceUpdate = &gateway.MessageDataPresenceUpdate{}
	}
	for _, opt := range opts {
		opt(presenceUpdate)
	}
	return *presenceUpdate
}
