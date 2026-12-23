package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"strings"
	"testing"
)

func TestRoot(t *testing.T) {
	m := model{}
	if m.Init() != nil {
		t.Fatal("unexpected startup command")
	}
	for _, d := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {10, 1}, {1, 1}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: d[0], Height: d[1]})
		v := next.View()
		if !v.AltScreen || strings.Contains(v.Content, "\x1b") {
			t.Fatal("unexpected terminal controls")
		}
		for _, line := range strings.Split(v.Content, "\n") {
			if lipgloss.Width(line) > d[0] {
				t.Fatal(d)
			}
		}
	}
	for _, k := range []tea.KeyPressMsg{{Code: 'c', Mod: tea.ModCtrl}, {Code: 'd', Mod: tea.ModCtrl}, {Code: tea.KeyEsc}} {
		next, cmd := m.Update(k)
		if cmd == nil || !next.(model).exiting {
			t.Fatal(k)
		}
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 'x'}); cmd != nil {
		t.Fatal("unexpected command")
	}
}

func BenchmarkRoot(b *testing.B) {
	m := model{width: 80, height: 24}
	for b.Loop() {
		next, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
		_ = next.View()
	}
}
