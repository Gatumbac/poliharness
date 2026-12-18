package tui

import tea "charm.land/bubbletea/v2"

type model struct {
	version       string
	logo          string
	theme         theme
	width, height int
	exiting       bool
}

func (model) Init() tea.Cmd { return nil }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.ColorProfileMsg, tea.BackgroundColorMsg:
		cmd := m.theme.update(v)
		m.logo = m.theme.wordmark()
		return m, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyPressMsg:
		switch v.String() {
		case "ctrl+c", "ctrl+d", "esc":
			m.exiting = true
			return m, tea.Quit
		}
	}
	return m, nil
}
