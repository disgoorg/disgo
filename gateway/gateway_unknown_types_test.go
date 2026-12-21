package gateway

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/internal/jsonhelper"
)

// A dispatch that fails to decode makes the gateway reconnect and replay it, so
// a channel type added by Discord must not fail the event.
func TestUnmarshalEventData_UnknownChannelType(t *testing.T) {
	channel := `{"id":"2","type":99,"guild_id":"1","name":"new-kind"}`

	tests := []struct {
		eventType EventType
		data      string
	}{
		{EventTypeGuildCreate, `{"id":"1","channels":[{"id":"3","type":0,"name":"general"},` + channel + `]}`},
		{EventTypeChannelCreate, channel},
		{EventTypeChannelUpdate, channel},
		{EventTypeChannelDelete, channel},
	}
	for _, tt := range tests {
		t.Run(string(tt.eventType), func(t *testing.T) {
			e, err := unmarshalEventData(tt.eventType, jsonhelper.DecodeBytes([]byte(tt.data)))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			var ch discord.GuildChannel
			switch e := e.(type) {
			case EventGuildCreate:
				if _, ok := e.Channels[0].(discord.GuildTextChannel); !ok {
					t.Errorf("expected GuildTextChannel, got %T", e.Channels[0])
				}
				ch = e.Channels[1]
			case EventChannelCreate:
				ch = e.GuildChannel
			case EventChannelUpdate:
				ch = e.GuildChannel
			case EventChannelDelete:
				ch = e.GuildChannel
			default:
				t.Fatalf("unexpected event %T", e)
			}
			if _, ok := ch.(discord.UnknownChannel); !ok {
				t.Errorf("expected UnknownChannel, got %T", ch)
			}
		})
	}
}

func TestUnknownRawMessageTypesMarshal(t *testing.T) {
	payload := jsontext.Value(`{"guild_id":"1","self_mute":false}`)

	tests := []struct {
		name  string
		value any
	}{
		{name: "message data", value: MessageDataUnknown(payload)},
		{name: "event", value: EventUnknown(payload)},
		{name: "rate limit metadata", value: RateLimitedMetadataUnknown(payload)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(payload) {
				t.Fatalf("marshal = %s, want %s", got, payload)
			}
		})
	}

	event, err := unmarshalEventData(EventTypeRateLimited, jsonhelper.DecodeBytes([]byte(`{"opcode":99,"retry_after":1.5,"meta":{"future":true}}`)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte(`"meta":{"future":true}`)) {
		t.Fatalf("rate limited event = %s", got)
	}
}
