package tui

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/demo"
	"sync"
)
import tea "charm.land/bubbletea/v2"
import "charm.land/bubbles/v2/key"

type model struct {
	settings
	navigation
	ctx           context.Context
	workers       *sync.WaitGroup
	factory       demo.Factory
	cancel        context.CancelFunc
	id            uint64
	result        outcome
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
	case accountResult:
		m.applyAccount(v)
	case tea.PasteMsg:
		if m.screen == keyEntry && !m.busy {
			m.secret.add(v.Content)
		}
	case outcome:
		m.receive(v)
	case tea.KeyPressMsg:
		if m.busy {
			if v.String() == "ctrl+d" {
				m.cancel()
				m.exiting = true
				return m, tea.Quit
			}
			if key.Matches(v, back, exit) {
				m.aborted = true
				m.cancel()
			}
			return m, nil
		}
		if key.Matches(v, back) && m.screen == local && len(m.history) == 0 {
			m.exiting = true
			return m, tea.Quit
		}

		if key.Matches(v, back) || v.String() == "ctrl+c" && m.cancel != nil {
			if m.screen != welcome {
				cmd := m.route(previous)
				return m, cmd
			}
		}
		if key.Matches(v, back, exit) {
			m.discard()
			m.exiting = true
			return m, tea.Quit
		}
		if m.cancel != nil {
			return m, nil
		}
		if m.screen >= academic && (m.width < 12 || m.height < 4+len(m.page().choices)) {
			return m, nil
		}
		if (m.screen == warning || m.screen == disconnect || m.screen == keyEntry) && key.Matches(v, confirm) && m.scroll < m.maxScroll() {
			m.scroll = min(m.scroll+m.pageSize(), m.maxScroll())
			return m, nil
		}
		if used, cmd := m.edit(v); used {
			return m, cmd
		}
		options := m.page().choices
		switch v.Code {
		case tea.KeyPgDown:
			m.scroll = min(m.scroll+m.pageSize(), m.maxScroll())
		case tea.KeyPgUp:
			m.scroll = max(0, min(m.scroll, m.maxScroll())-m.pageSize())
		default:
			if key.Matches(v, confirm) {
				cmd := m.route(options[m.focus].target)
				return m, cmd
			}
			enabled := make([]bool, len(options))
			for i := range enabled {
				enabled[i] = true
			}
			m.focus = moveFocus(m.focus, enabled, v)
		}
	}
	return m, nil
}
