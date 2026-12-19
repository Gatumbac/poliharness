package cli

import (
	"bytes"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	w "github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	deps := Dependencies{Workspace: func() (*w.Service, error) {
		store, e := config.New(root)
		if e != nil {
			return nil, e
		}
		return w.New(store, root, "demo", "demo")
	}, Now: func() time.Time { return time.Unix(0, 0) }, Identity: academic.DemoIdentity(), Source: func(now time.Time) academic.Source { return demo.NewCoursework(now) }}
	for _, tc := range []struct {
		cmd, want string
		code      int
	}{
		{"status --json", "\"links\":[]", 0}, {"link --id tests", "", 2}, {"link --course programming --id bad", "", 1},
		{"link --course programming --id tests --json", "tests", 0},
		{"status", "Pruebas", 0}, {"link --course programming --id tests --scope .", "", 1},
		{"link --course programming --id tests --scope . --replace", "Se vinculó", 0},
		{"status --json", "\"available\":true", 0}, {"unlink --course programming --id tests --json", "tests", 0}, {"status", "no tiene tareas vinculadas", 0},
	} {
		var out, diag bytes.Buffer
		code := Run(t.Context(), strings.Fields(tc.cmd), &out, &diag, deps)
		if code != tc.code || !strings.Contains(out.String(), tc.want) || strings.Contains(tc.cmd, "--json") && !json.Valid(out.Bytes()) || code != 0 && out.Len() != 0 {
			t.Fatal(tc, code, out.String(), diag.String())
		}
	}
	if entries, e := os.ReadDir(root); e != nil || len(entries) != 0 {
		t.Fatal(entries, e)
	}
}
