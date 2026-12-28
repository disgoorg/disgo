package handlers

import (
	"context"
	"log/slog"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/httpserver"
)

var _ bot.HTTPServerEventHandler = (*httpserverHandlerInteractionCreate)(nil)

type httpserverHandlerInteractionCreate struct{}

func (h *httpserverHandlerInteractionCreate) HandleHTTPEvent(ctx context.Context, client *bot.Client, respondFunc httpserver.RespondFunc, event httpserver.EventInteractionCreate) {
	// we just want to pong all pings
	// no need for any event
	if event.Type() == discord.InteractionTypePing {
		client.Logger.DebugContext(ctx, "received http interaction ping. responding with pong")
		if err := respondFunc(discord.InteractionResponse{
			Type: discord.InteractionResponseTypePong,
		}); err != nil {
			client.Logger.ErrorContext(ctx, "failed to respond to http interaction ping", slog.Any("err", err))
		}
		return
	}
	handleInteraction(ctx, client, -1, -1, respondFunc, event.Interaction)
}
