package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type readingWindow struct{ visible, limit, offset int }

func windowFor(total, visible, offset int) readingWindow {
	visible = max(1, visible)
	limit := max(0, total-visible)
	return readingWindow{visible, limit, max(0, min(offset, limit))}
}

func (w readingWindow) move(key string) int {
	step := max(1, w.visible-1)
	switch key {
	case "up":
		step = -1
	case "down":
		step = 1
	case "wheelup":
		step = -3
	case "wheeldown":
		step = 3
	case "pgup":
		step = -step
	case "pgdown":
	case "home", "ctrl+home":
		return 0
	case "end", "ctrl+end":
		return w.limit
	default:
		return w.offset
	}
	return max(0, min(w.limit, w.offset+step))
}

func (w readingWindow) view(lines []string) tea.View {
	v := tea.NewView(strings.Join(lines, "\n"))
	if w.limit > 0 {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (w readingWindow) title(width int, label string, arrows bool) string {
	pct := fmt.Sprintf("%d%%", 100*w.offset/w.limit)
	keys := "PgUp PgDn"
	if arrows {
		keys = "↑ ↓"
	}
	full := "PgUp PgDn Desplazar"
	if arrows {
		full = "↑ ↓ Desplazar    PgUp PgDn Página"
	}
	for _, s := range []string{"PoliHarness    " + full + "    " + label + " " + pct, "PoliHarness    " + keys + "    " + label + " " + pct, label + "    " + keys + "    " + pct, keys + " " + pct, pct} {
		if ansi.StringWidth(s) <= width {
			return s
		}
	}
	return pct
}

func (m model) chatWindow(body, footer []string) readingWindow {
	w := windowFor(len(body), m.contentHeight()-m.folderHeight()-len(footer)-1-m.bottomMargin(), 0)
	w.offset = m.chatOffset(w.limit)
	return w
}
func (c conversation) lineKeys() bool {
	if c.ask != nil {
		return false
	}
	if c.browsing {
		return c.detail || len(c.report.Findings) == 0
	}
	return c.draft == ""
}
func (m model) pageLineKeys() bool {
	return m.screen == termsPage || m.screen == privacyPage || m.onPanel() && m.readOnlyPage(m.page())
}

// Navigation only moves the text viewport. Never synthesize a selection key.
func (m *model) navigateText(key string, chat bool) bool {
	switch key {
	case "up", "down", "home", "end":
		if chat {
			if key == "home" || key == "end" {
				if !m.chat.browsing {
					return false
				}
			} else if !m.chat.lineKeys() {
				return false
			}
		} else if !m.pageLineKeys() {
			return false
		}
	case "pgup", "pgdown", "ctrl+home", "ctrl+end", "wheelup", "wheeldown":
	default:
		return false
	}
	if chat {
		if m.width < 20 || m.contentHeight() < 6 {
			return false
		}
		w := m.chatWindow(m.chatLines())
		if w.limit == 0 {
			return false
		}
		m.chat.scroll = w.move(key)
		m.chat.reading = m.chat.ask == nil && !m.chat.browsing
		return true
	}
	if m.screen == catalog || m.loading || m.busy || m.cancel != nil {
		return false
	}
	w := windowFor(len(m.bodyLines()), m.pageSize(), m.scroll)
	if w.limit == 0 {
		return false
	}
	m.scroll = w.move(key)
	return true
}

func (m *model) wheel(e tea.MouseWheelMsg) {
	if p := m.commandPopup(); p != nil {
		if len(p.items) > p.size {
			if e.Button == tea.MouseWheelDown {
				m.commandKey(p, "wheeldown")
			} else if e.Button == tea.MouseWheelUp {
				m.commandKey(p, "wheelup")
			}
		}
		return
	}
	if m.writing() && m.chat.ask != nil && m.chat.ask.picker {
		if e.Button == tea.MouseWheelDown {
			m.pickerKey("wheeldown", "")
		} else if e.Button == tea.MouseWheelUp {
			m.pickerKey("wheelup", "")
		}
		return
	}
	switch e.Button {
	case tea.MouseWheelUp:
		m.navigateText("wheelup", m.writing())
	case tea.MouseWheelDown:
		m.navigateText("wheeldown", m.writing())
	}
}
