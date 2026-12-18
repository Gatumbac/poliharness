package provider

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"os"
	"testing"
)

type fake struct {
	fail   bool
	prefs  config.Preferences
	models []string
}

func (f *fake) Load(context.Context) (config.Preferences, error) {
	if f.prefs.Provider == "" {
		return config.Preferences{Version: 1, Provider: "gemini", Model: "flash", CredentialStore: "file"}, nil
	}
	return f.prefs, nil
}
func (f *fake) Save(_ context.Context, p config.Preferences) error {
	if f.fail {
		return os.ErrPermission
	}
	f.prefs = p
	return nil
}
func (f *fake) List(context.Context, string) ([]string, error) {
	if len(f.models) > 0 {
		return f.models, nil
	}
	return []string{"flash"}, nil
}

func TestRollback(t *testing.T) {
	c := t.Context()
	m := &credentials.MemoryStore{}
	m.Set(c, "gemini", "previous")
	f := &fake{fail: true}
	s := New(f, m, map[string]Catalog{"gemini": f})
	s.Models(c, "gemini", "candidate")
	if s.Select(c, "flash", true) == nil {
		t.Fatal("expected failure")
	}
	if k, _ := m.Get(c, "gemini"); k != "previous" {
		t.Fatal("lost credential")
	}
	if s.Logout(c) != nil {
		t.Fatal("logout")
	}
	if _, ok, _ := s.Status(c); ok {
		t.Fatal("still connected")
	}
}

func TestReviewOverride(t *testing.T) {
	f := &fake{fail: true}
	s := New(f, &credentials.MemoryStore{}, map[string]Catalog{"gemini": f})
	c, e := s.ReviewClient(t.Context(), "flash", "temporary")
	if e != nil || c.Target().Model != "flash" {
		t.Fatal(e)
	}
	if _, ok, e := s.Status(t.Context()); ok || e != nil {
		t.Fatal("persisted")
	}
	if _, e = s.ReviewClient(t.Context(), "missing", "temporary"); e != ErrUnavailableModel {
		t.Fatal(e)
	}
}

func TestSwitchToOpenRouter(t *testing.T) {
	c := t.Context()
	store := &credentials.MemoryStore{}
	settings := &fake{}
	gem := &fake{models: []string{"gemini-3.5-flash-lite"}}
	or := &fake{models: []string{"openai/gpt-4.1-mini"}}
	s := New(settings, store, map[string]Catalog{"gemini": gem, "openrouter": or})
	if len(s.Providers()) != 2 || s.Providers()[0] != "gemini" || s.Providers()[1] != "openrouter" {
		t.Fatalf("unexpected providers: %v", s.Providers())
	}
	if _, e := s.Models(c, "openrouter", "or-key"); e != nil {
		t.Fatal(e)
	}
	if e := s.Select(c, "openai/gpt-4.1-mini", true); e != nil {
		t.Fatal(e)
	}
	p, ok, e := s.Status(c)
	if e != nil || !ok || p.Provider != "openrouter" || p.Model != "openai/gpt-4.1-mini" {
		t.Fatalf("unexpected status: %+v %v %v", p, ok, e)
	}
	client, e := s.Client(c)
	if e != nil || client.Target().Provider != "openrouter" || client.Target().Endpoint != config.OpenRouterBaseURL+"/chat/completions" {
		t.Fatalf("unexpected client: %v", e)
	}
	if e := s.Logout(c); e != nil {
		t.Fatal(e)
	}
	if _, ok, e := s.Status(c); e != nil || ok {
		t.Fatalf("still connected after logout: %v %v", ok, e)
	}
}

func TestSwitchToDeepSeek(t *testing.T) {
	c := t.Context()
	store := &credentials.MemoryStore{}
	settings := &fake{}
	ds := &fake{models: []string{"deepseek-chat", "deepseek-reasoner"}}
	s := New(settings, store, map[string]Catalog{"gemini": &fake{}, "openrouter": &fake{}, "deepseek": ds})
	if len(s.Providers()) != 3 || s.Providers()[2] != "deepseek" {
		t.Fatalf("unexpected providers: %v", s.Providers())
	}
	if _, e := s.Models(c, "deepseek", "ds-key"); e != nil {
		t.Fatal(e)
	}
	if e := s.Select(c, "deepseek-chat", true); e != nil {
		t.Fatal(e)
	}
	client, e := s.Client(c)
	if e != nil || client.Target().Provider != "deepseek" || client.Target().Endpoint != config.DeepSeekBaseURL+"/chat/completions" {
		t.Fatalf("unexpected client: %v", e)
	}
}
