// Package provider coordinates a single interactive provider session.
package provider

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"os"
	"slices"
)

type CredentialStore interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string) error
	Delete(context.Context, string) error
}
type Catalog interface {
	List(context.Context, string) ([]string, error)
}
type Settings interface {
	Load(context.Context) (config.Preferences, error)
	Save(context.Context, config.Preferences) error
}
type Service struct {
	prefs     Settings
	file      CredentialStore
	memory    credentials.MemoryStore
	catalog   Catalog
	temporary *config.Preferences
	pending   string
	models    []string
}

func New(p Settings, f CredentialStore, c Catalog) *Service {
	return &Service{prefs: p, file: f, catalog: c}
}
func (s *Service) Providers() []string { return []string{"gemini"} }
func (s *Service) store(p config.Preferences) CredentialStore {
	if p.CredentialStore == "memory" {
		return &s.memory
	}
	return s.file
}
func (s *Service) preferences(ctx context.Context) (config.Preferences, error) {
	if s.temporary != nil {
		return *s.temporary, nil
	}
	return s.prefs.Load(ctx)
}
func (s *Service) Status(ctx context.Context) (config.Preferences, bool, error) {
	p, e := s.preferences(ctx)
	if e != nil {
		return p, false, e
	}
	_, e = s.store(p).Get(ctx, p.Provider)
	if e == os.ErrNotExist {
		return p, false, nil
	}
	return p, e == nil, e
}
func (s *Service) Models(ctx context.Context, key string) ([]string, error) {
	s.pending = ""
	s.models = nil
	candidate := key
	if key == "" {
		p, e := s.preferences(ctx)
		if e != nil {
			return nil, e
		}
		key, e = s.store(p).Get(ctx, p.Provider)
		if e != nil {
			return nil, e
		}
	}
	m, e := s.catalog.List(ctx, key)
	if e != nil {
		return nil, e
	}
	s.pending = candidate
	s.models = slices.Clone(m)
	return m, nil
}

var ErrRestore = errors.New("credential restoration failed")

func (s *Service) Select(ctx context.Context, model string, persist bool) error {
	if !slices.Contains(s.models, model) {
		return errors.New("unknown model")
	}
	p, e := s.preferences(ctx)
	if e != nil {
		return e
	}
	p.Model = model
	if s.pending == "" {
		if s.temporary != nil {
			s.temporary = &p
			return nil
		}
		return s.prefs.Save(ctx, p)
	}
	defer func() { s.pending = "" }()
	p.CredentialStore = "memory"
	if persist {
		p.CredentialStore = "file"
	}
	store := s.store(p)
	old, e := store.Get(ctx, p.Provider)
	if e != nil && e != os.ErrNotExist {
		return e
	}
	if e = store.Set(ctx, p.Provider, s.pending); e != nil {
		return e
	}
	// A temporary login never replaces a saved connection.
	if !persist {
		if _, err := s.file.Get(ctx, p.Provider); err == nil {
			s.temporary = &p
			return nil
		} else if err != os.ErrNotExist {
			return err
		}
	}
	if e = s.prefs.Save(ctx, p); e != nil {
		undo := context.WithoutCancel(ctx)
		var err error
		if old == "" {
			err = store.Delete(undo, p.Provider)
		} else {
			err = store.Set(undo, p.Provider, old)
		}
		if err != nil {
			return ErrRestore
		}
	}
	if e == nil {
		s.temporary = nil
	}
	return e
}
func (s *Service) Logout(ctx context.Context) error {
	s.pending = ""
	s.models = nil
	s.temporary = nil
	if e := s.memory.Delete(ctx, "gemini"); e != nil {
		return e
	}
	if _, e := s.file.Get(ctx, "gemini"); e == os.ErrNotExist {
		return nil
	} else if e != nil {
		return e
	}
	return s.file.Delete(ctx, "gemini")
}
func (s *Service) Client(ctx context.Context) (*chatcompletions.Client, error) {
	p, e := s.preferences(ctx)
	if e != nil {
		return nil, e
	}
	key, e := s.store(p).Get(ctx, p.Provider)
	if e != nil {
		return nil, e
	}
	return chatcompletions.New(chatcompletions.Config{Provider: "gemini", BaseURL: config.GeminiBaseURL, Model: p.Model, APIKey: key})
}

var ErrUnavailableModel = errors.New("model not listed")

// ReviewClient validates overrides without changing preferences or storing the key.
func (s *Service) ReviewClient(ctx context.Context, override, key string) (*chatcompletions.Client, error) {
	if override == "" && key == "" {
		return s.Client(ctx)
	}
	p, e := s.preferences(ctx)
	if e != nil {
		return nil, e
	}
	if key == "" {
		key, e = s.store(p).Get(ctx, p.Provider)
		if e != nil {
			return nil, e
		}
	}
	if override != "" {
		p.Model = override
	}
	models, e := s.catalog.List(ctx, key)
	if e != nil {
		return nil, e
	}
	if !slices.Contains(models, p.Model) {
		return nil, ErrUnavailableModel
	}
	return chatcompletions.New(chatcompletions.Config{Provider: p.Provider, BaseURL: config.GeminiBaseURL, Model: p.Model, APIKey: key})
}
