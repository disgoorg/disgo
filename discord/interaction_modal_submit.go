package discord

import (
	"iter"

	"github.com/disgoorg/json/v2"
)

var _ Interaction = (*ModalSubmitInteraction)(nil)

// ModalSubmitInteraction is an [Interaction] of type [InteractionTypeModalSubmit], sent when a user submits a modal ([ModalCreate]).
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object
type ModalSubmitInteraction struct {
	baseInteraction
	// Data is the interaction data payload as [ModalSubmitInteractionData].
	Data ModalSubmitInteractionData `json:"data"`
	// Message is the [Message] the component that opened the modal was attached to.
	// It is only present if the modal was triggered from a component such as a button. Its [Message.GuildID] is populated by disgo.
	Message *Message `json:"message,omitempty"`
}

// UnmarshalJSON unmarshals the [ModalSubmitInteraction].
func (i *ModalSubmitInteraction) UnmarshalJSON(data []byte) error {
	var interaction struct {
		rawInteraction
		Data    ModalSubmitInteractionData `json:"data"`
		Message *Message                   `json:"message,omitempty"`
	}
	if err := json.Unmarshal(data, &interaction); err != nil {
		return err
	}

	i.id = interaction.ID
	i.applicationID = interaction.ApplicationID
	i.token = interaction.Token
	i.version = interaction.Version
	i.guild = interaction.Guild
	i.guildID = interaction.GuildID
	i.channel = interaction.Channel
	i.locale = interaction.Locale
	i.guildLocale = interaction.GuildLocale
	i.member = interaction.Member
	i.user = interaction.User
	i.appPermissions = interaction.AppPermissions
	i.entitlements = interaction.Entitlements
	i.authorizingIntegrationOwners = interaction.AuthorizingIntegrationOwners
	i.context = interaction.Context
	i.attachmentSizeLimit = interaction.AttachmentSizeLimit

	if i.member != nil && i.guildID != nil {
		i.member.GuildID = *i.guildID
	}

	i.Data = interaction.Data
	i.Message = interaction.Message
	if i.Message != nil {
		i.Message.GuildID = i.guildID
	}
	return nil
}

// MarshalJSON marshals the [ModalSubmitInteraction].
func (i ModalSubmitInteraction) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		rawInteraction
		Data ModalSubmitInteractionData `json:"data"`
		// Message is only present if the modal was triggered from a button
		Message *Message `json:"message,omitempty"`
	}{
		rawInteraction: rawInteraction{
			ID:                           i.id,
			Type:                         i.Type(),
			ApplicationID:                i.applicationID,
			Token:                        i.token,
			Version:                      i.version,
			Guild:                        i.guild,
			GuildID:                      i.guildID,
			Channel:                      i.channel,
			Locale:                       i.locale,
			GuildLocale:                  i.guildLocale,
			Member:                       i.member,
			User:                         i.user,
			AppPermissions:               i.appPermissions,
			Entitlements:                 i.entitlements,
			AuthorizingIntegrationOwners: i.authorizingIntegrationOwners,
			Context:                      i.context,
			AttachmentSizeLimit:          i.attachmentSizeLimit,
		},
		Data:    i.Data,
		Message: i.Message,
	})
}

// Type returns [InteractionTypeModalSubmit].
func (ModalSubmitInteraction) Type() InteractionType {
	return InteractionTypeModalSubmit
}

func (ModalSubmitInteraction) interaction() {}

// ModalSubmitInteractionData is the data of a [ModalSubmitInteraction].
//
// See: https://discord.com/developers/docs/interactions/receiving-and-responding#interaction-object-modal-submit-data-structure
type ModalSubmitInteractionData struct {
	// CustomID is the custom ID provided for the modal.
	CustomID string `json:"custom_id"`
	// Components are the values submitted by the user, as [LayoutComponent] values.
	Components []LayoutComponent `json:"components"`
	// Resolved contains the resolved entities from selected options as [ResolvedData].
	Resolved ResolvedData `json:"resolved"`
}

// UnmarshalJSON unmarshals the [ModalSubmitInteractionData] and its components.
func (d *ModalSubmitInteractionData) UnmarshalJSON(data []byte) error {
	var iData struct {
		CustomID   string               `json:"custom_id"`
		Components []UnmarshalComponent `json:"components"`
		Resolved   ResolvedData         `json:"resolved"`
	}

	if err := json.Unmarshal(data, &iData); err != nil {
		return err
	}

	d.CustomID = iData.CustomID
	d.Components = unmarshalComponents(iData.Components)

	d.Resolved = iData.Resolved
	return nil
}

// AllComponents returns an iterator over all [Component] values, including nested ones.
func (d ModalSubmitInteractionData) AllComponents() iter.Seq[Component] {
	return componentIter(d.Components)
}

// Component returns the [InteractiveComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) Component(customID string) (InteractiveComponent, bool) {
	for component := range d.AllComponents() {
		if ic, ok := component.(InteractiveComponent); ok && ic.GetCustomID() == customID {
			return ic, true
		}
	}
	return nil, false
}

// TextInput returns the [TextInputComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) TextInput(customID string) (TextInputComponent, bool) {
	if component, ok := d.Component(customID); ok {
		textInputComponent, ok := component.(TextInputComponent)
		return textInputComponent, ok
	}
	return TextInputComponent{}, false
}

// OptText returns the value of the [TextInputComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptText(customID string) (string, bool) {
	if textInputComponent, ok := d.TextInput(customID); ok {
		return textInputComponent.Value, true
	}
	return "", false
}

// Text returns the value of the [TextInputComponent] with the given custom ID, or an empty string if not found.
func (d ModalSubmitInteractionData) Text(customID string) string {
	if text, ok := d.OptText(customID); ok {
		return text
	}
	return ""
}

// StringSelectMenu returns the [StringSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) StringSelectMenu(customID string) (StringSelectMenuComponent, bool) {
	if component, ok := d.Component(customID); ok {
		selectMenuComponent, ok := component.(StringSelectMenuComponent)
		return selectMenuComponent, ok
	}
	return StringSelectMenuComponent{}, false
}

// OptStringValues returns the selected values of the [StringSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptStringValues(customID string) ([]string, bool) {
	if selectMenuComponent, ok := d.StringSelectMenu(customID); ok {
		return selectMenuComponent.Values, true
	}
	return nil, false
}

// StringValues returns the selected values of the [StringSelectMenuComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) StringValues(customID string) []string {
	if text, ok := d.OptStringValues(customID); ok {
		return text
	}
	return nil
}

// UserSelectMenu returns the [UserSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) UserSelectMenu(customID string) (UserSelectMenuComponent, bool) {
	if component, ok := d.Component(customID); ok {
		selectMenuComponent, ok := component.(UserSelectMenuComponent)
		return selectMenuComponent, ok
	}
	return UserSelectMenuComponent{}, false
}

// OptUsers returns the resolved [User] values selected in the [UserSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptUsers(customID string) ([]User, bool) {
	if selectMenuComponent, ok := d.UserSelectMenu(customID); ok {
		users := make([]User, 0, len(selectMenuComponent.Values))
		for _, userID := range selectMenuComponent.Values {
			if user, ok := d.Resolved.Users[userID]; ok {
				users = append(users, user)
			}
		}
		return users, true
	}
	return nil, false
}

// Users returns the resolved [User] values selected in the [UserSelectMenuComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) Users(customID string) []User {
	if users, ok := d.OptUsers(customID); ok {
		return users
	}
	return nil
}

// RoleSelectMenu returns the [RoleSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) RoleSelectMenu(customID string) (RoleSelectMenuComponent, bool) {
	if component, ok := d.Component(customID); ok {
		selectMenuComponent, ok := component.(RoleSelectMenuComponent)
		return selectMenuComponent, ok
	}
	return RoleSelectMenuComponent{}, false
}

// OptRoles returns the resolved [Role] values selected in the [RoleSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptRoles(customID string) ([]Role, bool) {
	if selectMenuComponent, ok := d.RoleSelectMenu(customID); ok {
		roles := make([]Role, 0, len(selectMenuComponent.Values))
		for _, roleID := range selectMenuComponent.Values {
			if role, ok := d.Resolved.Roles[roleID]; ok {
				roles = append(roles, role)
			}
		}
		return roles, true
	}
	return nil, false
}

// Roles returns the resolved [Role] values selected in the [RoleSelectMenuComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) Roles(customID string) []Role {
	if roles, ok := d.OptRoles(customID); ok {
		return roles
	}
	return nil
}

// MentionableValue is an interface for all values a [MentionableSelectMenuComponent] can return:
//   - [User]
//   - [ResolvedMember]
//   - [Role]
//   - [ResolvedChannel]
type MentionableValue interface {
	isMentionableValue()
}

// MentionableSelectMenu returns the [MentionableSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) MentionableSelectMenu(customID string) (MentionableSelectMenuComponent, bool) {
	if component, ok := d.Component(customID); ok {
		selectMenuComponent, ok := component.(MentionableSelectMenuComponent)
		return selectMenuComponent, ok
	}
	return MentionableSelectMenuComponent{}, false
}

// OptMentionables returns the resolved [User] and [Role] values selected in the [MentionableSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptMentionables(customID string) ([]Mentionable, bool) {
	if selectMenuComponent, ok := d.MentionableSelectMenu(customID); ok {
		mentionables := make([]Mentionable, 0, len(selectMenuComponent.Values))
		for _, id := range selectMenuComponent.Values {
			if user, ok := d.Resolved.Users[id]; ok {
				mentionables = append(mentionables, user)
				continue
			}
			if role, ok := d.Resolved.Roles[id]; ok {
				mentionables = append(mentionables, role)
				continue
			}
		}
		return mentionables, true
	}
	return nil, false
}

// Mentionables returns the resolved [User] and [Role] values selected in the [MentionableSelectMenuComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) Mentionables(customID string) []Mentionable {
	if mentionables, ok := d.OptMentionables(customID); ok {
		return mentionables
	}
	return nil
}

// ChannelSelectMenu returns the [ChannelSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) ChannelSelectMenu(customID string) (ChannelSelectMenuComponent, bool) {
	if component, ok := d.Component(customID); ok {
		selectMenuComponent, ok := component.(ChannelSelectMenuComponent)
		return selectMenuComponent, ok
	}
	return ChannelSelectMenuComponent{}, false
}

// OptChannels returns the resolved [ResolvedChannel] values selected in the [ChannelSelectMenuComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptChannels(customID string) ([]ResolvedChannel, bool) {
	if selectMenuComponent, ok := d.ChannelSelectMenu(customID); ok {
		channels := make([]ResolvedChannel, 0, len(selectMenuComponent.Values))
		for _, channelID := range selectMenuComponent.Values {
			if channel, ok := d.Resolved.Channels[channelID]; ok {
				channels = append(channels, channel)
			}
		}
		return channels, true
	}
	return nil, false
}

// Channels returns the resolved [ResolvedChannel] values selected in the [ChannelSelectMenuComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) Channels(customID string) []ResolvedChannel {
	if channels, ok := d.OptChannels(customID); ok {
		return channels
	}
	return nil
}

// FileUpload returns the [FileUploadComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) FileUpload(customID string) (FileUploadComponent, bool) {
	if component, ok := d.Component(customID); ok {
		fileUploadComponent, ok := component.(FileUploadComponent)
		return fileUploadComponent, ok
	}
	return FileUploadComponent{}, false
}

// OptAttachments returns the resolved [Attachment] values uploaded in the [FileUploadComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptAttachments(customID string) ([]Attachment, bool) {
	if fileUploadComponent, ok := d.FileUpload(customID); ok {
		attachments := make([]Attachment, 0, len(fileUploadComponent.Values))
		for _, attachmentID := range fileUploadComponent.Values {
			if attachment, ok := d.Resolved.Attachments[attachmentID]; ok {
				attachments = append(attachments, attachment)
			}
		}
		return attachments, true
	}
	return nil, false
}

// Attachments returns the resolved [Attachment] values uploaded in the [FileUploadComponent] with the given custom ID, or nil if not found.
func (d ModalSubmitInteractionData) Attachments(customID string) []Attachment {
	if attachments, ok := d.OptAttachments(customID); ok {
		return attachments
	}
	return nil
}

// RadioGroup returns the [RadioGroupComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) RadioGroup(customID string) (RadioGroupComponent, bool) {
	if component, ok := d.Component(customID); ok {
		radioGroupComponent, ok := component.(RadioGroupComponent)
		return radioGroupComponent, ok
	}
	return RadioGroupComponent{}, false
}

// OptRadioGroupValue returns the selected value of the [RadioGroupComponent] with the given custom ID.
// The bool is false if the component was not found or no option was selected.
func (d ModalSubmitInteractionData) OptRadioGroupValue(customID string) (string, bool) {
	if radioGroup, ok := d.RadioGroup(customID); ok && radioGroup.Value != nil {
		return *radioGroup.Value, true
	}
	return "", false
}

// CheckboxGroup returns the [CheckboxGroupComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) CheckboxGroup(customID string) (CheckboxGroupComponent, bool) {
	if component, ok := d.Component(customID); ok {
		checkboxGroupComponent, ok := component.(CheckboxGroupComponent)
		return checkboxGroupComponent, ok
	}
	return CheckboxGroupComponent{}, false
}

// OptCheckboxGroupValues returns the selected values of the [CheckboxGroupComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptCheckboxGroupValues(customID string) ([]string, bool) {
	if checkboxGroup, ok := d.CheckboxGroup(customID); ok {
		return checkboxGroup.Values, true
	}
	return nil, false
}

// Checkbox returns the [CheckboxComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) Checkbox(customID string) (CheckboxComponent, bool) {
	if component, ok := d.Component(customID); ok {
		checkboxComponent, ok := component.(CheckboxComponent)
		return checkboxComponent, ok
	}
	return CheckboxComponent{}, false
}

// OptBool returns the value of the [CheckboxComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) OptBool(customID string) (bool, bool) {
	if checkbox, ok := d.Checkbox(customID); ok {
		return checkbox.Value, ok
	}
	return false, false
}

// ColorPicker returns the [ColorPickerComponent] with the given custom ID and whether it was found.
func (d ModalSubmitInteractionData) ColorPicker(customID string) (ColorPickerComponent, bool) {
	if component, ok := d.Component(customID); ok {
		colorPickerComponent, ok := component.(ColorPickerComponent)
		return colorPickerComponent, ok
	}
	return ColorPickerComponent{}, false
}

// OptColor returns the selected color of the [ColorPickerComponent] with the given custom ID as an RGB integer.
// The bool is false if the component was not found or no color was selected.
func (d ModalSubmitInteractionData) OptColor(customID string) (int, bool) {
	if colorPicker, ok := d.ColorPicker(customID); ok && colorPicker.Value != nil {
		return *colorPicker.Value, true
	}
	return 0, false
}
