package cli

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"io"
	"strings"
	"testing"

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
