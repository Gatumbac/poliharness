package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

func TestDocumentNavigation(t *testing.T) {
	g := &gate{model: model{firstDecision: true, ctx: t.Context(), width: 32, height: 12}}
	g.screen = policies
	key := func(code rune) { g.Update(tea.KeyPressMsg{Code: code}) }
	key(tea.KeyEnter)
	if g.screen != termsPage || g.accepted {
		t.Fatal("initial focus")
	}
	g.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if g.scroll != 3 || g.accepted {
		t.Fatal(g.scroll)
	}
	key(tea.KeyUp)
	if g.scroll != 2 {
		t.Fatal(g.scroll)
	}
	key(tea.KeyPgDown)
	if g.scroll == 0 {
		t.Fatal("no scrolling")
	}
	g.Update(tea.WindowSizeMsg{Width: 20, Height: 10})
	_ = g.View()
	key(tea.KeyPgUp)
	key(tea.KeyEsc)
	key(tea.KeyDown)
	key(tea.KeyEnter)
	if g.screen != privacyPage || g.accepted {
		t.Fatal("privacy")
	}
	key(tea.KeyEsc)
	if g.focus != 1 || g.screen != policies {
		t.Fatal("lost focus")
	}
	m := model{settings: settings{service: &interaction.Connections{}}}
	for _, s := range []screen{welcome, local} {
		m.screen = s
		options := m.page().choices
		m.route(options[len(options)-1].target)
		m.route(termsPage)
		if !strings.Contains(m.page().body, "Borrador 0.3") {
			t.Fatal("missing terms")
		}
		m.route(previous)
		m.route(previous)
		if m.screen != s {
			t.Fatal("lost menu")
		}
	}
}
