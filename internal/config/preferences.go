package config

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
)

type Preferences struct {
	Version         int    `json:"version"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	CredentialStore string `json:"credentialStore"`
}
type Settings struct {
	Dir        private.Dir
	ValidModel func(string, string) bool
}

func (s Settings) valid(p Preferences) bool {
	return p.Version == 1 && s.ValidModel != nil && s.ValidModel(p.Provider, p.Model) && (p.CredentialStore == "file" || p.CredentialStore == "memory")
}
func (s Settings) readPrefs(r *os.Root) (Preferences, error) {
	var p Preferences
	e := private.Read(r, "config.json", &p)
	if e == nil && !s.valid(p) {
		e = private.ErrUnsafe
	}
	return p, e
}
func (s Settings) Load(ctx context.Context) (p Preferences, e error) {
	e = s.Dir.With(ctx, false, func(r *os.Root) error { var err error; p, err = s.readPrefs(r); return err })
	if e == os.ErrNotExist {
		return Preferences{1, "", "", "memory"}, nil
	}
	return
}
func (s Settings) Save(ctx context.Context, p Preferences) error {
	if !s.valid(p) {
		return private.ErrUnsafe
	}
	return s.Dir.With(ctx, true, func(r *os.Root) error {
		if _, e := s.readPrefs(r); e != nil && e != os.ErrNotExist {
			return e
		}
		return private.Write(ctx, r, "config.json", p)
	})
}
