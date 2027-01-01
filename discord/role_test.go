package discord

import (
	"testing"

	"github.com/disgoorg/json/v2"
)

func TestRoleTag_UnmarshalJSON(t *testing.T) {
	for data, want := range map[string]RoleTag{
		`{}`:                              {},
		`{"premium_subscriber":null}`:     {PremiumSubscriber: true},
		`{"available_for_purchase":null}`: {AvailableForPurchase: true},
		`{"guild_connections":null}`:      {GuildConnections: true},
		`{"premium_subscriber":true,"guild_connections":false}`: {PremiumSubscriber: true},
	} {
		var got RoleTag
		if err := json.Unmarshal([]byte(data), &got); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", data, got, want)
		}
	}
}
