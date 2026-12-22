package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) composer(width int) []string {
	c, t := m.chat, m.theme
	framed := m.width >= 40 && m.height >= 12
	inner := width - 2
	rows := m.height - 4 - m.bottomMargin()
	if framed {
		inner -= 4
		rows -= 2
	}
	inner = max(1, inner)
	rows = min(6, max(1, rows))
	before := c.draft[:c.cursor] + "▏"
	var lines []string
	if c.draft == "" {
		hint := "Pregúntale a Poli"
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
	accent := func(s string) string { return t.paint(lipgloss.Color(t.colors.cyan), s) }
	out := make([]string, 0, len(lines)+2)
	var edge, side string
	if framed {
		edge = strings.Repeat("─", width-2)
		side = accent("│")
		out = append(out, accent("╭"+edge+"╮"))
	}
	for i, line := range lines {
		prefix := "  "
		if i == 0 {
			prefix = accent("❯") + " "
		}
		if framed {
			line = side + " " + prefix + line + strings.Repeat(" ", max(0, inner-ansi.StringWidth(line))) + " " + side
		} else {
			line = prefix + line
		}
		out = append(out, line)
	}
	if framed {
		out = append(out, accent("╰"+edge+"╯"))
	}
	return out
}
