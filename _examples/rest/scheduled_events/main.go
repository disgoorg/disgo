package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
)

var (
	token = os.Getenv("disgo_token")
	// channelID is the voice channel the scheduled event is created in.
	channelID = snowflake.GetEnv("disgo_channel_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(gateway.IntentGuildScheduledEvents|gateway.IntentGuilds|gateway.IntentGuildMessages),
		),
		bot.WithCacheConfigOpts(
			cache.WithCaches(cache.FlagsAll),
		),
		bot.WithMemberChunkingFilter(bot.MemberChunkingFilterNone),
		bot.WithEventListeners(&events.ListenerAdapter{
			OnGuildScheduledEventCreate: func(event *events.GuildScheduledEventCreate) {
				slog.Info("OnGuildScheduledEventCreate")
			},
			OnGuildScheduledEventUpdate: func(event *events.GuildScheduledEventUpdate) {
				slog.Info("OnGuildScheduledEventUpdate")
			},
			OnGuildScheduledEventDelete: func(event *events.GuildScheduledEventDelete) {
				slog.Info("OnGuildScheduledEventDelete")
			},
			OnGuildScheduledEventUserAdd: func(event *events.GuildScheduledEventUserAdd) {
				slog.Info("OnGuildScheduledEventUserAdd")
			},
			OnGuildScheduledEventUserRemove: func(event *events.GuildScheduledEventUserRemove) {
				slog.Info("OnGuildScheduledEventUserRemove")
			},
			OnMessageCreate: func(event *events.MessageCreate) {
				if event.Message.Content != "test" || event.GuildID == nil {
					return
				}
				go showCaseScheduledEvent(event.Client(), *event.GuildID)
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

// showCaseScheduledEvent creates a scheduled event, starts it and completes it 10 seconds later.
func showCaseScheduledEvent(client *bot.Client, guildID snowflake.ID) {
	gse, err := client.Rest.CreateGuildScheduledEvent(guildID, discord.GuildScheduledEventCreate{
		ChannelID:          channelID,
		Name:               "test",
		PrivacyLevel:       discord.ScheduledEventPrivacyLevelGuildOnly,
		ScheduledStartTime: time.Now().Add(time.Hour),
		Description:        "test",
		EntityType:         discord.ScheduledEventEntityTypeVoice,
	})
	if err != nil {
		slog.Error("error while creating scheduled event", slog.Any("err", err))
		return
	}

	if _, err = client.Rest.UpdateGuildScheduledEvent(gse.GuildID, gse.ID, discord.GuildScheduledEventUpdate{
		Status: omit.Ptr(discord.ScheduledEventStatusActive),
	}); err != nil {
		slog.Error("error while starting scheduled event", slog.Any("err", err))
		return
	}

	time.Sleep(10 * time.Second)

	if _, err = client.Rest.UpdateGuildScheduledEvent(gse.GuildID, gse.ID, discord.GuildScheduledEventUpdate{
		Status: omit.Ptr(discord.ScheduledEventStatusCompleted),
	}); err != nil {
		slog.Error("error while completing scheduled event", slog.Any("err", err))
	}
}
