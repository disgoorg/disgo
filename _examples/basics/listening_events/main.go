package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
)

var (
	token   = os.Getenv("disgo_token")
	guildID = snowflake.GetEnv("disgo_guild_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithDefaultGateway(),
		bot.WithEventListenerFunc(eventListenerFunc),
		bot.WithEventListenerChan(eventListenerChan()),
		bot.WithEventListeners(&events.ListenerAdapter{OnMessageCreate: eventListenerFunc}),
	)
	if err != nil {
		slog.Error("error while building disgo instance", slog.Any("err", err))
		return
	}

	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		client.Close(closeCtx)
	}()

	if err = client.OpenGateway(ctx); err != nil {
		slog.Error("error while connecting to gateway", slog.Any("err", err))
		return
	}

	slog.Info("example is now running. Press CTRL-C to exit.")
	<-ctx.Done()
}

func eventListenerFunc(event *events.MessageCreate) {
	_, _ = event.Client().Rest.CreateMessage(event.ChannelID, discord.MessageCreate{
		Content: "pong",
	})
}

func eventListenerChan() chan<- *events.MessageCreate {
	c := make(chan *events.MessageCreate)
	go func() {
		defer close(c)
		for event := range c {
			if event.Message.Content == "ping" {
				_, _ = event.Client().Rest.CreateMessage(event.ChannelID, discord.MessageCreate{
					Content: "pong",
				})
			}
		}
	}()
	return c
}
