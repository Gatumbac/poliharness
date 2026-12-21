// Package interaction coordinates review decisions without terminal I/O.
package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type Dependencies struct {
	Access         *AcademicAccess
	LocalWorkspace func() (*workspace.Service, error)
	Workspace      func() (*workspace.Service, error)
	Academic       func() *academic.Service
	Provider       func() (*provider.Service, error)
	ReviewClient   func(context.Context, string) (agent.Provider, error)
}
type Prompter interface {
	Choose(context.Context, Selection) (int, error)
	Instructions(context.Context) (string, error)
	TemporaryKey(context.Context, provider.Info) (string, error)
	Authorize(context.Context, Approval) (bool, error)
}
type Hooks struct {
	Activity func(tools.Activity)
	Retry    func()
	Progress func(string)
	Failure  func(string, string)
}
type Coordinator struct{ d Dependencies }

func New(d Dependencies) *Coordinator { return &Coordinator{d} }

type Request struct {
	Review          review.Request
	Model, Question string
	Files           bool
}
type opening struct {
	identity academic.Identity
	d        Dependencies
	ui       Prompter
	req      review.Request
	model    string
	summary  Approval
	service  *review.Service
	link     *workspace.Key
}

func (u *opening) resolveClient(ctx context.Context) (agent.Provider, error) {
	if u.d.ReviewClient != nil {
		if err := u.resolve(ctx); err != nil {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return u.d.ReviewClient(ctx, u.model)
	}
	service, e := u.d.Provider()
	if e != nil {
		return nil, e
	}
	p, has, e := service.Status(ctx)
	if e != nil {
		return nil, e
	}
	info, ok := service.Provider(p.Provider)
	if !ok {
		return nil, review.ErrModel
	}
	if err := u.resolve(ctx); err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	key := ""
	if !has {
		key, e = u.ui.TemporaryKey(ctx, info)
		if e != nil {
			return nil, e
		}
		if key == "" {
			return nil, review.ErrModel
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return service.ReviewClient(ctx, u.model, key)
}

func (co *Coordinator) Open(parent context.Context, q Request, ui Prompter, h Hooks) (result *Session, err error) {
	ctx, cancel := context.WithCancel(parent)
	defer func() {
		if result == nil {
			cancel()
		}
	}()
	if co.d.Access != nil && !co.d.Access.AllowsReview() && q.Review.Mode != review.General && q.Review.Mode != review.Local {
		return nil, ErrCampusReview
	}
	if ui == nil {
		return nil, consent.ErrRequired
	}
	u := &opening{d: co.d, ui: ui, req: q.Review, model: q.Model}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	client, e := u.resolveClient(ctx)
	if e != nil {
		return nil, e
	}
	t, ok := client.(interface{ Target() consent.Target })
	if !ok {
		return nil, review.ErrModel
	}
	if c, ok := client.(interface{ OnRetry(func()) }); ok && h.Retry != nil {
		c.OnRetry(h.Retry)
	}
	p := permission{opening: u, ctx: ctx, target: t.Target()}
	o := review.Options{Activity: h.Activity, Agent: agent.Config{Provider: client, HistoryBytes: 512 << 10}, Files: u.req.Mode == review.Local || q.Files && u.req.Mode == review.Academic, LocalLink: u.link, Confirm: p.confirm, Approve: p.approve}
	if u.req.Mode == review.Academic && u.d.Access != nil {
		access := *u.d.Access
		stop := context.AfterFunc(access.Lifetime, cancel)
		context.AfterFunc(ctx, func() { stop() })
		o.Validate = access.Validate
		if err := access.Validate(ctx); err != nil {
			return nil, err
		}
	}
	s, e := u.service.Open(ctx, u.req, o)
	if ctx.Err() != nil && e != nil {
		return nil, ctx.Err()
	}
	if p.err != nil {
		return nil, p.err
	}
	if e != nil {
		return nil, e
	}

	if ctx.Err() != nil {
		s.Close()
		return nil, ctx.Err()
	}
	session := &Session{inner: s, info: u.summary, ctx: ctx, cancel: cancel, h: h, question: q.Question}
	// Parent cancellation can arrive while the presentation is idle.
	context.AfterFunc(ctx, func() { session.Close() })
	return session, nil
}
