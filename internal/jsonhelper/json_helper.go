// Package jsonhelper provides helpers on top of encoding/json/v2.
package jsonhelper

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"sync"
)

// MarshalMerged marshals each value as a JSON object and writes the fields of all of them to enc as one JSON object.
// If several values have a field with the same name, the field of the last one wins. Values marshaling to null are skipped.
func MarshalMerged(enc *jsontext.Encoder, values ...any) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	seen := make(map[string]struct{})
	// Walk backwards so the first occurrence of a name is the one that wins.
	for i := len(values) - 1; i >= 0; i-- {
		data, err := json.Marshal(values[i], enc.Options())
		if err != nil {
			return err
		}
		if err = writeFields(enc, data, seen); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

func writeFields(enc *jsontext.Encoder, data jsontext.Value, seen map[string]struct{}) error {
	dec := jsontext.NewDecoder(bytes.NewReader(data))
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	switch tok.Kind() {
	case 'n':
		return nil
	case '{':
	default:
		return fmt.Errorf("cannot merge JSON %s into a JSON object", tok.Kind())
	}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		// tok is only valid until the next read from dec.
		name := tok.String()
		value, err := dec.ReadValue()
		if err != nil {
			return err
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		if err = enc.WriteToken(jsontext.String(name)); err != nil {
			return err
		}
		if err = enc.WriteValue(value); err != nil {
			return err
		}
	}
	return nil
}

// WriteRaw writes the raw JSON value v to enc, or null if v is empty.
func WriteRaw(enc *jsontext.Encoder, v jsontext.Value) error {
	if len(v) == 0 {
		return enc.WriteToken(jsontext.Null)
	}
	return enc.WriteValue(v)
}

// ReadRaw reads the next JSON value from dec and returns a copy of it.
func ReadRaw(dec *jsontext.Decoder) (jsontext.Value, error) {
	v, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	return v.Clone(), nil
}

// UnquoteNumber returns the JSON number literal of v, which may be a plain JSON number or one quoted in a JSON string.
// It returns "" for null.
func UnquoteNumber(v jsontext.Value) (string, error) {
	switch v.Kind() {
	case 'n':
		return "", nil
	case '0':
		return string(v), nil
	case '"':
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return "", err
		}
		return s, nil
	default:
		return "", fmt.Errorf("cannot use JSON %s as number", v.Kind())
	}
}

type fieldDecoder struct {
	reader  bytes.Buffer
	decoder jsontext.Decoder
}

var fieldDecoders = sync.Pool{New: func() any { return new(fieldDecoder) }}

// UnmarshalField unmarshals the value of the top-level field name of the JSON object data into v.
// It stops at that field and skips the fields before it without decoding them.
// v is left untouched if data is null or has no such field.
func UnmarshalField(data []byte, name string, v any) error {
	_, err := unmarshalField(data, name, v)
	return err
}

// PeekField unmarshals the field name of the JSON object which is next in dec into v, like [UnmarshalField].
// The object must be decoded from the returned decoder afterwards, which is usually dec itself.
// This avoids reading the object twice, unless dec has not buffered enough of it yet.
func PeekField(dec *jsontext.Decoder, name string, v any) (*jsontext.Decoder, error) {
	dec.PeekKind() // makes sure something is buffered
	data := bytes.TrimLeft(dec.UnreadBuffer(), " \t\r\n,:")
	if complete, err := unmarshalField(data, name, v); complete && err == nil {
		return dec, nil
	}

	data, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	if err = UnmarshalField(data, name, v); err != nil {
		return nil, err
	}
	return jsontext.NewDecoder(bytes.NewBuffer(data), dec.Options()), nil
}

// unmarshalField implements [UnmarshalField]. It reports whether data continues after the last value it read,
// as a number at the very end may be cut off.
func unmarshalField(data []byte, name string, v any) (bool, error) {
	md := fieldDecoders.Get().(*fieldDecoder)
	defer func() {
		md.reader = bytes.Buffer{}
		md.decoder.Reset(&md.reader)
		fieldDecoders.Put(md)
	}()
	md.reader = *bytes.NewBuffer(data) // the decoder reads from a bytes.Buffer without copying it
	md.decoder.Reset(&md.reader)
	dec := &md.decoder

	tok, err := dec.ReadToken()
	if err != nil {
		return false, err
	}
	switch tok.Kind() {
	case 'n':
		return true, nil
	case '{':
	default:
		return false, fmt.Errorf("cannot read JSON %s as a JSON object", tok.Kind())
	}
	for dec.PeekKind() != '}' {
		if tok, err = dec.ReadToken(); err != nil {
			return false, err
		}
		if tok.String() == name {
			err = json.UnmarshalDecode(dec, v)
			return len(dec.UnreadBuffer()) > 0, err
		}
		if err = dec.SkipValue(); err != nil {
			return false, err
		}
	}
	return true, nil
}
