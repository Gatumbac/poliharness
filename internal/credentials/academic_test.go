package credentials

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/private"
)

type academicStore interface {
	Load(context.Context) (AcademicCredential, error)
	Save(context.Context, AcademicCredential) (AcademicCredential, error)
	Delete(context.Context, string) error
}

func sample() AcademicCredential {
	return AcademicCredential{Source: academic.ESPOL, AccountID: "9007199254740993", Token: "synthetic-secret"}
}

func TestAcademicStores(t *testing.T) {
	ctx := t.Context()
	dir := private.Dir(t.TempDir() + "/private")
	for _, s := range []academicStore{&AcademicMemoryStore{}, AcademicFileStore{dir}} {
		if _, err := s.Load(ctx); err != os.ErrNotExist {
			t.Fatal("expected absence")
		}
		for _, token := range []string{"", "two words", "bad\n", strings.Repeat("a", 4097)} {
			c := sample()
			c.Token = token
			if _, err := s.Save(ctx, c); err != private.ErrUnsafe {
				t.Fatal("unsafe token")
			}
		}
		for _, account := range []string{"", "0", "012", "x"} {
			c := sample()
			c.AccountID = account
			if _, err := s.Save(ctx, c); err != private.ErrUnsafe {
				t.Fatal("unsafe identity")
			}
		}
		c, err := s.Save(ctx, sample())
		if err != nil || c.Revision == "" {
			t.Fatal("save", err)
		}
		if _, ok := s.(*AcademicMemoryStore); ok {
			if _, err := os.Stat(string(dir)); !os.IsNotExist(err) {
				t.Fatal("unexpected persistence")
			}
		}
		b, err := json.Marshal(c)
		if err != nil || strings.Contains(fmt.Sprintf("%s %v %#v", b, c, c), c.Token) {
			t.Fatal("credential disclosed")
		}
		foreign := c
		foreign.AccountID = "42"
		if _, err := s.Save(ctx, foreign); err != ErrConflict {
			t.Fatal("foreign replacement")
		}
		stopped, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := s.Save(stopped, c); err != context.Canceled || s.Delete(stopped, c.Revision) != context.Canceled {
			t.Fatal("cancellation")
		}
		if got, err := s.Load(ctx); err != nil || got != c {
			t.Fatal("lost original")
		}
		c.Token = "replacement"
		results := make(chan error, 2)
		for range 2 {
			go func() { _, err := s.Save(ctx, c); results <- err }()
		}
		x, y := <-results, <-results
		if !(x == nil && y == ErrConflict || y == nil && x == ErrConflict) {
			t.Fatal("concurrent update", x, y)
		}
		if s.Delete(ctx, c.Revision) != ErrConflict {
			t.Fatal("stale deletion")
		}
		got, err := s.Load(ctx)
		if err != nil || got.Token != c.Token || got.Revision == c.Revision {
			t.Fatal("replacement")
		}
		if s.Delete(ctx, got.Revision) != nil || s.Delete(ctx, got.Revision) != nil {
			t.Fatal("delete")
		}
		if _, err := s.Load(ctx); err != os.ErrNotExist {
			t.Fatal("still present")
		}
	}
}

func TestAcademicFiles(t *testing.T) {
	ctx := t.Context()
	dir := private.Dir(t.TempDir() + "/private")
	s := AcademicFileStore{dir}
	ai := FileStore{dir}
	c, err := s.Save(ctx, sample())
	if err != nil {
		t.Fatal(err)
	}
	p := string(dir) + "/" + academicFilename
	for path, mode := range map[string]os.FileMode{string(dir): 0700, p: 0600} {
		if i, err := os.Stat(path); err != nil || i.Mode().Perm() != mode {
			t.Fatal("permissions")
		}
	}
	if ai.Set(ctx, "test", "fixture") != nil || ai.Delete(ctx, "test") != nil {
		t.Fatal("provider")
	}
	tmp := string(dir) + "/." + academicFilename + ".tmp"
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(tmp, nil, 0600))
	if _, err := s.Save(ctx, c); err == nil {
		t.Fatal("expected write failure")
	}
	must(os.Remove(tmp))
	if got, err := (AcademicFileStore{dir}).Load(ctx); err != nil || got != c {
		t.Fatal("reopen")
	}
	must(ai.Set(ctx, "test", "fixture"))
	must(s.Delete(ctx, c.Revision))
	if key, err := ai.Get(ctx, "test"); err != nil || key != "fixture" {
		t.Fatal("provider lost")
	}
	reject := func() {
		if _, err := s.Load(ctx); err != private.ErrUnsafe {
			t.Fatal("unsafe read")
		}
		if _, err := s.Save(ctx, sample()); err != private.ErrUnsafe {
			t.Fatal("unsafe overwrite")
		}
		if s.Delete(ctx, "") != private.ErrUnsafe {
			t.Fatal("unsafe deletion")
		}
	}
	for _, body := range []string{"{", `{"version":2}`, `{"version":1,"extra":true}`} {
		must(os.WriteFile(p, []byte(body), 0600))
		reject()
	}
	must(os.Remove(p))
	_, err = s.Save(ctx, sample())
	must(err)
	must(os.Chmod(p, 0644))
	reject()
	must(os.Chmod(p, 0600))
	must(os.Link(p, p+".copy"))
	reject()
	must(os.Remove(p))
	must(os.Symlink(p+".copy", p))
	reject()
}
