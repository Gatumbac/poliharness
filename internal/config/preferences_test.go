package config

import (
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
	"testing"
)

func TestPreferences(t *testing.T) {
	d := t.TempDir() + "/p"
	s := Settings{private.Dir(d)}
	p, e := s.Load(t.Context())
	if e != nil || p.Model == "" {
		t.Fatal(e)
	}
	if _, e = os.Stat(d); !os.IsNotExist(e) {
		t.Fatal("unexpected write")
	}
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
	for _, bad := range []Preferences{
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
