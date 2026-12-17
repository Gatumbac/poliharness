package config

import (
	"bytes"
	"context"
	"encoding/json"
	w "github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"time"
)

type Store struct{ dir string }
type document struct {
	Version int      `json:"version"`
	Links   []w.Link `json:"links"`
}

func New(project string) (*Store, error) {
	dir, e := os.UserConfigDir()
	if e != nil || !filepath.IsAbs(dir) {
		return nil, w.ErrDenied
	}
	root, err := filepath.Abs(project)
	if err != nil {
		return nil, w.ErrDenied
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, w.ErrDenied
	}
	target := filepath.Join(dir, "poliharness")
	// Resolve the nearest existing ancestor before creating any configuration directory.
	for p := target; ; p = filepath.Dir(p) {
		actual, err := filepath.EvalSymlinks(p)
		if os.IsNotExist(err) && p != filepath.Dir(p) {
			continue
		}
		if err != nil {
			return nil, w.ErrDenied
		}
		rel, err := filepath.Rel(root, actual)
		if err != nil || filepath.IsLocal(rel) {
			return nil, w.ErrDenied
		}
		break
	}
	return &Store{target}, nil
}
func (s *Store) Load(ctx context.Context) ([]w.Link, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if info, err := os.Lstat(s.dir); err == nil && (!info.IsDir() || info.Mode().Perm()&077 != 0) {
		return nil, w.ErrDenied
	}
	p := filepath.Join(s.dir, "links.json")
	info, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return []w.Link{}, nil
	}
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&077 != 0 {
		return nil, w.ErrDenied
	}
	data, e := os.ReadFile(p)
	if e != nil {
		return nil, w.ErrDenied
	}
	var d document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if !json.Valid(data) || decoder.Decode(&d) != nil || d.Version != 1 || d.Links == nil {
		return nil, w.ErrDenied
	}
	seen := map[w.Key]bool{}
	for _, l := range d.Links {
		if l.DirectoryID == "" || !filepath.IsAbs(l.Workspace) || l.Course == "" || l.Assignment == "" || l.Source == "" || l.Account == "" || l.Scopes == nil || seen[l.Key] {
			return nil, w.ErrDenied
		}
		seen[l.Key] = true
	}
	return d.Links, nil
}
func (s *Store) Update(ctx context.Context, change func([]w.Link) ([]w.Link, error)) error {
	if os.MkdirAll(s.dir, 0700) != nil {
		return w.ErrDenied
	}
	info, e := os.Lstat(s.dir)
	if e != nil || !info.IsDir() || info.Mode().Perm()&077 != 0 {
		return w.ErrDenied
	}
	// Lock the directory because the data file is replaced on each commit.
	lock, e := os.Open(s.dir)
	if e != nil {
		return w.ErrDenied
	}
	defer lock.Close()
	for {
		e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if e == nil {
			break
		}
		if e != syscall.EWOULDBLOCK {
			return w.ErrDenied
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
	all, e := s.Load(ctx)
	if e != nil {
		return e
	}
	next, e := change(append([]w.Link{}, all...))
	if e != nil {
		return e
	}
	if reflect.DeepEqual(all, next) {
		return nil
	}
	f, e := os.CreateTemp(s.dir, ".links-*")
	if e != nil {
		return w.ErrDenied
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(document{1, next})
	if f.Close() != nil || e != nil {
		return w.ErrDenied
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, "links.json"))
}
