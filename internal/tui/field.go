package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (t theme) field(lines []string, width int, framed bool) []string {
	inner := width - 6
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

func (m model) inputRows() []string {
	if m.busy || (!m.secretScreen() && m.screen != catalog) {
		return nil
	}
	w := fit(m.width, m.height).width
	if w < 6 {
		return nil
	}
	framed := w >= 36 && m.height >= 12
	if m.screen == catalog {
		framed = w >= 36 && m.height >= 16
	}
	inner := w - 2
	if framed {
		inner -= 4
	}
	if m.secretScreen() && m.secret.invalid {
		return []string{m.theme.tint(m.theme.colors.failure, "Entrada inválida. Pulsa Esc.")}
	}
	value := m.filter
	if m.secretScreen() {
		value = m.secret.mask()
	}
	line := ansi.TruncateLeft(value, max(0, ansi.StringWidth(value)-inner+1), "") + "▏"
	if m.screen == catalog && value == "" {
		line = "▏" + m.theme.tint(m.theme.colors.secondary, ansi.Truncate("Buscar modelo", inner-1, "…"))
	}
	return m.theme.field([]string{line}, w, framed)
}
