package workspace

import (
	"context"
	"os"
	"slices"
)

// Associations binds a confirmation to the effective root and records shown.
type Associations struct {
	service   *Service
	records   []Link
	directory string
	inherited bool
}

func (s *Service) Associations(ctx context.Context) (*Associations, error) {
	links, inherited, err := s.Status(ctx)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return &Associations{s, links, identity(root), inherited}, nil
}
func (a *Associations) Records() []Link {
	out := slices.Clone(a.records)
	for i := range out {
		out[i].Scopes = slices.Clone(out[i].Scopes)
	}
	return out
}
func (a *Associations) Folder() string  { return a.service.root }
func (a *Associations) Inherited() bool { return a.inherited }

// Add records metadata only. Clearing old scopes requires a separate choice.
func (a *Associations) Add(ctx context.Context, course, id string, clearScopes bool) error {
	return a.change(ctx, course, id, clearScopes, false)
}
func (a *Associations) Remove(ctx context.Context, course, id string) error {
	return a.change(ctx, course, id, false, true)
}
func (a *Associations) change(ctx context.Context, course, id string, clearScopes, remove bool) error {
	s := a.service
	if course == "" || id == "" || s.source == "" {
		return ErrDenied
	}
	return s.store.Update(ctx, func(all []Link) ([]Link, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		links, _, _ := s.nearestIn(all)
		if !slices.EqualFunc(links, a.records, func(x, y Link) bool {
			return x.Key == y.Key && x.DirectoryID == y.DirectoryID && slices.Equal(x.Scopes, y.Scopes)
		}) {
			return nil, ErrConflict
		}
		root, err := os.OpenRoot(s.root)
		if err != nil {
			return nil, ErrDenied
		}
		defer root.Close()
		if a.directory == "" || identity(root) != a.directory {
			return nil, ErrConflict
		}
		key := s.Selection(course, id)
		key.Workspace = s.root
		if remove && a.inherited {
			key.Workspace = links[0].Workspace
		}
		next := Link{a.directory, key, []string{}}
		for i, l := range all {
			if l.Key != key {
				continue
			}
			if remove {
				return slices.Delete(all, i, i+1), nil
			}
			if !clearScopes {
				return nil, ErrConflict
			}
			all[i] = next
			return all, nil
		}
		if remove || clearScopes {
			return nil, ErrMissing
		}
		return append(all, next), nil
	})
}
