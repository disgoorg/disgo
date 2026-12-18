package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
)

var token = os.Getenv("disgo_token")

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(gateway.IntentsAll),
		),
		bot.WithCacheConfigOpts(
			cache.WithCaches(cache.FlagsAll),
		),
		bot.WithMemberChunkingFilter(bot.MemberChunkingFilterAll),
		bot.WithEventListeners(&events.ListenerAdapter{
			OnMessageCreate: func(event *events.MessageCreate) {
				if channel, ok := event.Channel(); ok {
					if _, ok = channel.(discord.GuildThread); ok {
						slog.Info("MessageCreateEvent")
					}
				}
			},
			OnThreadCreate: func(event *events.ThreadCreate) {
				slog.Info("ThreadCreateEvent", slog.Bool("newly_created", event.NewlyCreated))
			},
			OnThreadUpdate: func(event *events.ThreadUpdate) {
				slog.Info("ThreadUpdateEvent")
			},
			OnThreadDelete: func(event *events.ThreadDelete) {
				slog.Info("ThreadDeleteEvent")
			},
			OnThreadHide: func(event *events.ThreadHide) {
				slog.Info("ThreadHideEvent")
			},
			OnThreadShow: func(event *events.ThreadShow) {
				slog.Info("ThreadShowEvent")
			},
			OnThreadMemberAdd: func(event *events.ThreadMemberAdd) {
				slog.Info("ThreadMemberAddEvent")
			},
			OnThreadMemberUpdate: func(event *events.ThreadMemberUpdate) {
				slog.Info("ThreadMemberUpdateEvent")
			},
			OnThreadMemberRemove: func(event *events.ThreadMemberRemove) {
				slog.Info("ThreadMemberRemoveEvent")
			},
		}),
	)
	if err != nil {
		slog.Error("error while building bot instance", slog.Any("err", err))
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
