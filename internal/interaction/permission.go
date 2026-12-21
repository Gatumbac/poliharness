package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"path/filepath"
	"slices"
)

type Approval struct {
	ReadOnly                    bool
	Source                      string
	Mode                        review.Mode
	Target                      consent.Target
	Course, Assignment, Project string
	Paths                       []string
	Files                       bool
}
type SessionInfo = Approval
type permission struct {
	ctx             context.Context
	opening         *opening
	target          consent.Target
	root            string
	paths           []string
	asked, accepted bool
	err             error
}

func (p *permission) confirm(root string, paths []string) bool {
	if p.ctx.Err() != nil {
		return false
	}
	if p.asked {
		return p.accepted && p.root == root && slices.Equal(paths, p.paths)
	}
	p.asked = true
	p.root = root
	p.paths = slices.Clone(paths)
	u := p.opening
	a := u.summary
	a.Mode = u.req.Mode
	a.Target = p.target
	a.Files = root != ""
	if a.Files {
		a.Project = filepath.Base(root)
	}
	a.Paths = slices.Clone(paths)
	u.summary = a
	a.ReadOnly = true
	a.Paths = slices.Clone(paths)
	ok, e := u.ui.Authorize(p.ctx, a)
	p.err = e
	p.accepted = ok && e == nil && p.ctx.Err() == nil
	return p.accepted
}
func (p *permission) approve(scope consent.Scope) bool {
	u := p.opening
	if scope.Target != p.target || string(scope.Mode) != string(u.req.Mode) || scope.Task.Course != u.req.Course || scope.Task.Assignment != u.req.Assignment {
		return false
	}
	if u.req.Mode == review.Academic && (scope.Task.Source != u.identity.Source || scope.Task.Account != u.identity.Account) {
		return false
	}
	if scope.Task.Workspace != "" && !p.confirm(scope.Task.Workspace, scope.Paths) {
		return false
	}
	if p.ctx.Err() != nil {
		return false
	}
	a := u.summary
	a.Mode = u.req.Mode
	a.Target = p.target
	u.summary = a
	a.Paths = slices.Clone(scope.Paths)
	ok, err := u.ui.Authorize(p.ctx, a)
	p.err = err
	return ok && err == nil && p.ctx.Err() == nil
}
