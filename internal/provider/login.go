package provider

import (
	"context"
	"os"
	"slices"
)

// LoginAttempt is single-use. Its identity distinguishes late catalog replies
// from the current login even when both use the same provider.
type LoginAttempt struct {
	service       *Service
	ctx           context.Context
	cancel        context.CancelFunc
	provider, key string
	models        []string
}

// Caller holds loginMu. Catalog I/O runs outside this lock.
func (s *Service) invalidateLogin() {
	if a := s.active; a != nil {
		s.active = nil
		a.key = ""
		a.cancel()
	}
}

// BeginLogin uses ctx for the lifetime of the attempt, including model selection.
func (s *Service) BeginLogin(ctx context.Context, id, key string) (*LoginAttempt, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if id == "" || key == "" || len(key) > 4096 {
		return nil, ErrCatalog
	}
	return s.begin(ctx, id, key)
}

// BeginModelSelection binds the displayed catalog to the active connection.
// The attempt never receives the stored credential.
func (s *Service) BeginModelSelection(ctx context.Context) (*LoginAttempt, error) {
	return s.begin(ctx, "", "")
}
func (s *Service) begin(ctx context.Context, id, key string) (*LoginAttempt, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	life, cancel := context.WithCancel(ctx)
	a := &LoginAttempt{service: s, ctx: life, cancel: cancel, provider: id}
	s.loginMu.Lock()
	if life.Err() != nil {
		s.loginMu.Unlock()
		cancel()
		return nil, life.Err()
	}
	if id == "" {
		p, e := s.preferencesLocked(ctx)
		if e != nil {
			s.loginMu.Unlock()
			cancel()
			return nil, e
		}
		id = p.Provider
		a.provider = id
	}
	s.invalidateLogin()
	s.active = a
	s.loginMu.Unlock()
	context.AfterFunc(life, a.Cancel)
	models, e := s.Models(life, id, key)
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	if life.Err() != nil {
		return nil, life.Err()
	}
	if e != nil {
		s.invalidateLogin()
		return nil, e
	}
	a.models = models
	if len(models) > 0 {
		a.key = key
	} else {
		s.invalidateLogin()
	}
	return a, nil
}
func (a *LoginAttempt) Models() []string { return slices.Clone(a.models) }
func (a *LoginAttempt) Cancel() {
	a.cancel()
	s := a.service
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	if s.active == a {
		s.invalidateLogin()
	}
}

func (a *LoginAttempt) Commit(ctx context.Context, model string, persist bool) error {
	s := a.service
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	if s.active != a {
		return context.Canceled
	}
	defer s.invalidateLogin()
	if a.ctx.Err() != nil {
		return a.ctx.Err()
	}
	if !slices.Contains(a.models, model) {
		return ErrUnavailableModel
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()
	p, e := s.preferencesLocked(ctx)
	if e != nil {
		return e
	}
	if a.key == "" {
		if p.Provider != a.provider || persist {
			return ErrUnavailableModel
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if a.ctx.Err() != nil {
			return a.ctx.Err()
		}
		p.Model = model
		if s.temporary != nil {
			s.temporary = &p
			return nil
		}
		return s.prefs.Save(ctx, p)
	}
	// Resolve temporary storage before changing either credential store.
	temporary := false
	if !persist {
		for _, id := range []string{a.provider, p.Provider} {
			if id == "" {
				continue
			}
			if _, err := s.file.Get(ctx, id); err == nil {
				temporary = true
				break
			} else if err != os.ErrNotExist {
				return err
			}
		}
	}
	p.Provider, p.Model, p.CredentialStore = a.provider, model, "memory"
	if persist {
		p.CredentialStore = "file"
	}
	store := s.store(p)
	old, e := store.Get(ctx, p.Provider)
	if e != nil && e != os.ErrNotExist {
		return e
	}
	missing := e == os.ErrNotExist
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if a.ctx.Err() != nil {
		return a.ctx.Err()
	}
	if e = store.Set(ctx, p.Provider, a.key); e != nil {
		return e
	}
	// Once preferences are published, a subsequent cancellation cannot undo them.
	switch {
	case ctx.Err() != nil:
		e = ctx.Err()
	case a.ctx.Err() != nil:
		e = a.ctx.Err()
	case temporary:
		s.temporary = &p
		return nil
	default:
		e = s.prefs.Save(ctx, p)
	}
	if e == nil {
		s.temporary = nil
		return nil
	}
	undo := context.WithoutCancel(ctx)
	var restore error
	if missing {
		restore = store.Delete(undo, p.Provider)
	} else {
		restore = store.Set(undo, p.Provider, old)
	}
	if restore != nil {
		return ErrRestore
	}
	return e
}

func (s *Service) SelectModel(ctx context.Context, model string) error {
	a, e := s.BeginModelSelection(ctx)
	if e != nil {
		return e
	}
	defer a.Cancel()
	return a.Commit(ctx, model, false)
}
