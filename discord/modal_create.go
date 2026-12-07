package discord

import (
	"slices"

	"github.com/disgoorg/json/v2"
)

var _ InteractionResponseData = (*ModalCreate)(nil)

// NewModalCreate creates a new [ModalCreate] with the provided custom ID, title and [LayoutComponent] values.
func NewModalCreate(customID string, title string, components ...LayoutComponent) ModalCreate {
	return ModalCreate{
		CustomID:   customID,
		Title:      title,
		Components: components,
	}
}

// ModalCreate is the interaction callback data used to respond to an [Interaction] with a popup modal.
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-response-object-modal
type ModalCreate struct {
	// CustomID is a developer-defined identifier for the modal, 1-100 characters.
	CustomID string `json:"custom_id"`
	// Title is the title of the popup modal, max 45 characters.
	Title string `json:"title"`
	// Components are between 1 and 5 (inclusive) [LayoutComponent] values that make up the modal.
	Components []LayoutComponent `json:"components"`
}

// UnmarshalJSON implements [json.Unmarshaler].
func (m *ModalCreate) UnmarshalJSON(data []byte) error {
	type modalCreate ModalCreate
	var v struct {
		Components []UnmarshalComponent `json:"components"`
		modalCreate
	}

	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*m = ModalCreate(v.modalCreate)

	if len(v.Components) > 0 {
		m.Components = unmarshalComponents(v.Components)
	}

	return nil
}

func (ModalCreate) interactionCallbackData() {}

// WithCustomID returns a new [ModalCreate] with the provided custom ID.
func (m ModalCreate) WithCustomID(customID string) ModalCreate {
	m.CustomID = customID
	return m
}

// WithTitle returns a new [ModalCreate] with the provided title.
func (m ModalCreate) WithTitle(title string) ModalCreate {
	m.Title = title
	return m
}

// WithComponents returns a new [ModalCreate] with the provided [LayoutComponent] values.
func (m ModalCreate) WithComponents(components ...LayoutComponent) ModalCreate {
	m.Components = components
	return m
}

// UpdateComponent returns a new [ModalCreate] with the provided [LayoutComponent] at the index.
func (m ModalCreate) UpdateComponent(i int, container LayoutComponent) ModalCreate {
	if len(m.Components) > i {
		m.Components = slices.Clone(m.Components)
		m.Components[i] = container
	}
	return m
}

// AddLabel returns a new [ModalCreate] with a new [LabelComponent] containing the provided label and component added.
func (m ModalCreate) AddLabel(label string, component LabelSubComponent) ModalCreate {
	m.Components = append(m.Components, NewLabel(label, component))
	return m
}

// AddComponents returns a new [ModalCreate] with the provided [LayoutComponent] values added.
func (m ModalCreate) AddComponents(containers ...LayoutComponent) ModalCreate {
	m.Components = append(m.Components, containers...)
	return m
}

// RemoveComponent returns a new [ModalCreate] with the [LayoutComponent] at the index removed.
func (m ModalCreate) RemoveComponent(i int) ModalCreate {
	if len(m.Components) > i {
		m.Components = slices.Delete(slices.Clone(m.Components), i, i+1)
	}
	return m
}

// ClearComponents returns a new [ModalCreate] with no [LayoutComponent] values.
func (m ModalCreate) ClearComponents() ModalCreate {
	m.Components = []LayoutComponent{}
	return m
}
