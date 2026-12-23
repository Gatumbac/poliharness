package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func TestInteractiveLinks(t *testing.T) {
	provider := new(chatProvider)
	m := chatModel(t, provider)
	m.saved = "demo"
	m.account.Present = false
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	store := new(fixtureLinks)
	m.data.Workspace = func() (*workspace.Service, error) { return workspace.New(store, child, "demo", "demo") }
	m.snap = m.data.Load(t.Context(), false)
	next, _ := m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	*m = next.(model)
	if !m.writing() || !strings.Contains(m.View().Content, "/links") {
		t.Fatal(m.View().Content)
	}
	m.chatLine("/link")
	m.pickerKey("down", "")
	m.pickerKey("enter", "")
	m.decide(0)
	if len(*store) != 0 {
		t.Fatal("cancel")
	}
	add := func() { m.chatLine("/link"); m.decide(1); m.decide(1) }
	add()
	add()
	if len(*store) != 1 || len((*store)[0].Scopes) != 0 || m.linked == nil {
		t.Fatal("association", m.chat.notice)
	}
	m.chatLine("/links")
	if !strings.Contains(m.View().Content, "Actividades vinculadas") {
		t.Fatal("list")
	}
	m.decide(0)
	m.chatLine("/unlink")
	m.decide(1)
	if len(*store) != 0 {
		t.Fatal("unlink")
	}
	parent, _ := workspace.New(store, root, "demo", "demo")
	if err := parent.Link(t.Context(), "missing", "old", []string{"."}, false); err != nil {
		t.Fatal(err)
	}
	add()
	if len(*store) != 2 || m.snap.Inherited {
		t.Fatal("nested")
	}
	m.chatLine("/unlink")
	m.decide(1)
	if !m.snap.Inherited {
		t.Fatal("restore parent")
	}
	m.chatLine("/unlink")
	if !strings.Contains(m.chat.ask.text, "superior") {
		t.Fatal("warning")
	}
	if err := parent.Link(t.Context(), "missing", "old", nil, true); err != nil {
		t.Fatal(err)
	}
	m.decide(1)
	if len(*store) != 1 {
		t.Fatal("stale confirmation")
	}
	m.chatLine("/unlink")
	m.decide(1)
	if len(*store) != 0 || provider.calls != 0 {
		t.Fatal("inherited unlink")
	}
}

func TestLinkSessionLifetime(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.saved = "demo"
	dir := t.TempDir()
	store := new(fixtureLinks)
	m.data.Workspace = func() (*workspace.Service, error) { return workspace.New(store, dir, "demo", "demo") }
	m.snap = m.data.Load(t.Context(), false)
	w, _ := m.data.Workspace()
	task := m.snap.Tasks[0]
	if err := w.Link(m.ctx, task.CourseID, task.ID, []string{"."}, false); err != nil {
		t.Fatal(err)
	}
	m.chat.history = []message{{}}
	m.chatLine("/link")
	m.decide(1)
	m.decide(0)
	if len((*store)[0].Scopes) != 1 {
		t.Fatal("lost scope")
	}
	m.chatLine("/link")
	m.decide(1)
	m.decide(1)
	if len((*store)[0].Scopes) != 0 || len(m.chat.history) != 1 {
		t.Fatal("clear permissions")
	}
	m.chat.info.Files = true
	m.chatLine("/unlink")
	if !strings.Contains(m.chat.ask.text, "cerrará") {
		t.Fatal("missing session warning")
	}
	m.decide(0)
	if !m.chat.info.Files {
		t.Fatal("cancel revoked session")
	}
	m.chatLine("/unlink")
	m.decide(1)
	if m.chat.info.Files || len(m.chat.history) > 0 {
		t.Fatal("session retained")
	}
}
