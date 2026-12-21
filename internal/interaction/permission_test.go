package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"testing"
)

type prompts struct {
	Prompter
	approve func(context.Context, Approval) (bool, error)
}

func (p prompts) Authorize(ctx context.Context, a Approval) (Decision, error) {
	ok, e := p.approve(ctx, a)
	if !ok {
		return Cancel, e
	}
	if a.Files {
		return WithFiles, e
	}
	return WithoutFiles, e
}
func TestFixedPermission(t *testing.T) {
	co := fixture(t, nil)
	w, _ := co.d.Workspace()
	calls := 0
	u := opening{workspace: w, req: review.Request{Mode: review.Local}, ui: prompts{approve: func(_ context.Context, a Approval) (bool, error) {
		calls++
		if !a.Files || a.Project == "" || a.Paths[0] != "." {
			t.Fatal("missing scope")
		}
		a.Paths[0] = "other"
		return true, nil
	}}}
	p := permission{ctx: t.Context(), opening: &u}
	folder, err := p.prepare(review.Context{Mode: review.Local})
	if err != nil {
		t.Fatal(err)
	}
	s := consent.Scope{Mode: consent.Local, Paths: []string{"."}}
	s.Task.Workspace = folder.Workspace
	if !p.confirm(s.Task.Workspace, s.Paths) || !p.approve(s) || calls != 1 {
		t.Fatal("expected one decision")
	}
	s.Target.Model = "other"
	if p.approve(s) {
		t.Fatal("changed destination")
	}
	s.Target.Model = ""
	s.Paths[0] = "other"
	if p.approve(s) {
		t.Fatal("changed paths")
	}
}
func TestReviewPermissionDenial(t *testing.T) {
	calls := 0
	co := fixture(t, func(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error) {
		t.Fatal("unexpected transfer")
		return agent.CompletionResponse{}, nil
	})
	ui := prompts{approve: func(_ context.Context, a Approval) (bool, error) {
		calls++
		if !a.Files {
			t.Fatal("missing folder")
		}
		return false, nil
	}}
	s, err := co.Open(t.Context(), Request{Files: true, Review: review.Request{Course: "research", Assignment: "proposal-01"}}, ui, Hooks{})
	if s != nil || err == nil || calls != 1 {
		t.Fatal("denial reopened session")
	}
}

func TestDirectoryChangedDuringDecision(t *testing.T) {
	root := t.TempDir() + "/project"
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	co := fixture(t, func(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error) {
		t.Fatal("unexpected transfer")
		return agent.CompletionResponse{}, nil
	})
	co.d.Workspace = func() (*workspace.Service, error) { return workspace.New(emptyLinks{}, root, "demo", "demo") }
	calls := 0
	ui := prompts{approve: func(_ context.Context, a Approval) (bool, error) {
		calls++
		if !a.Files || a.Project != "project" {
			t.Fatal("missing preview")
		}
		if err := os.Rename(root, root+"-old"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		return true, nil
	}}
	s, err := co.Open(t.Context(), Request{Files: true, Review: review.Request{Course: "research", Assignment: "proposal-01"}}, ui, Hooks{})
	if s != nil || err != workspace.ErrConflict || calls != 1 {
		t.Fatal("directory replacement accepted", err, calls)
	}
}
