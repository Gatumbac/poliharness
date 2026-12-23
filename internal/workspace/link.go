package workspace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

var ErrDenied = errors.New("access denied")
var ErrConflict = errors.New("different scopes")
var ErrMissing = errors.New("link missing")

type Key struct {
	Workspace  string `json:"workspace"`
	Source     string `json:"source_id"`
	Account    string `json:"account_id"`
	Course     string `json:"course_id"`
	Assignment string `json:"assignment_id"`
}

func identity(root *os.Root) string {
	info, e := root.Stat(".")
	if e != nil {
		return ""
	}
	st := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", st.Dev, st.Ino)
}

type Link struct {
	DirectoryID string `json:"directory_id"`
	Key
	Scopes []string `json:"scopes"`
}
type LinkStore interface {
	Load(context.Context) ([]Link, error)
	Update(context.Context, func([]Link) ([]Link, error)) error
}
type Service struct {
	store                 LinkStore
	root, source, account string
}

func New(store LinkStore, path, source, account string) (*Service, error) {
	if source == "" || account == "" {
		return nil, ErrDenied
	}
	s, e := NewLocal(store, path)
	if e != nil {
		return nil, e
	}
	s.source, s.account = source, account
	return s, nil
}

// NewLocal checks existing scope restrictions without requiring an LMS account.
func NewLocal(store LinkStore, path string) (*Service, error) {
	p, e := filepath.Abs(path)
	if e != nil {
		return nil, ErrDenied
	}
	p, e = filepath.EvalSymlinks(p)
	if e != nil || store == nil {
		return nil, ErrDenied
	}
	return &Service{store: store, root: p}, nil
}
func (s *Service) Link(ctx context.Context, course, id string, paths []string, replace bool) error {
	if s.source == "" || course == "" || id == "" {
		return ErrDenied
	}
	root, e := os.OpenRoot(s.root)
	if e != nil {
		return ErrDenied
	}
	defer root.Close()
	scopes := []string{}
	for _, p := range paths {
		if !filepath.IsLocal(p) || slices.Contains(strings.Split(p, "/"), "..") {
			return ErrDenied
		}
		p = filepath.Clean(p)
		if !allowed(root, p) {
			return ErrDenied
		}
		scopes = append(scopes, p)
	}
	slices.Sort(scopes)
	l := Link{identity(root), Key{s.root, s.source, s.account, course, id}, slices.Compact(scopes)}
	return s.store.Update(ctx, func(all []Link) ([]Link, error) {
		for i, v := range all {
			if v.Key == l.Key {
				if !replace && (v.DirectoryID != l.DirectoryID || !slices.Equal(v.Scopes, l.Scopes)) {
					return nil, ErrConflict
				}
				all[i] = l
				return all, nil
			}
		}
		return append(all, l), nil
	})
}
func (s *Service) Unlink(ctx context.Context, course, id string) error {
	if s.source == "" {
		return ErrDenied
	}
	return s.store.Update(ctx, func(all []Link) ([]Link, error) {
		for i, v := range all {
			if v.Key == (Key{s.root, s.source, s.account, course, id}) {
				return slices.Delete(all, i, i+1), nil
			}
		}
		return nil, ErrMissing
	})
}
func (s *Service) Status(ctx context.Context) ([]Link, bool, error) {
	links, inherited, err := s.nearest(ctx)
	if s.source == "" {
		return nil, inherited, err
	}
	return links, inherited, err
}

// LocalChoices exposes scope labels only. The selected scope is resolved
// again and confirmed before any temporary reader is returned.
func (s *Service) LocalChoices(ctx context.Context) ([]Link, bool, error) {
	if s.source != "" {
		return s.Status(ctx)
	}
	links, inherited, err := s.nearest(ctx)
	if err != nil {
		return nil, false, err
	}
	choices := make([]Link, len(links))
	for i, l := range links {
		choices[i].Key = scopeChoice(i, l)
	}
	return choices, inherited, nil
}
func scopeChoice(i int, l Link) Key {
	label := strings.Join(l.Scopes, ", ")
	if label == "" {
		label = "."
	}
	return Key{Workspace: l.Workspace, Course: fmt.Sprintf("Carpeta %d", i+1), Assignment: label}
}

// Local readers enforce inherited limits without exposing academic associations.
func (s *Service) nearest(ctx context.Context) ([]Link, bool, error) {
	all, e := s.store.Load(ctx)
	if e != nil {
		return nil, false, e
	}
	return s.nearestIn(all)
}
func (s *Service) nearestIn(all []Link) ([]Link, bool, error) {
	for p := s.root; ; p = filepath.Dir(p) {
		links := []Link{}
		for _, v := range all {
			if v.Workspace == p && (s.source == "" || v.Source == s.source && v.Account == s.account) {
				links = append(links, v)
			}
		}
		if len(links) > 0 {
			return links, p != s.root, nil
		}
		if p == filepath.Dir(p) {
			return links, false, nil
		}
	}
}
func allowed(root *os.Root, p string) bool {
	if !filepath.IsLocal(p) || filepath.Clean(p) != p {
		return false
	}
	base, e := root.Stat(".")
	if e != nil {
		return false
	}
	path := "."
	for _, part := range strings.Split(p, "/") {
		n := strings.ToLower(part)
		switch n {
		case ".git", ".svn", ".hg", ".ssh", ".aws", ".gnupg", ".npmrc", ".netrc", ".git-credentials", "node_modules", "vendor", ".venv", "dist", "build", "coverage", "target", "links.json":
			return false
		}
		if strings.HasPrefix(n, ".env") || strings.HasPrefix(n, "id_rsa") || strings.HasPrefix(n, "id_ed25519") || strings.Contains(n, "credentials") || strings.Contains(n, "secret") {
			return false
		}
		switch filepath.Ext(n) {
		case ".pem", ".key", ".p12", ".pdf", ".docx", ".xlsx", ".pptx", ".png", ".jpg", ".zip":
			return false
		}
		path = filepath.Join(path, part)
		info, e := root.Lstat(path)
		if e != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			return false
		}
		st := info.Sys().(*syscall.Stat_t)
		if st.Dev != base.Sys().(*syscall.Stat_t).Dev || info.Mode().IsRegular() && st.Nlink != 1 {
			return false
		}
	}
	return true
}

// Selection identifies an unlinked task in the current account without granting file access.
func (s *Service) Selection(course, id string) Key {
	return Key{Source: s.source, Account: s.account, Course: course, Assignment: id}
}
