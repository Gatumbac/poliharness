package tui

import (
	tea "charm.land/bubbletea/v2"
	"os"
	"sync"
	"testing"
)

func TestWalk(t *testing.T) {
	m := model{version: "dev", width: 80, height: 24, ctx: t.Context(), workers: new(sync.WaitGroup)}
	defer m.workers.Wait()
	press := func(code rune) tea.Cmd {
		next, cmd := m.Update(tea.KeyPressMsg{Code: code})
		m = next.(model)
		return cmd
	}
	golden := func(name string) {
		t.Helper()
		path := "testdata/golden/" + name + ".txt"
		got := m.View().Content + "\n"
		if os.Getenv("UPDATE_POLI_GOLDEN") == "1" {
			if err := os.WriteFile(path, []byte(got), 0644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil || got != string(want) {
			t.Fatal(name, got)
		}
	}
	press(tea.KeyEnter)
	golden("setup")
	press(tea.KeyEsc)
	press(tea.KeyUp)
	press(tea.KeyEnter)
	golden("local")
	press(tea.KeyEnter)
	golden("commands")
}
