package cli

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/tools"
	"io"
	"strings"
	"testing"
)

func TestReviewArgs(t *testing.T) {
	for _, a := range []string{"--local --general", "--course a", "--id a", "--model=", "--local --course a --id b", "a b", "--bad"} {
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
	if !reevaluate("Ya terminé, revísalo otra vez") || reevaluate("¿Por dónde empiezo?") {
		t.Fatal("routing")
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
	if strings.Contains(b.String(), "private-marker") || !strings.Contains(b.String(), "parcial") {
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
