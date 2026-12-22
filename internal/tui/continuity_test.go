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
