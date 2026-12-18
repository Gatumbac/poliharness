package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
	"io"
	"strings"
	"testing"
)

type testCatalog struct{ models []string }

func (c testCatalog) List(context.Context, string) ([]string, error) {
	return c.models, nil
}
func TestAccounts(t *testing.T) {
	dir := private.Dir(t.TempDir() + "/user")
	entries := builtin.Descriptors()
	entries[0].Catalog = testCatalog{[]string{"flash", "other"}}
	entries[1].Catalog = testCatalog{[]string{"google/gemini-2.5-flash", "openai/gpt-4.1-mini"}}
	entries[2].Catalog = testCatalog{[]string{"deepseek-chat", "deepseek-reasoner"}}
	fourth := provider.Descriptor{Info: provider.Info{ID: "test-provider", DisplayName: "Test Provider", CredentialTarget: "Test Organization", CredentialURL: "https://example.invalid/keys"}, BaseURL: "https://example.invalid/v1", Catalog: testCatalog{[]string{"unit-model"}}, ValidateModelID: func(id string) bool { return id == "unit-model" }}
	entries = append(entries, fourth)
	d := Dependencies{Interactive: func() bool { return true }, Provider: func() (*provider.Service, error) {
		r, e := provider.NewRegistry(entries...)
		if e != nil {
			return nil, e
		}
		return provider.New(config.Settings{Dir: dir, ValidModel: r.ValidModel}, credentials.FileStore{Dir: dir}, r), nil
	}}
	var diagnostics string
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
		diagnostics = diag.String()
		return out.String()
	}
	if status := run("auth status --json", 0); !strings.Contains(status, `"provider":""`) || !strings.Contains(status, `"model":""`) {
		t.Fatal(status)
	}
	run("auth logout", 0)
	for _, cmd := range []string{"models", "models select", "models --json", "review", "review --general"} {
		if run(cmd, 1) != "" || strings.TrimSpace(diagnostics) != loginRequired {
			t.Fatal(cmd)
		}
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

	if out := run("auth login", 0, "4", marker, "unit-model", "1", "s"); !strings.Contains(out, "4. Test Provider") || !strings.Contains(diagnostics, fourth.CredentialURL) || !strings.Contains(diagnostics, fourth.CredentialTarget) {
		t.Fatal("missing descriptor metadata")
	}
	if !strings.Contains(run("auth status --json", 0), "unit-model") {
		t.Fatal("missing saved model")
	}
	svc, err := d.Provider()
	if err != nil {
		t.Fatal(err)
	}
	client, err := svc.Client(t.Context())
	if err != nil || client.Target().Endpoint != fourth.BaseURL+"/chat/completions" {
		t.Fatal("wrong destination")
	}
	run("auth logout", 0)
	run("models --json", 1)
	entries = entries[3:]
	run("auth login", 0, marker, "1", "1", "s")
	run("auth logout", 0)
	entries = nil
	run("auth login", 1)
}

func TestAbandonedLogin(t *testing.T) {
	d := builtin.Descriptors()[0]
	d.Catalog = testCatalog{[]string{"flash"}}
	r, e := provider.NewRegistry(d)
	if e != nil {
		t.Fatal(e)
	}
	dir := private.Dir(t.TempDir() + "/user")
	store := &credentials.MemoryStore{}
	settings := config.Settings{Dir: dir, ValidModel: r.ValidModel}
	s := provider.New(settings, store, r)
	ctx := t.Context()
	a, e := s.BeginLogin(ctx, d.ID, "saved")
	if e != nil || a.Commit(ctx, "flash", true) != nil {
		t.Fatal("setup")
	}
	for _, tc := range []struct {
		err  error
		code int
	}{{context.Canceled, 130}, {io.EOF, 1}} {
		var out, diag bytes.Buffer
		deps := Dependencies{Provider: func() (*provider.Service, error) { return s, nil }, Read: func(secret bool) (string, error) {
			if secret {
				return "synthetic-candidate", nil
			}
			return "", tc.err
		}}
		if Run(ctx, []string{"auth", "login"}, &out, &diag, deps) != tc.code || strings.Contains(out.String()+diag.String(), "synthetic-candidate") {
			t.Fatal("unsafe termination")
		}
		if key, _ := store.Get(ctx, d.ID); key != "saved" {
			t.Fatal("replaced credential")
		}
	}
}
