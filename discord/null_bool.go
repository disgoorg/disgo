package discord

import "github.com/disgoorg/json/v2"

// nullBool is a bool which Discord sends as null if it is true and omits if it is false.
// Use it with omitzero, so false is omitted.
type nullBool bool

func (b nullBool) MarshalJSON() ([]byte, error) {
	return []byte("null"), nil
}

func (b *nullBool) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*b = true
		return nil
	}
	return json.Unmarshal(data, (*bool)(b))
}
