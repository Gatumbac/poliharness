package workspace

import (
	"context"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

const (
	maxFile    = 256 << 10
	maxTotal   = 2 << 20
	maxFiles   = 100
	maxEntries = 5000
	maxResults = 50
	maxDepth   = 12
)

type Evidence struct {
	Version            [32]byte `json:"-"`
	Total              int      `json:"-"`
	Search             bool     `json:"-"`
	Workspace, Path    string
	StartLine, EndLine int
	Excerpt            string
}
type Result struct {
	Files    []string
	Evidence []Evidence
	Partial  bool
}
type Reader struct {
	check  func(context.Context) error
	root   *os.Root
	key    Key
	scopes []string
}
type Confirm func(root string, scopes []string) bool

func (s *Service) Open(ctx context.Context, key Key, confirm Confirm) (*Reader, error) {
	if s.source == "" {
		return nil, ErrDenied
	}
	return s.openLink(ctx, key, confirm)
}
func (s *Service) openLink(ctx context.Context, key Key, confirm Confirm) (*Reader, error) {
	links, inherited, e := s.nearest(ctx)
	if e != nil {
		return nil, e
	}
	for _, l := range links {
		if l.Key != key {
			continue
		}
		scopes := l.Scopes
		if len(scopes) == 0 {
			scopes = []string{"."}
		}
		if inherited || len(l.Scopes) == 0 {
			if confirm == nil || !confirm(l.Workspace, slices.Clone(scopes)) {
				return nil, ErrDenied
			}
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		root, e := os.OpenRoot(l.Workspace)
		if e != nil {
			return nil, ErrDenied
		}
		if l.DirectoryID == "" || identity(root) != l.DirectoryID {
			root.Close()
			return nil, ErrConflict
		}
		return &Reader{func(ctx context.Context) error {
			current, _, err := s.nearest(ctx)
			if err != nil {
				return err
			}
			for _, v := range current {
				if v.Key == l.Key && v.DirectoryID == l.DirectoryID && slices.Equal(v.Scopes, l.Scopes) {
					return nil
				}
			}
			return ErrConflict
		}, root, l.Key, scopes}, nil
	}
	return nil, ErrDenied
}
func (r *Reader) Validate(ctx context.Context) error {
	if r == nil {
		return nil
	}
	if err := r.check(ctx); err != nil {
		return err
	}
	root, err := os.OpenRoot(r.key.Workspace)
	if err != nil {
		return ErrConflict
	}
	defer root.Close()
	if identity(root) != identity(r.root) {
		return ErrConflict
	}
	return ctx.Err()
}
func (r *Reader) Close() error { return r.root.Close() }

var sensitive = regexp.MustCompile(`(?i)(BEGIN [A-Z ]*PRIVATE KEY|(?:password|token|api[_-]?key|secret)["']?\s*[:=]|bearer\s+\S+|gh[pousr]_|AKIA[A-Z0-9]{16})`)

func (r *Reader) read(ctx context.Context, p string, budget *int) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if !slices.ContainsFunc(r.scopes, func(scope string) bool { return scope == "." || scope == p || strings.HasPrefix(p, scope+"/") }) || !allowed(r.root, p) {
		return "", ErrDenied
	}
	before, e := r.root.Lstat(p)
	if e != nil || !before.Mode().IsRegular() || before.Size() > int64(min(maxFile, *budget)) {
		return "", ErrDenied
	}
	f, e := r.root.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return "", ErrDenied
	}
	defer f.Close()
	after, e := f.Stat()
	if e != nil || !os.SameFile(before, after) {
		return "", ErrDenied
	}
	data, e := io.ReadAll(io.LimitReader(f, before.Size()+1))
	*budget -= len(data)
	if e != nil || int64(len(data)) != before.Size() || !utf8.Valid(data) || sensitive.Match(data) || slices.Contains(data, 0) {
		return "", ErrDenied
	}
	return string(data), ctx.Err()
}
func (r *Reader) Read(ctx context.Context, p string) (string, error) {
	budget := maxFile
	return r.read(ctx, p, &budget)
}
func lines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
func (r *Reader) ReadLines(ctx context.Context, p string, start, end int) (Evidence, error) {
	if start < 1 {
		return Evidence{}, ErrDenied
	}
	ev, _, err := r.ReadWindow(ctx, p, start, end, maxFile)
	return ev, err
}
func (r *Reader) List(ctx context.Context) (Result, error) {
	var res Result
	seen := map[string]bool{}
	remaining := maxEntries
	var walk func(string, int)
	walk = func(p string, depth int) {
		if seen[p] || ctx.Err() != nil {
			return
		}
		if depth > maxDepth || remaining <= 0 || len(res.Files) >= maxFiles || !allowed(r.root, p) {
			res.Partial = true
			return
		}
		seen[p] = true
		info, e := r.root.Lstat(p)
		if e != nil {
			res.Partial = true
			return
		}
		if !info.IsDir() {
			res.Files = append(res.Files, p)
			return
		}
		dir, e := r.root.OpenFile(p, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
		if e != nil {
			res.Partial = true
			return
		}
		names, e := dir.Readdirnames(remaining + 1)
		dir.Close()
		if e != nil && e != io.EOF || len(names) > remaining {
			remaining = 0
			res.Partial = true
			return
		}
		remaining -= len(names)
		slices.Sort(names)
		for _, name := range names {
			walk(filepath.Join(p, name), depth+1)
		}
	}
	for _, p := range r.scopes {
		walk(p, 0)
	}
	slices.Sort(res.Files)
	return res, ctx.Err()
}
func (r *Reader) Search(ctx context.Context, query string) (Result, error) {
	if query == "" {
		return Result{}, ErrDenied
	}
	res, e := r.List(ctx)
	if e != nil {
		return Result{}, e
	}
	budget := maxTotal
	for _, p := range res.Files {
		text, e := r.read(ctx, p, &budget)
		if e != nil {
			res.Partial = true
			continue
		}
		ls := lines(text)
		version := sha256.Sum256([]byte(text))
		for i, line := range ls {
			if strings.Contains(line, query) {
				if len(res.Evidence) == maxResults {
					res.Partial = true
					return res, ctx.Err()
				}
				res.Evidence = append(res.Evidence, Evidence{version, len(ls), true, r.key.Workspace, p, i + 1, i + 1, line})
			}
		}
	}
	return res, ctx.Err()
}

// Key identifies the authorized link without exposing the filesystem handle.
func (r *Reader) Key() Key { return r.key }

// ReadWindow returns an inclusive range and the line count from one snapshot.
// A zero range requests the first page. Explicit ranges must exist.
func (r *Reader) ReadWindow(ctx context.Context, p string, start, end, limit int) (Evidence, int, error) {
	text, e := r.Read(ctx, p)
	if e != nil {
		return Evidence{}, 0, e
	}
	l := lines(text)
	if start == 0 && end == 0 {
		start, end = 1, min(len(l), limit)
		if len(l) == 0 {
			return Evidence{Path: p}, 0, nil
		}
	}
	if start < 1 || end < start || end > len(l) || end-start >= limit {
		return Evidence{}, 0, ErrDenied
	}
	return Evidence{sha256.Sum256([]byte(text)), len(l), false, r.key.Workspace, p, start, end, strings.Join(l[start-1:end], "\n")}, len(l), nil
}

// Scopes returns the effective local authorization without exposing mutable state.
func (r *Reader) Scopes() []string { return slices.Clone(r.scopes) }
func Sensitive(text string) bool   { return sensitive.MatchString(text) }

// OpenTemporary never persists a link. Existing links remain an upper bound.
func (s *Service) OpenTemporary(ctx context.Context, selected *Key, confirm Confirm) (*Reader, error) {
	links, _, err := s.nearest(ctx)
	if err != nil {
		return nil, err
	}
	if confirm == nil {
		return nil, ErrDenied
	}
	if s.source == "" && selected != nil {
		match := false
		for i, l := range links {
			if scopeChoice(i, l) == *selected {
				selected = &links[i].Key
				match = true
				break
			}
		}
		if !match {
			return nil, ErrDenied
		}
	}
	if len(links) > 0 {
		if selected == nil {
			if len(links) != 1 {
				return nil, ErrConflict
			}
			selected = &links[0].Key
		}
		r, e := s.openLink(ctx, *selected, func(string, []string) bool { return true })
		if e != nil {
			return nil, e
		}
		if !confirm(r.key.Workspace, r.Scopes()) || ctx.Err() != nil {
			r.Close()
			return nil, ErrDenied
		}
		r.key = Key{Workspace: r.key.Workspace}
		return r, nil
	}
	if selected != nil {
		return nil, ErrMissing
	}
	return s.openUnlinked(ctx, confirm)
}
func (s *Service) openUnlinked(ctx context.Context, confirm Confirm) (*Reader, error) {
	if confirm == nil {
		return nil, ErrDenied
	}
	root, e := os.OpenRoot(s.root)
	if e != nil {
		return nil, ErrDenied
	}
	if ctx.Err() != nil || !confirm(s.root, []string{"."}) || ctx.Err() != nil {
		root.Close()
		return nil, ErrDenied
	}
	return &Reader{func(ctx context.Context) error {
		links, _, err := s.nearest(ctx)
		if err != nil || len(links) > 0 {
			return ErrConflict
		}
		return nil
	}, root, Key{Workspace: s.root}, []string{"."}}, nil
}

// OpenForTask attaches an unlinked selection only to this temporary reader.
func (s *Service) OpenForTask(ctx context.Context, k Key, confirm Confirm) (*Reader, error) {
	if s.source == "" || k.Course == "" || k.Assignment == "" || k != s.Selection(k.Course, k.Assignment) {
		return nil, ErrDenied
	}
	all := *s
	all.source = ""
	all.account = ""
	if links, _, err := all.nearest(ctx); err != nil || len(links) > 0 {
		return nil, ErrConflict
	}
	r, e := all.openUnlinked(ctx, confirm)
	if e != nil {
		return nil, e
	}
	k.Workspace = r.key.Workspace
	r.key = k
	return r, nil
}

// Preview resolves directory metadata without creating a content reader.
// A nil selection denotes an unlinked folder or the sole local link.
func (s *Service) Preview(ctx context.Context, selected *Key, local bool) (Link, error) {
	lookup := *s
	if !local && selected == nil {
		lookup.source, lookup.account = "", ""
	}
	links, _, err := lookup.nearest(ctx)
	if err != nil {
		return Link{}, err
	}
	var l Link
	switch {
	case len(links) == 0 && selected == nil:
		l.Workspace = s.root
	case local && selected == nil && len(links) == 1:
		l = links[0]
	case selected != nil:
		for i, v := range links {
			k := v.Key
			if local && s.source == "" {
				k = scopeChoice(i, v)
			}
			if k == *selected {
				l = v
				break
			}
		}
	default:
		return Link{}, ErrConflict
	}
	if l.Workspace == "" {
		return Link{}, ErrConflict
	}
	root, e := os.OpenRoot(l.Workspace)
	if e != nil {
		return Link{}, ErrDenied
	}
	defer root.Close()
	id := identity(root)
	if id == "" || len(links) > 0 && l.DirectoryID != id {
		return Link{}, ErrConflict
	}
	l.DirectoryID = id
	if len(l.Scopes) == 0 {
		l.Scopes = []string{"."}
	}
	l.Scopes = slices.Clone(l.Scopes)
	return l, nil
}

func (r *Reader) Matches(l Link) bool {
	return r != nil && identity(r.root) == l.DirectoryID && r.key.Workspace == l.Workspace && slices.Equal(r.scopes, l.Scopes)
}
