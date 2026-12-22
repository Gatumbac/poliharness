package cli

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/tools"
)

func TestReviewArgs(t *testing.T) {
	for _, a := range []string{"--general --source demo", "--source invalid", "--local --files", "--local --general", "--course a", "--id a", "--model=", "--local --course a --id b", "a b", "--bad"} {
		if new(reviewUI).parse(strings.Fields(a)) == nil {
			t.Fatal(a)
		}
	}
	var u reviewUI
	if u.parse([]string{"--model", "flash", "¿Está listo?"}) != nil || u.model != "flash" || u.question != "¿Está listo?" {
		t.Fatal("question")
	}
}
func TestReviewRouting(t *testing.T) {
	for _, tc := range []struct {
		input, question string
		repeat          bool
	}{
		{"/review", "", true},
		{"/otro revisa los cambios", "/otro revisa los cambios", false},
		{"Ya terminé, revísalo otra vez", "", true},
		{"Revisa los cambios, por favor.", "", true},
		{"Vuelve a evaluar la muestra", "Vuelve a evaluar la muestra", true},
		{"/review ¿Y las fechas?", "¿Y las fechas?", true},
		{"¿Por dónde empiezo?", "¿Por dónde empiezo?", false},
	} {
		if turn := interaction.ParseTurn(tc.input); turn.Question != tc.question || (turn.Kind == interaction.Assessment) != tc.repeat {
			t.Error("incorrect review scope", tc.input)
		}
	}
	var b strings.Builder
	if Run(t.Context(), []string{"review", "--help"}, &b, &b, Dependencies{}) != 0 || !strings.Contains(b.String(), "--model") {
		t.Fatal("help")
	}
	if Run(t.Context(), []string{"review"}, &b, &b, Dependencies{}) != 1 {
		t.Fatal("interactive only")
	}
}
func TestSafeActivity(t *testing.T) {
	var b strings.Builder
	u := reviewUI{diag: &b}
	u.activity(tools.Activity{Operation: "read_file", Path: "draft.md", Partial: true})
	u.activity(tools.Activity{Operation: "read_file", Path: "private-marker", Failed: true})
	if strings.Contains(b.String(), "private-marker") || !strings.Contains(b.String(), "parcial") || !strings.Contains(b.String(), "leer el archivo") {
		t.Fatal("unsafe output")
	}
}

func TestReviewCancelledBeforeConsent(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var diag strings.Builder
	code := Run(ctx, []string{"review", "--general", "question"}, io.Discard, &diag, Dependencies{Interactive: func() bool { return true }})
	if code != 130 || !strings.Contains(diag.String(), "Sesión cancelada.") {
		t.Fatal("cancellation not reported")
	}
}

func TestReviewExitContract(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		code    int
		message string
	}{
		{[]string{"review", "--local", "--general"}, 2, "Revisa las opciones con poli review --help.\n"},
		{[]string{"review", "--general"}, 1, "Abre una terminal interactiva para autorizar la sesión.\n"},
	} {
		var out, diag strings.Builder
		if code := Run(t.Context(), tc.args, &out, &diag, Dependencies{}); code != tc.code || out.Len() != 0 || diag.String() != tc.message {
			t.Errorf("unexpected exit or output for %v", tc.args)
		}
	}
}

type scriptedReviewProvider func(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error)

func (f scriptedReviewProvider) Complete(ctx context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	return f(ctx, r)
}
func (scriptedReviewProvider) Target() consent.Target {
	return consent.Target{Provider: "test", Model: "script", Endpoint: "https://example.invalid"}
}

type emptyLinkStore struct{ workspace.LinkStore }

func (emptyLinkStore) Load(context.Context) ([]workspace.Link, error) { return nil, nil }

func TestReviewActivityOnlyConversationalCLI(t *testing.T) {
	inputs := []string{"s", "/review", "¿Y la rúbrica?", "/exit"}
	idx := 0
	calls := 0
	prov := scriptedReviewProvider(func(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
		calls++
		if calls == 1 {
			return agent.CompletionResponse{Message: agent.Message{
				Role: agent.Assistant,
				Calls: []agent.ToolCall{{
					ID:        "c1",
					Name:      "get_assignment",
					Arguments: json.RawMessage(`{}`),
				}},
			}}, nil
		}
		if calls == 2 {
			return agent.CompletionResponse{Message: agent.Message{
				Role:    agent.Assistant,
				Content: "La actividad pide redactar una propuesta de investigación.",
			}}, nil
		}
		return agent.CompletionResponse{Message: agent.Message{
			Role:    agent.Assistant,
			Content: "La rúbrica evalúa cinco criterios.",
		}}, nil
	})
	now := time.Unix(0, 0)
	var out, diag strings.Builder
	d := Dependencies{
		Now:         func() time.Time { return now },
		Source:      func(t time.Time) academic.Source { return demo.NewCoursework(t) },
		Identity:    academic.DemoIdentity(),
		Interactive: func() bool { return true },
		Read: func(bool) (string, error) {
			if idx >= len(inputs) {
				return "", io.EOF
			}
			v := inputs[idx]
			idx++
			return v, nil
		},
		Workspace: func() (*workspace.Service, error) {
			return workspace.New(emptyLinkStore{}, t.TempDir(), "demo", "demo")
		},
		ReviewClient: func(context.Context, string) (agent.Provider, error) { return prov, nil },
	}
	code := Run(t.Context(), []string{"review", "--source", "demo", "--course", "research", "--id", "proposal-01", "¿Qué pide esta tarea?"}, &out, &diag, d)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; diag=%s", code, diag.String())
	}
	if !strings.Contains(out.String(), "propuesta de investigación") || !strings.Contains(out.String(), "cinco criterios") {
		t.Fatalf("expected conversational replies, got out=%q", out.String())
	}
	if !strings.Contains(diag.String(), "poli review --files") {
		t.Fatalf("expected guidance on /review without files, got diag=%q", diag.String())
	}
	if calls != 3 {
		t.Fatalf("expected 3 provider calls (tool + initial reply + follow-up), got %d", calls)
	}
}

type streamingScriptProvider struct {
	calls    int
	retained bool
}

func (p *streamingScriptProvider) Target() consent.Target {
	return consent.Target{Provider: "demo", Model: "flash", Endpoint: "https://example.invalid"}
}

func (p *streamingScriptProvider) Complete(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error) {
	return agent.CompletionResponse{}, errors.New("unexpected non-streaming call")
}

func (p *streamingScriptProvider) CompleteStream(_ context.Context, req agent.CompletionRequest, onText func(string)) (agent.CompletionResponse, error) {
	p.calls++
	for _, m := range req.Messages {
		if m.Role == agent.Assistant && m.Content == "Hola desde streaming" {
			p.retained = true
		}
	}
	if len(req.Tools) > 0 {
		onText("provisional\n")
	}
	onText("Hola ")
	onText("desde streaming")
	return agent.CompletionResponse{
		Message: agent.Message{Role: agent.Assistant, Content: "Hola desde streaming"},
	}, nil
}

func TestCLIStreamingAndFilesUpgradeDecline(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	prov := &streamingScriptProvider{}
	// s = authorize activity only; /files -> "" cancels folder consent (keeps activity-only session); "otra" -> streams; /exit
	inputs := []string{"s", "/files", "", "/files", "1", "otra", "/exit"}
	idx := 0
	var out, diag strings.Builder
	d := Dependencies{
		Now:         func() time.Time { return now },
		Source:      func(t time.Time) academic.Source { return demo.NewCoursework(t) },
		Identity:    academic.DemoIdentity(),
		Interactive: func() bool { return true },
		Read: func(bool) (string, error) {
			if idx >= len(inputs) {
				return "", io.EOF
			}
			v := inputs[idx]
			idx++
			return v, nil
		},
		Workspace: func() (*workspace.Service, error) {
			return workspace.New(emptyLinkStore{}, t.TempDir(), "demo", "demo")
		},
		ReviewClient: func(context.Context, string) (agent.Provider, error) { return prov, nil },
	}
	code := Run(t.Context(), []string{"review", "--source", "demo", "--course", "research", "--id", "proposal-01", "hola"}, &out, &diag, d)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d; diag=%s", code, diag.String())
	}
	if strings.Contains(out.String(), "provisional") {
		t.Fatal("published provisional text")
	}
	if !prov.retained || prov.calls != 2 {
		t.Fatal("lost history or unexpected call")
	}
	if strings.Count(out.String(), "Hola desde streaming") != 2 {
		t.Fatalf("expected 2 streamed replies without duplication, got out=%q", out.String())
	}
	if !strings.Contains(diag.String(), "Se mantiene la sesión actual") {
		t.Fatalf("expected decline notice keeping session open, got diag=%q", diag.String())
	}
}
