package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"path/filepath"
	"slices"
)

type Approval struct {
	Source                      string
	Mode                        review.Mode
	Target                      consent.Target
	Course, Assignment, Project string
	CourseID, AssignmentID      string
	Paths                       []string
	Files                       bool
}
type SessionInfo = Approval
type Decision uint8

const (
	Cancel Decision = iota
	WithoutFiles
	WithFiles
)

type permission struct {
	ctx      context.Context
	opening  *opening
	target   consent.Target
	offer    bool
	folder   *workspace.Link
	accepted bool
}

// Ask once before acquiring a reader. The two callbacks below only verify
// that the resulting capabilities exactly match the selected option.
func (p *permission) prepare(c review.Context) (*workspace.Link, error) {
	u := p.opening
	a := u.summary
	a.Mode = c.Mode
	a.Target = p.target
	if c.Mode != u.req.Mode {
		return nil, review.ErrSelection
	}
	if c.Mode == review.Academic {
		if c.Task == nil || c.Task.ID != u.req.Assignment || c.Task.CourseID != u.req.Course || c.Course.ID != u.req.Course {
			return nil, review.ErrSelection
		}
		a.Course, a.Assignment = c.Course.Name, c.Task.Title
		a.CourseID, a.AssignmentID = c.Course.ID, c.Task.ID
	}
	if c.Mode == review.Local || c.Mode == review.Academic && p.offer {
		key := u.link
		if c.Link != nil {
			key = &c.Link.Key
		}
		folder, err := u.workspace.Preview(p.ctx, key, c.Mode == review.Local)
		if err != nil && c.Mode == review.Local {
			return nil, err
		}
		if err == nil {
			p.folder = &folder
			a.Files = true
			a.Project = filepath.Base(folder.Workspace)
			a.Paths = slices.Clone(folder.Scopes)
		}
	}
	if err := p.ctx.Err(); err != nil {
		return nil, err
	}
	choice, err := u.ui.Authorize(p.ctx, a)
	if err != nil {
		return nil, err
	}
	if err := p.ctx.Err(); err != nil {
		return nil, err
	}
	switch choice {
	case WithoutFiles:
		if c.Mode == review.Local {
			return nil, consent.ErrDenied
		}
		p.folder = nil
		a.Files = false
		a.Project = ""
		a.Paths = nil
	case WithFiles:
		if p.folder == nil {
			return nil, consent.ErrDenied
		}
		a.Paths = slices.Clone(p.folder.Scopes)
	default:
		return nil, consent.ErrDenied
	}
	p.accepted = true
	u.summary = a
	return p.folder, nil
}
func (p *permission) confirm(root string, paths []string) bool {
	return p.accepted && p.ctx.Err() == nil && p.folder != nil && p.folder.Workspace == root && slices.Equal(p.folder.Scopes, paths)
}
func (p *permission) approve(scope consent.Scope) bool {
	u := p.opening
	if scope.Target != p.target || string(scope.Mode) != string(u.req.Mode) || scope.Task.Course != u.req.Course || scope.Task.Assignment != u.req.Assignment {
		return false
	}
	if u.req.Mode == review.Academic && (scope.Task.Source != u.identity.Source || scope.Task.Account != u.identity.Account) {
		return false
	}
	if p.folder != nil {
		return p.confirm(scope.Task.Workspace, scope.Paths)
	}
	return p.accepted && p.ctx.Err() == nil && scope.Task.Workspace == "" && len(scope.Paths) == 0
}
