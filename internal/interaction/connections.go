package interaction

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"slices"
	"strings"
	"unicode"
)

// Connections is owned by one interactive loop. Operations are serialized.
type Connections struct {
	OpenCampusSettings func()
	CampusPanel        func(AcademicAccess) Coursework
	Campus             *AcademicSession
	Directory          func() (private.Dir, error)
	New                func() (*provider.Service, error)
	service            *provider.Service
	attempt            *provider.LoginAttempt
}
type Account struct {
	Providers       []provider.Info
	Active          provider.Info
	Model           string
	Present, Memory bool
}

func (c *Connections) Status(ctx context.Context) (a Account, e error) {
	if c.service == nil {
		c.service, e = c.New()
		if e != nil {
			return
		}
	}
	s := c.service
	a.Providers = s.Providers()
	p, ok, e := s.Status(ctx)
	if e != nil {
		return a, e
	}
	a.Active, _ = s.Provider(p.Provider)
	a.Model = p.Model
	a.Memory = p.CredentialStore == "memory"
	a.Present = ok
	return
}
func (c *Connections) Cancel() {
	if c.attempt != nil {
		c.attempt.Cancel()
		c.attempt = nil
	}
}

var ErrEmpty = errors.New("empty catalog")

func (c *Connections) Catalog(ctx context.Context, id string, secret []byte) ([]string, error) {
	defer clear(secret)
	c.Cancel()
	var e error
	if id == "" {
		c.attempt, e = c.service.BeginModelSelection(ctx)
	} else {
		c.attempt, e = c.service.BeginLogin(ctx, id, string(secret))
	}
	if e != nil {
		return nil, e
	}
	models := c.attempt.Models()
	if len(models) == 0 {
		c.Cancel()
		return nil, ErrEmpty
	}
	seen := map[string]bool{}
	for _, m := range models {
		if m == "" || strings.IndexFunc(m, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 || len(secret) > 0 && strings.Contains(m, string(secret)) {
			c.Cancel()
			return nil, provider.ErrCatalog
		}
	}
	return slices.DeleteFunc(models, func(m string) bool { dup := seen[m]; seen[m] = true; return dup }), nil
}
func (c *Connections) Commit(ctx context.Context, id string, persist bool) error {
	if c.attempt == nil {
		return context.Canceled
	}
	defer c.Cancel()
	return c.attempt.Commit(ctx, id, persist)
}
func (c *Connections) Disconnect(ctx context.Context, a Account) error {
	c.Cancel()
	current, e := c.Status(ctx)
	if e != nil {
		return e
	}
	if current.Active.ID != a.Active.ID || current.Memory != a.Memory {
		return context.Canceled
	}
	if a.Memory {
		return c.service.EndTemporary(ctx)
	}
	return c.service.Logout(ctx)
}
func (c *Connections) Onboarding(ctx context.Context) (config.Onboarding, error) {
	d, e := c.Directory()
	if e != nil {
		return config.Onboarding{}, e
	}
	return config.LoadOnboarding(ctx, d)
}
func (c *Connections) Complete(ctx context.Context, source, observed string) error {
	d, e := c.Directory()
	if e != nil {
		return e
	}
	return config.SaveOnboarding(ctx, d, source, observed)
}

// ConversationProvider borrows the terminal's account, including temporary keys.
// The terminal serializes opening with connection mutations.
func (c *Connections) ConversationProvider() (*provider.Service, error) {
	if c.service == nil {
		return nil, provider.ErrUnknownProvider
	}
	return c.service, nil
}
