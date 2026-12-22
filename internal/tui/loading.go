package tui

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"time"
)

type loader struct {
	animated bool
	spin     spinner.Model
	spinning bool
	since    time.Time
	clock    func() time.Time
}

func (m model) now() time.Time {
	if m.clock != nil {
		return m.clock()
	}
	return time.Now()
}

func (m model) activeWork() bool {
	if m.loading || m.busy {
		return true
	}
	if m.cancel != nil && m.screen == example {
		return true
	}
	return m.chat.pending && m.chat.ask == nil && m.chat.notice != ""
}

func (m *model) startSpinner() tea.Cmd {
	if len(m.spin.Spinner.Frames) == 0 {
		m.spin = spinner.New(spinner.WithSpinner(spinner.MiniDot))
	}
	if !m.spinning {
		m.spinning = true
		m.since = m.now()
		return m.spin.Tick
	}
	return nil
}

func (m *model) withSpinner(cmd tea.Cmd) tea.Cmd {
	if cmd == nil || !m.animated {
		return cmd
	}
	if tick := m.startSpinner(); tick != nil {
		return tea.Batch(tick, cmd)
	}
	return cmd
}

func (m *model) syncSpinner() {
	if !m.activeWork() {
		m.spinning = false
		m.since = time.Time{}
	}
}

func (m model) statusLine(text string) string {
	if !m.animated {
		return text
	}
	frame := spinner.MiniDot.Frames[0]
	if len(m.spin.Spinner.Frames) > 0 {
		frame = m.spin.View()
	}
	if m.theme.colored() {
		frame = m.theme.paint(lipgloss.Color(m.theme.colors.cyan), frame)
	}
	line := frame + " " + text
	if !m.since.IsZero() {
		if d := m.now().Sub(m.since); d >= 2*time.Second {
			elapsed := fmt.Sprintf("(%ds)", int(d/time.Second))
			if m.theme.colored() {
				elapsed = m.theme.paint(lipgloss.Color(m.theme.colors.secondary), elapsed)
			}
			line += " " + elapsed
		}
	}
	return line
}
