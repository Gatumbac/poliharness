// Package review coordinates assistance without depending on a terminal or LMS.
package review

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type Mode string

const (
	Academic Mode = "academic"
	Local    Mode = "local"
	General  Mode = "general"
)

var ErrSelection = errors.New("invalid review selection")

type Source interface {
	Courses(context.Context) ([]academic.Course, error)
	Task(context.Context, string, string) (academic.Detail, error)
}
type Service struct {
	workspace *workspace.Service
	source    Source
}

func New(w *workspace.Service, a Source) *Service { return &Service{w, a} }

type Request struct {
	Mode                             Mode
	Course, Assignment, Instructions string
}
type Context struct {
	Mode         Mode
	Choices      []workspace.Link
	Inherited    bool
	Link         *workspace.Link
	Course       academic.Course
	Task         *academic.Detail
	Instructions string
	key          workspace.Key
}

// Resolve uses only link metadata until a single academic task is selected.
// An empty mode in the result means the caller must choose before opening.
func (s *Service) Resolve(ctx context.Context, q Request) (Context, error) {
	var empty Context
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	explicit := q.Course != "" || q.Assignment != ""
	if explicit && (q.Course == "" || q.Assignment == "" || q.Mode != "" && q.Mode != Academic) {
		return empty, ErrSelection
	}
	c := Context{Mode: q.Mode, Instructions: q.Instructions}
	if q.Mode == General {
		return c, nil
	}
	if s.workspace == nil {
		if q.Mode == "" && !explicit {
			return c, nil
		}
		return empty, ErrSelection
	}
	lookup := s.workspace.Status
	if q.Mode == Local {
		lookup = s.workspace.LocalChoices
	}
	links, inherited, e := lookup(ctx)
	if e != nil {
		return empty, e
	}
	c.Inherited = inherited
	if q.Mode == Local {
		c.Choices = links
		return c, nil
	}
	if q.Mode != "" && q.Mode != Academic {
		return empty, ErrSelection
	}
	if !explicit {
		if len(links) != 1 || s.source == nil {
			c.Mode = ""
			c.Choices = links
			return c, nil
		}
		q.Course, q.Assignment = links[0].Course, links[0].Assignment
	}
	if s.source == nil {
		return empty, ErrSelection
	}
	c.Mode = Academic
	c.key = s.workspace.Selection(q.Course, q.Assignment)
	if c.key.Source == "" || c.key.Account == "" {
		return empty, ErrSelection
	}
	for _, l := range links {
		if l.Course == q.Course && l.Assignment == q.Assignment {
			c.Link = &l
			c.key = l.Key
			break
		}
	}
	d, e := s.source.Task(ctx, q.Course, q.Assignment)
	if e != nil {
		return empty, e
	}
	if d.CourseID != q.Course || d.ID != q.Assignment {
		return empty, ErrSelection
	}
	c.Task = &d
	courses, e := s.source.Courses(ctx)
	if e != nil {
		return empty, e
	}
	for _, course := range courses {
		if course.ID == q.Course {
			c.Course = course
			return c, nil
		}
	}
	return empty, academic.ErrNotFound
}
