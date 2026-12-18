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
	"sync"
)

var (
	ErrCatalog          = errors.New("catalog unavailable")
	ErrUnknownProvider  = errors.New("unsupported provider")
	ErrRestore          = errors.New("credential restoration failed")
	ErrUnavailableModel = errors.New("model not listed")
)

type CatalogStatus int

func (s CatalogStatus) Error() string { return "catalog request rejected" }

func classifyCatalogError(ctx context.Context, err error) error {
	if err == nil || ctx.Err() != nil {
		return err
	}
	var status interface{ HTTPStatus() int }
	if errors.As(err, &status) {
		return CatalogStatus(status.HTTPStatus())
	}
	return ErrCatalog
}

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
	registry  Registry
	temporary *config.Preferences
	loginMu   sync.Mutex
	active    *LoginAttempt
}

func New(p Settings, f CredentialStore, registry Registry) *Service {
	return &Service{prefs: p, file: f, registry: registry}
}

func (s *Service) Providers() []Info { return slices.Clone(s.registry.ordered) }
func (s *Service) Provider(id string) (Info, bool) {
	d, ok := s.registry.entries[id]
	return d.Info, ok
}

func (s *Service) store(p config.Preferences) CredentialStore {
	if p.CredentialStore == "memory" {
		return &s.memory
	}
	return s.file
}
func (s *Service) preferences(ctx context.Context) (config.Preferences, error) {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	return s.preferencesLocked(ctx)
}

func (s *Service) preferencesLocked(ctx context.Context) (config.Preferences, error) {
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
	if p.Provider == "" {
		return p, false, nil
	}
	_, e = s.store(p).Get(ctx, p.Provider)
	if e == os.ErrNotExist {
		return p, false, nil
	}
	return p, e == nil, e
}

func (s *Service) Models(ctx context.Context, providerName, key string) ([]string, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if providerName == "" || key == "" {
		p, e := s.preferences(ctx)
		if e != nil {
			return nil, e
		}
		if providerName == "" {
			providerName = p.Provider
		}
		if _, ok := s.Provider(providerName); !ok {
			return nil, ErrUnknownProvider
		}
		if key == "" {
			store := s.file
			if providerName == p.Provider {
				store = s.store(p)
			}
			key, e = store.Get(ctx, providerName)
			if e != nil {
				return nil, e
			}
		}
	}
	cat := s.registry.entries[providerName].Catalog
	if cat == nil {
		return nil, ErrUnknownProvider
	}
	m, e := cat.List(ctx, key)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if e != nil {
		return nil, classifyCatalogError(ctx, e)
	}
	for _, model := range m {
		if !s.registry.ValidModel(providerName, model) {
			return nil, ErrCatalog
		}
	}
	return slices.Clone(m), nil
}
func (s *Service) Logout(ctx context.Context) error {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	s.invalidateLogin()
	s.temporary = nil
	p, e := s.prefs.Load(ctx)
	if e != nil {
		return e
	}
	if p.Provider == "" {
		return nil
	}
	if e := s.memory.Delete(ctx, p.Provider); e != nil {
		return e
	}
	if _, e := s.file.Get(ctx, p.Provider); e == os.ErrNotExist {
		return nil
	} else if e != nil {
		return e
	}
	return s.file.Delete(ctx, p.Provider)
}
func (s *Service) Client(ctx context.Context) (*chatcompletions.Client, error) {
	p, e := s.preferences(ctx)
	if e != nil {
		return nil, e
	}
	baseURL, e := s.registry.BaseURL(p.Provider)
	if e != nil {
		return nil, e
	}
	key, e := s.store(p).Get(ctx, p.Provider)
	if e != nil {
		return nil, e
	}
	return chatcompletions.New(chatcompletions.Config{Provider: p.Provider, BaseURL: baseURL, Model: p.Model, APIKey: key})
}

// ReviewClient validates overrides without changing preferences or storing the key.
func (s *Service) ReviewClient(ctx context.Context, override, key string) (*chatcompletions.Client, error) {
	if override == "" && key == "" {
		return s.Client(ctx)
	}
	p, e := s.preferences(ctx)
	if e != nil {
		return nil, e
	}
	baseURL, e := s.registry.BaseURL(p.Provider)
	if e != nil {
		return nil, e
	}
	cat := s.registry.entries[p.Provider].Catalog
	if cat == nil {
		return nil, ErrUnknownProvider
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
	models, e := cat.List(ctx, key)
	if e != nil {
		return nil, classifyCatalogError(ctx, e)
	}
	if !s.registry.ValidModel(p.Provider, p.Model) || !slices.Contains(models, p.Model) {
		return nil, ErrUnavailableModel
	}
	return chatcompletions.New(chatcompletions.Config{Provider: p.Provider, BaseURL: baseURL, Model: p.Model, APIKey: key})
}

// EndTemporary drops only process-local access, revealing any saved account.
func (s *Service) EndTemporary(ctx context.Context) error {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	s.invalidateLogin()
	p, e := s.preferencesLocked(ctx)
	if e != nil {
		return e
	}
	if p.CredentialStore != "memory" {
		return ErrUnavailableModel
	}
	if e = s.memory.Delete(ctx, p.Provider); e != nil {
		return e
	}
	s.temporary = nil
	return nil
}
