package review

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type links []workspace.Link

func (l links) Load(context.Context) ([]workspace.Link, error) { return l, nil }
func (links) Update(context.Context, func([]workspace.Link) ([]workspace.Link, error)) error {
	panic("unexpected write")
}
func TestResolve(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(0, 0)
	a := academic.New(demo.NewCoursework(now), now)
	var l links
	w, _ := workspace.New(&l, root, "demo", "demo")
	s := New(w, a)
	check := func(q Request, m Mode) {
		t.Helper()
		c, e := s.Resolve(t.Context(), q)
		if e != nil || c.Mode != m {
			t.Fatal(m, e)
		}
	}
	check(Request{}, "")
	for _, id := range [][2]string{{"programming", "inventory-01"}, {"research", "proposal-01"}} {
		l = append(l, workspace.Link{Key: workspace.Key{Workspace: root, Source: "demo", Account: "demo", Course: id[0], Assignment: id[1]}})
		if len(l) == 1 {
			check(Request{}, Academic)
		}
	}
	check(Request{}, "")
	check(Request{Course: "research", Assignment: "proposal-01"}, Academic)
	check(Request{Mode: General}, General)
	if _, e := s.Resolve(t.Context(), Request{Course: "research", Assignment: "missing"}); e == nil {
		t.Fatal("missing task")
	}
}

func TestTemporary(t *testing.T) {
	root := t.TempDir()
	w, _ := workspace.New(links{}, root, "demo", "demo")
	if _, e := w.OpenTemporary(t.Context(), nil, nil); e == nil {
		t.Fatal("missing permission")
	}
	r, e := w.OpenTemporary(t.Context(), nil, func(p string, s []string) bool { return p == root && len(s) == 1 && s[0] == "." })
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if r.Key() != (workspace.Key{Workspace: root}) {
		t.Fatal("unexpected task")
	}
}

func TestInheritedLocalLimits(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if e := os.Mkdir(child, 0700); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"draft.md", "other.md"} {
		if e := os.WriteFile(filepath.Join(root, name), []byte("text"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	store, e := config.New(root)
	if e != nil {
		t.Fatal(e)
	}
	w, e := workspace.New(store, root, "demo", "demo")
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Link(t.Context(), "research", "proposal-01", []string{"draft.md"}, false); e != nil {
		t.Fatal(e)
	}
	local, e := workspace.NewLocal(store, child)
	if e != nil {
		t.Fatal(e)
	}
	c, e := New(local, nil).Resolve(t.Context(), Request{Mode: Local})
	if e != nil || !c.Inherited {
		t.Fatal("expected inherited scope")
	}
	r, e := local.OpenTemporary(t.Context(), nil, func(_ string, paths []string) bool { return len(paths) == 1 && paths[0] == "draft.md" })
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if _, e = r.Read(t.Context(), "other.md"); e == nil {
		t.Fatal("expanded scope")
	}
	if _, e = r.Read(t.Context(), "draft.md"); e != nil {
		t.Fatal(e)
	}
}
