package discord

import (
	"testing"

	"github.com/disgoorg/json/v2"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
)

func TestMessageReference_MarshalFailIfNotExists(t *testing.T) {
	messageID := snowflake.ID(1)
	tests := []struct {
		name            string
		failIfNotExists *bool
		want            string
	}{
		{"unset", nil, `{"message_id":"1"}`},
		{"false", omit.Ptr(false), `{"message_id":"1","fail_if_not_exists":false}`},
		{"true", omit.Ptr(true), `{"message_id":"1","fail_if_not_exists":true}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(MessageReference{MessageID: &messageID, FailIfNotExists: tt.failIfNotExists})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
