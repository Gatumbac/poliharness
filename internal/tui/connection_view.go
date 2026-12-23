package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m model) providerSummary() string {
	if m.account.Active.ID == "" {
		return "Sin conectar"
	}
	_, state, _ := strings.Cut(m.summary(), "\n")
	return m.providerLabel() + "\n" + m.theme.tint(m.theme.colors.secondary, state)
}
func (m model) providerLabel() string {
	label := safeLabel(m.account.Active.DisplayName)
	if m.account.Model != "" {
		label += " / " + safeLabel(m.account.Model)
	}
	return label
}
func (m model) connectionOverview(src string) page {
	title := "Configura tus conexiones"
	choices := []choice{{"Aula Virtual Espol", academic}, {"Proveedor de IA", manage}, {"Continuar", finish}}
	if m.completed {
		title = "Conexiones"
		choices[0].label = "Administrar Aula Virtual Espol"
		choices[1].label = "Administrar proveedor de IA"
		choices[2].label = "Volver"
		if m.source != m.saved {
			choices[2].label = "Guardar y volver"
		}
	}
	campus := m.connectionState(src)
	if m.connected() {
		storage := "Token guardado en este equipo"
		if m.campusStatus.Temporary {
			storage = "Token temporal para esta sesión"
		}
		campus = m.connectionState("Conectada") + "\n" + m.theme.tint(m.theme.colors.secondary, storage)
	}
	body := title + "\n\n" + m.theme.emphasis("Aula Virtual Espol") + "\n" + campus + "\n\n" + m.theme.emphasis("Proveedor de IA") + "\n" + m.providerSummary()
	if m.notice != "" {
		body += "\n" + m.theme.tint(m.theme.colors.warning, m.notice)
	}
	if !m.completed {
		body += "\n\nAmbas conexiones son opcionales."
	}
	return page{body + m.messageLine(), choices}
}
func (m model) connectionConfirmation() string {
	if m.lastAction == remove {
		return "Proveedor desconectado\n\n" + m.providerSummary()
	}
	title, summary := "Conexión actualizada", m.providerSummary()
	if m.changing {
		title, summary = "Modelo actualizado", m.providerLabel()
	}
	return title + "\n\n" + summary + "\n\n" + m.theme.tint(m.theme.colors.secondary, "El proveedor puede cobrar por el uso del modelo.")
}

// Reserve the same space above the filter regardless of the result count.
func (m model) catalogView(p page, l layout) tea.View {
	w := l.width
	if w < 11 || m.contentHeight() < 4+len(p.choices) {
		return tea.NewView(ansi.Truncate("Amplía la terminal o pulsa Esc", m.width, ""))
	}
	ids := m.matches()
	input := m.inputRows()
	lines := []string{m.theme.emphasis("Modelos de " + m.selected.DisplayName)}
	// Four model rows plus both pagination choices can appear together.
	extra := m.contentHeight() - len(input) - 3 - min(6, len(m.models))

	if m.contentHeight() >= 18 {
		lines = append([]string{m.title(w), ""}, lines...)
	}
	if extra >= 1 {
		text := "Los precios y límites dependen del proveedor."
		if w < ansi.StringWidth(text) {
			text = "Pueden aplicarse cargos."
		}
		lines = append(lines, m.theme.tint(m.theme.colors.secondary, text))
	}
	if m.notice != "" && extra >= 2 {
		lines = append(lines, m.theme.tint(m.theme.colors.warning, m.notice))
	}
	if m.contentHeight() >= 18 {
		lines = append(lines, "")
	}
	lines = append(lines, input...)
	if m.contentHeight() >= 18 {
		lines = append(lines, "")
	}
	actions := []shortcut{}
	if len(ids) == 0 {
		msg := "No se encontraron modelos con ese nombre."
		if len(lines)+3 > m.contentHeight() || w < 24 {
			msg = "Sin coincidencias"
		}
		lines = append(lines, strings.Split(ansi.Wordwrap(msg, w, ""), "\n")...)
		if m.filter != "" {
			actions = append(actions, shortcut{"Backspace", "borrar"})
		}
	} else {
		count := fmt.Sprintf("%d resultados", len(ids))
		if len(ids) == 1 {
			count = "1 resultado"
		}
		lines = append(lines, m.theme.tint(m.theme.colors.secondary, count))
		for i, c := range p.choices {
			current := c.target == selectItem && m.selected.ID == m.account.Active.ID && c.label == m.account.Model
			label := c.label
			if current && w > 12 {
				label = ansi.Truncate(label, max(0, w-12), "…")
			}
			row := m.theme.option(label, m.focus == i)
			if current && w > 12 {
				row += "  " + m.theme.tint(m.theme.colors.success, "✓ Actual")
			}
			lines = append(lines, row)
		}
		if len(p.choices) > 1 {
			actions = append(actions, shortcut{"↑ ↓", "navegar"})
		}
		actions = append(actions, shortcut{"Enter", "elegir"})
		if len(ids) > 4 {
			actions = append(actions, shortcut{"PgUp PgDn", "página"})
		}
	}
	if len(lines)+2 < m.contentHeight() {
		lines = append(lines, "")
	}
	lines = append(lines, m.theme.hints(w, append(actions, shortcut{"Esc", "volver"})...))
	if len(lines) < m.contentHeight() && m.bottomMargin() > 0 {
		lines = append(lines, "")
	}
	for i, line := range lines {
		if line != "" {
			lines[i] = strings.Repeat(" ", l.margin) + ansi.Truncate(line, w, "")
		}
	}
	return tea.NewView(strings.Join(lines, "\n"))
}
