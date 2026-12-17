package credentials

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
	"testing"
)

func TestStores(t *testing.T) {
	d := t.TempDir() + "/p"
	f := FileStore{private.Dir(d)}
	for _, s := range []interface {
		Get(context.Context, string) (string, error)
		Set(context.Context, string, string) error
		Delete(context.Context, string) error
	}{f, &MemoryStore{}} {
		c := t.Context()
		for _, p := range []string{"a", "b", "a"} {
			if e := s.Set(c, p, "synthetic"); e != nil {
				t.Fatal(e)
			}
		}
		if s.Delete(c, "a") != nil {
			t.Fatal("delete")
		}
		if _, e := s.Get(c, "a"); e != os.ErrNotExist {
			t.Fatal(e)
		}
		if k, e := s.Get(c, "b"); e != nil || k != "synthetic" {
			t.Fatal(e)
		}
		ctx, cancel := context.WithCancel(c)
		cancel()
		if s.Delete(ctx, "b") == nil {
			t.Fatal("ignored cancellation")
		}
	}
	p := d + "/" + filename
	os.Chmod(p, 0644)
	if f.Set(t.Context(), "a", "test") == nil {
		t.Fatal("permissions")
	}
	os.Chmod(p, 0600)
	os.Link(p, p+".copy")
	if f.Delete(t.Context(), "b") == nil {
		t.Fatal("hard link")
	}
	os.Remove(p)
	os.Symlink(p+".copy", p)
	if _, e := f.Get(t.Context(), "b"); e == nil {
		t.Fatal("symlink")
	}
}
