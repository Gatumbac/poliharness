package tui

import tea "charm.land/bubbletea/v2"

func (m *model) discard() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.id++

	m.syncSpinner()
}
func (m *model) choose(target screen) tea.Cmd {
	m.discard()
	m.visit(target)
	return nil
}
func (m model) page() page {
	if m.screen >= policies {
		return documents(m.screen, m.firstDecision, m.notice)
	}
	p := m.standardPage()
	if m.service != nil && !m.busy && !m.loading && (m.screen == welcome || m.screen == local) {
		p.choices = append(p.choices, choice{"Términos y privacidad", policies})
	}
	return p
}
func (m model) standardPage() page {
	if m.onPanel() && !m.busy {
		return m.panelPage()
	}
	if m.service != nil {
		if m.busy || m.screen == setup || m.screen >= academic {
			return m.accountPage()
		}
		if m.screen == local {
			p := guide(local)
			p.body = "Opciones locales\n\n" + m.summary()
			if m.notice != "" {
				p.body += "\n" + m.notice
			}
			p.choices[1].label = "Administrar conexiones"
			return p
		}
		if m.screen == welcome && m.notice != "" {
			p := guide(welcome)
			p.body += "\n" + m.notice
			return p
		}
	}
	return guide(m.screen)
}
