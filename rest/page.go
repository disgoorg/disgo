package rest

import (
	"errors"
	"time"

	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgo/discord"
)

// ErrNoMorePages is set as the Err of a [Page] when a request returned no more items.
var ErrNoMorePages = errors.New("no more pages")

// Page is a generic paginator over snowflake ID based endpoints.
// Call [Page.Next] or [Page.Previous] to fetch a page, the fetched items are stored in [Page.Items].
type Page[T any] struct {
	getItemsFunc func(before snowflake.ID, after snowflake.ID) ([]T, error)
	getIDFunc    func(t T) snowflake.ID

	// Items are the items of the current page.
	Items []T
	// Err is the error which occurred while fetching the last page, or [ErrNoMorePages] when there are no more items.
	Err error

	// ID is the snowflake ID used as the before or after param for the next request.
	ID snowflake.ID
}

// Next fetches the items after ID and returns whether it was successful.
// If the current page has items, ID is set to the ID of the first item before fetching.
func (p *Page[T]) Next() bool {
	if p.Err != nil {
		return false
	}

	if len(p.Items) > 0 {
		p.ID = p.getIDFunc(p.Items[0])
	}

	p.Items, p.Err = p.getItemsFunc(0, p.ID)
	if p.Err == nil && len(p.Items) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// Previous fetches the items before ID and returns whether it was successful.
// If the current page has items, ID is set to the ID of the last item before fetching.
func (p *Page[T]) Previous() bool {
	if p.Err != nil {
		return false
	}

	if len(p.Items) > 0 {
		p.ID = p.getIDFunc(p.Items[len(p.Items)-1])
	}

	p.Items, p.Err = p.getItemsFunc(p.ID, 0)
	if p.Err == nil && len(p.Items) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// AuditLogPage is a paginator over the [discord.AuditLogEntry] entries of a guild.
// Call [AuditLogPage.Next] or [AuditLogPage.Previous] to fetch a page, the fetched audit log is stored in the embedded [discord.AuditLog].
type AuditLogPage struct {
	getItems func(before snowflake.ID, after snowflake.ID) (discord.AuditLog, error)

	discord.AuditLog
	// Err is the error which occurred while fetching the last page, or [ErrNoMorePages] when there are no more items.
	Err error

	// ID is the snowflake ID used as the before or after param for the next request.
	ID snowflake.ID
}

// Next fetches the audit log entries after ID and returns whether it was successful.
// If the current page has entries, ID is set to the ID of the first entry before fetching.
func (p *AuditLogPage) Next() bool {
	if p.Err != nil {
		return false
	}

	if len(p.AuditLogEntries) > 0 {
		p.ID = p.AuditLogEntries[0].ID
	}

	p.AuditLog, p.Err = p.getItems(0, p.ID)
	if p.Err == nil && len(p.AuditLogEntries) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// Previous fetches the audit log entries before ID and returns whether it was successful.
// If the current page has entries, ID is set to the ID of the last entry before fetching.
func (p *AuditLogPage) Previous() bool {
	if p.Err != nil {
		return false
	}

	if len(p.AuditLogEntries) > 0 {
		p.ID = p.AuditLogEntries[len(p.AuditLogEntries)-1].ID
	}

	p.AuditLog, p.Err = p.getItems(p.ID, 0)
	if p.Err == nil && len(p.AuditLogEntries) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// ThreadMemberPage is a paginator over the [discord.ThreadMember] objects of a thread.
// Call [ThreadMemberPage.Next] to fetch a page, the fetched thread members are stored in [ThreadMemberPage.Items].
type ThreadMemberPage struct {
	getItems func(after snowflake.ID) ([]discord.ThreadMember, error)

	// Items are the items of the current page.
	Items []discord.ThreadMember
	// Err is the error which occurred while fetching the last page, or [ErrNoMorePages] when there are no more items.
	Err error

	// ID is the snowflake ID used as the before or after param for the next request.
	ID snowflake.ID
}

// Next fetches the thread members after ID and returns whether it was successful.
// If the current page has items, ID is set to the user ID of the first thread member before fetching.
func (p *ThreadMemberPage) Next() bool {
	if p.Err != nil {
		return false
	}

	if len(p.Items) > 0 {
		p.ID = p.Items[len(p.Items)-1].UserID
	}

	p.Items, p.Err = p.getItems(p.ID)
	if p.Err == nil && len(p.Items) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// PollAnswerVotesPage is a paginator over the [discord.User] objects which voted for a [discord.PollAnswer].
// Call [PollAnswerVotesPage.Next] to fetch a page, the fetched users are stored in [PollAnswerVotesPage.Items].
type PollAnswerVotesPage struct {
	getItems func(after snowflake.ID) ([]discord.User, error)

	// Items are the items of the current page.
	Items []discord.User
	// Err is the error which occurred while fetching the last page, or [ErrNoMorePages] when there are no more items.
	Err error

	// ID is the snowflake ID used as the before or after param for the next request.
	ID snowflake.ID
}

// Next fetches the users after ID and returns whether it was successful.
// If the current page has items, ID is set to the ID of the first user before fetching.
func (p *PollAnswerVotesPage) Next() bool {
	if p.Err != nil {
		return false
	}

	if len(p.Items) > 0 {
		p.ID = p.Items[len(p.Items)-1].ID
	}

	p.Items, p.Err = p.getItems(p.ID)
	if p.Err == nil && len(p.Items) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}

// ChannelPinsPage is a paginator over the [discord.MessagePin] objects of a channel.
// Call [ChannelPinsPage.Previous] to fetch a page, the fetched pins are stored in [ChannelPinsPage.Items].
type ChannelPinsPage struct {
	getItems func(before time.Time) ([]discord.MessagePin, error)

	// Items are the items of the current page.
	Items []discord.MessagePin
	// Err is the error which occurred while fetching the last page, or [ErrNoMorePages] when there are no more items.
	Err error

	// Time is the timestamp used as the before param for the next request.
	Time time.Time
}

// Previous fetches the pins pinned before Time and returns whether it was successful.
// If the current page has items, Time is set to the [discord.MessagePin.PinnedAt] of the last pin before fetching.
func (p *ChannelPinsPage) Previous() bool {
	if p.Err != nil {
		return false
	}

	if len(p.Items) > 0 {
		p.Time = p.Items[len(p.Items)-1].PinnedAt
	}

	p.Items, p.Err = p.getItems(p.Time)
	if p.Err == nil && len(p.Items) == 0 {
		p.Err = ErrNoMorePages
	}
	return p.Err == nil
}
