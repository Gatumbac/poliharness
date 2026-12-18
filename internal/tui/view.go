package tui

import (
	tea "charm.land/bubbletea/v2"
	"strings"
)

func (m model) View() tea.View {
	if m.exiting || m.width < 3 || m.height < 1 {
		return tea.NewView("")
	}
	l := fit(m.width, m.height)
	if m.height < 2 || m.width < 12 {
		if m.width < 10 {
			return tea.NewView("Esc")
		}
		return tea.NewView("Esc  Salir")
	}
	indent := strings.Repeat(" ", l.margin)
	lines := []string{}
	if l.artwork {
		logo := m.logo
		if logo == "" {
			logo = mark
		}
		lines = append(lines, strings.Split(logo, "\n")...)
		if l.spacious {
			lines = append(lines, "")
		}
	}
	title := "PoliHarness"
	if m.width >= 40 && m.height >= 5 {
		title = m.title(l.width)
	}
	lines = append(lines, title)
	if l.artwork {
		lines = append(lines, headline)
	}
	if m.height >= 5 {
		lines = append(lines, "")
	}
	if l.artwork && l.spacious {
		lines = append(lines, "")
	}
	hint := "Ctrl+C  Salir"
	if m.width < 40 {
		hint = "Esc  Salir"
	}
	lines = append(lines, hint)
	for i, s := range lines {
		if s != "" {
			lines[i] = indent + s
		}
	}
	return tea.NewView(strings.Join(lines, "\n"))
}
