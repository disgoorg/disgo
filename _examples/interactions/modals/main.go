package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/handler"
)

var (
	token = os.Getenv("disgo_token")

	integrationTypes = []discord.ApplicationIntegrationType{
		discord.ApplicationIntegrationTypeUserInstall,
		discord.ApplicationIntegrationTypeGuildInstall,
	}
	contexts = []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
		discord.InteractionContextTypeBotDM,
		discord.InteractionContextTypePrivateChannel,
	}

	commands = []discord.ApplicationCommandCreate{
		discord.SlashCommandCreate{
			Name:             "modal",
			Description:      "brings up a modal with text inputs and select menus",
			IntegrationTypes: integrationTypes,
			Contexts:         contexts,
		},
		discord.SlashCommandCreate{
			Name:             "survey",
			Description:      "brings up a modal with radio buttons, checkboxes, a color picker and a file upload",
			IntegrationTypes: integrationTypes,
			Contexts:         contexts,
		},
	}
)

func main() {
	slog.Info("starting example...")
	slog.Info("disgo version", slog.String("version", disgo.Version))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	r := handler.New()
	r.SlashCommand("/modal", onModal)
	r.Modal("/modal", onModalSubmit)
	r.SlashCommand("/survey", onSurvey)
	r.Modal("/survey", onSurveySubmit)

	client, err := disgo.New(token,
		bot.WithGatewayConfigOpts(gateway.WithIntents(gateway.IntentsNone)),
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

	if err = handler.SyncCommands(client, commands, nil); err != nil {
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

// onModal opens a modal with a text display, text inputs and select menus.
// A modal holds between 1 and 5 top-level components.
func onModal(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.Modal(discord.NewModalCreate("/modal", "Modal Title").
		AddComponents(discord.NewTextDisplay("Every input in a modal is wrapped in a label.")).
		AddLabel("Short text", discord.NewShortTextInput("short-text")).
		AddLabel("Paragraph text", discord.NewParagraphTextInput("paragraph-text").WithRequired(false)).
		AddLabel("Select menu", discord.NewStringSelectMenu("select-menu", "Select up to 2 options",
			discord.NewStringSelectMenuOption("Rogue", "rogue"),
			discord.NewStringSelectMenuOption("Mage", "mage"),
			discord.NewStringSelectMenuOption("Priest", "priest"),
		).
			WithMinValues(0).
			WithMaxValues(2),
		).
		AddLabel("User", discord.NewUserSelectMenu("user", "Select a user")),
	)
}

func onModalSubmit(e *handler.ModalEvent) error {
	var content strings.Builder
	fmt.Fprintf(&content, "short text: %s\n", e.Data.Text("short-text"))
	fmt.Fprintf(&content, "paragraph text: %s\n", e.Data.Text("paragraph-text"))
	fmt.Fprintf(&content, "select menu: %s\n", strings.Join(e.Data.StringValues("select-menu"), ", "))
	for _, user := range e.Data.Users("user") {
		fmt.Fprintf(&content, "user: %s\n", user.Mention())
	}

	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContent(content.String()),
	)
}

// onSurvey opens a modal with the modal-only inputs: radio group, checkbox group, checkbox, color picker and file upload.
func onSurvey(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.Modal(discord.NewModalCreate("/survey", "Survey").
		AddLabel("Favorite class", discord.NewRadioGroup("class",
			discord.NewRadioGroupOption("rogue", "Rogue").WithDescription("Sneak n stab"),
			discord.NewRadioGroupOption("mage", "Mage").WithDescription("Turn 'em into a sheep"),
			discord.NewRadioGroupOption("priest", "Priest").WithDefault(true),
		).WithRequired(true)).
		AddLabel("Roles you play", discord.NewCheckboxGroup("roles",
			discord.NewCheckboxGroupOption("tank", "Tank"),
			discord.NewCheckboxGroupOption("healer", "Healer"),
			discord.NewCheckboxGroupOption("damage", "Damage"),
		)).
		AddLabel("Notify me about updates", discord.NewCheckbox("notify").WithDefault(true)).
		AddLabel("Accent color", discord.NewColorPicker("color").WithDefault(0x5865F2)).
		AddLabel("Screenshot", discord.NewFileUpload("screenshot").WithRequired(false).WithMaxValues(1)),
	)
}

func onSurveySubmit(e *handler.ModalEvent) error {
	var content strings.Builder

	if class, ok := e.Data.OptRadioGroupValue("class"); ok {
		fmt.Fprintf(&content, "class: %s\n", class)
	}
	if roles, ok := e.Data.OptCheckboxGroupValues("roles"); ok {
		fmt.Fprintf(&content, "roles: %s\n", strings.Join(roles, ", "))
	}
	if notify, ok := e.Data.OptBool("notify"); ok {
		fmt.Fprintf(&content, "notify: %t\n", notify)
	}
	// the color is missing if the color picker is not required and no color was selected
	if color, ok := e.Data.OptColor("color"); ok {
		fmt.Fprintf(&content, "color: #%06X\n", color)
	}
	for _, attachment := range e.Data.Attachments("screenshot") {
		fmt.Fprintf(&content, "screenshot: %s\n", attachment.URL)
	}

	return e.CreateMessage(discord.NewMessageCreate().
		WithEphemeral(true).
		WithContent(content.String()),
	)
}
