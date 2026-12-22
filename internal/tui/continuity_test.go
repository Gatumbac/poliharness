package tui

import (
	a "github.com/Gatumbac/poliharness/internal/academic"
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
