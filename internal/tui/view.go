package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) bottomMargin() int {
	if m.contentHeight() >= 12 {
		return 1
	}
	return 0
}
func choiceLines(c choice, width int) []string {
	return strings.Split(ansi.Hardwrap(ansi.Wordwrap(c.label, max(1, width-4), ""), max(1, width-4), false), "\n")
}

func (m model) pageSize() int {
	if m.onPanel() {
		space := m.panelSpace()
		m.inline = true
		width := fit(m.width, m.height).width
		rows := 0
		p := m.page()
		if m.readOnlyPage(p) {
			return space
		}
		groups := m.groupHeadings()
		for i, c := range p.choices {
			rows += len(choiceLines(c, width))
			if groups[i] != "" {
				rows++
			}
			if rows >= space/2 {
				break
			}
		}
		return max(1, space-min(rows, max(1, space/2)))
	}
	return max(1, m.contentHeight()-len(m.page().choices)-3-len(m.inputRows()))
}
func (m model) bodyLines() []string {
	m.inline = true
	w := max(1, fit(m.width, m.height).width)
	body := m.page().body
	if strings.HasPrefix(body, "╭") {
		return strings.Split(ansi.Hardwrap(body, w, false), "\n")
	}
	if !m.loading && !m.busy {
		title, rest, found := strings.Cut(body, "\n")
		if m.onPanel() && m.active() && title == m.data.Identity.Label() && found {
			sub, more, _ := strings.Cut(rest, "\n")
			body = title + "\n" + m.theme.emphasis(sub)
			if more != "" {
				body += "\n" + more
			}
		} else if title != "" {
			body = m.theme.emphasis(title)
			if m.screen == warning || m.screen == tokenConsent || m.screen == disconnect || m.screen == campusLogout {
				body = m.theme.tint(m.theme.colors.warning, body)
			}
			if m.screen == success {
				body = m.theme.tint(m.theme.colors.success, body)
			}
			if m.panelError {
				body = m.theme.tint(m.theme.colors.failure, body)
			}
			if found {
				body += "\n" + rest
			}
		}
	}
	return strings.Split(ansi.Hardwrap(ansi.Wordwrap(body, w, ""), w, false), "\n")
}
func (m model) maxScroll() int { return max(0, len(m.bodyLines())-m.pageSize()) }
func (m model) View() tea.View {
	v := m.render()
	if v.Content != "" && m.topMargin() > 0 {
		v.Content = "\n" + v.Content
	}
	v.AltScreen = true
	return v
}

func (m model) render() tea.View {
	if m.exiting || m.width < 3 || m.contentHeight() < 1 {
		return tea.NewView("")
	}
	m.inline = true
	if m.loadingHome() {
		if m.chatConfigured() {
			return m.chatView()
		}
		// Use the panel layout on this render copy without enabling navigation.
		m.busy, m.loading = false, true
	}
	if m.writing() {
		return m.chatView()
	}
	l := fit(m.width, m.height)
	p := m.page()
	if m.onPanel() && !m.busy {
		return m.panelView(p, l)
	}
	if m.screen == catalog && !m.busy {
		return m.catalogView(p, l)
	}
	options := []string{}
	for i, c := range p.choices {
		row := m.theme.option(c.label, m.focus == i)
		if m.focus == i && (c.target == disconnect || c.target == remove) {
			row = m.theme.tint(m.theme.colors.failure, m.theme.emphasis("› "+c.label))
		}
		options = append(options, row)
	}
	if m.contentHeight() < 4+len(options) || m.width < 12 {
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
	action := "continuar"
	if m.screen == manage || m.screen == setup && m.completed {
		action = "abrir"
	}
	hint := m.theme.hints(l.width, shortcut{"↑ ↓", "navegar"}, shortcut{"Enter", action}, shortcut{"Esc", backAction})
	if m.cancel != nil {
		hint = m.theme.cancelHint(l.width)
	}
	if m.secretScreen() && !m.busy {
		hint = m.theme.hints(l.width, shortcut{"Enter", "comprobar"}, shortcut{"Esc", "cancelar"})
	}
	w := windowFor(len(body), m.pageSize(), m.scroll)
	if w.limit > 0 {
		start := w.offset
		body = body[start : start+m.pageSize()]
		if m.cancel == nil && !m.busy {
			lines[0] = w.title(l.width, "Texto", m.pageLineKeys())
			hint = m.theme.hints(l.width, shortcut{"PgUp PgDn", "desplazar"}, shortcut{"Enter", "continuar"}, shortcut{"Esc", "volver"})
		}
	} else {
		extra := m.pageSize() - len(body)
		if m.screen == welcome && l.artwork && extra >= 8 {
			logo := m.logo
			if logo == "" {
				logo = mark
			}
			lines = append(strings.Split(logo, "\n"), append([]string{""}, lines...)...)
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
	if m.screen == success && !m.busy {
		options = nil
		hint = m.theme.hints(l.width, shortcut{"Enter", "continuar"})
	}
	lines = append(lines, m.inputRows()...)
	lines = append(lines, options...)
	lines = append(lines, hint)
	if m.bottomMargin() > 0 && len(lines) < m.contentHeight() {
		lines = append(lines, "")
	}
	indent := strings.Repeat(" ", l.margin)
	for i, s := range lines {
		if s != "" {
			lines[i] = indent + ansi.Truncate(s, l.width, "")
		}
	}
	if m.loading || m.busy || m.cancel != nil {
		w.limit = 0
	}
	return w.view(lines)
}

// Keep the focused row visible even if the menu itself exceeds the terminal.
func (m model) panelView(p page, l layout) tea.View {
	width := max(1, l.width)
	actions := []shortcut{{"↑ ↓", "navegar"}, {"Enter", "abrir"}}
	singleBack := len(p.choices) == 1 && p.choices[0].target == previous && m.screen != local
	if m.readOnlyPage(p) {
		p.choices = nil
		singleBack = true
	}
	if singleBack {
		actions = nil
	}
	if m.screen == local && !m.temporary {
		if m.canChat() {
			actions = append(actions, shortcut{"Esc/Tab", "volver al chat"})
		}
		actions = append(actions, shortcut{"Ctrl+C", "salir"})
	} else {
		if m.screen == tasksView || m.screen == courseView {
			actions = append(actions, shortcut{"F", "filtrar"})
		}
		actions = append(actions, shortcut{"Esc", "volver"})
	}
	if m.canResetFilters() {
		actions = append(actions, shortcut{"0", "restablecer"})
	}
	if m.screen == filtersView && !m.courseFilters() {
		actions = append(actions, shortcut{"Tab", "grupo"})
	}
	if m.active() {
		if m.screen == local && m.canChat() && width < 80 {
			actions[2].action = "chat"
		}
		actions = append(actions, shortcut{"R", "actualizar"})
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
	var rows []string
	start, end := 0, 0
	groups := m.groupHeadings()
	var headings, starts []int
	for i, c := range p.choices {
		if heading := groups[i]; heading != "" {
			headings = append(headings, len(rows))
			rows = append(rows, m.theme.emphasis(heading))
		}
		starts = append(starts, len(rows))
		if i == m.focus {
			start = len(rows)
		}
		parts := choiceLines(c, width)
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
	space := m.panelSpace()
	lines := []string{title}
	w := windowFor(len(body), m.pageSize(), m.scroll)
	extra := space - len(body) - len(rows)
	// Expand only when every course still fits on screen.
	if m.screen == coursesView && len(starts) > 1 && extra >= len(starts)+1 {
		expanded := make([]string, 0, len(rows)+len(starts)-1)
		for i, start := range starts {
			if i > 0 {
				expanded = append(expanded, "")
			}
			end := len(rows)
			if i+1 < len(starts) {
				end = starts[i+1]
			}
			expanded = append(expanded, rows[start:end]...)
		}
		rows = expanded
		extra -= len(starts) - 1
	}
	lines = append(lines, m.folderRows()...)
	if m.screen == local && !m.chat.manual && len(m.chat.history) == 0 && l.artwork && extra >= 8 {
		logo := m.logo
		if logo == "" {
			logo = mark
		}
		gap := max(0, min(extra-8, m.menuSlack(width))/2)
		lines = padTo(lines, len(lines)+gap)
		extra -= gap
		lines = append(lines, centeredMark(logo, width)...)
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
		n := min(len(body), w.visible)
		if n < len(body) {
			off := w.offset
			if !m.loading {
				label := "Texto"
				if m.screen == detailView {
					label = "Actividad"
				}
				lines[0] = w.title(width, label, m.pageLineKeys())
			}
			if m.screen == rubricView {
				title := fmt.Sprintf("Rúbrica    %d%%", 100*off/w.limit)
				lines[0] = title
				actions = []shortcut{{"↑ ↓", "línea"}, {"PgUp PgDn", "página"}, {"Esc", "volver"}, {"R", "actualizar"}}
				hint = m.theme.hints(width, actions...)
			}
			body = body[off : off+n]
			if !m.loading && m.screen != rubricView {
				scrollHint := shortcut{"PgUp PgDn", "desplazar"}
				if singleBack || len(p.choices) > 1 {
					actions = append([]shortcut{scrollHint}, actions...)
				} else {
					actions[0] = scrollHint
				}
				hint = m.theme.hints(width, actions...)
			}
		}
		limit := max(1, space-len(body))
		if len(rows) > limit {
			off := min(start, max(0, end-limit))
			if m.screen == tasksView || m.screen == weekView || m.screen == courseView || m.screen == coursesView || m.screen == filtersView {
				rows = visibleOptions(rows, starts, headings, groups, m.focus, off, end, limit)
			} else {
				rows = rows[off:min(len(rows), off+limit)]
			}
		}
	}

	lines = append(lines, body...)
	if m.screen == detailView && m.contentHeight() >= 16 && len(rows) > 0 && len(body) > 0 && body[len(body)-1] != "" {
		lines = append(lines, "")
	}
	lines = append(lines, rows...)
	bar := m.statusBar(width)
	if m.screen == local {
		lines = padTo(lines, m.contentHeight()-len(bar)-1-bottom)
	}
	lines = append(lines, bar...)
	if m.screen != local && bottom > 0 && len(lines)+1 < m.contentHeight() {
		lines = append(lines, "")
		bottom--
	}
	if !m.loading {
		for _, item := range actions {
			if (item.key == "F" || item.key == "0") && !strings.Contains(hint, item.action) {
				prefix := m.theme.emphasis(item.key) + " " + item.action + "  "
				if remaining := width - ansi.StringWidth(prefix); remaining >= 10 {
					compact := []shortcut{{"Esc", ""}, {"Enter", ""}}
					for _, other := range actions {
						if other.key != item.key && other.key != "Esc" && other.key != "Enter" {
							compact = append(compact, shortcut{other.key, ""})
						}
					}
					hint = prefix + m.theme.hints(remaining, compact...)
				}
			}
		}
	}
	lines = append(lines, hint)
	if bottom > 0 && len(lines) < m.contentHeight() {
		lines = append(lines, "")
	}
	if m.contentHeight() < 4 && len(rows) > 0 {
		lines = rows
	}
	lines = lines[:min(len(lines), m.contentHeight())]
	for i, line := range lines {
		if line != "" {
			lines[i] = strings.Repeat(" ", l.margin) + ansi.Truncate(line, width, "")
		}
	}
	if m.loading || m.busy || m.cancel != nil {
		w.limit = 0
	}
	return w.view(lines)
}
