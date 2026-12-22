package tui

import (
	tea "charm.land/bubbletea/v2"
	"strings"
	"testing"
)

func TestReadingWindow(t *testing.T) {
	w := windowFor(30, 10, 8)
	for key, expected := range map[string]int{"up": 7, "down": 9, "wheelup": 5, "wheeldown": 11, "pgup": 0, "pgdown": 17, "ctrl+home": 0, "ctrl+end": 20} {
		if got := w.move(key); got != expected {
			t.Errorf("%s: %d", key, got)
		}
	}
}
func TestConversationWheel(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 16}, {32, 12}} {
		p := new(chatProvider)
		m := chatModel(t, p)
		m.width, m.height = size[0], size[1]
		m.chat.record(messageUser, "Question")
		m.chat.record(messageReply, strings.Repeat("**Line**\n", 80))
		if m.View().MouseMode != tea.MouseModeCellMotion {
			t.Fatal(size)
		}
		m.chatKey(tea.KeyPressMsg{Code: tea.KeyDown})
		if m.chat.scroll != 1 {
			t.Fatal(size, m.chat.scroll)
		}
		m.chat.insert("one\ntwo")
		m.chatKey(tea.KeyPressMsg{Code: tea.KeyDown})
		next, cmd := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
		n := next.(model)
		if cmd != nil || n.chat.scroll != 4 || n.chat.draft != "one\ntwo" || n.chat.cursor != 7 || p.calls != 0 {
			t.Fatal(size)
		}
		n.height = 200
		if n.View().MouseMode != tea.MouseModeNone {
			t.Fatal(size)
		}
	}
}
