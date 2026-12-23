package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCommandSearch(t *testing.T) {
	if len(commandMatches("", false)) != 17 || len(commandMatches("", true)) != 18 {
		t.Fatal("catalog size")
	}
	for q, want := range map[string]string{"rvw": "/review", "re": "/review", "SEMANA": "/week", "tareas": "/tasks", "materias": "/courses", "modelo": "/models", "evaluar": "/review", "informe": "/report", "permisos": "/status", "salir": "/exit", "quit": "/quit", "back": "/back", "revision": "/review", "autorización": "/status"} {
		items := commandMatches(q, false)
		if len(items) == 0 || items[0].name != want {
			t.Errorf("%s: %v", q, items)
		}
	}
	for _, cmd := range commandsList {
		if !strings.Contains(commandHelp(), cmd.name) || commandMatches(cmd.name[1:], true)[0].name != cmd.name {
			t.Fatal(cmd.name)
		}
	}
}

func TestCommandPopup(t *testing.T) {
	provider := new(chatProvider)
	m := chatModel(t, provider)
	defer m.endChat()
	key := func(code rune) { m.chatKey(tea.KeyPressMsg{Code: code}) }
	draft := func(s string) { m.chat.draft = ""; m.chat.cursor = 0; m.chat.insert(s) }
	for _, s := range []string{"//help", "https://example.invalid", "a/b", "/review pregunta", "/report 2", "/a\nb"} {
		draft(s)
		if m.commandPopup() != nil {
			t.Fatal(s)
		}
	}
	draft("/")
	chatGolden(t, m, "commands")
	key(tea.KeyDown)
	key(tea.KeyTab)
	if m.chat.draft != "/review " || m.commandPopup() != nil {
		t.Fatal(m.chat.draft)
	}
	draft("/permisos")
	key(tea.KeyEnter)
	if !strings.Contains(m.chat.notice, "Sin autorización") {
		t.Fatal(m.chat.notice)
	}
	draft("/xyz")
	if !strings.Contains(m.View().Content, "Sin coincidencias") {
		t.Fatal("empty")
	}
	key(tea.KeyEnter)
	if !strings.Contains(m.chat.notice, "desconocido") || provider.calls != 0 {
		t.Fatal("unknown command dispatched")
	}
	draft("/")
	m.chat.scroll = 2
	key(tea.KeyPgDown)
	m.wheel(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.commandPopup().index != 9 {
		t.Fatal("paging")
	}
	for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {80, 24}} {
		m.width, m.height = size[0], size[1]
		rows := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(rows) != m.height || !strings.Contains(strings.Join(rows, "\n"), "› /connections") {
			t.Fatal(size, rows)
		}
		for _, row := range rows {
			if ansi.StringWidth(row) > m.width {
				t.Fatal(size, row)
			}
		}
	}
	key(tea.KeyEsc)
	if m.chat.menu || m.chat.scroll != 2 || m.chat.draft != "/" || m.commandPopup() != nil {
		t.Fatal("dismiss")
	}
	m.chat.insert("rep")
	key(tea.KeyTab)
	if m.chat.draft != "/report " {
		t.Fatal(m.chat.draft)
	}
	key(tea.KeyTab)
	if !m.chat.menu {
		t.Fatal("menu")
	}
}

func TestCommandPasteAndGuards(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	defer m.endChat()
	next, cmd := m.Update(tea.PasteMsg{Content: "/exit"})
	got := next.(model)
	if cmd != nil || got.exiting || p.calls != 0 || got.commandPopup() == nil {
		t.Fatal("paste must only edit")
	}
	for _, block := range []func(*model){
		func(v *model) { v.chat.manual = true },
		func(v *model) { v.chat.pending = true },
		func(v *model) { v.chat.ask = &decision{} },
		func(v *model) { v.chat.browsing = true },
		func(v *model) { v.loading = true },
		func(v *model) { v.screen = tokenEntry },
		func(v *model) { v.screen = keyEntry },
	} {
		v := got
		block(&v)
		if v.commandPopup() != nil {
			t.Fatal("selector outside chat editor")
		}
	}
}

func TestRetiredInteractiveDemo(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	if cmd := m.chatLine("/demo"); cmd != nil || !strings.Contains(m.chat.notice, "Comando desconocido") || m.chat.pending {
		t.Fatal("retired command must stay local")
	}
	for _, s := range []screen{welcome, local, commands, setup, academic} {
		m.screen = s
		text := strings.ToLower(m.linear())
		for _, word := range []string{"demo", "borrador", "pruebas", "rc1", "simulad"} {
			if strings.Contains(text, word) {
				t.Errorf("unexpected %q on screen %d", word, s)
			}
		}
	}
}
