package discord

import "testing"

func TestComponentIter(t *testing.T) {
	components := []LayoutComponent{
		NewActionRow(
			NewPrimaryButton("button1", "button1").WithID(2),
			NewSecondaryButton("button2", "button2").WithID(3),
		).WithID(1),
		NewSmallSeparator().WithID(4),
		NewActionRow(
			NewStringSelectMenu("select1", "select1",
				NewStringSelectMenuOption("option1", "option1"),
				NewStringSelectMenuOption("option2", "option21"),
			).WithID(6),
		).WithID(5),
		NewSection(
			NewTextDisplay("text1").WithID(8),
			NewTextDisplay("text2").WithID(9),
		).WithID(7),
		NewContainer(
			NewActionRow(
				NewPrimaryButton("button2", "button2").WithID(12),
			).WithID(11),
			NewSection(
				NewTextDisplay("text3").WithID(14),
				NewTextDisplayf("text%d", 4).WithID(15),
			).WithID(13),
		).WithID(10),
		NewLabel("label1", NewStringSelectMenu("select2", "select2",
			NewStringSelectMenuOption("option1", "option1"),
			NewStringSelectMenuOption("option2", "option2"),
		).WithID(17),
		).WithID(16),
		NewCollapsible(
			NewCollapsibleItem("item1",
				TextDisplayComponent{ID: 19, Content: "text4"},
				NewActionRow(
					NewPrimaryButton("button3", "button3").WithID(21),
				).WithID(20),
			),
			NewCollapsibleItem("item2",
				TextDisplayComponent{ID: 22, Content: "text5"},
			),
		).WithID(18),
		NewContainer(
			NewCollapsible(
				NewCollapsibleItem("item3",
					TextDisplayComponent{ID: 25, Content: "text6"},
				),
			).WithID(24),
		).WithID(23),
		NewLabel("label2", NewColorPicker("color1").WithID(27)).WithID(26),
		NewActionRow(
			NewOverflowMenu(
				NewOverflowMenuGroup(
					NewDefaultMenuActionItem("item1", "/item1").WithID(30),
					NewDangerMenuActionItem("item2", "/item2").WithID(31),
				),
			).WithID(29),
		).WithID(28),
	}

	var i int
	for c := range componentIter(components) {
		i++
		if c.GetID() != i {
			t.Errorf("expected component with ID %d, got %d", i, c.GetID())
		}
	}
	if i != 31 {
		t.Errorf("expected 31 components, got %d", i)
	}
}
