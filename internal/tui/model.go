package tui

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/demo"
	"sync"
)
import tea "charm.land/bubbletea/v2"
import "charm.land/bubbles/v2/key"

type model struct {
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
	case outcome:
		m.receive(v)
	case tea.KeyPressMsg:
		if key.Matches(v, back) || v.String() == "ctrl+c" && m.cancel != nil {
			if m.screen != welcome {
				m.choose(previous)
				return m, nil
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
		options := m.page().choices
		switch v.Code {
		case tea.KeyPgDown:
			m.scroll = min(m.scroll+m.pageSize(), m.maxScroll())
		case tea.KeyPgUp:
			m.scroll = max(0, min(m.scroll, m.maxScroll())-m.pageSize())
		default:
			if key.Matches(v, confirm) {
				cmd := m.choose(options[m.focus].target)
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
