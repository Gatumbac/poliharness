package config_test

import (
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
	"os"
	"testing"
)

func TestPreferences(t *testing.T) {
	d := t.TempDir() + "/p"
	r, err := builtin.Registry()
	if err != nil {
		t.Fatal(err)
	}
	s := config.Settings{Dir: private.Dir(d), ValidModel: r.ValidModel}
	p, e := s.Load(t.Context())
	if e != nil || p.Model != "" || p.Provider != "" {
		t.Fatal(e)
	}
	if _, e = os.Stat(d); !os.IsNotExist(e) {
		t.Fatal("unexpected write")
	}
	p.Provider = "gemini"
	p.Model = "other"
	if e = s.Save(t.Context(), p); e != nil {
		t.Fatal(e)
	}
	if got, e := s.Load(t.Context()); e != nil || got != p {
		t.Fatal(e)
	}
	p.Provider = "openrouter"
	p.Model = "openai/gpt-4.1-mini"
	if e = s.Save(t.Context(), p); e != nil {
		t.Fatal(e)
	}
	if got, e := s.Load(t.Context()); e != nil || got != p {
		t.Fatal(e)
	}
	p.Provider = "deepseek"
	p.Model = "deepseek-chat"
	if e = s.Save(t.Context(), p); e != nil {
		t.Fatal(e)
	}
	if got, e := s.Load(t.Context()); e != nil || got != p {
		t.Fatal(e)
	}
	for _, bad := range []config.Preferences{
		{1, "openrouter", "no-slash", "file"},
		{1, "openrouter", "openai/../bad", "file"},
		{1, "openrouter", "openai/bad:", "file"},
		{1, "gemini", "openai/gpt-4.1-mini", "file"},
		{1, "deepseek", "deepseek/chat", "file"},
	} {
		if s.Save(t.Context(), bad) == nil {
			t.Fatalf("accepted invalid preferences %+v", bad)
		}
	}
	os.WriteFile(d+"/config.json", []byte("{}"), 0600)
	if s.Save(t.Context(), p) == nil {
		t.Fatal("overwrote corrupt settings")
	}
}
