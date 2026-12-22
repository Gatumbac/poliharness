package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"strings"
	"testing"
)

func TestContextDrafts(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.chat.insert("á\nβ")
	m.chat.cursor = 2
	first := a.Assignment{ID: "a", CourseID: "one"}
	second := a.Assignment{ID: "a", CourseID: "two"}
	m.pickActivity(first)
	if m.chat.draft != "" {
		t.Fatal("leaked general draft")
	}
	m.chat.insert("first")
	m.pickActivity(first)
	m.pickActivity(second)
	if m.chat.draft != "" {
		t.Fatal("leaked across courses")
	}
	m.pickActivity(first)
	if m.chat.draft != "first" {
		t.Fatal("missing draft")
	}
	m.chatLine("/new")
	if m.chat.draft != "á\nβ" || m.chat.cursor != 2 {
		t.Fatal("lost general draft")
	}
	m.pickActivity(first)
	if m.chat.draft != "" {
		t.Fatal("reset draft returned")
	}
}
func TestCanceledReviewOrigin(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.snap = m.data.Load(t.Context(), true)
	task := m.snap.Tasks[0]
	m.detail.Assignment = task
	m.pickActivity(task)
	closed := make(chan struct{})
	close(closed)
	m.chat.live = &dialog{cancel: func() {}, closed: closed, origin: &navigation{position: position{screen: detailView, focus: 1, scroll: 3}, history: []position{{screen: weekView, focus: 2}}}}
	m.restoreCanceled()
	if m.chat.live != nil || m.screen != detailView || m.focus != 1 || m.scroll != 3 || m.chat.request().Review.Assignment != task.ID {
		t.Fatal("lost review context")
	}
	m.visit(previous)
	if m.screen != weekView || m.focus != 2 {
		t.Fatal("lost list position")
	}
}
func TestSearchContext(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	for i := 0; i < 100; i++ {
		m.snap.Tasks = append(m.snap.Tasks, a.Assignment{ID: fmt.Sprint(i), CourseID: fmt.Sprint(i % 2), Title: fmt.Sprintf("Álgebra %d", i)})
	}
	m.contextMenu()
	m.pickerKey("", "ALGEBRA 99")
	m.width, m.height = 32, 12
	if !strings.Contains(m.View().Content, "Álgebra 99") {
		t.Fatal(m.View().Content)
	}
	m.pickerKey("", "z")
	if !strings.Contains(m.View().Content, "Sin resultados") {
		t.Fatal(m.View().Content)
	}
	m.pickerKey("backspace", "")
	m.pickerKey("enter", "")
	if m.chat.request().Review.Assignment != "99" {
		t.Fatal("wrong task")
	}
}

func TestEscapeAndFilterReset(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.snap = m.data.Load(t.Context(), true)
	m.chat.insert("draft")
	press := func(r rune) { next, _ := m.Update(tea.KeyPressMsg{Code: r}); *m = next.(model) }
	press(tea.KeyEsc)
	if !m.chat.menu {
		t.Fatal("menu missing")
	}
	press(tea.KeyEsc)
	if m.exiting || !m.writing() || m.chat.draft != "draft" {
		t.Fatal("lost editor")
	}
	m.chat.menu = true
	m.visit(tasksView)
	m.category = 1
	m.width = 40
	if !strings.Contains(m.View().Content, "F filtrar") {
		t.Fatal(m.View().Content)
	}
	press('f')
	press('0')
	if m.screen != tasksView || m.category != 0 {
		t.Fatal("reset failed")
	}
}
