package tui

import (
	tea "charm.land/bubbletea/v2"
	"errors"
	"github.com/Gatumbac/poliharness/internal/demo"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestWalk(t *testing.T) {
	m := model{version: "dev", width: 80, height: 24, ctx: t.Context(), factory: demo.New, workers: new(sync.WaitGroup)}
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
	press(tea.KeyDown)
	press(tea.KeyEnter)
	golden("commands")
	press(tea.KeyEsc)
	press(tea.KeyEsc)
	press(tea.KeyUp)
	first := press(tea.KeyEnter)
	if press(tea.KeyEnter) != nil {
		t.Fatal("double submit")
	}
	press(tea.KeyEsc)
	m.receive(first().(outcome))
	if m.screen != welcome || m.focus != 1 || m.result.session != nil {
		t.Fatal("stale result")
	}
	m.receive(press(tea.KeyEnter)().(outcome))
	golden("review")
	s := m.result.session
	m.receive(press(tea.KeyEnter)().(outcome))
	if m.result.session != s || !strings.Contains(m.result.reply, "contactarás") {
		t.Fatal("lost session")
	}
	golden("follow")
	press(tea.KeyDown)
	m.receive(press(tea.KeyEnter)().(outcome))
	if m.result.session == s {
		t.Fatal("reused session")
	}
	m.result.err = errors.New("secret-marker")
	golden("error")
}
func BenchmarkFirstDemo(b *testing.B) {
	for b.Loop() {
		r := turn(b.Context(), demo.New, outcome{question: demo.Review})
		if r.err != nil {
			b.Fatal(r.err)
		}
	}
}

func TestDemoInterruptAndScroll(t *testing.T) {
	m := model{width: 32, height: 12, ctx: t.Context(), workers: new(sync.WaitGroup), factory: demo.New}
	defer m.workers.Wait()
	cmd := m.choose(example)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	m = next.(model)
	m.receive(cmd().(outcome))
	if m.exiting || m.screen != welcome || m.result.session != nil {
		t.Fatal("interrupt failed")
	}
	m.receive(m.choose(example)().(outcome))
	for i := 0; i < 10; i++ {
		next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
		m = next.(model)
	}
	if m.scroll == 0 || !strings.Contains(m.View().Content, "cronograma") {
		t.Fatal(m.View().Content)
	}
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(next.View().Content, "Demostración") {
		t.Fatal("lost content after resize")
	}
}
