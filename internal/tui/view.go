package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) bottomMargin() int {
	if m.height >= 12 {
		return 1
	}
	return 0
}
func (m model) pageSize() int {
	if m.onPanel() {
		space := max(1, m.height-2-m.bottomMargin())
		return max(1, space-min(len(m.page().choices), max(1, space/2)))
	}
	return max(1, m.height-len(m.page().choices)-3)
}
func (m model) bodyLines() []string {
	return strings.Split(ansi.Hardwrap(ansi.Wordwrap(m.page().body, max(1, fit(m.width, m.height).width), ""), max(1, fit(m.width, m.height).width), false), "\n")
}
func (m model) maxScroll() int { return max(0, len(m.bodyLines())-m.pageSize()) }
func (m model) View() tea.View {
	if m.exiting || m.width < 3 || m.height < 1 {
		return tea.NewView("")
	}
	if m.writing() {
		return m.chatView()
	}
	l := fit(m.width, m.height)
	p := m.page()
	if m.onPanel() && !m.busy {
		return m.panelView(p, l)
	}
	options := []string{}
	for i, c := range p.choices {
		options = append(options, m.theme.option(c.label, m.focus == i))
	}
	if m.height < 4+len(options) || m.width < 12 {
		if m.screen >= academic {
			return tea.NewView(ansi.Truncate("Amplía la terminal o pulsa Esc", m.width, ""))
		}
		s := "Esc"
		if len(options) > 0 {
			s = options[m.focus]
		}
		return tea.NewView(ansi.Truncate(s, m.width, ""))
	}
	lines := []string{"PoliHarness"}
	if m.width >= 40 {
		lines[0] = m.title(l.width)
	}
	body := m.bodyLines()
	backAction := "volver"
	if m.screen == welcome {
		backAction = "salir"
	}
	hint := m.theme.hints(l.width, shortcut{"↑ ↓", "navegar"}, shortcut{"Enter", "continuar"}, shortcut{"Esc", backAction})
	if m.cancel != nil {
		hint = m.theme.cancelHint(l.width)
	}
	if m.secretScreen() && !m.busy {
		hint = m.theme.hints(l.width, shortcut{"Enter", "comprobar"}, shortcut{"Esc", "cancelar"})
	}
	if len(body) > m.pageSize() {
		start := min(m.scroll, m.maxScroll())
		body = body[start : start+m.pageSize()]
		if m.cancel == nil {
			hint = m.theme.hints(l.width, shortcut{"PgUp PgDn", "desplazar"}, shortcut{"Enter", "continuar"}, shortcut{"Esc", "volver"})
		}
	} else {
		extra := m.pageSize() - len(body)
		if (m.screen == welcome || m.screen == local && m.startup && m.busy) && l.artwork && extra >= 8 {
			logo := m.logo
			if logo == "" {
				logo = mark
			}
			lines = append(strings.Split(logo, "\n"), append([]string{""}, lines...)...)
			lines = append(lines, headline)
			extra -= 8
		}
		if extra >= 1 {
			lines = append(lines, "")
		}
		if extra >= 2 {
			body = append(body, "")
		}
		if extra >= 3 {
			options = append(options, "")
		}
	}
	lines = append(lines, body...)
	lines = append(lines, options...)
	lines = append(lines, hint)
	if m.bottomMargin() > 0 && len(lines) < m.height {
		lines = append(lines, "")
	}
	indent := strings.Repeat(" ", l.margin)
	for i, s := range lines {
		if s != "" {
			lines[i] = indent + ansi.Truncate(s, l.width, "")
		}
	}
	return tea.NewView(strings.Join(lines, "\n"))
}

// Keep the focused row visible even if the menu itself exceeds the terminal.
func (m model) panelView(p page, l layout) tea.View {
	width := max(1, l.width)
	actions := []shortcut{{"↑ ↓", "navegar"}, {"Enter", "abrir"}}
	if m.screen == local && !m.temporary {
		if m.canChat() {
			actions = append(actions, shortcut{"Tab", "volver al chat"})
		}
		actions = append(actions, shortcut{"Ctrl+C", "salir"})
	} else {
		if m.screen == tasksView {
			actions = append(actions, shortcut{"F", "filtrar"})
		}
		actions = append(actions, shortcut{"Esc", "volver"})
	}
	hint := m.theme.hints(width, actions...)
	if m.loading {
		hint = m.theme.cancelHint(width)
	}
	title := "PoliHarness"
	if m.width >= 40 {
		title = m.title(width)
	}
	body := m.bodyLines()
	if strings.HasPrefix(p.body, "╭") {
		body = nil
		for _, line := range strings.Split(p.body, "\n") {
			body = append(body, strings.Split(ansi.Hardwrap(line, width, false), "\n")...)
		}
	}
	var rows []string
	start, end := 0, 0
	for i, c := range p.choices {
		if i == m.focus {
			start = len(rows)
		}
		parts := strings.Split(ansi.Hardwrap(ansi.Wordwrap(c.label, max(1, width-4), ""), max(1, width-4), false), "\n")
		for j, line := range parts {
			if j > 0 && width > 6 {
				line = "  " + line
			}
			rows = append(rows, m.theme.option(line, i == m.focus && j == 0))
		}
		if i == m.focus {
			end = len(rows)
		}
	}
	bottom := m.bottomMargin()
	space := max(1, m.height-2-bottom)
	lines := []string{title}
	extra := space - len(body) - len(rows)
	if m.screen == local && l.artwork && extra >= 8 {
		logo := m.logo
		if logo == "" {
			logo = mark
		}
		lines = append(strings.Split(logo, "\n"), "", title, headline)
		extra -= 8
	}
	sharedHome := m.screen == local && m.canChat()
	if extra >= 1 && !sharedHome {
		lines = append(lines, "")
	}
	if extra >= 2 || extra == 1 && sharedHome {
		body = append(body, "")
	}
	if extra < 0 {
		if m.active() && !m.campusPanel() {
			lines[0] = "Demo    PoliHarness"
		}
		n := min(len(body), max(1, space-min(len(rows), max(1, space/2))))
		if n < len(body) {
			off := min(m.scroll, len(body)-n)
			body = body[off : off+n]
			if !m.loading {
				actions[0] = shortcut{"PgUp PgDn", "desplazar"}
				hint = m.theme.hints(width, actions...)
			}
		}
		limit := max(1, space-len(body))
		if len(rows) > limit {
			off := min(start, max(0, end-limit))
			rows = rows[off:min(len(rows), off+limit)]
		}
	}
	lines = append(lines, body...)
	lines = append(lines, rows...)
	lines = append(lines, hint)
	if bottom > 0 && len(lines) < m.height {
		lines = append(lines, "")
	}
	if m.height < 4 && len(rows) > 0 {
		lines = rows
	}
	lines = lines[:min(len(lines), m.height)]
	for i, line := range lines {
		if line != "" {
			lines[i] = strings.Repeat(" ", l.margin) + ansi.Truncate(line, width, "")
		}
	}
	return tea.NewView(strings.Join(lines, "\n"))
}
