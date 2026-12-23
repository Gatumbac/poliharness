package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"os"
	"sync"
)

type model struct {
	workingFolder string
	firstDecision bool
	inline        bool // Set only on a view copy, never on the linear model.
	campusUI
	terminal  *os.File
	base      interaction.Coursework
	suspended *dashboard
	lifetime  context.Context
	access    interaction.AcademicAccess

	chat   conversation
	drafts map[draftKey]editorDraft

	chatCoordinator *interaction.Coordinator
	dashboard
	loader
	initial tea.Cmd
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

func (m model) Init() tea.Cmd { return m.initial }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !m.busy && !m.checkCampus() {
		return m, nil
	}
	switch v := msg.(type) {
	case tea.ColorProfileMsg, tea.BackgroundColorMsg:
		cmd := m.theme.update(v)
		m.logo = m.theme.wordmark()
		return m, cmd
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		if m.chat.browsing && !m.chat.detail {
			m.focusCriterion()
		}
		if m.chat.ask != nil {
			m.chat.scroll = 0
		}
	case spinner.TickMsg:
		if !m.activeWork() {
			m.syncSpinner()
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(v)
		return m, cmd
	case panelResult:
		m.acceptPanel(v)
	case campusResult:
		m.applyCampus(v)
		cmd := m.ensurePanel()
		return m, cmd
	case accountResult:
		m.applyAccount(v)
		cmd := m.ensurePanel()
		return m, cmd
	case tea.PasteMsg:
		if m.writing() && m.chat.ask != nil && m.chat.ask.picker {
			m.pickerKey("", v.Content)
			return m, nil
		}
		if m.writing() && !m.chat.pending && m.chat.ask == nil {
			m.chat.insert(v.Content)
			return m, nil
		}
		if m.secretScreen() && !m.busy {
			m.secret.add(v.Content)
		}
	case outcome:
		m.receive(v)
	case chatEvent:
		cmd := m.chatResult(v)
		return m, cmd
	case tea.MouseWheelMsg:
		m.wheel(v)
	case tea.KeyPressMsg:
		if v.Text == "/" && !m.writing() && m.linkShortcut() {
			m.chat.linksOnly = true
			m.chat.menu = false
		}
		if m.writing() || m.canChat() && m.screen == local && (v.String() == "tab" || v.String() == "shift+tab") {
			cmd := m.chatKey(v)
			return m, cmd
		}
		if m.loading {
			if v.String() == "esc" || v.String() == "ctrl+c" {
				m.cancelPanel()
				return m, nil
			}
			if v.String() != "ctrl+d" {
				return m, nil
			}
		}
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
		if key.Matches(v, back) && m.screen == local && m.canChat() {
			m.chat.menu = false
			return m, nil
		}
		if key.Matches(v, back) && m.screen == local && !m.temporary && len(m.history) == 0 {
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
		force := m.onPanel() && m.active() && (v.String() == "r" || v.String() == "R" || key.Matches(v, confirm) && m.page().choices[m.focus].target == refresh)
		if cmd := m.rollover(force); cmd != nil {
			return m, cmd
		}
		if m.screen >= academic && (m.width < 12 || m.contentHeight() < 4+len(m.page().choices)) {
			return m, nil
		}
		if (m.screen == tokenConsent || m.screen == tokenStorage || m.screen == campusLogout || m.screen == warning || m.screen == disconnect || m.secretScreen()) && key.Matches(v, confirm) && m.scroll < m.maxScroll() {
			m.scroll = min(m.scroll+m.pageSize(), m.maxScroll())
			return m, nil
		}
		if m.navigateText(v.String(), false) {
			return m, nil
		}
		if used, cmd := m.edit(v); used {
			return m, cmd
		}
		options := m.page().choices
		if m.onPanel() {
			if m.readOnlyPage(page{choices: options}) && key.Matches(v, confirm) {
				return m, nil
			}
			switch v.String() {
			case "tab", "shift+tab":
				if m.screen == filtersView && !m.courseFilters() {
					if m.focus <= len(m.snap.Courses) {
						m.focus = len(m.snap.Courses) + 1
					} else {
						m.focus = 0
					}
					return m, nil
				}
			case "home":
				m.focus = 0
				return m, nil
			case "end":
				m.focus = len(options) - 1
				return m, nil
			case "r", "R":
				if m.active() {
					cmd := m.route(refresh)
					return m, cmd
				}
			case "0":
				if m.canResetFilters() {
					cmd := m.route(resetFilters)
					return m, cmd
				}
			case "f", "F":
				if m.screen == tasksView || m.screen == courseView {
					cmd := m.route(filtersView)
					return m, cmd
				}
			}
		}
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
	return m, nil
}
