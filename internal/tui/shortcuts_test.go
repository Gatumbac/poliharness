package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestShortcutStylesAndWidths(t *testing.T) {
	for _, palette := range []palette{dark, light} {
		th := theme{known: true, colors: palette, profile: colorprofile.TrueColor}
		hint := th.cancelHint(30)
		if ansi.Strip(hint) != "Esc para cancelar" || !strings.Contains(hint, "\x1b[1mEsc") || !strings.Contains(hint, "38;2;") || !strings.Contains(th.option("Abrir", true), "\x1b[1mAbrir") {
			t.Fatal(hint)
		}
		for width := 0; width < 35; width++ {
			line := th.cancelHint(width)
			if ansi.StringWidth(line) > width {
				t.Fatal(width, line)
			}
			switch ansi.Strip(line) {
			case "", "Esc", "Esc para cancelar":
			default:
				t.Fatal(line)
			}
		}
		th.noColor = true
		if th.cancelHint(30) != "Esc para cancelar" || th.option("Abrir", true) != "› Abrir" {
			t.Fatal("unexpected styling")
		}
	}
}

func TestHomeFocusKeepsCard(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "42"}
	d.Origin = a.ESPOLOrigin
	attachCampus(t, m, d)
	m.syncAction(refresh)
	m.width = 120
	m.chat.draft = "borrador"
	tab := tea.KeyPressMsg{Code: tea.KeyTab}
	for h := 24; h <= 40; h++ {
		m.height = h
		before := m.View().Content
		m.chatKey(tab)
		menu := m.View().Content
		prefix, _, ok := strings.Cut(before, "Tu semana")
		if !ok || !strings.HasPrefix(menu, prefix+"Tu semana") || !strings.Contains(menu, "Tab volver al chat") || !strings.Contains(menu, "Contexto: Consulta general") {
			t.Fatalf("height %d\n%s\n%s", h, before, menu)
		}
		m.chatKey(tab)
		if m.View().Content != before || m.chat.draft != "borrador" {
			t.Fatal("editor was not restored")
		}
	}
}
