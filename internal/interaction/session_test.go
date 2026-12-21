package interaction

import (
	"context"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type script func(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error)

func (f script) Complete(ctx context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	return f(ctx, r)
}
func (script) Target() consent.Target {
	return consent.Target{Provider: "test", Model: "script", Endpoint: "https://example.invalid"}
}

type emptyLinks struct{ workspace.LinkStore }

func (emptyLinks) Load(context.Context) ([]workspace.Link, error) { return nil, nil }
func fixture(t *testing.T, f script) *Coordinator {
	now := time.Unix(0, 0)
	return New(Dependencies{
		Workspace:    func() (*workspace.Service, error) { return workspace.New(emptyLinks{}, t.TempDir(), "demo", "demo") },
		Academic:     func() *academic.Service { return academic.New(demo.NewCoursework(now), now) },
		ReviewClient: func(context.Context, string) (agent.Provider, error) { return f, nil },
	})
}
func TestReviewWithoutTerminal(t *testing.T) {
	calls, approvals := 0, 0
	co := fixture(t, func(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
		calls++
		return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: "ok"}}, nil
	})
	ui := prompts{approve: func(_ context.Context, a Approval) (bool, error) {
		approvals++
		if a.Files || a.Mode != review.Academic {
			t.Fatal("unexpected scope")
		}
		return !a.Files, nil
	}}
	// Without files and without an initial question, Initial() yields no turn.
	sEmpty, e := co.Open(t.Context(), Request{Review: review.Request{Course: "research", Assignment: "proposal-01"}}, ui, Hooks{})
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := sEmpty.Initial(); ok {
		t.Fatal("expected no initial turn for activity-only session without question")
	}
	sEmpty.Close()

	// Without files and with a question, Initial() runs as conversational FollowUp.
	s, e := co.Open(t.Context(), Request{Review: review.Request{Course: "research", Assignment: "proposal-01"}, Question: "¿Qué pide esta tarea?"}, ui, Hooks{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	first, ok := s.Initial()
	if !ok || first.Kind != FollowUp || s.Info().Files || approvals != 2 {
		t.Fatal("expected conversational initial turn for activity-only session")
	}
	r, e := s.Run(t.Context(), first)
	if e != nil || r.Report != nil || r.Reply != "ok" {
		t.Fatal("unexpected initial reply", e)
	}
	// Formal assessment without files is rejected without closing the session.
	if _, e := s.Run(t.Context(), ParseTurn("/review")); e != ErrFilesRequired {
		t.Fatalf("expected ErrFilesRequired, got %v", e)
	}
	r, e = s.Run(t.Context(), ParseTurn("why?"))
	if e != nil || r.Report != nil || r.Reply != "ok" {
		t.Fatal("session should remain open after ErrFilesRequired", e)
	}
	if calls != 2 || approvals != 2 {
		t.Fatal("session was not reused")
	}
}
func TestConcurrentCancellation(t *testing.T) {
	started := make(chan struct{})
	co := fixture(t, func(ctx context.Context, _ agent.CompletionRequest) (agent.CompletionResponse, error) {
		close(started)
		<-ctx.Done()
		return agent.CompletionResponse{}, ctx.Err()
	})
	ui := prompts{approve: func(context.Context, Approval) (bool, error) { return true, nil }}
	s, e := co.Open(t.Context(), Request{Review: review.Request{Mode: review.General}}, ui, Hooks{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	turn := ParseTurn("question")
	done := make(chan error, 1)
	go func() { _, e := s.Run(t.Context(), turn); done <- e }()
	select {
	case <-started:
	case e := <-done:
		t.Fatal(e)
	}
	if _, e = s.Run(t.Context(), turn); e != ErrBusy {
		t.Fatal(e)
	}
	s.Cancel()
	if e = <-done; e != context.Canceled {
		t.Fatal(e)
	}
	if s.Close() != nil || s.Close() != nil {
		t.Fatal("close")
	}
	if _, e = s.Run(t.Context(), turn); e != review.ErrClosed {
		t.Fatal(e)
	}
}
func TestPendingApprovalCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	ui := prompts{approve: func(ctx context.Context, _ Approval) (bool, error) {
		close(started)
		<-ctx.Done()
		return false, ctx.Err()
	}}
	co := fixture(t, func(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error) {
		panic("unauthorized generation")
	})
	done := make(chan error, 1)
	go func() {
		_, e := co.Open(ctx, Request{Review: review.Request{Mode: review.General}}, ui, Hooks{})
		done <- e
	}()
	select {
	case <-started:
	case e := <-done:
		t.Fatal(e)
	}
	cancel()
	if e := <-done; e != context.Canceled {
		t.Fatal(e)
	}
}

func TestConversationWithoutReader(t *testing.T) {
	calls, approvals := 0, 0
	co := fixture(t, func(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
		calls++
		if len(r.Tools) != 1 {
			t.Fatal("unexpected tools")
		}
		return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: "ok"}}, nil
	})
	ui := prompts{approve: func(_ context.Context, a Approval) (bool, error) { approvals++; return !a.Files, nil }}
	s, e := co.Open(t.Context(), Request{Review: review.Request{Mode: review.Academic, Course: "research", Assignment: "proposal-01"}}, ui, Hooks{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, q := range []string{"question", "follow-up"} {
		r, e := s.Run(t.Context(), ParseTurn(q))
		if e != nil || r.Report != nil || r.Reply != "ok" {
			t.Fatal(e)
		}
	}
	if calls != 2 || approvals != 1 {
		t.Fatal(calls, approvals)
	}
}
