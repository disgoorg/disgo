package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
)

// UnmarshalOptions are the encoding/json/v2 options needed to unmarshal disgo's interface types,
// such as [Channel], [Component], [Interaction], [PermissionOverwrite] or [ApplicationCommandOption].
// The concrete type is picked from the JSON (usually its type field).
//
// Pass them when unmarshalling into one of these interfaces directly:
//
//	var channel discord.Channel
//	err := json.Unmarshal(data, &channel, discord.UnmarshalOptions)
//
// disgo's structs that contain these interfaces, such as [Message], apply them on their own,
// so they can be unmarshalled without any options.
var UnmarshalOptions = json.WithUnmarshalers(json.JoinUnmarshalers(
	// Top level interfaces.
	unmarshalWith(unmarshalChannel),
	unmarshalWith(unmarshalComponent),
	unmarshalWith(unmarshalInteraction),
	unmarshalWith(unmarshalPermissionOverwrite),
	unmarshalWith(unmarshalApplicationCommand),
	unmarshalWith(unmarshalApplicationCommandOption),
	unmarshalWith(unmarshalApplicationCommandPermission),
	unmarshalWith(unmarshalIntegration),
	unmarshalWith(unmarshalWebhook),
	unmarshalWith(unmarshalSlashCommandOption),
	unmarshalWith(unmarshalAutocompleteOption),
	unmarshalWith(unmarshalApplicationCommandInteractionData),
	unmarshalWith(unmarshalComponentInteractionData),

	// Interfaces which are only sent to Discord.
	unmarshalWith(unmarshalApplicationCommandCreate),
	unmarshalWith(unmarshalApplicationCommandUpdate),
	unmarshalWith(unmarshalApplicationCommandOptionChoice),
	unmarshalWith(unmarshalAutocompleteChoice),
	unmarshalWith(unmarshalChannelCreate),
	unmarshalWith(unmarshalThreadCreate),
	unmarshalWith(unmarshalPermissionOverwriteUpdate),
	unmarshalWith(unmarshalAttachmentUpdate),

	// Narrower interfaces, which error if the JSON is a different kind of the type.
	unmarshalAs[GuildChannel](unmarshalChannel),
	unmarshalAs[MessageChannel](unmarshalChannel),
	unmarshalAs[GuildMessageChannel](unmarshalChannel),
	unmarshalAs[GuildAudioChannel](unmarshalChannel),
	unmarshalAs[GuildChannelCreate](unmarshalChannelCreate),
	unmarshalAs[ContextCommandInteractionData](unmarshalApplicationCommandInteractionData),
	unmarshalAs[SelectMenuInteractionData](unmarshalComponentInteractionData),

	// Component interfaces. Components that do not fit where they are used are dropped instead of failing,
	// so a component Discord adds somewhere new does not break decoding the whole message.
	unmarshalComponentsAs[LayoutComponent](),
	unmarshalComponentsAs[ActionRowSubComponent](),
	unmarshalComponentsAs[SectionSubComponent](),
	unmarshalComponentsAs[ContainerSubComponent](),
	unmarshalComponentsAs[CollapsibleSubComponent](),
	unmarshalComponentAs[LayoutComponent](),
	unmarshalComponentAs[InteractiveComponent](),
	unmarshalComponentAs[SelectMenuComponent](),
	unmarshalComponentAs[ActionRowSubComponent](),
	unmarshalComponentAs[SectionSubComponent](),
	unmarshalComponentAs[SectionAccessoryComponent](),
	unmarshalComponentAs[ContainerSubComponent](),
	unmarshalComponentAs[CollapsibleSubComponent](),
	unmarshalComponentAs[LabelSubComponent](),
))

// unmarshalTo unmarshals the next value of dec into a new T.
func unmarshalTo[T any](dec *jsontext.Decoder) (T, error) {
	var v T
	err := json.UnmarshalDecode(dec, &v)
	return v, err
}

// unmarshalWith returns an unmarshaler for the interface I which decodes it with decode.
// JSON null leaves the interface nil.
func unmarshalWith[I any](decode func(dec *jsontext.Decoder) (I, error)) *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *I) error {
		if dec.PeekKind() == 'n' {
			var zero I
			*v = zero
			return dec.SkipValue()
		}
		value, err := decode(dec)
		if err != nil {
			return err
		}
		*v = value
		return nil
	})
}

// unmarshalAs returns an unmarshaler for the interface I, which decodes a value with decode and requires it to implement I.
func unmarshalAs[I any, V any](decode func(dec *jsontext.Decoder) (V, error)) *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *I) error {
		if dec.PeekKind() == 'n' {
			var zero I
			*v = zero
			return dec.SkipValue()
		}
		value, err := decode(dec)
		if err != nil {
			return err
		}
		i, ok := any(value).(I)
		if !ok {
			return fmt.Errorf("cannot use %T as %s", value, reflect.TypeFor[I]())
		}
		*v = i
		return nil
	})
}

// unmarshalComponentsAs returns an unmarshaler for []I which decodes each component and keeps the ones implementing I.
func unmarshalComponentsAs[I any]() *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *[]I) error {
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		switch tok.Kind() {
		case 'n':
			*v = nil
			return nil
		case '[':
		default:
			return fmt.Errorf("cannot unmarshal JSON %s into %s", tok.Kind(), reflect.TypeFor[[]I]())
		}
		components := (*v)[:0]
		for dec.PeekKind() != ']' {
			component, err := unmarshalComponent(dec)
			if err != nil {
				return err
			}
			if c, ok := component.(I); ok {
				components = append(components, c)
			}
		}
		if _, err = dec.ReadToken(); err != nil {
			return err
		}
		*v = components
		return nil
	})
}

// unmarshalComponentAs returns an unmarshaler for the component interface I, which leaves it nil if the component does not implement I.
func unmarshalComponentAs[I any]() *json.Unmarshalers {
	return json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *I) error {
		var zero I
		*v = zero
		if dec.PeekKind() == 'n' {
			return dec.SkipValue()
		}
		component, err := unmarshalComponent(dec)
		if err != nil {
			return err
		}
		if c, ok := component.(I); ok {
			*v = c
		}
		return nil
	})
}
