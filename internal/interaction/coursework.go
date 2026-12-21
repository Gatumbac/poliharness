package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"path/filepath"
	"time"
)

type Coursework struct {
	Identity       academic.Identity
	Origin         string
	Now            func() time.Time
	Source         func(time.Time) academic.Source
	Workspace      func() (*workspace.Service, error)
	LocalWorkspace func() (*workspace.Service, error)
}
type Snapshot struct {
	FetchedAt time.Time
	Error     error
	academic.Overview
	Service              *academic.Service
	Links                []*academic.Assignment
	Inherited, LinkError bool
	Folder               string
}

func (c Coursework) Load(ctx context.Context, temporary bool) (s Snapshot) {
	if !c.Identity.Valid(c.Origin) {
		return
	}
	loc, e := time.LoadLocation(academic.DefaultZone)
	if e != nil {
		return
	}
	now := c.Now().In(loc)
	s.Service = academic.New(c.Source(now), now)
	s.Overview, s.Error = s.Service.Overview(ctx)
	if s.Error == nil || s.Courses != nil {
		s.FetchedAt = now
	}
	if s.Error != nil {
		return
	}
	if temporary || c.Workspace == nil || ctx.Err() != nil {
		return
	}
	w, e := c.Workspace()
	if e != nil {
		s.LinkError = true
		return
	}
	key := w.Selection("", "")
	if key.Source != c.Identity.Source || key.Account != c.Identity.Account {
		s.LinkError = true
		return
	}
	links, inherited, e := w.Status(ctx)
	if e != nil {
		s.LinkError = true
		return
	}
	s.Inherited = inherited
	if len(links) > 0 {
		s.Folder = filepath.Base(links[0].Workspace)
	}
	// Keep missing links in the selection count, but never expose paths or grants.
	for _, l := range links {
		var match *academic.Assignment
		for i, a := range s.Tasks {
			if a.CourseID == l.Course && a.ID == l.Assignment {
				match = &s.Tasks[i]
				break
			}
		}
		s.Links = append(s.Links, match)
	}
	return
}
