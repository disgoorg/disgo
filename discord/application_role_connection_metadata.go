package discord

// ApplicationRoleConnectionMetadata is a representation of role connection metadata for an [Application].
//
// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#application-role-connection-metadata-object-application-role-connection-metadata-structure
type ApplicationRoleConnectionMetadata struct {
	// Type is the [ApplicationRoleConnectionMetadataType] of the metadata value.
	Type ApplicationRoleConnectionMetadataType `json:"type"`
	// Key is the dictionary key for the metadata field (must be a-z, 0-9, or _ characters; 1-50 characters).
	Key string `json:"key"`
	// Name is the name of the metadata field (1-100 characters).
	Name string `json:"name"`
	// NameLocalizations are the translations of the name, keyed by [Locale].
	NameLocalizations map[Locale]string `json:"name_localizations,omitempty"`
	// Description is the description of the metadata field (1-200 characters).
	Description string `json:"description"`
	// DescriptionLocalizations are the translations of the description, keyed by [Locale].
	DescriptionLocalizations map[Locale]string `json:"description_localizations,omitempty"`
}

// ApplicationRoleConnectionMetadataType is the type of an [ApplicationRoleConnectionMetadata] value.
// Each metadata type offers a comparison operation that allows guilds to configure role requirements based on metadata values stored by the bot.
//
// See: https://discord.com/developers/docs/resources/application-role-connection-metadata#application-role-connection-metadata-object-application-role-connection-metadata-type
type ApplicationRoleConnectionMetadataType int

// All [ApplicationRoleConnectionMetadataType] values.
const (
	// ApplicationRoleConnectionMetadataTypeIntegerLessThanOrEqual means the metadata value (integer) is less than or equal to the guild's configured value (integer).
	ApplicationRoleConnectionMetadataTypeIntegerLessThanOrEqual ApplicationRoleConnectionMetadataType = iota + 1
	// ApplicationRoleConnectionMetadataTypeIntegerGreaterThanOrEqual means the metadata value (integer) is greater than or equal to the guild's configured value (integer).
	ApplicationRoleConnectionMetadataTypeIntegerGreaterThanOrEqual
	// ApplicationRoleConnectionMetadataTypeIntegerEqual means the metadata value (integer) is equal to the guild's configured value (integer).
	ApplicationRoleConnectionMetadataTypeIntegerEqual
	// ApplicationRoleConnectionMetadataTypeIntegerNotEqual means the metadata value (integer) is not equal to the guild's configured value (integer).
	ApplicationRoleConnectionMetadataTypeIntegerNotEqual
	// ApplicationRoleConnectionMetadataTypeDateTimeLessThanOrEqual means the metadata value (ISO8601 string) is less than or equal to the guild's configured value (integer; days before current date).
	ApplicationRoleConnectionMetadataTypeDateTimeLessThanOrEqual
	// ApplicationRoleConnectionMetadataTypeDateTimeGreaterThanOrEqual means the metadata value (ISO8601 string) is greater than or equal to the guild's configured value (integer; days before current date).
	ApplicationRoleConnectionMetadataTypeDateTimeGreaterThanOrEqual
	// ApplicationRoleConnectionMetadataTypeBooleanEqual means the metadata value (integer) is equal to the guild's configured value (integer; 1).
	ApplicationRoleConnectionMetadataTypeBooleanEqual
	// ApplicationRoleConnectionMetadataTypeBooleanNotEqual means the metadata value (integer) is not equal to the guild's configured value (integer; 1).
	ApplicationRoleConnectionMetadataTypeBooleanNotEqual
)
