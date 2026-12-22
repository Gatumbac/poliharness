package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestContextResizeAndNavigation(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.snap = m.data.Load(t.Context(), true)
	m.contextMenu()
	m.pickerKey("end", "")
	index := m.chat.index
	for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {120, 40}} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		*m = next.(model)
		view := m.View().Content
		lines := strings.Split(view, "\n")
		if len(lines) > m.height || !strings.Contains(view, "› ") || m.chat.index != index || !strings.Contains(view, "cierra el chat") {
			t.Fatal(size, view)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > m.width {
				t.Fatal(size, line)
			}
		}
	}
	m.pickerKey("home", "")
	m.pickerKey("pgdown", "")
	if m.chat.index == 0 {
		t.Fatal("paging did not move selection")
	}
	m.pickerKey("home", "")
	m.width, m.height = 32, 12
	m.wheel(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.chat.index != 3 {
		t.Fatal("wheel did not move selection")
	}
	m.pickerKey("", "metodologia")
	m.pickerKey("enter", "")
	if m.chat.request().Review.Course != "research" {
		t.Fatal("wrong course")
	}
}

func TestPickerPaletteGeometry(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.snap = m.data.Load(t.Context(), true)
	m.contextMenu()
	m.pickerKey("", "investigacion")
	for _, width := range []int{120, 100, 80, 60, 40, 32} {
		m.width = width
		m.theme = theme{}
		plain := m.View().Content
		for _, palette := range []palette{dark, light} {
			m.theme = theme{known: true, colors: palette, profile: colorprofile.TrueColor}
			colored := m.View().Content
			if colored == plain || ansi.Strip(colored) != plain {
				t.Fatal("palette changed geometry", width)
			}
		}
	}
}
