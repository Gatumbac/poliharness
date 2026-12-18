package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"testing"
)

type prompts struct {
	Prompter
	approve func(context.Context, Approval) (bool, error)
}

func (p prompts) Authorize(ctx context.Context, a Approval) (bool, error) { return p.approve(ctx, a) }
func TestFixedPermission(t *testing.T) {
	calls := 0
	u := opening{req: review.Request{Mode: review.Local}, ui: prompts{approve: func(_ context.Context, a Approval) (bool, error) {
		calls++
		if a.Project != "project" {
			t.Fatal("private root")
		}
		a.Paths[0] = "."
		return true, nil
	}}}
	p := permission{ctx: t.Context(), opening: &u}
	s := consent.Scope{Mode: consent.Local, Paths: []string{"src"}}
	s.Task.Workspace = "/private/project"
	if !p.confirm(s.Task.Workspace, s.Paths) || !p.approve(s) || calls != 1 {
		t.Fatal("duplicate prompt")
	}
	s.Target.Model = "other"
	if p.approve(s) {
		t.Fatal("changed destination")
	}
	s.Target.Model = ""
	s.Paths[0] = "."
	if p.approve(s) {
		t.Fatal("expanded access")
	}
}
