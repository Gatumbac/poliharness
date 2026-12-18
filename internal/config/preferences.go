package config

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
	"regexp"
	"strings"
)

type Preferences struct {
	Version         int    `json:"version"`
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	CredentialStore string `json:"credentialStore"`
}
type Settings struct{ Dir private.Dir }

var (
	geminiModelID     = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$")
	openRouterModelID = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}/[a-zA-Z0-9][a-zA-Z0-9._:-]{0,63}$")
)

func ValidModel(provider, model string) bool {
	if len(model) == 0 || len(model) > 128 || strings.Contains(model, "..") {
		return false
	}
	switch provider {
	case "gemini", "deepseek":
		return geminiModelID.MatchString(model)
	case "openrouter":
		return openRouterModelID.MatchString(model) && !strings.HasSuffix(model, ":")
	default:
		return false
	}
}

func (p Preferences) valid() bool {
	return p.Version == 1 && ValidModel(p.Provider, p.Model) && (p.CredentialStore == "file" || p.CredentialStore == "memory")
}
func readPrefs(r *os.Root) (Preferences, error) {
	var p Preferences
	e := private.Read(r, "config.json", &p)
	if e == nil && !p.valid() {
		e = private.ErrUnsafe
	}
	return p, e
}
func (s Settings) Load(ctx context.Context) (p Preferences, e error) {
	e = s.Dir.With(ctx, false, func(r *os.Root) error { var err error; p, err = readPrefs(r); return err })
	if e == os.ErrNotExist {
		return Preferences{1, "gemini", "gemini-3.5-flash-lite", "memory"}, nil
	}
	return
}
func (s Settings) Save(ctx context.Context, p Preferences) error {
	if !p.valid() {
		return private.ErrUnsafe
	}
	return s.Dir.With(ctx, true, func(r *os.Root) error {
		if _, e := readPrefs(r); e != nil && e != os.ErrNotExist {
			return e
		}
		return private.Write(ctx, r, "config.json", p)
	})
}
