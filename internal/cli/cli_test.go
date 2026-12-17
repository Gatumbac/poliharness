package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/Gatumbac/poliharness/internal/demo"
)

func TestCommands(t *testing.T) {
	for _, tc := range []struct {
		args string
		want string
		code int
	}{{"", "Bienvenido", 0}, {"-h", "Uso", 0}, {"--help", "Uso", 0}, {"version", "poli dev", 0}, {"bad", "", 2}, {"version extra", "", 2}} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(tc.args), &out, &diag, nil) != tc.code || !strings.Contains(out.String(), tc.want) || (diag.Len() > 0) != (tc.code != 0) || tc.code != 0 && out.Len() != 0 {
			t.Errorf("unexpected output for %q", tc.args)
		}
	}
}

func TestDemo(t *testing.T) {
	var out, diag bytes.Buffer
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if Run(ctx, []string{"demo"}, &out, &diag, demo.New) != 0 || !strings.Contains(out.String(), "participantes") || diag.Len() != 0 {
		t.Fatal(out.String())
	}
	cancel()
	if Run(ctx, []string{"demo"}, &out, &diag, demo.New) != 130 {
		t.Fatal("expected cancellation")
	}
}
