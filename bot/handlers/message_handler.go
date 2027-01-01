package handlers

import (
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
)

func gatewayHandlerMessageCreate(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventMessageCreate) {
	if event.Flags.Has(discord.MessageFlagEphemeral) {
		// Ignore ephemeral messages as they miss guild_id & member
		return
	}

	if event.Member != nil {
		event.Member.User = event.Author
	}

	client.Caches.AddMessage(event.Message)

	if channel, ok := client.Caches.GuildMessageChannel(event.ChannelID); ok {
		client.Caches.AddChannel(discord.ApplyLastMessageIDToChannel(channel, event.ID))
	}

	if channel, ok := client.Caches.GuildThread(event.ChannelID); ok {
		channel.TotalMessageSent++
		channel.MessageCount++
		client.Caches.AddChannel(channel)
	}

	genericEvent := events.NewGenericEvent(client, sequenceNumber, shardID)
	client.EventManager.DispatchEvent(&events.MessageCreate{
		GenericMessage: &events.GenericMessage{
			GenericEvent: genericEvent,
			MessageID:    event.ID,
			Message:      event.Message,
			ChannelID:    event.ChannelID,
			GuildID:      event.GuildID,
		},
	})

	if event.GuildID == nil {
		client.EventManager.DispatchEvent(&events.DMMessageCreate{
			GenericDMMessage: &events.GenericDMMessage{
				GenericEvent: genericEvent,
				MessageID:    event.ID,
				Message:      event.Message,
				ChannelID:    event.ChannelID,
			},
		})
	} else {
		client.EventManager.DispatchEvent(&events.GuildMessageCreate{
			GenericGuildMessage: &events.GenericGuildMessage{
				GenericEvent: genericEvent,
				MessageID:    event.ID,
				Message:      event.Message,
				ChannelID:    event.ChannelID,
				GuildID:      *event.GuildID,
			},
		})
	}
}

func gatewayHandlerMessageUpdate(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventMessageUpdate) {
	oldMessage, _ := client.Caches.Message(event.ChannelID, event.ID)
	client.Caches.AddMessage(event.Message)

	genericEvent := events.NewGenericEvent(client, sequenceNumber, shardID)
	client.EventManager.DispatchEvent(&events.MessageUpdate{
		GenericMessage: &events.GenericMessage{
			GenericEvent: genericEvent,
			MessageID:    event.ID,
			Message:      event.Message,
			ChannelID:    event.ChannelID,
			GuildID:      event.GuildID,
		},
		OldMessage: oldMessage,
	})

	if event.GuildID == nil {
		client.EventManager.DispatchEvent(&events.DMMessageUpdate{
			GenericDMMessage: &events.GenericDMMessage{
				GenericEvent: genericEvent,
				MessageID:    event.ID,
				Message:      event.Message,
				ChannelID:    event.ChannelID,
			},
			OldMessage: oldMessage,
		})
	} else {
		client.EventManager.DispatchEvent(&events.GuildMessageUpdate{
			GenericGuildMessage: &events.GenericGuildMessage{
				GenericEvent: genericEvent,
				MessageID:    event.ID,
				Message:      event.Message,
				ChannelID:    event.ChannelID,
				GuildID:      *event.GuildID,
			},
			OldMessage: oldMessage,
		})
	}
}

func gatewayHandlerMessageDelete(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventMessageDelete) {
	message, _ := removeCachedMessage(client, event.ChannelID, event.ID)
	dispatchMessageDelete(client, events.NewGenericEvent(client, sequenceNumber, shardID), event.ID, message, event.ChannelID, event.GuildID, false)
}

func gatewayHandlerMessageDeleteBulk(client *bot.Client, sequenceNumber int, shardID int, event gateway.EventMessageDeleteBulk) {
	messages := make(map[snowflake.ID]discord.Message)
	for _, messageID := range event.IDs {
		if message, ok := removeCachedMessage(client, event.ChannelID, messageID); ok {
			messages[messageID] = message
		}
	}

	genericEvent := events.NewGenericEvent(client, sequenceNumber, shardID)
	client.EventManager.DispatchEvent(&events.MessageDeleteBulk{
		GenericEvent: genericEvent,
		MessageIDs:   event.IDs,
		Messages:     messages,
		ChannelID:    event.ChannelID,
		GuildID:      event.GuildID,
	})

	if event.GuildID != nil {
		client.EventManager.DispatchEvent(&events.GuildMessageDeleteBulk{
			GenericEvent: genericEvent,
			MessageIDs:   event.IDs,
			Messages:     messages,
			ChannelID:    event.ChannelID,
			GuildID:      *event.GuildID,
		})
	}

	if client.EventManager.BulkMessageDeleteSplittingEnabled() {
		for _, messageID := range event.IDs {
			dispatchMessageDelete(client, genericEvent, messageID, messages[messageID], event.ChannelID, event.GuildID, true)
		}
	}
}

// removeCachedMessage removes and returns the message from the cache, if it was cached, and updates the message count of the thread it was sent in, if any.
func removeCachedMessage(client *bot.Client, channelID snowflake.ID, messageID snowflake.ID) (discord.Message, bool) {
	message, ok := client.Caches.RemoveMessage(channelID, messageID)

	if channel, ok := client.Caches.GuildThread(channelID); ok {
		if channel.MessageCount > 0 {
			channel.MessageCount--
		}
		client.Caches.AddChannel(channel)
	}

	return message, ok
}

func dispatchMessageDelete(client *bot.Client, genericEvent *events.GenericEvent, messageID snowflake.ID, message discord.Message, channelID snowflake.ID, guildID *snowflake.ID, bulk bool) {
	client.EventManager.DispatchEvent(&events.MessageDelete{
		GenericMessage: &events.GenericMessage{
			GenericEvent: genericEvent,
			MessageID:    messageID,
			Message:      message,
			ChannelID:    channelID,
			GuildID:      guildID,
		},
		Bulk: bulk,
	})

	if guildID == nil {
		client.EventManager.DispatchEvent(&events.DMMessageDelete{
			GenericDMMessage: &events.GenericDMMessage{
				GenericEvent: genericEvent,
				MessageID:    messageID,
				Message:      message,
				ChannelID:    channelID,
			},
		})
	} else {
		client.EventManager.DispatchEvent(&events.GuildMessageDelete{
			GenericGuildMessage: &events.GenericGuildMessage{
				GenericEvent: genericEvent,
				MessageID:    messageID,
				Message:      message,
				ChannelID:    channelID,
				GuildID:      *guildID,
			},
			Bulk: bulk,
		})
	}
}
