package consent

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"testing"
)

func TestScope(t *testing.T) {
	c := t.Context()
	s := Scope{Academic, workspace.Key{Source: "demo", Account: "demo", Course: "c", Assignment: "a", Workspace: "/private/project"}, Target{"gemini", "flash", "https://example.org"}, []string{"src"}}
	if _, e := Authorize(c, s, nil); e != ErrRequired {
		t.Fatal(e)
	}
	if _, e := Authorize(c, s, func(Scope) bool { return false }); e != ErrDenied {
		t.Fatal(e)
	}
	g, e := Authorize(c, s, func(p Scope) bool { p.Paths[0] = "."; return true })
	if e != nil {
		t.Fatal(e)
	}
	ctx, done, e := g.Bind(c, s)
	if e != nil {
		t.Fatal(e)
	}
	defer done()
	calls := 0
	send := func(_ context.Context, v workspace.Snapshot) error { calls++; return nil }
	for _, p := range []string{`"password=hidden"`, `"synthetic-key"`, `"/private/project/file"`, `"{\"apiKey\":\"hidden\"}"`} {
		if Transfer(ctx, s.Target, p, "synthetic-key", send) != ErrDenied {
			t.Fatal("secret")
		}
	}
	if Transfer(ctx, s.Target, `"student@example.org"`, "synthetic-key", send) != nil || calls != 1 {
		t.Fatal("ordinary content")
	}
	for _, change := range []func(*Scope){func(p *Scope) { p.Task.Account = "new" }, func(p *Scope) { p.Task.Assignment = "new" }, func(p *Scope) { p.Target.Endpoint = "new" }, func(p *Scope) { p.Target.Model = "new" }, func(p *Scope) { p.Paths = []string{"."} }} {
		p := s
		change(&p)
		if _, _, e = g.Bind(c, p); e != ErrRequired {
			t.Fatal("scope changed")
		}
	}
	g.Revoke()
	if Transfer(ctx, s.Target, `"ok"`, "", send) == nil || calls != 1 {
		t.Fatal("revoked")
	}
}

func TestStandalone(t *testing.T) {
	for _, mode := range []Mode{General, Local} {
		s := Scope{Mode: mode, Target: Target{"provider", "model", "https://example.org"}}
		if mode == Local {
			s.Task.Workspace = "/project"
			s.Paths = []string{"src"}
		}
		approve := func(Scope) bool { return true }
		g, e := Authorize(t.Context(), s, approve)
		if e != nil {
			t.Fatal(e)
		}
		defer g.Revoke()
		s.Task.Account = "unexpected"
		if _, e = Authorize(t.Context(), s, approve); e == nil {
			t.Fatal("mixed context")
		}
	}
}
