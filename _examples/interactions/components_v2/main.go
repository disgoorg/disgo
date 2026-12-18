package main

import (
	"bytes"
	"context"
	_ "embed"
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

	//go:embed thumbnail.jpg
	thumbnail []byte

	commands = []discord.ApplicationCommandCreate{
		discord.SlashCommandCreate{
			Name:        "test",
			Description: "sends a message built with components v2",
			Options: []discord.ApplicationCommandOption{
				discord.ApplicationCommandOptionBool{
					Name:        "ephemeral",
					Description: "if the message should be ephemeral",
					Required:    false,
				},
			},
			IntegrationTypes: []discord.ApplicationIntegrationType{
				discord.ApplicationIntegrationTypeGuildInstall,
				discord.ApplicationIntegrationTypeUserInstall,
			},
			Contexts: []discord.InteractionContextType{
				discord.InteractionContextTypeGuild,
				discord.InteractionContextTypeBotDM,
				discord.InteractionContextTypePrivateChannel,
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
	r.SlashCommand("/test", onTest)
	// buttons and menu action items are different component types, so they can share a pattern
	r.ButtonComponent("/player/{action}", onPlayerButton)
	r.MenuActionItemComponent("/player/{action}", onPlayerMenuActionItem)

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

func onTest(data discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	// components v2 messages need the IS_COMPONENTS_V2 flag and can't have content or embeds
	flags := discord.MessageFlagIsComponentsV2
	if ephemeral, ok := data.OptBool("ephemeral"); !ok || ephemeral {
		flags = flags.Add(discord.MessageFlagEphemeral)
	}

	return e.CreateMessage(discord.MessageCreate{
		Flags: flags,
		Components: []discord.LayoutComponent{
			discord.NewContainer(
				discord.NewSection(
					discord.NewTextDisplay("**Name: [Seeing Red](https://open.spotify.com/track/65qBr6ToDUjTD1RiE1H4Gl)**"),
					discord.NewTextDisplay("**Artist: [Architects](https://open.spotify.com/artist/3ZztVuWxHzNpl0THurTFCv)**"),
					discord.NewTextDisplay("**Album:  [The Sky, The Earth & All Between](https://open.spotify.com/album/2W82VyyIFAXigJEiLm5TT1)**"),
				).WithAccessory(
					discord.NewThumbnail("attachment://thumbnail.jpg").
						WithDescription("album cover").
						WithSize(discord.ThumbnailSizeMedium),
				),
				discord.NewTextDisplay("`0:08`/`3:40`"),
				discord.NewTextDisplay("[🔘▬▬▬▬▬▬▬▬▬]"),
				discord.NewSmallSeparator(),
				// an action row holds up to 5 buttons and overflow menus combined
				discord.NewActionRow(
					discord.NewPrimaryButton("", "/player/previous").WithEmoji(discord.ComponentEmoji{Name: "⏮"}),
					discord.NewPrimaryButton("", "/player/pause_play").WithEmoji(discord.ComponentEmoji{Name: "⏯"}),
					discord.NewPrimaryButton("", "/player/next").WithEmoji(discord.ComponentEmoji{Name: "⏭"}),
					discord.NewDangerButton("", "/player/stop").WithEmoji(discord.ComponentEmoji{Name: "⏹"}),
					discord.NewOverflowMenu(
						discord.NewOverflowMenuGroup(
							discord.NewDefaultMenuActionItem("Like", "/player/like").WithEmoji(discord.ComponentEmoji{Name: "❤️"}),
							discord.NewDefaultMenuActionItem("Add to queue", "/player/queue").WithDescription("Plays this track again later"),
						).WithLabel("Track"),
						discord.NewOverflowMenuGroup(
							discord.NewLinkMenuActionItem("Open in Spotify", "https://open.spotify.com/track/65qBr6ToDUjTD1RiE1H4Gl"),
							discord.NewDangerMenuActionItem("Remove from queue", "/player/remove"),
						),
					),
				),
				// collapsibles are expanded and collapsed on the user's client and don't send an interaction
				discord.NewCollapsible(
					discord.NewCollapsibleItem("Up next",
						discord.NewTextDisplay("1. The next track\n2. The track after that"),
					).WithExpanded(true),
					discord.NewCollapsibleItem("About",
						discord.NewTextDisplay("Requested by you a few seconds ago."),
					).WithDescription("Details about this track"),
				),
			).WithAccentColor(0x5c5fea),
		},
		Files: []*discord.File{
			discord.NewFile("thumbnail.jpg", "", bytes.NewReader(thumbnail)),
		},
	})
}

func onPlayerButton(_ discord.ButtonInteractionData, e *handler.ComponentEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContentf("You pressed the %s button", e.Vars["action"]),
	)
}

func onPlayerMenuActionItem(_ discord.MenuActionItemInteractionData, e *handler.ComponentEvent) error {
	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContentf("You picked the %s menu action", e.Vars["action"]),
	)
}
