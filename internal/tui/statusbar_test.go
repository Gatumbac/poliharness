package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
)

func TestPinnedScope(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	c := &m.chat
	c.scope.Review.Mode = review.Academic
	c.title = "Proyecto " + strings.Repeat("界", 100)
	c.scope.Files = true
	c.record(messageAssistant, strings.Repeat("Line\n", 80))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c.live = &dialog{ctx: ctx}
	check := func(scope string) {
		t.Helper()
		for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {20, 6}} {
			m.width, m.height = size[0], size[1]
			for _, scroll := range []int{0, 100} {
				c.scroll = scroll
				view := m.View().Content
				if !strings.Contains(view, scope) || !strings.Contains(view, "Proyecto") || strings.Count(view, "\n") >= m.height {
					t.Fatal(size, view)
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatal(line)
					}
				}
			}
		}
	}
	check("Sin autorizar")
	c.info.Mode = review.Academic
	check("Solo actividad")
	c.info.Files = true
	c.pending = true
	check("Actividad y carpeta")
	c.pending = false
	c.ask = &decision{}
	if m.statusBar(40) != nil {
		t.Fatal("consent must replace status")
	}
	c.ask = nil
	c.scope.Review.Mode = review.Local
	c.info.Mode = review.Local
	c.info.Project = "ensayo"
	if got := strings.Join(m.statusBar(40), " "); !strings.Contains(got, "Carpeta: ensayo") {
		t.Fatal(got)
	}
	cancel()
	if strings.Contains(strings.Join(m.statusBar(40), " "), "ensayo") {
		t.Fatal("stale access")
	}
	m.screen = tasksView
	if m.statusBar(40) != nil {
		t.Fatal("unexpected academic footer")
	}
}

func TestInlineFields(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.chat.insert(m.suggestion())
	if strings.Count(m.View().Content, m.suggestion()) != 1 {
		t.Fatal("duplicate suggestion")
	}
	for _, screen := range []screen{keyEntry, tokenEntry} {
		m.screen = screen
		m.secret = new(secretInput)
		m.secret.add("a")
		first := m.View().Content
		m.secret.add("synthetic-only")
		second := m.View().Content
		if first != second || !strings.Contains(first, "••••••") || strings.Contains(second, "synthetic-only") {
			t.Fatal("invalid mask")
		}
	}
	m.screen = catalog
	m.filter = strings.Repeat("界", 41)
	view := m.View().Content
	if strings.Contains(view, "/buscar") || !strings.Contains(view, "No se encontraron modelos") || !strings.Contains(view, "▏") {
		t.Fatal(view)
	}
	if !strings.Contains(m.page().body, "/buscar") {
		t.Fatal("plain search help lost")
	}
}
