package review

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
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
