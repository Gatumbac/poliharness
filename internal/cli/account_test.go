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

type testCatalog struct{ models []string }

func (c testCatalog) List(context.Context, string) ([]string, error) {
	return c.models, nil
}
func TestAccounts(t *testing.T) {
	dir := private.Dir(t.TempDir() + "/user")
	d := Dependencies{Provider: func() (*provider.Service, error) {
		return provider.New(config.Settings{Dir: dir}, credentials.FileStore{Dir: dir}, map[string]provider.Catalog{
			"gemini":     testCatalog{[]string{"flash", "other"}},
			"openrouter": testCatalog{[]string{"google/gemini-2.5-flash", "openai/gpt-4.1-mini"}},
			"deepseek":   testCatalog{[]string{"deepseek-chat", "deepseek-reasoner"}},
		}), nil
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
			t.Fatalf("%s returned %d (want %d): out=%q diag=%q", cmd, got, code, out.String(), diag.String())
		}
		if code == 0 && strings.Contains(cmd, "--json") && !json.Valid(out.Bytes()) {
			t.Fatal("invalid JSON")
		}
		return out.String()
	}
	run("auth login", 130, "1", marker, "1", "1", "n")
	run("models --json", 1)
	run("auth login", 0, "1", marker, "1", "2")
	run("models --json", 1)
	run("auth login", 0, "1", marker, "1", "1", "s")
	run("models --json", 0)
	run("models select", 0, "2")
	if !strings.Contains(run("auth status --json", 0), `"other"`) {
		t.Fatal("wrong model")
	}
	// Switch to OpenRouter and select by exact model ID.
	run("auth login", 0, "2", marker, "openai/gpt-4.1-mini", "1", "s")
	status := run("auth status --json", 0)
	if !strings.Contains(status, `"openrouter"`) || !strings.Contains(status, `"openai/gpt-4.1-mini"`) {
		t.Fatalf("unexpected openrouter status: %s", status)
	}
	if !strings.Contains(run("auth status", 0), "Proveedor: OpenRouter") {
		t.Fatal("missing OpenRouter label")
	}
	run("models --json", 0)
	run("models select", 0, "google/gemini-2.5-flash")
	if !strings.Contains(run("auth status --json", 0), `"google/gemini-2.5-flash"`) {
		t.Fatal("wrong openrouter model")
	}
	run("auth logout", 0)
	run("models --json", 1)
	// Switch to DeepSeek and verify status, models, and logout.
	run("auth login", 0, "3", marker, "1", "1", "s")
	if !strings.Contains(run("auth status", 0), "Proveedor: DeepSeek") {
		t.Fatal("missing DeepSeek label")
	}
	if !strings.Contains(run("auth status --json", 0), `"deepseek-chat"`) {
		t.Fatal("wrong deepseek model")
	}
	run("models --json", 0)
	run("auth logout", 0)
	run("models --json", 1)
}
