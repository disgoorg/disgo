package discord

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"time"
)

// NewPollCreate returns a new [PollCreate] with the given question and answers.
func NewPollCreate(question string, answers ...PollMedia) PollCreate {
	return PollCreate{
		Question: PollMedia{
			Text: &question,
		},
		Answers: answers,
	}
}

// Poll is a poll attached to a [Message].
//
// See: https://discord.com/developers/docs/resources/poll#poll-object
type Poll struct {
	// Question is the question ([PollMedia]) of the poll. Only text is supported.
	Question PollMedia `json:"question"`
	// Answers are each of the answers ([PollAnswer]) available in the poll.
	Answers []PollAnswer `json:"answers"`
	// Expiry is the time when the poll ends.
	Expiry *time.Time `json:"expiry"`
	// AllowMultiselect is whether a user can select multiple answers.
	AllowMultiselect bool `json:"allow_multiselect"`
	// LayoutType is the [PollLayoutType] of the poll.
	LayoutType PollLayoutType `json:"layout_type"`
	// Results are the results ([PollResults]) of the poll.
	// They may be not present in certain responses, which should be treated as "unknown results", as opposed to "no results".
	Results *PollResults `json:"results"`
}

// PollCreate is the request object used when creating a poll across the different endpoints.
// The main difference to [Poll] is that the request has a duration which eventually becomes the expiry.
//
// See: https://discord.com/developers/docs/resources/poll#poll-create-request-object
type PollCreate struct {
	// Question is the question ([PollMedia]) of the poll. Only text is supported.
	Question PollMedia `json:"question"`
	// Answers are each of the answers available in the poll, up to 10.
	// They are marshalled as [PollAnswer] values by disgo.
	Answers []PollMedia `json:"-"`
	// Duration is the number of hours the poll should be open for, up to 32 days. Defaults to 24.
	Duration int `json:"duration"`
	// AllowMultiselect is whether a user can select multiple answers. Defaults to false.
	AllowMultiselect bool `json:"allow_multiselect"`
	// LayoutType is the layout type of the poll. Defaults to [PollLayoutTypeDefault].
	LayoutType PollLayoutType `json:"layout_type,omitzero"`
}

// MarshalJSONTo marshals the [PollCreate], wrapping each answer in a [PollAnswer].
func (p PollCreate) MarshalJSONTo(enc *jsontext.Encoder) error {
	type pollCreate PollCreate

	answers := make([]PollAnswer, 0, len(p.Answers))
	for _, answer := range p.Answers {
		answers = append(answers, PollAnswer{
			PollMedia: answer,
		})
	}
	return json.MarshalEncode(enc, struct {
		Answers []PollAnswer `json:"answers"`
		pollCreate
	}{
		Answers:    answers,
		pollCreate: pollCreate(p),
	})
}

// WithQuestion sets the question of the [Poll].
func (p PollCreate) WithQuestion(text string) PollCreate {
	p.Question = PollMedia{
		Text: &text,
	}
	return p
}

// WithAnswers sets the answers of the [Poll].
func (p PollCreate) WithAnswers(answers ...PollMedia) PollCreate {
	p.Answers = answers
	return p
}

// AddAnswer adds an answer to the [Poll].
func (p PollCreate) AddAnswer(text string, emoji *PartialEmoji) PollCreate {
	p.Answers = append(p.Answers, PollMedia{
		Text:  &text,
		Emoji: emoji,
	})
	return p
}

// RemoveAnswer removes an answer from the [Poll].
func (p PollCreate) RemoveAnswer(i int) PollCreate {
	if len(p.Answers) > i {
		p.Answers = slices.Delete(slices.Clone(p.Answers), i, i+1)
	}
	return p
}

// ClearAnswers removes all answers of the [Poll].
func (p PollCreate) ClearAnswers() PollCreate {
	p.Answers = []PollMedia{}
	return p
}

// WithDuration sets the duration of the [Poll] (in hours).
func (p PollCreate) WithDuration(duration int) PollCreate {
	p.Duration = duration
	return p
}

// WithAllowMultiselect sets whether users will be able to vote for more than one answer of the [Poll].
func (p PollCreate) WithAllowMultiselect(multiselect bool) PollCreate {
	p.AllowMultiselect = multiselect
	return p
}

// WithLayoutType sets the layout of the [Poll].
func (p PollCreate) WithLayoutType(layout PollLayoutType) PollCreate {
	p.LayoutType = layout
	return p
}

// PollMedia is a common object that backs both the question and answers of a [Poll].
// For now, the question only supports text, while answers can have an optional emoji.
//
// See: https://discord.com/developers/docs/resources/poll#poll-media-object
type PollMedia struct {
	// Text is the text of the field.
	// The maximum length is 300 for the question, and 55 for any answer.
	Text *string `json:"text"`
	// Emoji is the emoji ([PartialEmoji]) of the field.
	// When creating a poll answer with an emoji, one only needs to send either the id (custom emoji) or name (default emoji) as the only field.
	Emoji *PartialEmoji `json:"emoji,omitzero"`
}

// PollAnswer is an answer of a [Poll].
//
// See: https://discord.com/developers/docs/resources/poll#poll-answer-object
type PollAnswer struct {
	// AnswerID is the id of the answer. It is only sent as part of responses from Discord's API/Gateway.
	AnswerID *int `json:"answer_id,omitzero"`
	// PollMedia is the data of the answer.
	PollMedia PollMedia `json:"poll_media"`
}

// PollResults contains the number of votes for each answer of a [Poll].
//
// See: https://discord.com/developers/docs/resources/poll#poll-results-object
type PollResults struct {
	// IsFinalized is whether the votes have been precisely counted.
	IsFinalized bool `json:"is_finalized"`
	// AnswerCounts are the counts ([PollAnswerCount]) for each answer.
	// If it does not contain an entry for a particular answer, then there are no votes for that answer.
	AnswerCounts []PollAnswerCount `json:"answer_counts"`
}

// PollAnswerCount is the vote count of a single [PollAnswer].
//
// See: https://discord.com/developers/docs/resources/poll#poll-results-object-poll-answer-count-object-structure
type PollAnswerCount struct {
	// ID is the [PollAnswer.AnswerID].
	ID int `json:"id"`
	// Count is the number of votes for this answer.
	Count int `json:"count"`
	// MeVoted is whether the current user voted for this answer.
	MeVoted bool `json:"me_voted"`
}

// PollLayoutType is the layout type of a [Poll].
//
// See: https://discord.com/developers/docs/resources/poll#layout-type
type PollLayoutType int

const (
	// PollLayoutTypeDefault is the default layout type.
	PollLayoutTypeDefault PollLayoutType = iota + 1
)
