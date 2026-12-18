package provider_test

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider"
	"testing"
)

type catalogFunc func(context.Context, string) ([]string, error)

func (f catalogFunc) List(c context.Context, k string) ([]string, error) { return f(c, k) }

func TestLateCatalog(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	cat := catalogFunc(func(ctx context.Context, k string) ([]string, error) {
		if k == "first" {
			close(started)
			<-release
		}
		return []string{"flash"}, nil
	})
	store := &credentials.MemoryStore{}
	s := provider.New(&fake{}, store, testRegistry(t, map[string]provider.Catalog{"gemini": cat}))
	ctx := t.Context()
	done := make(chan error, 1)
	go func() { _, e := s.BeginLogin(ctx, "gemini", "first"); done <- e }()
	<-started
	a, e := s.BeginLogin(ctx, "gemini", "second")
	close(release)
	if e != nil || <-done != context.Canceled {
		t.Fatal("late result accepted")
	}
	if _, e = s.Models(ctx, "gemini", "unrelated"); e != nil {
		t.Fatal(e)
	}
	if e = a.Commit(ctx, "flash", true); e != nil {
		t.Fatal(e)
	}
	if k, _ := store.Get(ctx, "gemini"); k != "second" {
		t.Fatal("wrong connection")
	}
	if a.Commit(ctx, "flash", true) == nil {
		t.Fatal("reused login")
	}
}

type cancelStore struct {
	credentials.MemoryStore
	cancel context.CancelFunc
}

func (s *cancelStore) Set(ctx context.Context, id, key string) error {
	e := s.MemoryStore.Set(ctx, id, key)
	if key == "candidate" {
		s.cancel()
	}
	return e
}
func TestLoginCancellation(t *testing.T) {
	ctx := t.Context()
	commit, cancel := context.WithCancel(ctx)
	defer cancel()
	store := &cancelStore{cancel: cancel}
	store.Set(ctx, "gemini", "saved")
	f := &fake{}
	s := provider.New(f, store, testRegistry(t, map[string]provider.Catalog{"gemini": f}))
	begin := func() *provider.LoginAttempt {
		a, e := s.BeginLogin(ctx, "gemini", "candidate")
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	a := begin()
	a.Cancel()
	a.Cancel()
	if a.Commit(ctx, "flash", true) != context.Canceled {
		t.Fatal("accepted cancelled attempt")
	}
	a = begin()
	a.Models()[0] = "other"
	if a.Commit(ctx, "other", true) != provider.ErrUnavailableModel {
		t.Fatal("accepted unlisted model")
	}
	if begin().Commit(commit, "flash", true) != context.Canceled {
		t.Fatal("expected rollback")
	}
	if k, _ := store.Get(ctx, "gemini"); k != "saved" || f.prefs.Provider != "" {
		t.Fatal("lost original connection")
	}
	if e := begin().Commit(ctx, "flash", false); e != nil {
		t.Fatal(e)
	}
	if k, _ := store.Get(ctx, "gemini"); k != "saved" || f.prefs.Provider != "" {
		t.Fatal("temporary login persisted")
	}
	a = begin()
	if s.Logout(ctx) != nil || a.Commit(ctx, "flash", true) != context.Canceled {
		t.Fatal("logout retained attempt")
	}
}

func TestCancelledCatalog(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cat := catalogFunc(func(c context.Context, _ string) ([]string, error) {
		cancel()
		<-c.Done()
		return []string{"flash"}, nil
	})
	s := provider.New(&fake{}, &credentials.MemoryStore{}, testRegistry(t, map[string]provider.Catalog{"gemini": cat}))
	if a, e := s.BeginLogin(ctx, "gemini", "candidate"); a != nil || e != context.Canceled {
		t.Fatal("cancelled catalog accepted")
	}
}

func TestModelSelection(t *testing.T) {
	ctx := t.Context()
	f := &fake{models: []string{"flash", "other"}}
	store := &credentials.MemoryStore{}
	store.Set(ctx, "gemini", "saved")
	s := provider.New(f, store, testRegistry(t, map[string]provider.Catalog{"gemini": f}))
	if e := s.SelectModel(ctx, "other"); e != nil || f.prefs.Model != "other" {
		t.Fatal("model selection failed")
	}
	if e := s.SelectModel(ctx, "missing"); e != provider.ErrUnavailableModel || f.prefs.Model != "other" {
		t.Fatal("invalid model selection")
	}
}
