package interaction

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/review"
)

var ErrCampusReview = errors.New("campus review unavailable")

var ErrDismissed = errors.New("review dismissed")

type SelectionKind int

const (
	SelectMode SelectionKind = iota
	SelectTask
	SelectLink
)

type Option struct{ Name, ID string }
type Selection struct {
	Kind    SelectionKind
	Options []Option
	Notice  string
}

func (u *opening) choose(ctx context.Context, s Selection, count int) (int, error) {
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	i, e := u.ui.Choose(ctx, s)
	if e != nil {
		return 0, e
	}
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if i < 0 || i >= count {
		return 0, ErrChoice
	}
	return i, nil
}
func (u *opening) resolve(ctx context.Context) error {
	if u.req.Mode == review.General {
		u.service = review.New(nil, nil)
		return nil
	}
	if u.d.Workspace == nil {
		return review.ErrSelection
	}
	w, e := u.d.Workspace()
	if e != nil {
		return e
	}
	var a *academic.Service
	if u.req.Mode != review.Local && u.d.Academic != nil {
		a = u.d.Academic()
	}
	if a == nil && u.req.Mode != review.Local {
		return review.ErrSelection
	}
	if u.req.Mode != review.Local {
		k := w.Selection("", "")
		u.identity = academic.Identity{Source: k.Source, Account: k.Account}
		if u.d.Access == nil && u.identity != academic.DemoIdentity() || u.d.Access != nil && u.d.Access.Identity != u.identity {
			return review.ErrSelection
		}
		if u.d.Access != nil {
			if err := u.d.Access.Validate(ctx); err != nil {
				return err
			}
			a = a.WithSource(u.d.Access.Source)
		}
		u.summary.Source = u.identity.Label()
	}
	u.service = review.New(w, a)
	c, e := u.service.Resolve(ctx, u.req)
	if e != nil {
		return e
	}
	if c.Mode == "" && len(c.Choices) == 0 {
		n, e := u.choose(ctx, Selection{Kind: SelectMode}, 4)
		if e != nil {
			return e
		}
		switch n {
		case 0:
			u.req.Mode = review.Local
			if u.d.LocalWorkspace != nil {
				local, err := u.d.LocalWorkspace()
				if err != nil {
					return err
				}
				u.service = review.New(local, nil)
			}
		case 1:
			list, e := a.Tasks(ctx, "")
			if e != nil {
				return e
			}
			var options []Option
			if len(list.Tasks) == 0 {
				return review.ErrSelection
			}
			for _, v := range list.Tasks {
				options = append(options, Option{v.Title, v.CourseID})
			}
			sel := Selection{Kind: SelectTask, Options: options}
			if list.Coverage.Partial() {
				sel.Notice = CoverageNotice(list.Coverage)
			}
			i, e := u.choose(ctx, sel, len(options))
			if e != nil {
				return e
			}
			u.req.Course = list.Tasks[i].CourseID
			u.req.Assignment = list.Tasks[i].ID
		case 2:
			u.req.Mode = review.General
		case 3:
			return ErrDismissed
		}
		c, e = u.service.Resolve(ctx, u.req)
		if e != nil {
			return e
		}
	}
	if len(c.Choices) > 1 || c.Mode == "" && len(c.Choices) == 1 {
		var options []Option
		for _, v := range c.Choices {
			options = append(options, Option{v.Course, v.Assignment})
		}
		i, e := u.choose(ctx, Selection{Kind: SelectLink, Options: options}, len(options))
		if e != nil {
			return e
		}
		k := c.Choices[i].Key
		if c.Mode == review.Local {
			u.link = &k
		} else {
			u.req.Course = k.Course
			u.req.Assignment = k.Assignment
			c, e = u.service.Resolve(ctx, u.req)
			if e != nil {
				return e
			}
		}
	}
	u.req.Mode = c.Mode
	if c.Task != nil {
		u.summary.Course = c.Course.Name
		u.summary.Assignment = c.Task.Title
		u.req.Course = c.Task.CourseID
		u.req.Assignment = c.Task.ID
	}
	if c.Mode != review.Academic {
		u.summary = Approval{}
	}
	if c.Mode == review.Local {
		u.req.Instructions, e = u.ui.Instructions(ctx)
	}
	return e
}
