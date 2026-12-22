package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	nextFocus = key.NewBinding(key.WithKeys("down", "tab"))
	prevFocus = key.NewBinding(key.WithKeys("up", "shift+tab"))
	confirm   = key.NewBinding(key.WithKeys("enter"))
	back      = key.NewBinding(key.WithKeys("esc"))
	exit      = key.NewBinding(key.WithKeys("ctrl+c", "ctrl+d"))
)

func moveFocus(current int, enabled []bool, msg tea.KeyPressMsg) int {
	step := 1
	if key.Matches(msg, prevFocus) {
		step = -1
	} else if !key.Matches(msg, nextFocus) {
		return current
	}
	if current < 0 || current >= len(enabled) {
		if step < 0 {
			current = 0
		} else {
			current = -1
		}
	}
	for range enabled {
		current = (current + step + len(enabled)) % len(enabled)
		if enabled[current] {
			return current
		}
	}
	return -1
}
func (t theme) option(label string, selected bool) string {
	if !selected {
		return "  " + label
	}
	marker := "›"
	if t.colored() {
		marker = t.paint(lipgloss.Color(t.colors.blue), marker)
	}
	return marker + " " + t.emphasis(label)
}
