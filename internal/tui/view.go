package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) pageSize() int { return max(1, m.height-len(m.page().choices)-3) }
func (m model) bodyLines() []string {
	return strings.Split(ansi.Hardwrap(ansi.Wordwrap(m.page().body, max(1, fit(m.width, m.height).width), ""), max(1, fit(m.width, m.height).width), false), "\n")
}
func (m model) maxScroll() int { return max(0, len(m.bodyLines())-m.pageSize()) }
func (m model) View() tea.View {
	if m.exiting || m.width < 3 || m.height < 1 {
		return tea.NewView("")
	}
	l := fit(m.width, m.height)
	p := m.page()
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
	hint := "↑ ↓  Navegar    Enter  Continuar    Esc  Volver"
	if m.screen == welcome {
		hint = "↑ ↓  Navegar    Enter  Continuar    Esc  Salir"
	}
	if l.width < 46 {
		hint = "↑ ↓   Enter   Esc"
	}
	if m.cancel != nil {
		hint = "Esc  Cancelar"
	}
	if m.screen == keyEntry && !m.busy {
		hint = "Enter  Comprobar    Esc  Cancelar"
	}
	if len(body) > m.pageSize() {
		start := min(m.scroll, m.maxScroll())
		body = body[start : start+m.pageSize()]
		hint = "PgUp PgDn   Enter   Esc"
	} else {
		extra := m.pageSize() - len(body)
		if m.screen == welcome && l.artwork && extra >= 8 {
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
	indent := strings.Repeat(" ", l.margin)
	for i, s := range lines {
		if s != "" {
			lines[i] = indent + ansi.Truncate(s, l.width, "")
		}
	}
	return tea.NewView(strings.Join(lines, "\n"))
}
