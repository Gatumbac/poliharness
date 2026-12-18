package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"testing"
)

func TestFocus(t *testing.T) {
	enabled := []bool{true, false, true}
	for _, msg := range []tea.KeyPressMsg{{Code: tea.KeyTab}, {Code: tea.KeyDown}, {Code: tea.KeyUp}, {Code: tea.KeyTab, Mod: tea.ModShift}} {
		if moveFocus(0, enabled, msg) != 2 || moveFocus(2, enabled, msg) != 0 || moveFocus(0, []bool{false}, msg) != -1 {
			t.Fatal(msg)
		}
	}
	if !key.Matches(tea.KeyPressMsg{Code: tea.KeyEnter}, confirm) || (theme{}).option("Item", true) != "› Item" {
		t.Fatal("missing keyboard affordance")
	}
}
