package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

var (
	token   = os.Getenv("disgo_token")
	guildID = snowflake.GetEnv("disgo_guild_id")

	commands = []discord.ApplicationCommandCreate{
		discord.SlashCommandCreate{
			Name:        "test",
			Description: "sends a message with buttons and a select menu",
		},
	}
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r := handler.New()
	r.SlashCommand("/test", onTest)
	r.ButtonComponent("/button/{name}", onButton)
	r.SelectMenuComponent("/select", onSelect)

	client, err := disgo.New(token,
		bot.WithDefaultGateway(),
		bot.WithEventListeners(r),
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

	if err = handler.SyncCommands(client, commands, []snowflake.ID{guildID}); err != nil {
		slog.Error("error while syncing commands", slog.Any("err", err))
		return
	}

	if err = client.OpenGateway(ctx); err != nil {
		slog.Error("error while connecting to gateway", slog.Any("err", err))
		return
	}

	slog.Info("example is now running. Press CTRL-C to exit.")
	<-ctx.Done()
}

func onTest(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithContent("Pick something:").
		AddActionRow(
			discord.NewPrimaryButton("Primary", "/button/primary"),
			discord.NewSecondaryButton("Secondary", "/button/secondary"),
			discord.NewDangerButton("Danger", "/button/danger"),
			discord.NewLinkButton("Source", "https://github.com/disgoorg/disgo"),
		).
		AddActionRow(
			discord.NewStringSelectMenu("/select", "Select up to 2 classes",
				discord.NewStringSelectMenuOption("Rogue", "rogue"),
				discord.NewStringSelectMenuOption("Mage", "mage"),
				discord.NewStringSelectMenuOption("Priest", "priest"),
			).WithMaxValues(2),
		),
	)
}

func onButton(_ discord.ButtonInteractionData, e *handler.ComponentEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContentf("You clicked the %s button", e.Vars["name"]),
	)
}

func onSelect(_ discord.SelectMenuInteractionData, e *handler.ComponentEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContentf("You selected: %s", strings.Join(e.StringSelectMenuInteractionData().Values, ", ")),
	)
}
