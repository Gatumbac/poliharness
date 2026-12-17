package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"strings"
	"testing"
)

type testCatalog struct{}

func (testCatalog) List(context.Context, string) ([]string, error) {
	return []string{"flash", "other"}, nil
}
func TestAccounts(t *testing.T) {
	dir := private.Dir(t.TempDir() + "/user")
	d := Dependencies{Provider: func() (*provider.Service, error) {
		return provider.New(config.Settings{Dir: dir}, credentials.FileStore{Dir: dir}, testCatalog{}), nil
	}}
	const marker = "synthetic-private"
	run := func(cmd string, code int, answers ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		d.Read = func(hidden bool) (string, error) {
			if len(answers) == 0 {
				t.Fatal("unexpected prompt")
			}
			v := answers[0]
			answers = answers[1:]
			if hidden != (v == marker) {
				t.Fatal("echo policy")
			}
			return v, nil
		}
		got := Run(t.Context(), strings.Fields(cmd), &out, &diag, d)
		if got != code || strings.Contains(out.String()+diag.String(), marker) {
			t.Fatalf("%s returned %d", cmd, got)
		}
		if code == 0 && strings.Contains(cmd, "--json") && !json.Valid(out.Bytes()) {
			t.Fatal("invalid JSON")
		}
		return out.String()
	}
	run("auth login", 130, marker, "1", "1", "n")
	run("models --json", 1)
	run("auth login", 0, marker, "1", "2")
	run("models --json", 1)
	run("auth login", 0, marker, "1", "1", "s")
	run("models --json", 0)
	run("models select", 0, "2")
	if !strings.Contains(run("auth status --json", 0), "other") {
		t.Fatal("wrong model")
	}
	run("auth logout", 0)
	run("models --json", 1)
}
