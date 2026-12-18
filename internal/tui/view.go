package tui

import tea "charm.land/bubbletea/v2"

func (m model) View() tea.View {
	s := "PoliHarness\nCtrl+C o Esc para salir."
	if m.height < 2 || m.width < 24 {
		s = "Esc para salir"
	}
	if m.width < 14 {
		s = "Esc"
	}
	if m.width >= 80 && m.height >= 16 {
		s = m.logo + "\n\n" + m.title(56) + "\n" + headline + "\n\nCtrl+C  Salir"
	}
	if m.exiting || m.width < 3 || m.height < 1 {
		s = ""
	}
	return tea.NewView(s)
}
