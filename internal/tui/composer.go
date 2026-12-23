package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) composer(width int) []string {
	return m.composeRows(width, len(m.statusBar(width)))
}
func (m model) composeRows(width, reserved int) []string {
	c, t := m.chat, m.theme
	framed := m.width >= 40 && m.contentHeight() >= 12
	inner := width - 2
	rows := m.contentHeight() - m.folderHeight() - 3 - m.bottomMargin() - reserved
	if framed {
		inner -= 4
		rows -= 2
	}
	inner = max(1, inner)
	rows = min(6, max(1, rows))
	before := c.draft[:c.cursor] + "▏"
	var lines []string
	if c.draft == "" {
		hint := "Escribe un mensaje…"
		if c.manual {
			hint = "Escribe las instrucciones o pulsa Enter"
			if c.intent != "" {
				hint = "Escribe los requisitos"
			}
		}
		if len(hint) > inner-1 {
			hint = ansi.Truncate(hint, inner-1, "…")
		}
		lines = []string{before + t.paint(lipgloss.Color(t.colors.secondary), hint)}
	} else {
		lines = strings.Split(ansi.Hardwrap(before+c.draft[c.cursor:], inner, true), "\n")
	}

	if len(lines) > rows {
		cursor := strings.Count(ansi.Hardwrap(before, inner, true), "\n")
		start := min(max(0, cursor-rows+1), len(lines)-rows)
		lines = lines[start : start+rows]
	}
	return t.field(lines, width, framed)
}
