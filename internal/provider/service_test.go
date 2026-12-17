package provider

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"os"
	"testing"
)

type fake struct{ fail bool }

func (fake) Load(context.Context) (config.Preferences, error) {
	return config.Preferences{Provider: "gemini", CredentialStore: "file"}, nil
}
func (f fake) Save(context.Context, config.Preferences) error {
	if f.fail {
		return os.ErrPermission
	}
	return nil
}
func (fake) List(context.Context, string) ([]string, error) { return []string{"flash"}, nil }
func TestRollback(t *testing.T) {
	c := t.Context()
	m := &credentials.MemoryStore{}
	m.Set(c, "gemini", "previous")
	s := New(fake{true}, m, fake{})
	s.Models(c, "candidate")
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
	s := New(fake{true}, &credentials.MemoryStore{}, fake{})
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
