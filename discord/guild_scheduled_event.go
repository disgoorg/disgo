package discord

import (
	"time"

	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

// GuildScheduledEvent represents a scheduled event in a guild.
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-object
type GuildScheduledEvent struct {
	// ID is the id of the scheduled event.
	ID snowflake.ID `json:"id"`
	// GuildID is the id of the [Guild] which the scheduled event belongs to.
	GuildID snowflake.ID `json:"guild_id"`
	// ChannelID is the id of the [Channel] in which the scheduled event will be hosted, or nil if the entity type is [ScheduledEventEntityTypeExternal].
	ChannelID *snowflake.ID `json:"channel_id"`
	// CreatorID is the id of the [User] that created the scheduled event.
	// It is not present for events created before October 25th, 2021.
	CreatorID snowflake.ID `json:"creator_id"`
	// Name is the name of the scheduled event (1-100 characters).
	Name string `json:"name"`
	// Description is the description of the scheduled event (1-1000 characters).
	Description string `json:"description"`
	// ScheduledStartTime is the time the scheduled event will start.
	ScheduledStartTime time.Time `json:"scheduled_start_time"`
	// ScheduledEndTime is the time the scheduled event will end, required if the entity type is [ScheduledEventEntityTypeExternal].
	ScheduledEndTime *time.Time `json:"scheduled_end_time"`
	// PrivacyLevel is the privacy level of the scheduled event.
	PrivacyLevel ScheduledEventPrivacyLevel `json:"privacy_level"`
	// Status is the status of the scheduled event.
	Status ScheduledEventStatus `json:"status"`
	// EntityType is the type of the scheduled event.
	EntityType ScheduledEventEntityType `json:"entity_type"`
	// EntityID is the id of an entity associated with a guild scheduled event.
	EntityID *snowflake.ID `json:"entity_id"`
	// EntityMetaData is additional metadata for the guild scheduled event.
	EntityMetaData *EntityMetaData `json:"entity_metadata"`
	// Creator is the [User] that created the scheduled event.
	Creator User `json:"creator"`
	// UserCount is the number of users subscribed to the scheduled event.
	UserCount int `json:"user_count"`
	// Image is the cover image hash of the scheduled event.
	Image *string `json:"image"`
	// RecurrenceRule is the definition for how often this event should recur.
	RecurrenceRule *ScheduledEventRecurrenceRule `json:"recurrence_rule"`
}

// CreatedAt returns the creation time of the [GuildScheduledEvent], derived from its ID.
func (e GuildScheduledEvent) CreatedAt() time.Time {
	return e.ID.Time()
}

// CoverURL returns the cover URL if set or nil.
func (e GuildScheduledEvent) CoverURL(opts ...CDNOpt) *string {
	if e.Image == nil {
		return nil
	}
	url := formatAssetURL(GuildScheduledEventCover, opts, e.ID, e.Image)
	return &url
}

// GuildScheduledEventCreate is the data used to create a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#create-guild-scheduled-event
type GuildScheduledEventCreate struct {
	// ChannelID is the id of the [Channel] of the scheduled event.
	ChannelID snowflake.ID `json:"channel_id,omitzero"`
	// EntityMetaData is the entity metadata of the scheduled event.
	EntityMetaData *EntityMetaData `json:"entity_metadata,omitzero"`
	// Name is the name of the scheduled event.
	Name string `json:"name"`
	// PrivacyLevel is the privacy level of the scheduled event.
	PrivacyLevel ScheduledEventPrivacyLevel `json:"privacy_level"`
	// ScheduledStartTime is the time to schedule the scheduled event.
	ScheduledStartTime time.Time `json:"scheduled_start_time"`
	// ScheduledEndTime is the time when the scheduled event is scheduled to end.
	ScheduledEndTime *time.Time `json:"scheduled_end_time,omitzero"`
	// Description is the description of the scheduled event.
	Description string `json:"description,omitzero"`
	// EntityType is the entity type of the scheduled event.
	EntityType ScheduledEventEntityType `json:"entity_type"`
	// Image is the cover image of the scheduled event.
	Image *Icon `json:"image,omitzero"`
	// RecurrenceRule is the definition for how often this event should recur.
	RecurrenceRule *ScheduledEventRecurrenceRule `json:"recurrence_rule,omitzero"`
}

// GuildScheduledEventUpdate is the data used to update a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#modify-guild-scheduled-event
type GuildScheduledEventUpdate struct {
	// ChannelID is the id of the [Channel] of the scheduled event, set to nil if changing the entity type to [ScheduledEventEntityTypeExternal].
	ChannelID *snowflake.ID `json:"channel_id,omitzero"`
	// EntityMetaData is the entity metadata of the scheduled event.
	EntityMetaData *EntityMetaData `json:"entity_metadata,omitzero"`
	// Name is the name of the scheduled event.
	Name string `json:"name,omitzero"`
	// PrivacyLevel is the privacy level of the scheduled event.
	PrivacyLevel *ScheduledEventPrivacyLevel `json:"privacy_level,omitzero"`
	// ScheduledStartTime is the time to schedule the scheduled event.
	ScheduledStartTime *time.Time `json:"scheduled_start_time,omitzero"`
	// ScheduledEndTime is the time when the scheduled event is scheduled to end.
	ScheduledEndTime *time.Time `json:"scheduled_end_time,omitzero"`
	// Description is the description of the scheduled event.
	Description *string `json:"description,omitzero"`
	// EntityType is the entity type of the scheduled event.
	EntityType *ScheduledEventEntityType `json:"entity_type,omitzero"`
	// Status is the status of the scheduled event.
	Status *ScheduledEventStatus `json:"status,omitzero"`
	// Image is the cover image of the scheduled event.
	Image omit.Omit[*Icon] `json:"image,omitzero"`
	// RecurrenceRule is the definition for how often this event should recur.
	RecurrenceRule omit.Omit[*ScheduledEventRecurrenceRule] `json:"recurrence_rule,omitzero"`
}

// GuildScheduledEventUser represents a [User] subscribed to a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-user-object
type GuildScheduledEventUser struct {
	// GuildScheduledEventID is the id of the [GuildScheduledEvent] which the user subscribed to.
	GuildScheduledEventID snowflake.ID `json:"guild_scheduled_event_id"`
	// User is the [User] which subscribed to an event.
	User User `json:"user"`
	// Member is the [Member] data for this user for the guild which this event belongs to, if any.
	Member *Member `json:"member"`
}

// ScheduledEventPrivacyLevel is the privacy level of a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-object-guild-scheduled-event-privacy-level
type ScheduledEventPrivacyLevel int

const (
	_ ScheduledEventPrivacyLevel = iota + 1
	// ScheduledEventPrivacyLevelGuildOnly means the scheduled event is only accessible to guild members.
	ScheduledEventPrivacyLevelGuildOnly
)

// ScheduledEventStatus is the status of a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-object-guild-scheduled-event-status
type ScheduledEventStatus int

const (
	// ScheduledEventStatusScheduled means the scheduled event has not started yet.
	ScheduledEventStatusScheduled ScheduledEventStatus = iota + 1
	// ScheduledEventStatusActive means the scheduled event is currently active.
	ScheduledEventStatusActive
	// ScheduledEventStatusCompleted is a final status; once set it can't be changed.
	ScheduledEventStatusCompleted
	// ScheduledEventStatusCancelled is a final status; once set it can't be changed.
	ScheduledEventStatusCancelled
)

// ScheduledEventEntityType is the entity type of a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-object-guild-scheduled-event-entity-types
type ScheduledEventEntityType int

const (
	// ScheduledEventEntityTypeStageInstance means the scheduled event is hosted in a [GuildStageVoiceChannel].
	ScheduledEventEntityTypeStageInstance ScheduledEventEntityType = iota + 1
	// ScheduledEventEntityTypeVoice means the scheduled event is hosted in a [GuildVoiceChannel].
	ScheduledEventEntityTypeVoice
	// ScheduledEventEntityTypeExternal means the scheduled event is hosted at an external [EntityMetaData.Location].
	ScheduledEventEntityTypeExternal
)

// ScheduledEventRecurrenceRule is the definition for how often a [GuildScheduledEvent] should recur.
// Nil By* fields are not sent, empty ones are sent as empty arrays.
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-recurrence-rule-object
type ScheduledEventRecurrenceRule struct {
	// Start is the starting time of the recurrence interval.
	Start time.Time `json:"start"`
	// End is the ending time of the recurrence interval. It cannot be set by the application.
	End *time.Time `json:"end"`
	// Frequency is how often the event occurs.
	Frequency ScheduledEventRecurrenceRuleFrequency `json:"frequency"`
	// Interval is the spacing between the events, defined by [ScheduledEventRecurrenceRule.Frequency].
	// For example, a Frequency of [ScheduledEventRecurrenceRuleFrequencyWeekly] and an Interval of 2 would be "every-other week".
	Interval int `json:"interval"`
	// ByWeekday is the set of specific days within a week for the event to recur on.
	ByWeekday []ScheduledEventRecurrenceRuleWeekday `json:"by_weekday,omitzero"`
	// ByNWeekday is the list of specific days within a specific week (1-5) to recur on.
	ByNWeekday []ScheduledEventRecurrenceRuleNWeekday `json:"by_n_weekday,omitzero"`
	// ByMonth is the set of specific months to recur on.
	ByMonth []ScheduledEventRecurrenceRuleMonth `json:"by_month,omitzero"`
	// ByMonthDay is the set of specific dates within a month to recur on.
	ByMonthDay []int `json:"by_month_day,omitzero"`
	// ByYearDay is the set of days within a year to recur on (1-364). It cannot be set by the application.
	ByYearDay []int `json:"by_year_day,omitzero"`
	// Count is the total amount of times that the event is allowed to recur before stopping. It cannot be set by the application.
	Count *int `json:"count"`
}

// ScheduledEventRecurrenceRuleFrequency is how often a [GuildScheduledEvent] occurs.
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-recurrence-rule-object-guild-scheduled-event-recurrence-rule-frequency
type ScheduledEventRecurrenceRuleFrequency int

const (
	// ScheduledEventRecurrenceRuleFrequencyYearly means the event recurs yearly.
	ScheduledEventRecurrenceRuleFrequencyYearly ScheduledEventRecurrenceRuleFrequency = iota
	// ScheduledEventRecurrenceRuleFrequencyMonthly means the event recurs monthly.
	ScheduledEventRecurrenceRuleFrequencyMonthly
	// ScheduledEventRecurrenceRuleFrequencyWeekly means the event recurs weekly.
	ScheduledEventRecurrenceRuleFrequencyWeekly
	// ScheduledEventRecurrenceRuleFrequencyDaily means the event recurs daily.
	ScheduledEventRecurrenceRuleFrequencyDaily
)

// ScheduledEventRecurrenceRuleWeekday is a day of the week used in a [ScheduledEventRecurrenceRule].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-recurrence-rule-object-guild-scheduled-event-recurrence-rule-weekday
type ScheduledEventRecurrenceRuleWeekday int

const (
	// ScheduledEventRecurrenceRuleWeekdayMonday is Monday.
	ScheduledEventRecurrenceRuleWeekdayMonday ScheduledEventRecurrenceRuleWeekday = iota
	// ScheduledEventRecurrenceRuleWeekdayTuesday is Tuesday.
	ScheduledEventRecurrenceRuleWeekdayTuesday
	// ScheduledEventRecurrenceRuleWeekdayWednesday is Wednesday.
	ScheduledEventRecurrenceRuleWeekdayWednesday
	// ScheduledEventRecurrenceRuleWeekdayThursday is Thursday.
	ScheduledEventRecurrenceRuleWeekdayThursday
	// ScheduledEventRecurrenceRuleWeekdayFriday is Friday.
	ScheduledEventRecurrenceRuleWeekdayFriday
	// ScheduledEventRecurrenceRuleWeekdaySaturday is Saturday.
	ScheduledEventRecurrenceRuleWeekdaySaturday
	// ScheduledEventRecurrenceRuleWeekdaySunday is Sunday.
	ScheduledEventRecurrenceRuleWeekdaySunday
)

// ScheduledEventRecurrenceRuleNWeekday is a specific day within a specific week used in a [ScheduledEventRecurrenceRule].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-recurrence-rule-object-guild-scheduled-event-recurrence-rule-nweekday-structure
type ScheduledEventRecurrenceRuleNWeekday struct {
	// N is the week to reoccur on (1-5).
	N int `json:"n"`
	// Day is the day within the week to reoccur on.
	Day ScheduledEventRecurrenceRuleWeekday `json:"day"`
}

// ScheduledEventRecurrenceRuleMonth is a month used in a [ScheduledEventRecurrenceRule].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-recurrence-rule-object-guild-scheduled-event-recurrence-rule-month
type ScheduledEventRecurrenceRuleMonth int

const (
	// ScheduledEventRecurrenceRuleMonthJanuary is January.
	ScheduledEventRecurrenceRuleMonthJanuary ScheduledEventRecurrenceRuleMonth = iota + 1
	// ScheduledEventRecurrenceRuleMonthFebruary is February.
	ScheduledEventRecurrenceRuleMonthFebruary
	// ScheduledEventRecurrenceRuleMonthMarch is March.
	ScheduledEventRecurrenceRuleMonthMarch
	// ScheduledEventRecurrenceRuleMonthApril is April.
	ScheduledEventRecurrenceRuleMonthApril
	// ScheduledEventRecurrenceRuleMonthMay is May.
	ScheduledEventRecurrenceRuleMonthMay
	// ScheduledEventRecurrenceRuleMonthJune is June.
	ScheduledEventRecurrenceRuleMonthJune
	// ScheduledEventRecurrenceRuleMonthJuly is July.
	ScheduledEventRecurrenceRuleMonthJuly
	// ScheduledEventRecurrenceRuleMonthAugust is August.
	ScheduledEventRecurrenceRuleMonthAugust
	// ScheduledEventRecurrenceRuleMonthSeptember is September.
	ScheduledEventRecurrenceRuleMonthSeptember
	// ScheduledEventRecurrenceRuleMonthOctober is October.
	ScheduledEventRecurrenceRuleMonthOctober
	// ScheduledEventRecurrenceRuleMonthNovember is November.
	ScheduledEventRecurrenceRuleMonthNovember
	// ScheduledEventRecurrenceRuleMonthDecember is December.
	ScheduledEventRecurrenceRuleMonthDecember
)

// EntityMetaData is additional metadata for a [GuildScheduledEvent].
//
// See: https://discord.com/developers/docs/resources/guild-scheduled-event#guild-scheduled-event-object-guild-scheduled-event-entity-metadata
type EntityMetaData struct {
	// Location is the location of the event (1-100 characters). It is required for events with [ScheduledEventEntityTypeExternal].
	Location string `json:"location"`
}
