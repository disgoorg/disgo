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
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
)

var (
	token     = os.Getenv("disgo_token")
	guildID   = snowflake.GetEnv("disgo_guild_id")
	channelID = snowflake.GetEnv("disgo_channel_id")
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithIntents(gateway.IntentAutoModerationConfiguration, gateway.IntentAutoModerationExecution)),
		bot.WithEventListenerFunc(func(event *events.Ready) {
			go showCaseAutoMod(event.Client())
		}),
		bot.WithEventListenerFunc(func(event *events.AutoModerationRuleCreate) {
			slog.Info("rule created", slog.Any("rule", event.AutoModerationRule))
		}),
		bot.WithEventListenerFunc(func(event *events.AutoModerationRuleUpdate) {
			slog.Info("rule updated", slog.Any("rule", event.AutoModerationRule))
		}),
		bot.WithEventListenerFunc(func(event *events.AutoModerationRuleDelete) {
			slog.Info("rule deleted", slog.Any("rule", event.AutoModerationRule))
		}),
		bot.WithEventListenerFunc(func(event *events.AutoModerationActionExecution) {
			slog.Info("action executed", slog.Any("execution", event.EventAutoModerationActionExecution))
		}),
	)
	if err != nil {
		slog.Error("error while building bot", slog.Any("err", err))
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

func showCaseAutoMod(client *bot.Client) {
	rule, err := client.Rest.CreateAutoModerationRule(guildID, discord.AutoModerationRuleCreate{
		Name:        "test-rule",
		EventType:   discord.AutoModerationEventTypeMessageSend,
		TriggerType: discord.AutoModerationTriggerTypeKeyword,
		TriggerMetadata: &discord.AutoModerationTriggerMetadata{
			KeywordFilter: []string{"*test*"},
		},
		Actions: []discord.AutoModerationAction{
			{
				Type: discord.AutoModerationActionTypeSendAlertMessage,
				Metadata: &discord.AutoModerationActionMetadata{
					ChannelID: channelID,
				},
			},
			{
				Type: discord.AutoModerationActionTypeBlockMessage,
			},
		},
		Enabled: omit.Ptr(true),
	})
	if err != nil {
		slog.Error("error while creating rule", slog.Any("err", err))
		return
	}

	time.Sleep(10 * time.Second)

	rule, err = client.Rest.UpdateAutoModerationRule(guildID, rule.ID, discord.AutoModerationRuleUpdate{
		Name: omit.Ptr("test-rule-updated"),
		TriggerMetadata: &discord.AutoModerationTriggerMetadata{
			KeywordFilter: []string{"*test2*"},
		},
		Actions: omit.New([]discord.AutoModerationAction{
			{
				Type: discord.AutoModerationActionTypeSendAlertMessage,
				Metadata: &discord.AutoModerationActionMetadata{
					ChannelID: channelID,
				},
			},
		}),
	})
	if err != nil {
		slog.Error("error while updating rule", slog.Any("err", err))
		return
	}

	time.Sleep(10 * time.Second)

	if err = client.Rest.DeleteAutoModerationRule(guildID, rule.ID); err != nil {
		slog.Error("error while deleting rule", slog.Any("err", err))
	}
}
