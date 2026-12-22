package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type shortcut struct{ key, action string }

func (t theme) emphasis(s string) string {
	if !t.colored() {
		return s
	}
	return lipgloss.NewStyle().Bold(true).Render(s)
}

// Keep the footer on one row. Drop descriptions before dropping whole keys.
func (t theme) hints(width int, items ...shortcut) string {
	var full, keys []string
	for _, item := range items {
		key := t.emphasis(item.key)
		keys = append(keys, key)
		label := key
		if item.action != "" {
			action := item.action
			if t.colored() {
				action = t.paint(lipgloss.Color(t.colors.secondary), action)
			}
			label += " " + action
		}
		full = append(full, label)
	}
	if line := strings.Join(full, "    "); ansi.StringWidth(line) <= width {
		return line
	}
	for len(keys) > 0 {
		if line := strings.Join(keys, "  "); ansi.StringWidth(line) <= width {
			return line
		}
		keys = keys[:len(keys)-1]
	}
	return ""
}

func (t theme) cancelHint(width int) string {
	return t.hints(width, shortcut{"Esc", "para cancelar"})
}
