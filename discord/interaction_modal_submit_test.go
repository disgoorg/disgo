package discord

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestModalSubmitInteractionDataGroups(t *testing.T) {
	var data ModalSubmitInteractionData
	if err := json.Unmarshal([]byte(`{
		"custom_id": "modal",
		"components": [
			{"type": 18, "id": 1, "component": {"type": 21, "id": 2, "custom_id": "class", "value": "mage"}},
			{"type": 18, "id": 3, "component": {"type": 21, "id": 4, "custom_id": "unselected", "value": null}},
			{"type": 18, "id": 5, "component": {"type": 22, "id": 6, "custom_id": "roles", "values": ["tank", "healer"]}}
		]
	}`), &data); err != nil {
		t.Fatalf("failed to unmarshal modal submit data: %v", err)
	}

	if value, ok := data.OptRadioGroupValue("class"); !ok || value != "mage" {
		t.Errorf("expected radio group value mage, got %q (found: %t)", value, ok)
	}
	if _, ok := data.RadioGroup("unselected"); !ok {
		t.Error("expected unselected radio group to be found")
	}
	if value, ok := data.OptRadioGroupValue("unselected"); ok {
		t.Errorf("expected no value for unselected radio group, got %q", value)
	}
	if _, ok := data.OptRadioGroupValue("roles"); ok {
		t.Error("expected no radio group value for a checkbox group")
	}

	if values, ok := data.OptCheckboxGroupValues("roles"); !ok || !slices.Equal(values, []string{"tank", "healer"}) {
		t.Errorf("expected checkbox group values [tank healer], got %v (found: %t)", values, ok)
	}
	if _, ok := data.OptCheckboxGroupValues("missing"); ok {
		t.Error("expected no values for a missing checkbox group")
	}
}
