package discord

import (
	"fmt"
	"iter"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/snowflake/v2"
)

// ComponentType is the type of a [Component].
//
// See: https://discord.com/developers/docs/components/reference#component-object-component-types
type ComponentType int

// Supported [ComponentType] values.
const (
	// ComponentTypeActionRow is a container to display a row of interactive components.
	ComponentTypeActionRow ComponentType = iota + 1
	// ComponentTypeButton is a button object.
	ComponentTypeButton
	// ComponentTypeStringSelectMenu is a select menu for picking from defined text options.
	ComponentTypeStringSelectMenu
	// ComponentTypeTextInput is a text input object.
	ComponentTypeTextInput
	// ComponentTypeUserSelectMenu is a select menu for users.
	ComponentTypeUserSelectMenu
	// ComponentTypeRoleSelectMenu is a select menu for roles.
	ComponentTypeRoleSelectMenu
	// ComponentTypeMentionableSelectMenu is a select menu for mentionables (users and roles).
	ComponentTypeMentionableSelectMenu
	// ComponentTypeChannelSelectMenu is a select menu for channels.
	ComponentTypeChannelSelectMenu
	// ComponentTypeSection is a container to display text alongside an accessory component.
	ComponentTypeSection
	// ComponentTypeTextDisplay is markdown text.
	ComponentTypeTextDisplay
	// ComponentTypeThumbnail is a small image that can be used as an accessory.
	ComponentTypeThumbnail
	// ComponentTypeMediaGallery displays images and other media.
	ComponentTypeMediaGallery
	// ComponentTypeFile displays an attached file.
	ComponentTypeFile
	// ComponentTypeSeparator is a component to add vertical padding between other components.
	ComponentTypeSeparator
	_
	// ComponentTypeContentInventoryEntry cannot be used by bots.
	ComponentTypeContentInventoryEntry
	// ComponentTypeContainer is a container that visually groups a set of components.
	ComponentTypeContainer
	// ComponentTypeLabel is a container associating a label and description with a component.
	ComponentTypeLabel
	// ComponentTypeFileUpload is a component for uploading files.
	ComponentTypeFileUpload
	_
	// ComponentTypeRadioGroup is a single-choice set of options.
	ComponentTypeRadioGroup
	// ComponentTypeCheckboxGroup is a multi-selectable group of checkboxes.
	ComponentTypeCheckboxGroup
	// ComponentTypeCheckbox is a single checkbox for a yes/no choice.
	ComponentTypeCheckbox
	// ComponentTypeCollapsible is a layout component that lets users expand or collapse groups of components.
	ComponentTypeCollapsible
	// ComponentTypeOverflowMenu is a menu of grouped [ComponentTypeMenuActionItem] components shown when clicked.
	ComponentTypeOverflowMenu
	// ComponentTypeMenuActionItem is an item inside an [ComponentTypeOverflowMenu] component.
	ComponentTypeMenuActionItem
	_
	// ComponentTypeColorPicker is a color selection input.
	ComponentTypeColorPicker
)

// Component is an interface for all components.
//
//   - [ActionRowComponent]
//   - [ButtonComponent]
//   - [StringSelectMenuComponent]
//   - [TextInputComponent] (only supported in modals)
//   - [UserSelectMenuComponent]
//   - [RoleSelectMenuComponent]
//   - [MentionableSelectMenuComponent]
//   - [ChannelSelectMenuComponent]
//   - [SectionComponent]
//   - [TextDisplayComponent]
//   - [ThumbnailComponent]
//   - [MediaGalleryComponent]
//   - [FileComponent]
//   - [SeparatorComponent]
//   - [ContainerComponent]
//   - [FileUploadComponent]
//   - [RadioGroupComponent] (only supported in modals)
//   - [CheckboxGroupComponent] (only supported in modals)
//   - [CheckboxComponent] (only supported in modals)
//   - [ColorPickerComponent] (only supported in modals)
//   - [CollapsibleComponent]
//   - [OverflowMenuComponent]
//   - [MenuActionItemComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#component-object
type Component interface {
	json.Marshaler
	// Type returns the [ComponentType] of the [Component].
	Type() ComponentType
	// GetID returns the id of the [Component], a 32 bit integer used as an optional identifier for the component.
	// The id must be unique within the [Message] and is generated sequentially by Discord if left empty.
	GetID() int
	// component is a marker to simulate unions.
	component()
}

// ComponentIter is an optional interface a [Component] can implement to return an iterator over its sub components.
type ComponentIter interface {
	// SubComponents returns an [iter.Seq] over the sub components of the [Component].
	SubComponents() iter.Seq[Component]
}

// InteractiveComponent is an interface for all components that can be present in an [ActionRowComponent].
//
//   - [ButtonComponent]
//   - [StringSelectMenuComponent]
//   - [TextInputComponent] (only supported in modals)
//   - [UserSelectMenuComponent]
//   - [RoleSelectMenuComponent]
//   - [MentionableSelectMenuComponent]
//   - [ChannelSelectMenuComponent]
//   - [ButtonComponent]
//   - [SelectMenuComponent]
//   - [FileUploadComponent]
//   - [RadioGroupComponent] (only supported in modals)
//   - [CheckboxGroupComponent] (only supported in modals)
//   - [CheckboxComponent] (only supported in modals)
//   - [MenuActionItemComponent]
//   - [UnknownComponent]
type InteractiveComponent interface {
	Component
	// GetCustomID returns the custom id of the [Component], a developer-defined identifier (1-100 characters).
	// This can be used to identify or transport data with the [Component].
	GetCustomID() string
	// interactiveComponent is a marker to simulate unions.
	interactiveComponent()
}

// ActionRowSubComponent is an interface for all components that can be present in an [ActionRowComponent].
//
//   - [ButtonComponent]
//   - [StringSelectMenuComponent]
//   - [TextInputComponent] (only supported in modals)
//   - [UserSelectMenuComponent]
//   - [RoleSelectMenuComponent]
//   - [MentionableSelectMenuComponent]
//   - [ChannelSelectMenuComponent]
//   - [OverflowMenuComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#action-row-action-row-child-components
type ActionRowSubComponent interface {
	Component
	// actionRowSubComponent is a marker to simulate unions.
	actionRowSubComponent()
}

// LayoutComponent is an interface for all components that can be present as a top level component in a [Message].
//
//   - [ActionRowComponent]
//   - [SectionComponent]
//   - [TextDisplayComponent]
//   - [MediaGalleryComponent]
//   - [FileComponent]
//   - [SeparatorComponent]
//   - [ContainerComponent]
//   - [LabelComponent] (only supported in modals)
//   - [CollapsibleComponent]
//   - [UnknownComponent]
type LayoutComponent interface {
	Component
	// layoutComponent is a marker to simulate unions.
	layoutComponent()
}

// SectionSubComponent is an interface for all components that can be present in a [SectionComponent].
//
//   - [TextDisplayComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#section-section-child-components
type SectionSubComponent interface {
	Component
	// sectionSubComponent is a marker to simulate unions.
	sectionSubComponent()
}

// SectionAccessoryComponent is an interface for all components that can be present as an accessory in [SectionComponent.Accessory].
//
//   - [ButtonComponent]
//   - [ThumbnailComponent]
//   - [OverflowMenuComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#section-section-accessory-components
type SectionAccessoryComponent interface {
	Component
	// sectionAccessoryComponent is a marker to simulate unions.
	sectionAccessoryComponent()
}

// ContainerSubComponent is an interface for all components that can be present in a [ContainerComponent].
//
//   - [ActionRowComponent]
//   - [SectionComponent]
//   - [TextDisplayComponent]
//   - [MediaGalleryComponent]
//   - [FileComponent]
//   - [SeparatorComponent]
//   - [CollapsibleComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#container-container-child-components
type ContainerSubComponent interface {
	Component
	// containerSubComponent is a marker to simulate unions.
	containerSubComponent()
}

// CollapsibleSubComponent is an interface for all components that can be present in a [CollapsibleItem].
//
//   - [ActionRowComponent]
//   - [SectionComponent]
//   - [TextDisplayComponent]
//   - [MediaGalleryComponent]
//   - [FileComponent]
//   - [SeparatorComponent]
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#collapsible-collapsible-item-child-components
type CollapsibleSubComponent interface {
	Component
	// collapsibleSubComponent is a marker to simulate unions.
	collapsibleSubComponent()
}

// LabelSubComponent is an interface for all components that can be present in a [LabelComponent].
//
//   - [StringSelectMenuComponent]
//   - [TextInputComponent]
//   - [UserSelectMenuComponent]
//   - [RoleSelectMenuComponent]
//   - [MentionableSelectMenuComponent]
//   - [ChannelSelectMenuComponent]
//   - [FileUploadComponent]
//   - [RadioGroupComponent] (only supported in modals)
//   - [CheckboxGroupComponent] (only supported in modals)
//   - [CheckboxComponent] (only supported in modals)
//   - [ColorPickerComponent] (only supported in modals)
//   - [UnknownComponent]
//
// See: https://discord.com/developers/docs/components/reference#label-label-child-components
type LabelSubComponent interface {
	Component
	// labelSubComponent is a marker to simulate unions.
	labelSubComponent()
}

// UnmarshalComponent is a helper to unmarshal any [Component] based on its [ComponentType].
// Unrecognized types are unmarshalled into an [UnknownComponent].
type UnmarshalComponent struct {
	Component
}

// UnmarshalJSON implements [json.Unmarshaler].
func (u *UnmarshalComponent) UnmarshalJSON(data []byte) error {
	var cType struct {
		Type ComponentType `json:"type"`
	}

	if err := json.Unmarshal(data, &cType); err != nil {
		return err
	}

	var (
		component Component
		err       error
	)

	switch cType.Type {
	case ComponentTypeActionRow:
		var v ActionRowComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeButton:
		var v ButtonComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeStringSelectMenu:
		var v StringSelectMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeTextInput:
		var v TextInputComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeUserSelectMenu:
		var v UserSelectMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeRoleSelectMenu:
		var v RoleSelectMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeMentionableSelectMenu:
		var v MentionableSelectMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeChannelSelectMenu:
		var v ChannelSelectMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeSection:
		var v SectionComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeTextDisplay:
		var v TextDisplayComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeThumbnail:
		var v ThumbnailComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeMediaGallery:
		var v MediaGalleryComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeFile:
		var v FileComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeSeparator:
		var v SeparatorComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeContainer:
		var v ContainerComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeLabel:
		var v LabelComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeFileUpload:
		var v FileUploadComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeRadioGroup:
		var v RadioGroupComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeCheckboxGroup:
		var v CheckboxGroupComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeCheckbox:
		var v CheckboxComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeCollapsible:
		var v CollapsibleComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeColorPicker:
		var v ColorPickerComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeOverflowMenu:
		var v OverflowMenuComponent
		err = json.Unmarshal(data, &v)
		component = v

	case ComponentTypeMenuActionItem:
		var v MenuActionItemComponent
		err = json.Unmarshal(data, &v)
		component = v

	default:
		var v UnknownComponent
		err = json.Unmarshal(data, &v)
		component = v
	}
	if err != nil {
		return err
	}

	u.Component = component
	return nil
}

// ComponentEmoji is a partial emoji used in components, containing only the `id`, `name` and `animated` fields.
//
// See: https://discord.com/developers/docs/resources/emoji#emoji-object
type ComponentEmoji struct {
	// ID is the emoji id (for custom emojis).
	ID snowflake.ID `json:"id,omitempty"`
	// Name is the emoji name (the unicode character for standard emojis).
	Name string `json:"name,omitempty"`
	// Animated is whether this emoji is animated.
	Animated bool `json:"animated,omitempty"`
}

// NewComponentEmoji creates a new [ComponentEmoji] with the provided name (for Unicode emojis).
func NewComponentEmoji(name string) ComponentEmoji {
	return ComponentEmoji{
		Name: name,
	}
}

// NewCustomComponentEmoji creates a new [ComponentEmoji] with the provided id (for custom Discord emojis).
func NewCustomComponentEmoji(id snowflake.ID) ComponentEmoji {
	return ComponentEmoji{
		ID: id,
	}
}

// WithAnimated returns a new [ComponentEmoji] with the provided animated flag.
func (c ComponentEmoji) WithAnimated(animated bool) ComponentEmoji {
	c.Animated = animated
	return c
}

// NewActionRow creates a new [ActionRowComponent] with the provided [ActionRowSubComponent] values.
func NewActionRow(components ...ActionRowSubComponent) ActionRowComponent {
	return ActionRowComponent{
		Components: components,
	}
}

var (
	_ Component               = (*ActionRowComponent)(nil)
	_ LayoutComponent         = (*ActionRowComponent)(nil)
	_ ContainerSubComponent   = (*ActionRowComponent)(nil)
	_ CollapsibleSubComponent = (*ActionRowComponent)(nil)
	_ ComponentIter           = (*ActionRowComponent)(nil)
)

// ActionRowComponent is a top-level layout component used to display a row of [ActionRowSubComponent] values.
//
// See: https://discord.com/developers/docs/components/reference#action-row
type ActionRowComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Components are up to 5 [ButtonComponent] and [OverflowMenuComponent] values combined or a single select component.
	Components []ActionRowSubComponent `json:"components"`
}

// MarshalJSON implements [json.Marshaler].
func (c ActionRowComponent) MarshalJSON() ([]byte, error) {
	type actionRowComponent ActionRowComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		actionRowComponent
	}{
		Type:               c.Type(),
		actionRowComponent: actionRowComponent(c),
	})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (c *ActionRowComponent) UnmarshalJSON(data []byte) error {
	var actionRowComponent struct {
		ID         int                  `json:"id,omitempty"`
		Components []UnmarshalComponent `json:"components"`
	}
	if err := json.Unmarshal(data, &actionRowComponent); err != nil {
		return err
	}

	c.ID = actionRowComponent.ID
	components := make([]ActionRowSubComponent, 0, len(actionRowComponent.Components))
	for _, component := range actionRowComponent.Components {
		if sub, ok := component.Component.(ActionRowSubComponent); ok {
			components = append(components, sub)
		}
	}
	c.Components = components
	return nil
}

// Type returns the [ComponentType] of the [ActionRowComponent].
func (ActionRowComponent) Type() ComponentType {
	return ComponentTypeActionRow
}

// GetID returns the id of the [ActionRowComponent].
func (c ActionRowComponent) GetID() int {
	return c.ID
}

func (ActionRowComponent) component()               {}
func (ActionRowComponent) layoutComponent()         {}
func (ActionRowComponent) containerSubComponent()   {}
func (ActionRowComponent) collapsibleSubComponent() {}

// SubComponents returns an [iter.Seq] over the sub [Component] values of the [ActionRowComponent] and their sub [Component] values.
func (c ActionRowComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		for _, cc := range c.Components {
			if !yield(cc) {
				return
			}
			if ic, ok := cc.(ComponentIter); ok {
				for ccc := range ic.SubComponents() {
					if !yield(ccc) {
						return
					}
				}
			}
		}
	}
}

// WithID returns a new [ActionRowComponent] with the provided id.
func (c ActionRowComponent) WithID(id int) ActionRowComponent {
	c.ID = id
	return c
}

// WithComponents returns a new [ActionRowComponent] with the provided [ActionRowSubComponent] values.
func (c ActionRowComponent) WithComponents(components ...ActionRowSubComponent) ActionRowComponent {
	c.Components = components
	return c
}

// UpdateComponent returns a new [ActionRowComponent] with the [ActionRowSubComponent] which has the id replaced with the provided component.
func (c ActionRowComponent) UpdateComponent(id int, component ActionRowSubComponent) ActionRowComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components[i] = component
			return c
		}
	}
	return c
}

// AddComponents returns a new [ActionRowComponent] with the provided [ActionRowSubComponent] values added.
func (c ActionRowComponent) AddComponents(components ...ActionRowSubComponent) ActionRowComponent {
	c.Components = append(c.Components, components...)
	return c
}

// RemoveComponent returns a new [ActionRowComponent] with the [ActionRowSubComponent] which has the provided id removed.
func (c ActionRowComponent) RemoveComponent(id int) ActionRowComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components = append(c.Components[:i], c.Components[i+1:]...)
			return c
		}
	}
	return c
}

// ButtonStyle defines how the [ButtonComponent] looks like.
//
// See: https://discord.com/developers/docs/components/reference#button-button-styles
type ButtonStyle int

// Supported [ButtonStyle] values.
const (
	// ButtonStylePrimary is for the most important or recommended action in a group of options. Requires a custom_id.
	ButtonStylePrimary ButtonStyle = iota + 1
	// ButtonStyleSecondary is for alternative or supporting actions. Requires a custom_id.
	ButtonStyleSecondary
	// ButtonStyleSuccess is for positive confirmation or completion actions. Requires a custom_id.
	ButtonStyleSuccess
	// ButtonStyleDanger is for an action with irreversible consequences. Requires a custom_id.
	ButtonStyleDanger
	// ButtonStyleLink navigates to a URL. Requires a url.
	ButtonStyleLink
	// ButtonStylePremium is for a purchase. Requires a sku_id.
	ButtonStylePremium
)

// NewButton creates a new [ButtonComponent] with the provided parameters. Link buttons need a URL and other buttons need a customID.
func NewButton(style ButtonStyle, label string, customID string, url string, skuID snowflake.ID) ButtonComponent {
	return ButtonComponent{
		Style:    style,
		CustomID: customID,
		URL:      url,
		Label:    label,
		SkuID:    skuID,
	}
}

// NewPrimaryButton creates a new [ButtonComponent] with [ButtonStylePrimary] & the provided parameters.
func NewPrimaryButton(label string, customID string) ButtonComponent {
	return ButtonComponent{
		Style:    ButtonStylePrimary,
		Label:    label,
		CustomID: customID,
	}
}

// NewSecondaryButton creates a new [ButtonComponent] with [ButtonStyleSecondary] & the provided parameters.
func NewSecondaryButton(label string, customID string) ButtonComponent {
	return ButtonComponent{
		Style:    ButtonStyleSecondary,
		Label:    label,
		CustomID: customID,
	}
}

// NewSuccessButton creates a new [ButtonComponent] with [ButtonStyleSuccess] & the provided parameters.
func NewSuccessButton(label string, customID string) ButtonComponent {
	return ButtonComponent{
		Style:    ButtonStyleSuccess,
		Label:    label,
		CustomID: customID,
	}
}

// NewDangerButton creates a new [ButtonComponent] with [ButtonStyleDanger] & the provided parameters.
func NewDangerButton(label string, customID string) ButtonComponent {
	return ButtonComponent{
		Style:    ButtonStyleDanger,
		Label:    label,
		CustomID: customID,
	}
}

// NewLinkButton creates a new link [ButtonComponent] with [ButtonStyleLink] & the provided parameters.
func NewLinkButton(label string, url string) ButtonComponent {
	return ButtonComponent{
		Style: ButtonStyleLink,
		Label: label,
		URL:   url,
	}
}

// NewPremiumButton creates a new [ButtonComponent] with [ButtonStylePremium] & the provided parameters.
func NewPremiumButton(skuID snowflake.ID) ButtonComponent {
	return ButtonComponent{
		Style: ButtonStylePremium,
		SkuID: skuID,
	}
}

var (
	_ Component                 = (*ButtonComponent)(nil)
	_ InteractiveComponent      = (*ButtonComponent)(nil)
	_ ActionRowSubComponent     = (*ButtonComponent)(nil)
	_ SectionAccessoryComponent = (*ButtonComponent)(nil)
)

// ButtonComponent is an interactive component that can only be used in messages.
// It creates clickable elements that users can interact with, sending an [Interaction] to your app when clicked.
//
// See: https://discord.com/developers/docs/components/reference#button
type ButtonComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Style is the [ButtonStyle] of the button.
	Style ButtonStyle `json:"style"`
	// Label is the text that appears on the button; max 80 characters.
	Label string `json:"label,omitempty"`
	// Emoji is the [ComponentEmoji] of the button (`name`, `id`, and `animated`).
	Emoji *ComponentEmoji `json:"emoji,omitempty"`
	// CustomID is a developer-defined identifier for the button; 1-100 characters.
	CustomID string `json:"custom_id,omitempty"`
	// SkuID is the identifier for a purchasable [SKU], only available when using premium-style buttons.
	SkuID snowflake.ID `json:"sku_id,omitempty"`
	// URL is the URL for link-style buttons; max 512 characters.
	URL string `json:"url,omitempty"`
	// Disabled is whether the button is disabled (defaults to false).
	Disabled bool `json:"disabled,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c ButtonComponent) MarshalJSON() ([]byte, error) {
	type buttonComponent ButtonComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		buttonComponent
	}{
		Type:            c.Type(),
		buttonComponent: buttonComponent(c),
	})
}

// Type returns the [ComponentType] of the [ButtonComponent].
func (ButtonComponent) Type() ComponentType {
	return ComponentTypeButton
}

// GetID returns the id of the [ButtonComponent].
func (c ButtonComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [ButtonComponent].
func (c ButtonComponent) GetCustomID() string {
	return c.CustomID
}

func (ButtonComponent) component()                 {}
func (ButtonComponent) interactiveComponent()      {}
func (ButtonComponent) actionRowSubComponent()     {}
func (ButtonComponent) sectionAccessoryComponent() {}

// WithID returns a new [ButtonComponent] with the provided id.
func (c ButtonComponent) WithID(id int) ButtonComponent {
	c.ID = id
	return c
}

// WithStyle returns a new [ButtonComponent] with the provided [ButtonStyle].
func (c ButtonComponent) WithStyle(style ButtonStyle) ButtonComponent {
	c.Style = style
	return c
}

// WithLabel returns a new [ButtonComponent] with the provided label.
func (c ButtonComponent) WithLabel(label string) ButtonComponent {
	c.Label = label
	return c
}

// WithEmoji returns a new [ButtonComponent] with the provided [ComponentEmoji].
func (c ButtonComponent) WithEmoji(emoji ComponentEmoji) ButtonComponent {
	c.Emoji = &emoji
	return c
}

// WithCustomID returns a new [ButtonComponent] with the provided custom id.
func (c ButtonComponent) WithCustomID(customID string) ButtonComponent {
	c.CustomID = customID
	return c
}

// WithURL returns a new [ButtonComponent] with the provided URL.
func (c ButtonComponent) WithURL(url string) ButtonComponent {
	c.URL = url
	return c
}

// WithSkuID returns a new [ButtonComponent] with the provided skuID.
func (c ButtonComponent) WithSkuID(skuID snowflake.ID) ButtonComponent {
	c.SkuID = skuID
	return c
}

// AsEnabled returns a new [ButtonComponent] but enabled.
func (c ButtonComponent) AsEnabled() ButtonComponent {
	c.Disabled = false
	return c
}

// AsDisabled returns a new [ButtonComponent] but disabled.
func (c ButtonComponent) AsDisabled() ButtonComponent {
	c.Disabled = true
	return c
}

// WithDisabled returns a new [ButtonComponent] but disabled/enabled.
func (c ButtonComponent) WithDisabled(disabled bool) ButtonComponent {
	c.Disabled = disabled
	return c
}

// MenuActionItemStyle defines how the [MenuActionItemComponent] looks like and which fields are valid for it.
// Non-link items must have a custom_id and cannot have a url. Link items must have a url and cannot have a custom_id.
//
// See: https://discord.com/developers/docs/components/reference#menu-action-item-menu-action-item-styles
type MenuActionItemStyle int

// Supported MenuActionItemStyle values.
const (
	// MenuActionItemStyleDefault is for a standard action. Requires a custom_id.
	MenuActionItemStyleDefault MenuActionItemStyle = iota + 1
	// MenuActionItemStyleDanger is for an action with irreversible consequences. Requires a custom_id.
	MenuActionItemStyleDanger
	// MenuActionItemStyleLink navigates to a URL. Requires a url.
	MenuActionItemStyleLink
)

// NewMenuActionItem creates a new [MenuActionItemComponent] with the provided parameters. Link menu action items need a URL and other menu action items need a customID.
func NewMenuActionItem(style MenuActionItemStyle, label string, customID string, url string) MenuActionItemComponent {
	return MenuActionItemComponent{
		Style:    style,
		CustomID: customID,
		URL:      url,
		Label:    label,
	}
}

// NewDefaultMenuActionItem creates a new [MenuActionItemComponent] with [MenuActionItemStyleDefault] & the provided parameters.
func NewDefaultMenuActionItem(label string, customID string) MenuActionItemComponent {
	return MenuActionItemComponent{
		Style:    MenuActionItemStyleDefault,
		Label:    label,
		CustomID: customID,
	}
}

// NewDangerMenuActionItem creates a new [MenuActionItemComponent] with [MenuActionItemStyleDanger] & the provided parameters.
func NewDangerMenuActionItem(label string, customID string) MenuActionItemComponent {
	return MenuActionItemComponent{
		Style:    MenuActionItemStyleDanger,
		Label:    label,
		CustomID: customID,
	}
}

// NewLinkMenuActionItem creates a new link [MenuActionItemComponent] with [MenuActionItemStyleLink] & the provided parameters.
func NewLinkMenuActionItem(label string, url string) MenuActionItemComponent {
	return MenuActionItemComponent{
		Style: MenuActionItemStyleLink,
		Label: label,
		URL:   url,
	}
}

var (
	_ Component            = (*MenuActionItemComponent)(nil)
	_ InteractiveComponent = (*MenuActionItemComponent)(nil)
)

// MenuActionItemComponent is an interactive item inside an [OverflowMenuGroup] which is shown when the [OverflowMenuComponent] is opened.
// Clicking it sends an [Interaction] to your app, unless it is a link menu action item.
//
// See: https://discord.com/developers/docs/components/reference#menu-action-item
type MenuActionItemComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the menu action item; 1-100 characters.
	CustomID string `json:"custom_id,omitempty"`
	// Label is the text that appears on the menu action item; 1-80 characters.
	Label string `json:"label"`
	// Style is the [MenuActionItemStyle] of the menu action item (defaults to [MenuActionItemStyleDefault]).
	Style MenuActionItemStyle `json:"style,omitempty"`
	// Description is the text that appears below the label; 1-100 characters.
	Description string `json:"description,omitempty"`
	// URL is the URL for link-style menu action items; max 512 characters.
	URL string `json:"url,omitempty"`
	// Emoji is the [ComponentEmoji] of the menu action item (`name`, `id`, and `animated`).
	Emoji *ComponentEmoji `json:"emoji,omitempty"`
	// Disabled is whether the menu action item is disabled (defaults to false).
	Disabled bool `json:"disabled,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c MenuActionItemComponent) MarshalJSON() ([]byte, error) {
	type menuActionItemComponent MenuActionItemComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		menuActionItemComponent
	}{
		Type:                    c.Type(),
		menuActionItemComponent: menuActionItemComponent(c),
	})
}

// Type returns the [ComponentType] of the [MenuActionItemComponent].
func (MenuActionItemComponent) Type() ComponentType {
	return ComponentTypeMenuActionItem
}

// GetID returns the id of the [MenuActionItemComponent].
func (c MenuActionItemComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [MenuActionItemComponent].
func (c MenuActionItemComponent) GetCustomID() string {
	return c.CustomID
}

func (MenuActionItemComponent) component()            {}
func (MenuActionItemComponent) interactiveComponent() {}

// WithID returns a new [MenuActionItemComponent] with the provided id.
func (c MenuActionItemComponent) WithID(id int) MenuActionItemComponent {
	c.ID = id
	return c
}

// WithStyle returns a new [MenuActionItemComponent] with the provided [MenuActionItemStyle].
func (c MenuActionItemComponent) WithStyle(style MenuActionItemStyle) MenuActionItemComponent {
	c.Style = style
	return c
}

// WithLabel returns a new [MenuActionItemComponent] with the provided label.
func (c MenuActionItemComponent) WithLabel(label string) MenuActionItemComponent {
	c.Label = label
	return c
}

// WithDescription returns a new [MenuActionItemComponent] with the provided description.
func (c MenuActionItemComponent) WithDescription(description string) MenuActionItemComponent {
	c.Description = description
	return c
}

// WithEmoji returns a new [MenuActionItemComponent] with the provided [ComponentEmoji].
func (c MenuActionItemComponent) WithEmoji(emoji ComponentEmoji) MenuActionItemComponent {
	c.Emoji = &emoji
	return c
}

// WithCustomID returns a new [MenuActionItemComponent] with the provided custom id.
func (c MenuActionItemComponent) WithCustomID(customID string) MenuActionItemComponent {
	c.CustomID = customID
	return c
}

// WithURL returns a new [MenuActionItemComponent] with the provided URL.
func (c MenuActionItemComponent) WithURL(url string) MenuActionItemComponent {
	c.URL = url
	return c
}

// WithDisabled returns a new [MenuActionItemComponent] but disabled/enabled.
func (c MenuActionItemComponent) WithDisabled(disabled bool) MenuActionItemComponent {
	c.Disabled = disabled
	return c
}

// NewOverflowMenuGroup creates a new [OverflowMenuGroup] with the provided [MenuActionItemComponent] values.
func NewOverflowMenuGroup(components ...MenuActionItemComponent) OverflowMenuGroup {
	return OverflowMenuGroup{
		Components: components,
	}
}

// OverflowMenuGroup is a group of [MenuActionItemComponent] values shown inside an [OverflowMenuComponent].
//
// See: https://discord.com/developers/docs/components/reference#overflow-menu-overflow-menu-group-structure
type OverflowMenuGroup struct {
	// Label is an optional header text displayed above the group; 1-80 characters.
	Label string `json:"label,omitempty"`
	// Components are the 1 to 8 [MenuActionItemComponent] values of the group.
	Components []MenuActionItemComponent `json:"components"`
}

// WithLabel returns a new [OverflowMenuGroup] with the provided label.
func (c OverflowMenuGroup) WithLabel(label string) OverflowMenuGroup {
	c.Label = label
	return c
}

// WithComponents returns a new [OverflowMenuGroup] with the provided [MenuActionItemComponent] values.
func (c OverflowMenuGroup) WithComponents(components ...MenuActionItemComponent) OverflowMenuGroup {
	c.Components = components
	return c
}

// UpdateComponent returns a new [OverflowMenuGroup] with the [MenuActionItemComponent] which has the id replaced with the provided component.
func (c OverflowMenuGroup) UpdateComponent(id int, component MenuActionItemComponent) OverflowMenuGroup {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components[i] = component
			return c
		}
	}
	return c
}

// AddComponents returns a new [OverflowMenuGroup] with the provided [MenuActionItemComponent] values added.
func (c OverflowMenuGroup) AddComponents(components ...MenuActionItemComponent) OverflowMenuGroup {
	c.Components = append(c.Components, components...)
	return c
}

// RemoveComponent returns a new [OverflowMenuGroup] with the [MenuActionItemComponent] which has the provided id removed.
func (c OverflowMenuGroup) RemoveComponent(id int) OverflowMenuGroup {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components = append(c.Components[:i], c.Components[i+1:]...)
			return c
		}
	}
	return c
}

// NewOverflowMenu creates a new [OverflowMenuComponent] with the provided [OverflowMenuGroup] values.
func NewOverflowMenu(groups ...OverflowMenuGroup) OverflowMenuComponent {
	return OverflowMenuComponent{
		Groups: groups,
	}
}

var (
	_ Component                 = (*OverflowMenuComponent)(nil)
	_ ActionRowSubComponent     = (*OverflowMenuComponent)(nil)
	_ SectionAccessoryComponent = (*OverflowMenuComponent)(nil)
	_ ComponentIter             = (*OverflowMenuComponent)(nil)
)

// OverflowMenuComponent is a component which shows a menu of grouped [MenuActionItemComponent] values when clicked.
// It can only be used in an [ActionRowComponent] or as a [SectionComponent.Accessory] and requires [MessageFlagIsComponentsV2].
// In an [ActionRowComponent] it can be combined with [ButtonComponent] and other [OverflowMenuComponent] values, but not with select menus.
//
// See: https://discord.com/developers/docs/components/reference#overflow-menu
type OverflowMenuComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Groups are the 1 to 8 [OverflowMenuGroup] values shown in the overflow menu; max 8 [MenuActionItemComponent] values across all groups.
	Groups []OverflowMenuGroup `json:"groups"`
}

// MarshalJSON implements [json.Marshaler].
func (c OverflowMenuComponent) MarshalJSON() ([]byte, error) {
	type overflowMenuComponent OverflowMenuComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		overflowMenuComponent
	}{
		Type:                  c.Type(),
		overflowMenuComponent: overflowMenuComponent(c),
	})
}

// Type returns the [ComponentType] of the [OverflowMenuComponent].
func (OverflowMenuComponent) Type() ComponentType {
	return ComponentTypeOverflowMenu
}

// GetID returns the id of the [OverflowMenuComponent].
func (c OverflowMenuComponent) GetID() int {
	return c.ID
}

func (OverflowMenuComponent) component()                 {}
func (OverflowMenuComponent) actionRowSubComponent()     {}
func (OverflowMenuComponent) sectionAccessoryComponent() {}

// SubComponents returns an [iter.Seq] over the [MenuActionItemComponent] values of all groups of the [OverflowMenuComponent].
func (c OverflowMenuComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		for _, group := range c.Groups {
			for _, cc := range group.Components {
				if !yield(cc) {
					return
				}
			}
		}
	}
}

// WithID returns a new [OverflowMenuComponent] with the provided id.
func (c OverflowMenuComponent) WithID(id int) OverflowMenuComponent {
	c.ID = id
	return c
}

// WithGroups returns a new [OverflowMenuComponent] with the provided [OverflowMenuGroup] values.
func (c OverflowMenuComponent) WithGroups(groups ...OverflowMenuGroup) OverflowMenuComponent {
	c.Groups = groups
	return c
}

// AddGroups returns a new [OverflowMenuComponent] with the provided [OverflowMenuGroup] values added.
func (c OverflowMenuComponent) AddGroups(groups ...OverflowMenuGroup) OverflowMenuComponent {
	c.Groups = append(c.Groups, groups...)
	return c
}

// TextInputStyle is the style of a [TextInputComponent].
//
// See: https://discord.com/developers/docs/components/reference#text-input-text-input-styles
type TextInputStyle int

// Supported [TextInputStyle] values.
const (
	// TextInputStyleShort is a single-line input.
	TextInputStyleShort TextInputStyle = iota + 1
	// TextInputStyleParagraph is a multi-line input.
	TextInputStyleParagraph
)

// NewTextInput creates a new [TextInputComponent] with the provided parameters.
func NewTextInput(customID string, style TextInputStyle) TextInputComponent {
	return TextInputComponent{
		CustomID: customID,
		Style:    style,
	}
}

// NewShortTextInput creates a new [TextInputComponent] with [TextInputStyleShort] & the provided parameters.
func NewShortTextInput(customID string) TextInputComponent {
	return NewTextInput(customID, TextInputStyleShort)
}

// NewParagraphTextInput creates a new [TextInputComponent] with [TextInputStyleParagraph] & the provided parameters.
func NewParagraphTextInput(customID string) TextInputComponent {
	return NewTextInput(customID, TextInputStyleParagraph)
}

var (
	_ Component            = (*TextInputComponent)(nil)
	_ InteractiveComponent = (*TextInputComponent)(nil)
	_ LabelSubComponent    = (*TextInputComponent)(nil)
)

// TextInputComponent is an interactive component that allows users to enter free-form text responses in modals ([ModalCreate]).
//
// See: https://discord.com/developers/docs/components/reference#text-input
type TextInputComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the input; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Style is the [TextInputStyle] of the text input.
	Style TextInputStyle `json:"style"`
	// MinLength is the minimum input length for a text input; min 0, max 4000.
	MinLength *int `json:"min_length,omitempty"`
	// MaxLength is the maximum input length for a text input; min 1, max 4000.
	MaxLength int `json:"max_length,omitempty"`
	// Required is whether this component is required to be filled (defaults to true).
	Required bool `json:"required"`
	// Placeholder is custom placeholder text if the input is empty; max 100 characters.
	Placeholder string `json:"placeholder,omitempty"`
	// Value is a pre-filled value for this component; max 4000 characters.
	// When received from an [InteractionTypeModalSubmit], it is the user's input text.
	Value string `json:"value,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c TextInputComponent) MarshalJSON() ([]byte, error) {
	type textInputComponent TextInputComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		textInputComponent
	}{
		Type:               c.Type(),
		textInputComponent: textInputComponent(c),
	})
}

// Type returns the [ComponentType] of the [TextInputComponent].
func (TextInputComponent) Type() ComponentType {
	return ComponentTypeTextInput
}

// GetID returns the id of the [TextInputComponent].
func (c TextInputComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [TextInputComponent].
func (c TextInputComponent) GetCustomID() string {
	return c.CustomID
}

func (TextInputComponent) component()             {}
func (TextInputComponent) interactiveComponent()  {}
func (TextInputComponent) actionRowSubComponent() {}
func (TextInputComponent) labelSubComponent()     {}

// WithID returns a new [TextInputComponent] with the provided id.
func (c TextInputComponent) WithID(id int) TextInputComponent {
	c.ID = id
	return c
}

// WithCustomID returns a new [TextInputComponent] with the provided customID.
func (c TextInputComponent) WithCustomID(customID string) TextInputComponent {
	c.CustomID = customID
	return c
}

// WithStyle returns a new [TextInputComponent] with the provided [TextInputStyle].
func (c TextInputComponent) WithStyle(style TextInputStyle) TextInputComponent {
	c.Style = style
	return c
}

// WithMinLength returns a new [TextInputComponent] with the provided minLength.
func (c TextInputComponent) WithMinLength(minLength int) TextInputComponent {
	c.MinLength = &minLength
	return c
}

// WithMaxLength returns a new [TextInputComponent] with the provided maxLength.
func (c TextInputComponent) WithMaxLength(maxLength int) TextInputComponent {
	c.MaxLength = maxLength
	return c
}

// WithRequired returns a new [TextInputComponent] with the provided required.
func (c TextInputComponent) WithRequired(required bool) TextInputComponent {
	c.Required = required
	return c
}

// WithPlaceholder returns a new [TextInputComponent] with the provided placeholder.
func (c TextInputComponent) WithPlaceholder(placeholder string) TextInputComponent {
	c.Placeholder = placeholder
	return c
}

// WithValue returns a new [TextInputComponent] with the provided value.
func (c TextInputComponent) WithValue(value string) TextInputComponent {
	c.Value = value
	return c
}

// UnfurledMediaItemLoadingState is the loading state of an [UnfurledMediaItem].
// This is not documented by Discord.
type UnfurledMediaItemLoadingState int

// Supported [UnfurledMediaItemLoadingState] values.
const (
	// UnfurledMediaItemLoadingStateUnknown means the loading state is unknown.
	UnfurledMediaItemLoadingStateUnknown UnfurledMediaItemLoadingState = iota
	// UnfurledMediaItemLoadingStateLoading means the media item is still loading.
	UnfurledMediaItemLoadingStateLoading
	// UnfurledMediaItemLoadingStateLoadedSuccess means the media item was loaded successfully.
	UnfurledMediaItemLoadingStateLoadedSuccess
	// UnfurledMediaItemLoadingStateLoadedNotFound means the media item could not be found.
	UnfurledMediaItemLoadingStateLoadedNotFound
)

// UnfurledMediaItem is a piece of media, represented by a URL, that is used within a component such as a [ThumbnailComponent], [MediaGalleryItem] or [FileComponent].
// It can be constructed via either uploading media to Discord, or by referencing external media via a direct link to the asset.
// Only the URL field is settable by developers, all other fields are populated by Discord.
//
// See: https://discord.com/developers/docs/components/reference#unfurled-media-item
type UnfurledMediaItem struct {
	// URL supports arbitrary urls and attachment://<filename> references.
	URL string `json:"url"`
	// ProxyURL is a proxied version of the URL. This can't be set by bots.
	ProxyURL string `json:"proxy_url,omitempty"`
	// Height is the height of the media item (if image or video) in pixels. This can't be set by bots.
	Height int `json:"height,omitempty"`
	// Width is the width of the media item (if image or video) in pixels. This can't be set by bots.
	Width int `json:"width,omitempty"`
	// Placeholder is the [Thumbhash] placeholder (if image or video). This can't be set by bots.
	//
	// [Thumbhash]: https://evanw.github.io/thumbhash/
	Placeholder string `json:"placeholder,omitempty"`
	// PlaceholderVersion is the version of the placeholder (if image or video). This can't be set by bots.
	PlaceholderVersion int `json:"placeholder_version,omitempty"`
	// ContentType is the media type of the content. This can't be set by bots.
	ContentType string `json:"content_type,omitempty"`
	// Flags is the [UnfurledMediaItemFlags] combined as a bitfield. This can't be set by bots.
	Flags UnfurledMediaItemFlags `json:"flags"`
	// AttachmentID is the id of the uploaded [Attachment]. Only present if the media item was uploaded as an attachment.
	// This can't be set by bots.
	AttachmentID snowflake.ID `json:"attachment_id,omitempty"`
	// LoadingState is the [UnfurledMediaItemLoadingState] of the media item. This can't be set by bots and is not documented by Discord.
	LoadingState UnfurledMediaItemLoadingState `json:"loading_state,omitempty"`
	// ContentScanMetadata is the [UnfurledMediaItemContentScanMetadata] holding the results of Discord's content scanning, if the media item has been scanned. This can't be set by bots.
	//
	// Content scanning runs after the message is sent, so this may not be present on the initial message and can be added later in a message update event.
	ContentScanMetadata *UnfurledMediaItemContentScanMetadata `json:"content_scan_metadata,omitempty"`
}

// UnfurledMediaItemContentScanMetadata holds the results of Discord's content scanning for an [UnfurledMediaItem].
//
// See: https://discord.com/developers/docs/components/reference#unfurled-media-item-content-scan-metadata-structure
type UnfurledMediaItemContentScanMetadata struct {
	// Flags are the [UnfurledMediaItemContentScanMetadataFlags] combined as a bitfield.
	Flags UnfurledMediaItemContentScanMetadataFlags `json:"flags"`
}

// UnfurledMediaItemContentScanMetadataFlags are the flags set by Discord's content scanning on an [UnfurledMediaItem].
//
// See: https://discord.com/developers/docs/components/reference#unfurled-media-item-content-scan-metadata-flags
type UnfurledMediaItemContentScanMetadataFlags int

// Supported [UnfurledMediaItemContentScanMetadataFlags]
const (
	// UnfurledMediaItemContentScanMetadataFlagIsExplicitContent means this media was flagged as explicit by Discord's content scanning.
	UnfurledMediaItemContentScanMetadataFlagIsExplicitContent UnfurledMediaItemContentScanMetadataFlags = 1 << iota
	// UnfurledMediaItemContentScanMetadataFlagIsGoreContent means this media was flagged as gore by Discord's content scanning.
	UnfurledMediaItemContentScanMetadataFlagIsGoreContent
	// UnfurledMediaItemContentScanMetadataFlagIsSelfHarmContent means this media was flagged as self-harm by Discord's content scanning.
	UnfurledMediaItemContentScanMetadataFlagIsSelfHarmContent
	// UnfurledMediaItemContentScanMetadataFlagsNone means no flags are set.
	UnfurledMediaItemContentScanMetadataFlagsNone UnfurledMediaItemContentScanMetadataFlags = 0
)

// UnfurledMediaItemFlags are the flags of an [UnfurledMediaItem].
//
// See: https://discord.com/developers/docs/components/reference#unfurled-media-item-unfurled-media-item-flags
type UnfurledMediaItemFlags int

// Supported [UnfurledMediaItemFlags]
const (
	// UnfurledMediaItemFlagIsAnimated means this image is animated.
	UnfurledMediaItemFlagIsAnimated UnfurledMediaItemFlags = 1 << iota
	// UnfurledMediaItemFlagsNone means no flags are set.
	UnfurledMediaItemFlagsNone UnfurledMediaItemFlags = 0
)

// NewSection creates a new [SectionComponent] with the provided components.
func NewSection(components ...SectionSubComponent) SectionComponent {
	return SectionComponent{
		Components: components,
	}
}

var (
	_ Component               = (*SectionComponent)(nil)
	_ LayoutComponent         = (*SectionComponent)(nil)
	_ ContainerSubComponent   = (*SectionComponent)(nil)
	_ CollapsibleSubComponent = (*SectionComponent)(nil)
)

// SectionComponent is a top-level layout component that allows you to contextually associate content with an accessory component.
// It can contain one to three [SectionSubComponent] values and a [SectionAccessoryComponent].
//
// See: https://discord.com/developers/docs/components/reference#section
type SectionComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Components are one to three [SectionSubComponent] values representing the content of the section that is contextually associated to the accessory.
	Components []SectionSubComponent `json:"components"`
	// Accessory is a [SectionAccessoryComponent] that is contextually associated to the content of the section.
	Accessory SectionAccessoryComponent `json:"accessory"`
}

// MarshalJSON implements [json.Marshaler].
func (c SectionComponent) MarshalJSON() ([]byte, error) {
	type sectionComponent SectionComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		sectionComponent
	}{
		Type:             c.Type(),
		sectionComponent: sectionComponent(c),
	})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (c *SectionComponent) UnmarshalJSON(data []byte) error {
	var sectionComponent struct {
		ID         int                  `json:"id,omitempty"`
		Components []UnmarshalComponent `json:"components"`
		Accessory  *UnmarshalComponent  `json:"accessory"`
	}
	if err := json.Unmarshal(data, &sectionComponent); err != nil {
		return err
	}

	c.ID = sectionComponent.ID

	components := make([]SectionSubComponent, 0, len(sectionComponent.Components))
	for _, component := range sectionComponent.Components {
		if sub, ok := component.Component.(SectionSubComponent); ok {
			components = append(components, sub)
		}
	}
	c.Components = components

	if sectionComponent.Accessory != nil {
		if accessory, ok := sectionComponent.Accessory.Component.(SectionAccessoryComponent); ok {
			c.Accessory = accessory
		}
	} else {
		c.Accessory = nil
	}

	return nil
}

// Type returns the [ComponentType] of the [SectionComponent].
func (SectionComponent) Type() ComponentType {
	return ComponentTypeSection
}

// GetID returns the id of the [SectionComponent].
func (c SectionComponent) GetID() int {
	return c.ID
}

func (SectionComponent) component()               {}
func (SectionComponent) layoutComponent()         {}
func (SectionComponent) containerSubComponent()   {}
func (SectionComponent) collapsibleSubComponent() {}

// SubComponents returns an [iter.Seq] over the sub [Component] values and [SectionComponent.Accessory] of the [SectionComponent] and their sub [Component] values.
func (c SectionComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		for _, cc := range c.Components {
			if !yield(cc) {
				return
			}
		}

		if c.Accessory != nil {
			if !yield(c.Accessory) {
				return
			}
			if ic, ok := c.Accessory.(ComponentIter); ok {
				for cc := range ic.SubComponents() {
					if !yield(cc) {
						return
					}
				}
			}
		}
	}
}

// WithID returns a new [SectionComponent] with the provided id.
func (c SectionComponent) WithID(id int) SectionComponent {
	c.ID = id
	return c
}

// WithAccessory returns a new [SectionComponent] with the provided [SectionAccessoryComponent].
func (c SectionComponent) WithAccessory(accessory SectionAccessoryComponent) SectionComponent {
	c.Accessory = accessory
	return c
}

// WithComponents returns a new [SectionComponent] with the provided [SectionSubComponent] values.
func (c SectionComponent) WithComponents(components ...SectionSubComponent) SectionComponent {
	c.Components = components
	return c
}

// UpdateComponent returns a new [SectionComponent] with the [SectionSubComponent] which has the id replaced with the provided component.
func (c SectionComponent) UpdateComponent(id int, component SectionSubComponent) SectionComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components[i] = component
			return c
		}
	}
	return c
}

// AddComponents returns a new [SectionComponent] with the provided [SectionSubComponent] values added.
func (c SectionComponent) AddComponents(components ...SectionSubComponent) SectionComponent {
	c.Components = append(c.Components, components...)
	return c
}

// RemoveComponent returns a new [SectionComponent] with the [SectionSubComponent] which has the provided id removed.
func (c SectionComponent) RemoveComponent(id int) SectionComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components = append(c.Components[:i], c.Components[i+1:]...)
			return c
		}
	}
	return c
}

// NewTextDisplayf creates a new [TextDisplayComponent] with the provided content and format.
func NewTextDisplayf(content string, a ...any) TextDisplayComponent {
	return NewTextDisplay(fmt.Sprintf(content, a...))
}

// NewTextDisplay creates a new [TextDisplayComponent] with the provided content.
func NewTextDisplay(content string) TextDisplayComponent {
	return TextDisplayComponent{
		Content: content,
	}
}

var (
	_ Component               = (*TextDisplayComponent)(nil)
	_ ContainerSubComponent   = (*TextDisplayComponent)(nil)
	_ SectionSubComponent     = (*TextDisplayComponent)(nil)
	_ LayoutComponent         = (*TextDisplayComponent)(nil)
	_ CollapsibleSubComponent = (*TextDisplayComponent)(nil)
)

// TextDisplayComponent is a top-level content component that allows you to add markdown formatted text, including mentions (users, roles, etc) and emojis.
//
// See: https://discord.com/developers/docs/components/reference#text-display
type TextDisplayComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Content is the text that will be displayed similar to a [Message] (up to 4000 characters).
	Content string `json:"content"`
}

// MarshalJSON implements [json.Marshaler].
func (c TextDisplayComponent) MarshalJSON() ([]byte, error) {
	type textDisplayComponent TextDisplayComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		textDisplayComponent
	}{
		Type:                 c.Type(),
		textDisplayComponent: textDisplayComponent(c),
	})
}

// Type returns the [ComponentType] of the [TextDisplayComponent].
func (TextDisplayComponent) Type() ComponentType {
	return ComponentTypeTextDisplay
}

// GetID returns the id of the [TextDisplayComponent].
func (c TextDisplayComponent) GetID() int {
	return c.ID
}

func (TextDisplayComponent) component()               {}
func (TextDisplayComponent) sectionSubComponent()     {}
func (TextDisplayComponent) containerSubComponent()   {}
func (TextDisplayComponent) layoutComponent()         {}
func (TextDisplayComponent) collapsibleSubComponent() {}

// WithID returns a new [TextDisplayComponent] with the provided id as a [SectionSubComponent].
func (c TextDisplayComponent) WithID(i int) SectionSubComponent {
	c.ID = i
	return c
}

// WithContent returns a new [TextDisplayComponent] with the provided content.
func (c TextDisplayComponent) WithContent(content string) TextDisplayComponent {
	c.Content = content
	return c
}

// NewThumbnail creates a new [ThumbnailComponent] with the provided media url.
func NewThumbnail(url string) ThumbnailComponent {
	return ThumbnailComponent{
		Media: UnfurledMediaItem{
			URL: url,
		},
	}
}

var (
	_ Component                 = (*ThumbnailComponent)(nil)
	_ SectionAccessoryComponent = (*ThumbnailComponent)(nil)
)

// ThumbnailSize is the size of a [ThumbnailComponent].
// Thumbnails are square. Responsive sizes switch to a smaller size when the message has less room to display.
//
// See: https://discord.com/developers/docs/components/reference#thumbnail-thumbnail-sizes
type ThumbnailSize int

const (
	// ThumbnailSizeLargeResponsive is a large thumbnail that switches to a smaller size when the message has less room to display.
	ThumbnailSizeLargeResponsive ThumbnailSize = iota
	// ThumbnailSizeLarge is a large thumbnail.
	ThumbnailSizeLarge
	// ThumbnailSizeMediumResponsive is a medium thumbnail that switches to a smaller size when the message has less room to display.
	ThumbnailSizeMediumResponsive
	// ThumbnailSizeMedium is a medium thumbnail.
	ThumbnailSizeMedium
	// ThumbnailSizeSmall is a small thumbnail.
	ThumbnailSizeSmall
)

// ThumbnailComponent is a content component that displays visual media in a small form-factor.
// Thumbnails are currently only available in messages as an accessory in a [SectionComponent].
//
// See: https://discord.com/developers/docs/components/reference#thumbnail
type ThumbnailComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Media is a url or attachment provided as an [UnfurledMediaItem].
	Media UnfurledMediaItem `json:"media"`
	// Description is the alt text for the media, max 1024 characters.
	Description string `json:"description,omitempty"`
	// Spoiler is whether the thumbnail should be a spoiler (or blurred out). Defaults to false.
	Spoiler bool `json:"spoiler,omitempty"`
	// Size is the size of the thumbnail. Defaults to [ThumbnailSizeLargeResponsive].
	Size ThumbnailSize `json:"size,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c ThumbnailComponent) MarshalJSON() ([]byte, error) {
	type thumbnailComponent ThumbnailComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		thumbnailComponent
	}{
		Type:               c.Type(),
		thumbnailComponent: thumbnailComponent(c),
	})
}

// Type returns the [ComponentType] of the [ThumbnailComponent].
func (ThumbnailComponent) Type() ComponentType {
	return ComponentTypeThumbnail
}

// GetID returns the id of the [ThumbnailComponent].
func (c ThumbnailComponent) GetID() int {
	return c.ID
}

func (ThumbnailComponent) component()                 {}
func (ThumbnailComponent) sectionAccessoryComponent() {}

// WithID returns a new [ThumbnailComponent] with the provided id.
func (c ThumbnailComponent) WithID(id int) ThumbnailComponent {
	c.ID = id
	return c
}

// WithMediaURL returns a new [ThumbnailComponent] with the provided media url.
func (c ThumbnailComponent) WithMediaURL(url string) ThumbnailComponent {
	c.Media.URL = url
	return c
}

// WithDescription returns a new [ThumbnailComponent] with the provided description.
func (c ThumbnailComponent) WithDescription(description string) ThumbnailComponent {
	c.Description = description
	return c
}

// WithSpoiler returns a new [ThumbnailComponent] with the provided spoiler.
func (c ThumbnailComponent) WithSpoiler(spoiler bool) ThumbnailComponent {
	c.Spoiler = spoiler
	return c
}

// WithSize returns a new [ThumbnailComponent] with the provided [ThumbnailSize].
func (c ThumbnailComponent) WithSize(size ThumbnailSize) ThumbnailComponent {
	c.Size = size
	return c
}

// MediaGalleryItem is an item in a [MediaGalleryComponent].
//
// See: https://discord.com/developers/docs/components/reference#media-gallery-media-gallery-item-structure
type MediaGalleryItem struct {
	// Media is a url or attachment provided as an [UnfurledMediaItem].
	Media UnfurledMediaItem `json:"media"`
	// Description is the alt text for the media, max 1024 characters.
	Description string `json:"description,omitempty"`
	// Spoiler is whether the media should be a spoiler (or blurred out). Defaults to false.
	Spoiler bool `json:"spoiler,omitempty"`
}

// NewMediaGallery creates a new [MediaGalleryComponent] with the provided items.
func NewMediaGallery(items ...MediaGalleryItem) MediaGalleryComponent {
	return MediaGalleryComponent{
		Items: items,
	}
}

var (
	_ Component               = (*MediaGalleryComponent)(nil)
	_ LayoutComponent         = (*MediaGalleryComponent)(nil)
	_ ContainerSubComponent   = (*MediaGalleryComponent)(nil)
	_ CollapsibleSubComponent = (*MediaGalleryComponent)(nil)
)

// MediaGalleryComponent is a top-level content component that allows you to display 1-10 media attachments in an organized gallery format.
// Media Galleries are currently only available in messages.
//
// See: https://discord.com/developers/docs/components/reference#media-gallery
type MediaGalleryComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Items are 1 to 10 [MediaGalleryItem] values.
	Items []MediaGalleryItem `json:"items"`
}

// MarshalJSON implements [json.Marshaler].
func (c MediaGalleryComponent) MarshalJSON() ([]byte, error) {
	type mediaGalleryComponent MediaGalleryComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		mediaGalleryComponent
	}{
		Type:                  c.Type(),
		mediaGalleryComponent: mediaGalleryComponent(c),
	})
}

// Type returns the [ComponentType] of the [MediaGalleryComponent].
func (MediaGalleryComponent) Type() ComponentType {
	return ComponentTypeMediaGallery
}

// GetID returns the id of the [MediaGalleryComponent].
func (c MediaGalleryComponent) GetID() int {
	return c.ID
}

func (MediaGalleryComponent) component()               {}
func (MediaGalleryComponent) layoutComponent()         {}
func (MediaGalleryComponent) containerSubComponent()   {}
func (MediaGalleryComponent) collapsibleSubComponent() {}

// WithID returns a new [MediaGalleryComponent] with the provided id.
func (c MediaGalleryComponent) WithID(id int) MediaGalleryComponent {
	c.ID = id
	return c
}

// WithItems returns a new [MediaGalleryComponent] with the provided [MediaGalleryItem] values.
func (c MediaGalleryComponent) WithItems(items ...MediaGalleryItem) MediaGalleryComponent {
	c.Items = items
	return c
}

// SeparatorSpacingSize is the size of the padding of a [SeparatorComponent].
//
// See: https://discord.com/developers/docs/components/reference#separator-separator-structure
type SeparatorSpacingSize int

// Supported [SeparatorSpacingSize] values.
const (
	// SeparatorSpacingSizeSmall is small padding.
	SeparatorSpacingSizeSmall SeparatorSpacingSize = iota + 1
	// SeparatorSpacingSizeLarge is large padding.
	SeparatorSpacingSizeLarge
)

// NewSmallSeparator creates a new [SeparatorComponent] with the small spacing ([SeparatorSpacingSizeSmall]).
func NewSmallSeparator() SeparatorComponent {
	return NewSeparator(SeparatorSpacingSizeSmall)
}

// NewLargeSeparator creates a new [SeparatorComponent] with the large spacing ([SeparatorSpacingSizeLarge]).
func NewLargeSeparator() SeparatorComponent {
	return NewSeparator(SeparatorSpacingSizeLarge)
}

// NewSeparator creates a new [SeparatorComponent] with the provided spacing.
func NewSeparator(spacing SeparatorSpacingSize) SeparatorComponent {
	return SeparatorComponent{
		Spacing: spacing,
	}
}

var (
	_ Component               = (*SeparatorComponent)(nil)
	_ LayoutComponent         = (*MediaGalleryComponent)(nil)
	_ ContainerSubComponent   = (*MediaGalleryComponent)(nil)
	_ CollapsibleSubComponent = (*SeparatorComponent)(nil)
)

// SeparatorComponent is a top-level layout component that adds vertical padding and visual division between other components.
//
// See: https://discord.com/developers/docs/components/reference#separator
type SeparatorComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Divider is whether a visual divider should be displayed in the component. Defaults to true.
	Divider *bool `json:"divider,omitempty"`
	// Spacing is the [SeparatorSpacingSize] of separator padding. Defaults to [SeparatorSpacingSizeSmall].
	Spacing SeparatorSpacingSize `json:"spacing,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c SeparatorComponent) MarshalJSON() ([]byte, error) {
	type separatorComponent SeparatorComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		separatorComponent
	}{
		Type:               c.Type(),
		separatorComponent: separatorComponent(c),
	})
}

// Type returns the [ComponentType] of the [SeparatorComponent].
func (SeparatorComponent) Type() ComponentType {
	return ComponentTypeSeparator
}

// GetID returns the id of the [SeparatorComponent].
func (c SeparatorComponent) GetID() int {
	return c.ID
}

func (SeparatorComponent) component()               {}
func (SeparatorComponent) layoutComponent()         {}
func (SeparatorComponent) containerSubComponent()   {}
func (SeparatorComponent) collapsibleSubComponent() {}

// WithID returns a new [SeparatorComponent] with the provided id as a [LayoutComponent].
func (c SeparatorComponent) WithID(i int) LayoutComponent {
	c.ID = i
	return c
}

// WithDivider returns a new [SeparatorComponent] with the provided divider.
func (c SeparatorComponent) WithDivider(divider bool) SeparatorComponent {
	c.Divider = &divider
	return c
}

// WithSpacing returns a new [SeparatorComponent] with the provided [SeparatorSpacingSize].
func (c SeparatorComponent) WithSpacing(spacing SeparatorSpacingSize) SeparatorComponent {
	c.Spacing = spacing
	return c
}

// NewFileComponent creates a new [FileComponent] with the provided url.
func NewFileComponent(url string) FileComponent {
	return FileComponent{
		File: UnfurledMediaItem{
			URL: url,
		},
	}
}

var (
	_ Component               = (*FileComponent)(nil)
	_ ContainerSubComponent   = (*FileComponent)(nil)
	_ LayoutComponent         = (*FileComponent)(nil)
	_ CollapsibleSubComponent = (*FileComponent)(nil)
)

// FileComponent is a top-level content component that allows you to display an uploaded file as an [Attachment] to the [Message] and reference it in the component.
// Files are currently only available in messages.
//
// See: https://discord.com/developers/docs/components/reference#file
type FileComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// File is an [UnfurledMediaItem] which only supports attachment references using the attachment://<filename> syntax.
	File UnfurledMediaItem `json:"file"`
	// Spoiler is whether the media should be a spoiler (or blurred out). Defaults to false.
	Spoiler bool `json:"spoiler,omitempty"`
	// Name is the name of the file. This field is ignored and provided by the API as part of the response.
	Name string `json:"name,omitempty"`
	// Size is the size of the file in bytes. This field is ignored and provided by the API as part of the response.
	Size int `json:"size,omitempty"`
}

// MarshalJSON implements [json.Marshaler].
func (c FileComponent) MarshalJSON() ([]byte, error) {
	type fileComponent FileComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		fileComponent
	}{
		Type:          c.Type(),
		fileComponent: fileComponent(c),
	})
}

// Type returns the [ComponentType] of the [FileComponent].
func (FileComponent) Type() ComponentType {
	return ComponentTypeFile
}

// GetID returns the id of the [FileComponent].
func (c FileComponent) GetID() int {
	return c.ID
}

func (FileComponent) component()               {}
func (FileComponent) layoutComponent()         {}
func (FileComponent) containerSubComponent()   {}
func (FileComponent) collapsibleSubComponent() {}

// WithID returns a new [FileComponent] with the provided id.
func (c FileComponent) WithID(id int) FileComponent {
	c.ID = id
	return c
}

// WithMediaURL returns a new [FileComponent] with the provided file url.
func (c FileComponent) WithMediaURL(url string) FileComponent {
	c.File.URL = url
	return c
}

// WithSpoiler returns a new [FileComponent] with the provided spoiler.
func (c FileComponent) WithSpoiler(spoiler bool) FileComponent {
	c.Spoiler = spoiler
	return c
}

// NewContainer creates a new [ContainerComponent] with the provided components.
func NewContainer(components ...ContainerSubComponent) ContainerComponent {
	return ContainerComponent{
		Components: components,
	}
}

var (
	_ Component       = (*ContainerComponent)(nil)
	_ LayoutComponent = (*ContainerComponent)(nil)
)

// ContainerComponent is a top-level layout component which lets you visually encapsulate a collection of components
// and have an optional customizable accent color bar.
// Containers are currently only available in messages.
//
// See: https://discord.com/developers/docs/components/reference#container
type ContainerComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// AccentColor is the color for the accent on the container as RGB from 0x000000 to 0xFFFFFF (use 0 for no color).
	AccentColor int `json:"accent_color,omitempty"`
	// Spoiler is whether the container should be a spoiler (or blurred out). Defaults to false.
	Spoiler bool `json:"spoiler,omitempty"`
	// Components are the child [ContainerSubComponent] values that are encapsulated within the Container.
	Components []ContainerSubComponent `json:"components"`
}

// MarshalJSON implements [json.Marshaler].
func (c ContainerComponent) MarshalJSON() ([]byte, error) {
	type containerComponent ContainerComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		containerComponent
	}{
		Type:               c.Type(),
		containerComponent: containerComponent(c),
	})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (c *ContainerComponent) UnmarshalJSON(data []byte) error {
	var containerComponent struct {
		ID          int                  `json:"id,omitempty"`
		AccentColor int                  `json:"accent_color,omitempty"`
		Spoiler     bool                 `json:"spoiler,omitempty"`
		Components  []UnmarshalComponent `json:"components"`
	}
	if err := json.Unmarshal(data, &containerComponent); err != nil {
		return err
	}

	c.ID = containerComponent.ID
	c.AccentColor = containerComponent.AccentColor
	c.Spoiler = containerComponent.Spoiler

	components := make([]ContainerSubComponent, 0, len(containerComponent.Components))
	for _, component := range containerComponent.Components {
		if sub, ok := component.Component.(ContainerSubComponent); ok {
			components = append(components, sub)
		}
	}
	c.Components = components
	return nil
}

// Type returns the [ComponentType] of the [ContainerComponent].
func (ContainerComponent) Type() ComponentType {
	return ComponentTypeContainer
}

// GetID returns the id of the [ContainerComponent].
func (c ContainerComponent) GetID() int {
	return c.ID
}

func (ContainerComponent) component()       {}
func (ContainerComponent) layoutComponent() {}

// WithID returns a new [ContainerComponent] with the provided id.
func (c ContainerComponent) WithID(id int) ContainerComponent {
	c.ID = id
	return c
}

// WithAccentColor returns a new [ContainerComponent] with the provided accentColor.
func (c ContainerComponent) WithAccentColor(accentColor int) ContainerComponent {
	c.AccentColor = accentColor
	return c
}

// WithSpoiler returns a new [ContainerComponent] with the provided spoiler.
func (c ContainerComponent) WithSpoiler(spoiler bool) ContainerComponent {
	c.Spoiler = spoiler
	return c
}

// SubComponents returns an [iter.Seq] over the sub [Component] values of the [ContainerComponent],
// including the sub components of nested components implementing [ComponentIter].
func (c ContainerComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		for _, cc := range c.Components {
			if !yield(cc) {
				return
			}
			if ic, ok := cc.(ComponentIter); ok {
				for cc := range ic.SubComponents() {
					if !yield(cc) {
						return
					}
				}
			}
		}
	}
}

// WithComponents returns a new [ContainerComponent] with the provided [ContainerSubComponent] values.
func (c ContainerComponent) WithComponents(components ...ContainerSubComponent) ContainerComponent {
	c.Components = components
	return c
}

// UpdateComponent returns a new [ContainerComponent] with the [ContainerSubComponent] which has the id replaced with the provided component.
func (c ContainerComponent) UpdateComponent(id int, component ContainerSubComponent) ContainerComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components[i] = component
			return c
		}
	}
	return c
}

// AddComponents returns a new [ContainerComponent] with the provided [ContainerSubComponent] values added.
func (c ContainerComponent) AddComponents(components ...ContainerSubComponent) ContainerComponent {
	c.Components = append(c.Components, components...)
	return c
}

// RemoveComponent returns a new [ContainerComponent] with the [ContainerSubComponent] which has the provided id removed.
func (c ContainerComponent) RemoveComponent(id int) ContainerComponent {
	for i, cc := range c.Components {
		if cc.GetID() == id {
			c.Components = append(c.Components[:i], c.Components[i+1:]...)
			return c
		}
	}
	return c
}

// NewCollapsible creates a new [CollapsibleComponent] with the provided [CollapsibleItem] values.
func NewCollapsible(items ...CollapsibleItem) CollapsibleComponent {
	return CollapsibleComponent{
		Items: items,
	}
}

var (
	_ Component             = (*CollapsibleComponent)(nil)
	_ LayoutComponent       = (*CollapsibleComponent)(nil)
	_ ContainerSubComponent = (*CollapsibleComponent)(nil)
	_ ComponentIter         = (*CollapsibleComponent)(nil)
)

// CollapsibleComponent is a top-level layout component that lets users expand or collapse groups of components in a message.
// It can contain one to ten [CollapsibleItem] values and can be placed at the top level or inside a [ContainerComponent].
//
// See: https://discord.com/developers/docs/components/reference#collapsible
type CollapsibleComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Items are one to ten [CollapsibleItem] values.
	Items []CollapsibleItem `json:"items"`
}

// MarshalJSON implements [json.Marshaler].
func (c CollapsibleComponent) MarshalJSON() ([]byte, error) {
	type collapsibleComponent CollapsibleComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		collapsibleComponent
	}{
		Type:                 c.Type(),
		collapsibleComponent: collapsibleComponent(c),
	})
}

// Type returns the [ComponentType] of the CollapsibleComponent.
func (CollapsibleComponent) Type() ComponentType {
	return ComponentTypeCollapsible
}

// GetID returns the id of the CollapsibleComponent.
func (c CollapsibleComponent) GetID() int {
	return c.ID
}

func (CollapsibleComponent) component()             {}
func (CollapsibleComponent) layoutComponent()       {}
func (CollapsibleComponent) containerSubComponent() {}

// SubComponents returns an [iter.Seq] over the sub [Component] values of the CollapsibleComponent,
// including the sub components of nested components implementing [ComponentIter].
func (c CollapsibleComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		for _, item := range c.Items {
			for _, cc := range item.Components {
				if !yield(cc) {
					return
				}
				if ic, ok := cc.(ComponentIter); ok {
					for cc := range ic.SubComponents() {
						if !yield(cc) {
							return
						}
					}
				}
			}
		}
	}
}

// WithID returns a new CollapsibleComponent with the provided id.
func (c CollapsibleComponent) WithID(id int) CollapsibleComponent {
	c.ID = id
	return c
}

// WithItems returns a new CollapsibleComponent with the provided [CollapsibleItem] values.
func (c CollapsibleComponent) WithItems(items ...CollapsibleItem) CollapsibleComponent {
	c.Items = items
	return c
}

// NewCollapsibleItem creates a new [CollapsibleItem] with the provided label and [CollapsibleSubComponent] values.
func NewCollapsibleItem(label string, components ...CollapsibleSubComponent) CollapsibleItem {
	return CollapsibleItem{
		Label:      label,
		Components: components,
	}
}

// CollapsibleItem is an item in a [CollapsibleComponent].
//
// See: https://discord.com/developers/docs/components/reference#collapsible-collapsible-item-structure
type CollapsibleItem struct {
	// Label is the user-facing label of the item; 1-100 characters.
	Label string `json:"label"`
	// Description is an optional description of the item; 1-100 characters.
	Description string `json:"description,omitempty"`
	// Components are the child [CollapsibleSubComponent] values shown when the item is expanded.
	Components []CollapsibleSubComponent `json:"components"`
	// Expanded is whether the item is expanded by default. Defaults to false.
	Expanded bool `json:"expanded,omitempty"`
}

// UnmarshalJSON implements [json.Unmarshaler].
func (i *CollapsibleItem) UnmarshalJSON(data []byte) error {
	var item struct {
		Label       string               `json:"label"`
		Description string               `json:"description,omitempty"`
		Components  []UnmarshalComponent `json:"components"`
		Expanded    bool                 `json:"expanded,omitempty"`
	}
	if err := json.Unmarshal(data, &item); err != nil {
		return err
	}

	i.Label = item.Label
	i.Description = item.Description
	i.Expanded = item.Expanded

	components := make([]CollapsibleSubComponent, 0, len(item.Components))
	for _, component := range item.Components {
		if sub, ok := component.Component.(CollapsibleSubComponent); ok {
			components = append(components, sub)
		}
	}
	i.Components = components
	return nil
}

// WithLabel returns a new CollapsibleItem with the provided label.
func (i CollapsibleItem) WithLabel(label string) CollapsibleItem {
	i.Label = label
	return i
}

// WithDescription returns a new CollapsibleItem with the provided description.
func (i CollapsibleItem) WithDescription(description string) CollapsibleItem {
	i.Description = description
	return i
}

// WithComponents returns a new CollapsibleItem with the provided [CollapsibleSubComponent] values.
func (i CollapsibleItem) WithComponents(components ...CollapsibleSubComponent) CollapsibleItem {
	i.Components = components
	return i
}

// AddComponents returns a new CollapsibleItem with the provided [CollapsibleSubComponent] values added.
func (i CollapsibleItem) AddComponents(components ...CollapsibleSubComponent) CollapsibleItem {
	i.Components = append(i.Components, components...)
	return i
}

// WithExpanded returns a new CollapsibleItem with the provided expanded state.
func (i CollapsibleItem) WithExpanded(expanded bool) CollapsibleItem {
	i.Expanded = expanded
	return i
}

// NewLabel creates a new [LabelComponent] with the provided label and subcomponent.
func NewLabel(label string, component LabelSubComponent) LabelComponent {
	return LabelComponent{
		Label:     label,
		Component: component,
	}
}

var (
	_ Component       = (*LabelComponent)(nil)
	_ LayoutComponent = (*LabelComponent)(nil)
)

// LabelComponent is a top-level layout component. Labels wrap modal components with text as a label and optional description.
// Only supported in [ModalCreate].
//
// See: https://discord.com/developers/docs/components/reference#label
type LabelComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// Label is the label text; max 45 characters.
	Label string `json:"label"`
	// Description is an optional description text for the label; max 100 characters.
	// It may display above or below the [Component] depending on the platform.
	Description string `json:"description,omitempty"`
	// Component is the [LabelSubComponent] within the label.
	Component LabelSubComponent `json:"component"`
}

// MarshalJSON implements [json.Marshaler].
func (c LabelComponent) MarshalJSON() ([]byte, error) {
	type labelComponent LabelComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		labelComponent
	}{
		Type:           c.Type(),
		labelComponent: labelComponent(c),
	})
}

// UnmarshalJSON implements [json.Unmarshaler].
func (c *LabelComponent) UnmarshalJSON(data []byte) error {
	var labelComponent struct {
		ID          int                `json:"id,omitempty"`
		Label       string             `json:"label"`
		Description string             `json:"description,omitempty"`
		Component   UnmarshalComponent `json:"component"`
	}
	if err := json.Unmarshal(data, &labelComponent); err != nil {
		return err
	}

	c.ID = labelComponent.ID
	c.Label = labelComponent.Label
	c.Description = labelComponent.Description
	if sub, ok := labelComponent.Component.Component.(LabelSubComponent); ok {
		c.Component = sub
	}
	return nil
}

// Type returns the [ComponentType] of the [LabelComponent].
func (LabelComponent) Type() ComponentType {
	return ComponentTypeLabel
}

// GetID returns the id of the [LabelComponent].
func (c LabelComponent) GetID() int {
	return c.ID
}

func (LabelComponent) component()       {}
func (LabelComponent) layoutComponent() {}

// SubComponents returns an [iter.Seq] over the sub [Component] of the [LabelComponent].
func (c LabelComponent) SubComponents() iter.Seq[Component] {
	return func(yield func(Component) bool) {
		if c.Component != nil {
			yield(c.Component)
		}
	}
}

// WithID returns a new [LabelComponent] with the provided id.
func (c LabelComponent) WithID(id int) LabelComponent {
	c.ID = id
	return c
}

// WithLabel returns a new [LabelComponent] with the provided label.
func (c LabelComponent) WithLabel(label string) LabelComponent {
	c.Label = label
	return c
}

// WithDescription returns a new [LabelComponent] with the provided description.
func (c LabelComponent) WithDescription(description string) LabelComponent {
	c.Description = description
	return c
}

// WithComponent returns a new [LabelComponent] with the provided [LabelSubComponent].
func (c LabelComponent) WithComponent(component LabelSubComponent) LabelComponent {
	c.Component = component
	return c
}

// NewFileUpload creates a new [FileUploadComponent].
func NewFileUpload(customID string) FileUploadComponent {
	return FileUploadComponent{
		CustomID: customID,
	}
}

var (
	_ Component            = (*FileUploadComponent)(nil)
	_ InteractiveComponent = (*FileUploadComponent)(nil)
	_ LabelSubComponent    = (*FileUploadComponent)(nil)
)

// FileUploadComponent is an interactive component that allows users to upload files in modals.
// File Uploads must be placed inside a [LabelComponent].
//
// See: https://discord.com/developers/docs/components/reference#file-upload
type FileUploadComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is the ID for the file upload; 1-100 characters.
	CustomID string `json:"custom_id"`
	// MinValues is the minimum number of items that must be uploaded (defaults to 1); min 0, max 10.
	MinValues *int `json:"min_values,omitempty"`
	// MaxValues is the maximum number of items that can be uploaded (defaults to 1); max 10.
	MaxValues int `json:"max_values,omitempty"`
	// Required is whether the file upload requires files to be uploaded before submitting the modal (defaults to true).
	Required bool `json:"required"`
	// FileTypes are the file types to filter for; can be image, video, audio, or any dot-prefixed extension such as .pdf; max 10.
	FileTypes []FileType `json:"file_types,omitempty"`
	// Values are the IDs of the uploaded files found in the resolved data.
	// Only set when the [FileUploadComponent] is received from an [InteractionTypeModalSubmit].
	Values []snowflake.ID `json:"values,omitempty"`
}

func (f FileUploadComponent) component()            {}
func (f FileUploadComponent) interactiveComponent() {}
func (f FileUploadComponent) labelSubComponent()    {}

// MarshalJSON implements [json.Marshaler].
func (f FileUploadComponent) MarshalJSON() ([]byte, error) {
	type fileUploadComponent FileUploadComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		fileUploadComponent
	}{
		Type:                f.Type(),
		fileUploadComponent: fileUploadComponent(f),
	})
}

// Type returns the [ComponentType] of the [FileUploadComponent].
func (FileUploadComponent) Type() ComponentType {
	return ComponentTypeFileUpload
}

// GetID returns the id of the [FileUploadComponent].
func (f FileUploadComponent) GetID() int {
	return f.ID
}

// GetCustomID returns the custom id of the [FileUploadComponent].
func (f FileUploadComponent) GetCustomID() string {
	return f.CustomID
}

// WithID returns a new [FileUploadComponent] with the provided id.
func (f FileUploadComponent) WithID(id int) FileUploadComponent {
	f.ID = id
	return f
}

// WithCustomID returns a new [FileUploadComponent] with the provided customID.
func (f FileUploadComponent) WithCustomID(customID string) FileUploadComponent {
	f.CustomID = customID
	return f
}

// WithMinValues returns a new [FileUploadComponent] with the provided minValues.
func (f FileUploadComponent) WithMinValues(minValues int) FileUploadComponent {
	f.MinValues = &minValues
	return f
}

// WithMaxValues returns a new [FileUploadComponent] with the provided maxValues.
func (f FileUploadComponent) WithMaxValues(maxValues int) FileUploadComponent {
	f.MaxValues = maxValues
	return f
}

// WithRequired returns a new [FileUploadComponent] with the provided required.
func (f FileUploadComponent) WithRequired(required bool) FileUploadComponent {
	f.Required = required
	return f
}

// WithFileTypes returns a new [FileUploadComponent] with the provided fileTypes.
func (f FileUploadComponent) WithFileTypes(fileTypes ...FileType) FileUploadComponent {
	f.FileTypes = fileTypes
	return f
}

// NewRadioGroup creates a new [RadioGroupComponent] with the provided customID and [RadioGroupOption] values.
func NewRadioGroup(customID string, options ...RadioGroupOption) RadioGroupComponent {
	return RadioGroupComponent{
		CustomID: customID,
		Options:  options,
	}
}

var (
	_ Component            = (*RadioGroupComponent)(nil)
	_ InteractiveComponent = (*RadioGroupComponent)(nil)
	_ LabelSubComponent    = (*RadioGroupComponent)(nil)
)

// RadioGroupComponent is an interactive component for selecting exactly one option from a defined list.
// Radio Groups are available in modals and must be placed inside a [LabelComponent].
//
// See: https://discord.com/developers/docs/components/reference#radio-group
type RadioGroupComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the input; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Required is whether a selection is required to submit the modal (defaults to true).
	Required bool `json:"required"`
	// Options is the list of [RadioGroupOption] values to show; min 2, max 10.
	Options []RadioGroupOption `json:"options"`
	// Value is only set when the [RadioGroupComponent] is received from an [InteractionTypeModalSubmit].
	// Nil if no option was selected, otherwise the value of the selected option.
	Value *string `json:"value,omitempty"`
}

func (c RadioGroupComponent) component()            {}
func (c RadioGroupComponent) interactiveComponent() {}
func (c RadioGroupComponent) labelSubComponent()    {}

// MarshalJSON implements [json.Marshaler].
func (c RadioGroupComponent) MarshalJSON() ([]byte, error) {
	type radioGroupComponent RadioGroupComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		radioGroupComponent
	}{
		Type:                c.Type(),
		radioGroupComponent: radioGroupComponent(c),
	})
}

// Type returns the [ComponentType] of the [RadioGroupComponent].
func (RadioGroupComponent) Type() ComponentType {
	return ComponentTypeRadioGroup
}

// GetID returns the id of the [RadioGroupComponent].
func (c RadioGroupComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [RadioGroupComponent].
func (c RadioGroupComponent) GetCustomID() string {
	return c.CustomID
}

// WithID returns a new [RadioGroupComponent] with the provided id.
func (c RadioGroupComponent) WithID(id int) RadioGroupComponent {
	c.ID = id
	return c
}

// WithCustomID returns a new [RadioGroupComponent] with the provided customID.
func (c RadioGroupComponent) WithCustomID(customID string) RadioGroupComponent {
	c.CustomID = customID
	return c
}

// WithRequired returns a new [RadioGroupComponent] with the provided required.
func (c RadioGroupComponent) WithRequired(required bool) RadioGroupComponent {
	c.Required = required
	return c
}

// WithOptions returns a new [RadioGroupComponent] with the provided [RadioGroupOption] values.
func (c RadioGroupComponent) WithOptions(options ...RadioGroupOption) RadioGroupComponent {
	c.Options = options
	return c
}

// NewRadioGroupOption creates a new [RadioGroupOption] with the provided value and label.
func NewRadioGroupOption(value string, label string) RadioGroupOption {
	return RadioGroupOption{
		Value: value,
		Label: label,
	}
}

// RadioGroupOption is an option in a [RadioGroupComponent].
//
// See: https://discord.com/developers/docs/components/reference#radio-group-option-structure
type RadioGroupOption struct {
	// Value is the dev-defined value of the option; max 100 characters.
	Value string `json:"value"`
	// Label is the user-facing label of the option; max 100 characters.
	Label string `json:"label"`
	// Description is an optional description for the option; max 100 characters.
	Description string `json:"description,omitempty"`
	// Default shows the option as selected by default.
	Default bool `json:"default"`
}

// WithValue returns a new [RadioGroupOption] with the provided value.
func (o RadioGroupOption) WithValue(value string) RadioGroupOption {
	o.Value = value
	return o
}

// WithLabel returns a new [RadioGroupOption] with the provided label.
func (o RadioGroupOption) WithLabel(label string) RadioGroupOption {
	o.Label = label
	return o
}

// WithDescription returns a new [RadioGroupOption] with the provided description.
func (o RadioGroupOption) WithDescription(description string) RadioGroupOption {
	o.Description = description
	return o
}

// WithDefault returns a new [RadioGroupOption] with the provided def.
func (o RadioGroupOption) WithDefault(def bool) RadioGroupOption {
	o.Default = def
	return o
}

// NewCheckboxGroup creates a new [CheckboxGroupComponent] with the provided customID and [CheckboxGroupOption] values.
func NewCheckboxGroup(customID string, options ...CheckboxGroupOption) CheckboxGroupComponent {
	return CheckboxGroupComponent{
		CustomID: customID,
		Options:  options,
	}
}

var (
	_ Component            = (*CheckboxGroupComponent)(nil)
	_ InteractiveComponent = (*CheckboxGroupComponent)(nil)
	_ LabelSubComponent    = (*CheckboxGroupComponent)(nil)
)

// CheckboxGroupComponent is an interactive component for selecting one or many options via checkboxes.
// Checkbox Groups are available in modals and must be placed inside a [LabelComponent].
//
// See: https://discord.com/developers/docs/components/reference#checkbox-group
type CheckboxGroupComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the input; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Required is whether selecting within the group is required (defaults to true).
	Required bool `json:"required"`
	// Options is the list of [CheckboxGroupOption] values to show; min 1, max 10.
	Options []CheckboxGroupOption `json:"options"`
	// MinValues is the minimum number of items that must be chosen; min 0, max 10 (defaults to 1).
	// It must be either omitted or at least 1 if [CheckboxGroupComponent.Required] is true.
	MinValues *int `json:"min_values,omitempty"`
	// MaxValues is the maximum number of items that can be chosen; min 1, max 10 (defaults to the number of options).
	MaxValues int `json:"max_values,omitempty"`
	// Values is only set when the [CheckboxGroupComponent] is received from an [InteractionTypeModalSubmit].
	Values []string `json:"values,omitempty"`
}

func (c CheckboxGroupComponent) component()            {}
func (c CheckboxGroupComponent) interactiveComponent() {}
func (c CheckboxGroupComponent) labelSubComponent()    {}

// MarshalJSON implements [json.Marshaler].
func (c CheckboxGroupComponent) MarshalJSON() ([]byte, error) {
	type checkboxGroupComponent CheckboxGroupComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		checkboxGroupComponent
	}{
		Type:                   c.Type(),
		checkboxGroupComponent: checkboxGroupComponent(c),
	})
}

// Type returns the [ComponentType] of the [CheckboxGroupComponent].
func (CheckboxGroupComponent) Type() ComponentType {
	return ComponentTypeCheckboxGroup
}

// GetID returns the id of the [CheckboxGroupComponent].
func (c CheckboxGroupComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [CheckboxGroupComponent].
func (c CheckboxGroupComponent) GetCustomID() string {
	return c.CustomID
}

// WithID returns a new [CheckboxGroupComponent] with the provided id.
func (c CheckboxGroupComponent) WithID(id int) CheckboxGroupComponent {
	c.ID = id
	return c
}

// WithCustomID returns a new [CheckboxGroupComponent] with the provided customID.
func (c CheckboxGroupComponent) WithCustomID(customID string) CheckboxGroupComponent {
	c.CustomID = customID
	return c
}

// WithRequired returns a new [CheckboxGroupComponent] with the provided required.
func (c CheckboxGroupComponent) WithRequired(required bool) CheckboxGroupComponent {
	c.Required = required
	return c
}

// WithOptions returns a new [CheckboxGroupComponent] with the provided [CheckboxGroupOption] values.
func (c CheckboxGroupComponent) WithOptions(options ...CheckboxGroupOption) CheckboxGroupComponent {
	c.Options = options
	return c
}

// WithMinValues returns a new [CheckboxGroupComponent] with the provided minValues.
func (c CheckboxGroupComponent) WithMinValues(minValues int) CheckboxGroupComponent {
	c.MinValues = &minValues
	return c
}

// WithMaxValues returns a new [CheckboxGroupComponent] with the provided maxValues.
func (c CheckboxGroupComponent) WithMaxValues(maxValues int) CheckboxGroupComponent {
	c.MaxValues = maxValues
	return c
}

// NewCheckboxGroupOption creates a new [CheckboxGroupOption] with the provided value and label.
func NewCheckboxGroupOption(value string, label string) CheckboxGroupOption {
	return CheckboxGroupOption{
		Value: value,
		Label: label,
	}
}

// CheckboxGroupOption is an option in a [CheckboxGroupComponent].
//
// See: https://discord.com/developers/docs/components/reference#checkbox-group-option-structure
type CheckboxGroupOption struct {
	// Value is the dev-defined value of the option; max 100 characters.
	Value string `json:"value"`
	// Label is the user-facing label of the option; max 100 characters.
	Label string `json:"label"`
	// Description is an optional description for the option; max 100 characters.
	Description string `json:"description,omitempty"`
	// Default shows the option as selected by default.
	Default bool `json:"default"`
}

// WithValue returns a new [CheckboxGroupOption] with the provided value.
func (o CheckboxGroupOption) WithValue(value string) CheckboxGroupOption {
	o.Value = value
	return o
}

// WithLabel returns a new [CheckboxGroupOption] with the provided label.
func (o CheckboxGroupOption) WithLabel(label string) CheckboxGroupOption {
	o.Label = label
	return o
}

// WithDescription returns a new [CheckboxGroupOption] with the provided description.
func (o CheckboxGroupOption) WithDescription(description string) CheckboxGroupOption {
	o.Description = description
	return o
}

// WithDefault returns a new [CheckboxGroupOption] with the provided default.
func (o CheckboxGroupOption) WithDefault(def bool) CheckboxGroupOption {
	o.Default = def
	return o
}

var (
	_ Component            = (*CheckboxComponent)(nil)
	_ InteractiveComponent = (*CheckboxComponent)(nil)
	_ LabelSubComponent    = (*CheckboxComponent)(nil)
)

// CheckboxComponent is a single interactive component for simple yes/no style questions.
// Checkboxes are available in modals and must be placed inside a [LabelComponent].
//
// See: https://discord.com/developers/docs/components/reference#checkbox
type CheckboxComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the input; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Default is whether the checkbox is selected by default.
	Default bool `json:"default"`
	// Value is the state of the checkbox (true if checked, false if unchecked).
	// Only set when the [CheckboxComponent] is received from an [InteractionTypeModalSubmit].
	Value bool `json:"value"`
}

func (c CheckboxComponent) component()            {}
func (c CheckboxComponent) interactiveComponent() {}
func (c CheckboxComponent) labelSubComponent()    {}

// MarshalJSON implements [json.Marshaler].
func (c CheckboxComponent) MarshalJSON() ([]byte, error) {
	type checkboxComponent CheckboxComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		checkboxComponent
	}{
		Type:              c.Type(),
		checkboxComponent: checkboxComponent(c),
	})
}

// Type returns the [ComponentType] of the [CheckboxComponent].
func (CheckboxComponent) Type() ComponentType {
	return ComponentTypeCheckbox
}

// GetID returns the id of the [CheckboxComponent].
func (c CheckboxComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [CheckboxComponent].
func (c CheckboxComponent) GetCustomID() string {
	return c.CustomID
}

// WithID returns a new [CheckboxComponent] with the provided id.
func (c CheckboxComponent) WithID(id int) CheckboxComponent {
	c.ID = id
	return c
}

// WithCustomID returns a new [CheckboxComponent] with the provided customID.
func (c CheckboxComponent) WithCustomID(customID string) CheckboxComponent {
	c.CustomID = customID
	return c
}

// WithDefault returns a new [CheckboxComponent] with the provided default.
func (c CheckboxComponent) WithDefault(def bool) CheckboxComponent {
	c.Default = def
	return c
}

// NewCheckbox creates a new [CheckboxComponent] with the provided customID.
func NewCheckbox(customID string) CheckboxComponent {
	return CheckboxComponent{
		CustomID: customID,
	}
}

var (
	_ Component            = (*ColorPickerComponent)(nil)
	_ InteractiveComponent = (*ColorPickerComponent)(nil)
	_ LabelSubComponent    = (*ColorPickerComponent)(nil)
)

// NewColorPicker creates a new [ColorPickerComponent] with the provided customID.
func NewColorPicker(customID string) ColorPickerComponent {
	return ColorPickerComponent{
		CustomID: customID,
	}
}

// ColorPickerComponent is an interactive component that lets users select a color.
// Color Pickers are available in modals and must be placed inside a [LabelComponent].
// Colors are represented as an RGB integer from 0x000000 to 0xFFFFFF; transparency isn't supported.
//
// See: https://discord.com/developers/docs/components/reference#color-picker
type ColorPickerComponent struct {
	// ID is an optional identifier for the component.
	ID int `json:"id,omitempty"`
	// CustomID is a developer-defined identifier for the input; 1-100 characters.
	CustomID string `json:"custom_id"`
	// Required is whether a color is required to submit the modal (defaults to true).
	Required bool `json:"required"`
	// Default is the color that is pre-selected when the modal opens, from 0x000000 to 0xFFFFFF.
	Default *int `json:"default,omitempty"`
	// Value is the selected color as an RGB integer, or nil if Required is false and no color was selected.
	// Only set when the [ColorPickerComponent] is received from an [InteractionTypeModalSubmit].
	//
	// See: https://discord.com/developers/docs/components/reference#color-picker-color-picker-interaction-response-structure
	Value *int `json:"value,omitempty"`
}

func (c ColorPickerComponent) component()            {}
func (c ColorPickerComponent) interactiveComponent() {}
func (c ColorPickerComponent) labelSubComponent()    {}

// MarshalJSON implements [json.Marshaler].
func (c ColorPickerComponent) MarshalJSON() ([]byte, error) {
	type colorPickerComponent ColorPickerComponent
	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		colorPickerComponent
	}{
		Type:                 c.Type(),
		colorPickerComponent: colorPickerComponent(c),
	})
}

// Type returns the [ComponentType] of the [ColorPickerComponent].
func (ColorPickerComponent) Type() ComponentType {
	return ComponentTypeColorPicker
}

// GetID returns the id of the [ColorPickerComponent].
func (c ColorPickerComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [ColorPickerComponent].
func (c ColorPickerComponent) GetCustomID() string {
	return c.CustomID
}

// WithID returns a new [ColorPickerComponent] with the provided id.
func (c ColorPickerComponent) WithID(id int) ColorPickerComponent {
	c.ID = id
	return c
}

// WithCustomID returns a new [ColorPickerComponent] with the provided customID.
func (c ColorPickerComponent) WithCustomID(customID string) ColorPickerComponent {
	c.CustomID = customID
	return c
}

// WithRequired returns a new [ColorPickerComponent] with the provided required.
func (c ColorPickerComponent) WithRequired(required bool) ColorPickerComponent {
	c.Required = required
	return c
}

// WithDefault returns a new [ColorPickerComponent] with the provided default color as an RGB integer from 0x000000 to 0xFFFFFF.
func (c ColorPickerComponent) WithDefault(defaultColor int) ColorPickerComponent {
	c.Default = &defaultColor
	return c
}

// NewUnknownComponent creates a new [UnknownComponent] with the provided type and data.
// This is useful for handling unknown components, but should be avoided if possible.
func NewUnknownComponent(componentType ComponentType, data json.RawMessage) UnknownComponent {
	return UnknownComponent{
		ComponentType: componentType,
		Data:          data,
	}
}

var (
	_ Component                 = (*UnknownComponent)(nil)
	_ InteractiveComponent      = (*UnknownComponent)(nil)
	_ LayoutComponent           = (*UnknownComponent)(nil)
	_ SelectMenuComponent       = (*UnknownComponent)(nil)
	_ SectionSubComponent       = (*UnknownComponent)(nil)
	_ SectionAccessoryComponent = (*UnknownComponent)(nil)
	_ ContainerSubComponent     = (*UnknownComponent)(nil)
	_ CollapsibleSubComponent   = (*UnknownComponent)(nil)
	_ LabelSubComponent         = (*UnknownComponent)(nil)
)

// UnknownComponent is a component that is not recognized by the library.
type UnknownComponent struct {
	// ComponentType is the [ComponentType] of the component.
	ComponentType ComponentType
	// ID is the optional identifier of the component.
	ID int
	// Data is the raw JSON payload of the component.
	Data json.RawMessage
}

// MarshalJSON implements [json.Marshaler].
func (c UnknownComponent) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(struct {
		Type ComponentType `json:"type"`
		ID   int           `json:"id,omitempty"`
	}{
		Type: c.ComponentType,
		ID:   c.ID,
	})
	if err != nil {
		return nil, err
	}

	return json.Merge(c.Data, data)
}

// UnmarshalJSON implements [json.Unmarshaler].
func (c *UnknownComponent) UnmarshalJSON(data []byte) error {
	var unknownComponent struct {
		Type ComponentType `json:"type"`
		ID   int           `json:"id,omitempty"`
	}
	if err := json.Unmarshal(data, &unknownComponent); err != nil {
		return err
	}

	c.ComponentType = unknownComponent.Type
	c.ID = unknownComponent.ID
	c.Data = data
	return nil
}

// Type returns the [ComponentType] of the [UnknownComponent].
func (c UnknownComponent) Type() ComponentType {
	return c.ComponentType
}

// GetID returns the id of the [UnknownComponent].
func (c UnknownComponent) GetID() int {
	return c.ID
}

// GetCustomID returns the custom id of the [UnknownComponent] by reading the custom_id field from its raw Data.
// It returns an empty string if the Data can't be parsed.
func (c UnknownComponent) GetCustomID() string {
	var data struct {
		CustomID string `json:"custom_id"`
	}
	if err := json.Unmarshal(c.Data, &data); err != nil {
		return ""
	}

	return data.CustomID
}

func (UnknownComponent) component()                 {}
func (UnknownComponent) interactiveComponent()      {}
func (UnknownComponent) actionRowSubComponent()     {}
func (UnknownComponent) layoutComponent()           {}
func (UnknownComponent) selectMenuComponent()       {}
func (UnknownComponent) containerSubComponent()     {}
func (UnknownComponent) collapsibleSubComponent()   {}
func (UnknownComponent) sectionSubComponent()       {}
func (UnknownComponent) sectionAccessoryComponent() {}
func (UnknownComponent) labelSubComponent()         {}
