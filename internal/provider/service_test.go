package provider_test

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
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
	s := provider.New(f, m, testRegistry(t, map[string]provider.Catalog{"gemini": f}))
	a, e := s.BeginLogin(c, "gemini", "candidate")
	if e != nil {
		t.Fatal(e)
	}
	if a.Commit(c, "flash", true) == nil {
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
	s := provider.New(f, &credentials.MemoryStore{}, testRegistry(t, map[string]provider.Catalog{"gemini": f}))
	c, e := s.ReviewClient(t.Context(), "flash", "temporary")
	if e != nil || c.Target().Model != "flash" {
		t.Fatal(e)
	}
	if _, ok, e := s.Status(t.Context()); ok || e != nil {
		t.Fatal("persisted")
	}
	if _, e = s.ReviewClient(t.Context(), "missing", "temporary"); e != provider.ErrUnavailableModel {
		t.Fatal(e)
	}
}

func TestSwitchToOpenRouter(t *testing.T) {
	c := t.Context()
	store := &credentials.MemoryStore{}
	settings := &fake{}
	gem := &fake{models: []string{"gemini-3.5-flash-lite"}}
	or := &fake{models: []string{"openai/gpt-4.1-mini"}}
	s := provider.New(settings, store, testRegistry(t, map[string]provider.Catalog{"gemini": gem, "openrouter": or}))
	if len(s.Providers()) != 2 || s.Providers()[0].ID != "gemini" || s.Providers()[1].ID != "openrouter" {
		t.Fatalf("unexpected providers: %v", s.Providers())
	}
	a, e := s.BeginLogin(c, "openrouter", "or-key")
	if e != nil {
		t.Fatal(e)
	}
	if e := a.Commit(c, "openai/gpt-4.1-mini", true); e != nil {
		t.Fatal(e)
	}
	p, ok, e := s.Status(c)
	if e != nil || !ok || p.Provider != "openrouter" || p.Model != "openai/gpt-4.1-mini" {
		t.Fatalf("unexpected status: %+v %v %v", p, ok, e)
	}
	client, e := s.Client(c)
	if e != nil || client.Target().Provider != "openrouter" || client.Target().Endpoint != "https://openrouter.ai/api/v1"+"/chat/completions" {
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
	s := provider.New(settings, store, testRegistry(t, map[string]provider.Catalog{"gemini": &fake{}, "openrouter": &fake{}, "deepseek": ds}))
	if len(s.Providers()) != 3 || s.Providers()[2].ID != "deepseek" {
		t.Fatalf("unexpected providers: %v", s.Providers())
	}
	a, e := s.BeginLogin(c, "deepseek", "ds-key")
	if e != nil {
		t.Fatal(e)
	}
	if e := a.Commit(c, "deepseek-chat", true); e != nil {
		t.Fatal(e)
	}
	client, e := s.Client(c)
	if e != nil || client.Target().Provider != "deepseek" || client.Target().Endpoint != "https://api.deepseek.com"+"/chat/completions" {
		t.Fatalf("unexpected client: %v", e)
	}
}

func testRegistry(t *testing.T, catalogs map[string]provider.Catalog) provider.Registry {
	t.Helper()
	var entries []provider.Descriptor
	for _, d := range builtin.Descriptors() {
		if cat, ok := catalogs[d.ID]; ok {
			d.Catalog = cat
			entries = append(entries, d)
		}
	}
	r, e := provider.NewRegistry(entries...)
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func TestRegistryValidation(t *testing.T) {
	d := builtin.Descriptors()[0]
	if _, err := provider.NewRegistry(d, d); err == nil {
		t.Fatal("duplicate provider")
	}
	for _, raw := range []string{"", "http://example.org", "https://user@example.org", "https://example.org?key=value"} {
		invalid := d
		invalid.BaseURL = raw
		if _, err := provider.NewRegistry(invalid); err == nil {
			t.Fatal("unsafe endpoint")
		}
	}
	d.ValidateModelID = nil
	if _, err := provider.NewRegistry(d); err == nil {
		t.Fatal("missing validator")
	}
}

func TestEndTemporary(t *testing.T) {
	c := t.Context()
	store := new(credentials.MemoryStore)
	store.Set(c, "gemini", "saved")
	s := provider.New(new(fake), store, testRegistry(t, map[string]provider.Catalog{"gemini": new(fake)}))
	a, e := s.BeginLogin(c, "gemini", "candidate")
	if e != nil || a.Commit(c, "flash", false) != nil || s.EndTemporary(c) != nil {
		t.Fatal("temporary access")
	}
	p, ok, e := s.Status(c)
	if e != nil || !ok || p.CredentialStore != "file" {
		t.Fatal("saved connection lost")
	}
}
