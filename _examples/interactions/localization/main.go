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
	"github.com/disgoorg/disgo/handler"
)

var (
	token   = os.Getenv("disgo_token")
	guildID = snowflake.GetEnv("disgo_guild_id")

	commands = []discord.ApplicationCommandCreate{
		discord.SlashCommandCreate{
			Name: "say",
			NameLocalizations: map[discord.Locale]string{
				discord.LocaleEnglishGB: "say",
				discord.LocaleGerman:    "sagen",
			},
			Description: "says what you say",
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocaleEnglishGB: "says what you say",
				discord.LocaleGerman:    "sagt was du sagst",
			},
			Options: []discord.ApplicationCommandOption{
				discord.ApplicationCommandOptionString{
					Name: "message",
					NameLocalizations: map[discord.Locale]string{
						discord.LocaleEnglishGB: "message",
						discord.LocaleGerman:    "nachricht",
					},
					Description: "What to say",
					DescriptionLocalizations: map[discord.Locale]string{
						discord.LocaleEnglishGB: "What to say",
						discord.LocaleGerman:    "Was soll ich sagen?",
					},
					Required: true,
				},
				discord.ApplicationCommandOptionBool{
					Name: "ephemeral",
					NameLocalizations: map[discord.Locale]string{
						discord.LocaleEnglishGB: "ephemeral",
						discord.LocaleGerman:    "kurzlebig",
					},
					Description: "If the response should only be visible to you",
					DescriptionLocalizations: map[discord.Locale]string{
						discord.LocaleEnglishGB: "If the response should only be visible to you",
						discord.LocaleGerman:    "Wenn die Antwort nur dir sichtbar sein soll",
					},
					Required: true,
				},
			},
		},
	}
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r := handler.New()
	r.SlashCommand("/say", onSay)

	client, err := disgo.New(token,
		bot.WithDefaultGateway(),
		bot.WithEventListeners(r),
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

func onSay(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithContent(data.String("message")).
		WithEphemeral(data.Bool("ephemeral")),
	)
}
