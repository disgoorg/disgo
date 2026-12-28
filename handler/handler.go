package handler

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
)

// SyncCommands sets the given commands ([discord.ApplicationCommandCreate]) for the given guilds or globally if guildIDs is empty. It will return on the first error for multiple guilds.
// It uses Bulk Overwrite Global Application Commands ([rest.Applications.SetGlobalCommands]) or Bulk Overwrite Guild Application Commands ([rest.Applications.SetGuildCommands]), which overwrite all existing commands.
//
// See: https://discord.com/developers/docs/interactions/application-commands#bulk-overwrite-global-application-commands
func SyncCommands(client *bot.Client, commands []discord.ApplicationCommandCreate, guildIDs []snowflake.ID, opts ...rest.RequestOpt) error {
	if len(guildIDs) == 0 {
		_, err := client.Rest.SetGlobalCommands(client.ApplicationID, commands, opts...)
		return err
	}
	for _, guildID := range guildIDs {
		_, err := client.Rest.SetGuildCommands(client.ApplicationID, guildID, commands, opts...)
		if err != nil {
			return err
		}
	}
	return nil
}

type handlerHolder[T any] struct {
	pattern string
	handler T
	t       discord.InteractionType
	t2      []int
}

func (h *handlerHolder[T]) Match(path string, t discord.InteractionType, t2 int) bool {
	if h.t > 0 && (h.t != t || (len(h.t2) > 0 && !slices.Contains(h.t2, t2))) {
		return false
	}
	parts := splitPath(path)
	patternParts := splitPath(h.pattern)
	if len(parts) < len(patternParts) {
		return false
	}

	for i, part := range patternParts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			continue
		}
		if len(parts) <= i || part != parts[i] {
			return false
		}
	}

	return true
}

func (h *handlerHolder[T]) Handle(path string, event *InteractionEvent) error {
	parseVariables(path, h.pattern, event.Vars)
	event.Pattern += h.pattern

	// Re-wrap event.Respond with the typed event's Ctx so that reassigning
	// e.Ctx inside a handler is picked up. This double-wraps the OnEvent
	// wrapper but the last WithCtx wins so the behavior is correct.

	switch handler := any(h.handler).(type) {
	case InteractionHandler:
		return handler(event)
	case CommandHandler, SlashCommandHandler, UserCommandHandler, MessageCommandHandler, EntryPointCommandHandler:
		e := &CommandEvent{
			ApplicationCommandInteractionCreate: &events.ApplicationCommandInteractionCreate{
				GenericEvent:                  event.GenericEvent,
				ApplicationCommandInteraction: event.Interaction.(discord.ApplicationCommandInteraction),
				Ctx:                           event.Ctx,
			},
			Pattern: event.Pattern,
			Vars:    event.Vars,
			Ctx:     event.Ctx,
		}
		e.Respond = wrapRespond(event.Respond, &e.Ctx)
		switch handler := any(h.handler).(type) {
		case CommandHandler:
			return handler(e)
		case SlashCommandHandler:
			return handler(e.SlashCommandInteractionData(), e)
		case UserCommandHandler:
			return handler(e.UserCommandInteractionData(), e)
		case MessageCommandHandler:
			return handler(e.MessageCommandInteractionData(), e)
		case EntryPointCommandHandler:
			return handler(e.EntryPointCommandInteractionData(), e)
		}
	case AutocompleteHandler:
		e := &AutocompleteEvent{
			AutocompleteInteractionCreate: &events.AutocompleteInteractionCreate{
				GenericEvent:            event.GenericEvent,
				AutocompleteInteraction: event.Interaction.(discord.AutocompleteInteraction),
				Ctx:                     event.Ctx,
			},
			Pattern: event.Pattern,
			Vars:    event.Vars,
			Ctx:     event.Ctx,
		}
		e.Respond = wrapRespond(event.Respond, &e.Ctx)
		return handler(e)
	case ComponentHandler, ButtonComponentHandler, MenuActionItemComponentHandler, SelectMenuComponentHandler:
		e := &ComponentEvent{
			ComponentInteractionCreate: &events.ComponentInteractionCreate{
				GenericEvent:         event.GenericEvent,
				ComponentInteraction: event.Interaction.(discord.ComponentInteraction),
				Ctx:                  event.Ctx,
			},
			Pattern: event.Pattern,
			Vars:    event.Vars,
			Ctx:     event.Ctx,
		}
		e.Respond = wrapRespond(event.Respond, &e.Ctx)
		switch handler := any(h.handler).(type) {
		case ComponentHandler:
			return handler(e)
		case ButtonComponentHandler:
			return handler(e.ButtonInteractionData(), e)
		case MenuActionItemComponentHandler:
			return handler(e.MenuActionItemInteractionData(), e)
		case SelectMenuComponentHandler:
			return handler(e.SelectMenuInteractionData(), e)
		}
	case ModalHandler:
		e := &ModalEvent{
			ModalSubmitInteractionCreate: &events.ModalSubmitInteractionCreate{
				GenericEvent:           event.GenericEvent,
				ModalSubmitInteraction: event.Interaction.(discord.ModalSubmitInteraction),
				Ctx:                    event.Ctx,
			},
			Pattern: event.Pattern,
			Vars:    event.Vars,
			Ctx:     event.Ctx,
		}
		e.Respond = wrapRespond(event.Respond, &e.Ctx)
		return handler(e)
	}
	return errors.New("unknown handler type")
}

func wrapRespond(respond events.InteractionResponderFunc, ctx *context.Context) events.InteractionResponderFunc {
	if respond == nil {
		return nil
	}
	return func(responseType discord.InteractionResponseType, data discord.InteractionResponseData, opts ...rest.RequestOpt) error {
		return respond(responseType, data, append([]rest.RequestOpt{rest.WithCtx(*ctx)}, opts...)...)
	}
}
