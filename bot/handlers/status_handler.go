package handlers

import (
	"context"
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/voice"
)

func gatewayHandlerRaw(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventRaw) {
	client.EventManager.DispatchEvent(&events.Raw{
		GenericEvent: events.NewGenericEvent(client, sequenceNumber, shardID),
		EventRaw:     event,
	})
}

func gatewayHandlerHeartbeatAck(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventHeartbeatAck) {
	client.EventManager.DispatchEvent(&events.HeartbeatAck{
		GenericEvent:      events.NewGenericEvent(client, sequenceNumber, shardID),
		EventHeartbeatAck: event,
	})
}

func gatewayHandlerReady(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventReady) {
	client.Caches.SetSelfUser(event.User)

	for _, guild := range event.Guilds {
		client.Caches.SetGuildUnready(guild.ID, true)
	}

	closeStaleVoiceConns(client, shardID)

	if client.MemberChunkingManager != nil {
		client.MemberChunkingManager.HandleReady(shardID)
	}

	client.EventManager.DispatchEvent(&events.Ready{
		GenericEvent: events.NewGenericEvent(client, sequenceNumber, shardID),
		EventReady:   event,
	})
}

// closeStaleVoiceConns closes the voice connections of the given shard.
// A new gateway session drops all voice connections of the previous one without sending a voice state update for them.
func closeStaleVoiceConns(client *bot.Client, shardID int) {
	if client.VoiceManager == nil {
		return
	}

	// collect first, closing removes the conn from the manager which locks it
	var conns []voice.Conn
	for conn := range client.VoiceManager.Conns() {
		shard, err := client.Shard(conn.GuildID())
		if err != nil || shard.ShardID() != shardID {
			continue
		}
		conns = append(conns, conn)
	}

	for _, conn := range conns {
		client.Logger.Debug("closing voice conn of previous gateway session", slog.Int64("guild_id", int64(conn.GuildID())))
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			conn.Close(ctx)
		}()
	}
}

func gatewayHandlerResumed(client *bot.Client, sequenceNumber int, shardID int, _ gateway.EventData) {
	client.EventManager.DispatchEvent(&events.Resumed{
		GenericEvent: events.NewGenericEvent(client, sequenceNumber, shardID),
	})
}

func gatewayHandlerRateLimited(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventRateLimited) {
	if client.MemberChunkingManager != nil {
		client.MemberChunkingManager.HandleRateLimited(shardID, event)
	}

	client.EventManager.DispatchEvent(&events.GatewayRateLimited{
		GenericEvent:     events.NewGenericEvent(client, sequenceNumber, shardID),
		EventRateLimited: event,
	})
}
