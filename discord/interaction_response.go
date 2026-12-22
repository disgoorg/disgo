package discord

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// InteractionResponseType is the type of an [InteractionResponse] (interaction callback type), indicating whether it's responding immediately or deferring to edit your response later.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-type
type InteractionResponseType int

// InteractionResponseTypeAcknowledge is strictly internal and will never be sent to discord.
//
// It is used to indicate that the HTTP response should be 202 Accepted.
const InteractionResponseTypeAcknowledge InteractionResponseType = -1

// Constants for the [InteractionResponseType] values.
const (
	// InteractionResponseTypePong ACKs a [PingInteraction].
	InteractionResponseTypePong InteractionResponseType = iota + 1
	_
	_
	// InteractionResponseTypeCreateMessage responds to an interaction with a [Message].
	InteractionResponseTypeCreateMessage
	// InteractionResponseTypeDeferredCreateMessage ACKs an interaction to edit a response later, the user sees a loading state.
	InteractionResponseTypeDeferredCreateMessage
	// InteractionResponseTypeDeferredUpdateMessage is for components, ACKs an interaction to edit the original message later; the user does not see a loading state.
	// It is only valid for modal submit and component-based interactions.
	InteractionResponseTypeDeferredUpdateMessage
	// InteractionResponseTypeUpdateMessage is for components, edits the message the component was attached to.
	// It is only valid for modal submit and component-based interactions.
	InteractionResponseTypeUpdateMessage
	// InteractionResponseTypeAutocompleteResult responds to an [AutocompleteInteraction] with suggested choices.
	InteractionResponseTypeAutocompleteResult
	// InteractionResponseTypeModal responds to an interaction with a popup modal ([ModalCreate]).
	// It is not available for [ModalSubmitInteraction] and [PingInteraction].
	InteractionResponseTypeModal
	_
	_
	// InteractionResponseTypeLaunchActivity launches the Activity associated with the app.
	// It is only available for apps with Activities enabled.
	InteractionResponseTypeLaunchActivity
)

// InteractionResponse is how you answer an [Interaction]. If an answer is not sent within 3 seconds of receiving it, the interaction is failed, and you will be unable to respond to it.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object
type InteractionResponse struct {
	// Type is the [InteractionResponseType] of the response.
	Type InteractionResponseType `json:"type"`
	// Data is an optional [InteractionResponseData]: a response message, autocomplete result or modal.
	Data InteractionResponseData `json:"data,omitzero"`
}

// UnmarshalJSONFrom unmarshals the [InteractionResponse] and its data into the [InteractionResponseData] type matching its [InteractionResponseType].
// Data is nil if there is none or the type does not use it.
func (r *InteractionResponse) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var response struct {
		Type InteractionResponseType `json:"type"`
		Data jsontext.Value          `json:"data"`
	}
	if err := json.UnmarshalDecode(dec, &response); err != nil {
		return err
	}

	*r = InteractionResponse{Type: response.Type}
	if len(response.Data) == 0 || response.Data.Kind() == 'n' {
		return nil
	}

	dataDec := jsontext.NewDecoder(bytes.NewBuffer(response.Data), dec.Options())
	var err error
	switch response.Type {
	case InteractionResponseTypeCreateMessage, InteractionResponseTypeDeferredCreateMessage:
		r.Data, err = unmarshalTo[MessageCreate](dataDec)
	case InteractionResponseTypeUpdateMessage, InteractionResponseTypeDeferredUpdateMessage:
		r.Data, err = unmarshalTo[MessageUpdate](dataDec)
	case InteractionResponseTypeAutocompleteResult:
		r.Data, err = unmarshalTo[AutocompleteResult](dataDec)
	case InteractionResponseTypeModal:
		r.Data, err = unmarshalTo[ModalCreate](dataDec)
	case InteractionResponseTypeAcknowledge, InteractionResponseTypePong, InteractionResponseTypeLaunchActivity:
		// These have no data.
	default:
		return fmt.Errorf("unknown interaction response type %d", response.Type)
	}
	return err
}

// ToBody returns the [InteractionResponse] ready for body.
func (r InteractionResponse) ToBody() (any, error) {
	if v, ok := r.Data.(InteractionResponseCreator); ok {
		return v.ToResponseBody(r)
	}
	return r, nil
}

// InteractionResponseData is the data of an [InteractionResponse] (interaction callback data).
// It is implemented by [MessageCreate], [MessageUpdate], [AutocompleteResult] and [ModalCreate].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-interaction-callback-data-structure
type InteractionResponseData interface {
	interactionCallbackData()
}

// InteractionResponseCreator is implemented by [InteractionResponseData] which need to build a custom request body,
// for example to upload files as multipart form data.
type InteractionResponseCreator interface {
	// ToResponseBody returns the request body for the given [InteractionResponse].
	ToResponseBody(response InteractionResponse) (any, error)
}

// AutocompleteResult is the [InteractionResponseData] used to respond to an [AutocompleteInteraction].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-autocomplete
type AutocompleteResult struct {
	// Choices are the [AutocompleteChoice] values (max of 25 choices).
	Choices []AutocompleteChoice `json:"choices"`
}

// UnmarshalJSONFrom unmarshals the [AutocompleteResult], decoding its choices.
func (r *AutocompleteResult) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type autocompleteResult AutocompleteResult
	*r = AutocompleteResult{}
	return json.UnmarshalDecode(dec, (*autocompleteResult)(r), UnmarshalOptions)
}

func (AutocompleteResult) interactionCallbackData() {}

// AutocompleteChoice is an application command option choice returned in an [AutocompleteResult].
// It is implemented by [AutocompleteChoiceString], [AutocompleteChoiceInt] and [AutocompleteChoiceFloat].
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type AutocompleteChoice interface {
	// ChoiceName returns the name of the choice.
	ChoiceName() string

	autoCompleteChoice()
}

// unmarshalAutocompleteChoice unmarshals the next value of dec into the concrete [AutocompleteChoice] type depending on its value.
// JSON does not tell whole floats from integers, so those become an [AutocompleteChoiceInt].
func unmarshalAutocompleteChoice(dec *jsontext.Decoder) (AutocompleteChoice, error) {
	var value jsontext.Value
	dec, err := jsonhelper.PeekField(dec, "value", &value)
	if err != nil {
		return nil, err
	}
	switch {
	case value.Kind() == '"':
		return unmarshalTo[AutocompleteChoiceString](dec)
	case bytes.ContainsAny(value, ".eE"):
		return unmarshalTo[AutocompleteChoiceFloat](dec)
	default:
		return unmarshalTo[AutocompleteChoiceInt](dec)
	}
}

// AutocompleteChoiceString is an [AutocompleteChoice] with a string value.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type AutocompleteChoiceString struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the localization dictionary for the Name field. Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice, up to 100 characters.
	Value string `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c AutocompleteChoiceString) ChoiceName() string {
	return c.Name
}

func (AutocompleteChoiceString) autoCompleteChoice() {}

// AutocompleteChoiceInt is an [AutocompleteChoice] with an integer value.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type AutocompleteChoiceInt struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the localization dictionary for the Name field. Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice.
	Value int `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c AutocompleteChoiceInt) ChoiceName() string {
	return c.Name
}

func (AutocompleteChoiceInt) autoCompleteChoice() {}

// AutocompleteChoiceFloat is an [AutocompleteChoice] with a float value.
//
// See: https://discord.com/developers/docs/interactions/application-commands#application-command-object-application-command-option-choice-structure
type AutocompleteChoiceFloat struct {
	// Name is the 1-100 character choice name.
	Name string `json:"name"`
	// NameLocalizations is the localization dictionary for the Name field. Values follow the same restrictions as Name.
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Value is the value for the choice.
	Value float64 `json:"value"`
}

// ChoiceName returns the name of the choice.
func (c AutocompleteChoiceFloat) ChoiceName() string {
	return c.Name
}

func (AutocompleteChoiceFloat) autoCompleteChoice() {}
