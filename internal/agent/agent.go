package agent

import (
	"context"
	"errors"
)

type Config struct {
	Provider                            Provider
	Registry                            *Registry
	Approver                            Approver
	Trace                               func(Event)
	Pricing                             *Pricing
	MaxTurns, OutputBytes, ContextBytes int
}

type Agent struct{ cfg Config }

func New(c Config) (*Agent, error) {
	if c.Provider == nil {
		return nil, errors.New("missing provider")
	}
	if c.Registry == nil {
		c.Registry, _ = NewRegistry()
	}
	if c.MaxTurns <= 0 {
		c.MaxTurns = 10
	}
	if c.OutputBytes <= 0 {
		c.OutputBytes = 16 << 10
	}
	if c.ContextBytes <= 0 {
		c.ContextBytes = 120000
	}
	return &Agent{c}, nil
}

type Result struct {
	Stats
	Reply string
}

func (a *Agent) Run(ctx context.Context, prompt string) (Result, error) {
	return a.NewSession().Send(ctx, prompt)
}

func (a *Agent) emit(kind string, n int) {
	if a.cfg.Trace != nil {
		a.cfg.Trace(Event{kind, n})
	}
}

func (s *Session) Send(ctx context.Context, prompt string) (r Result, err error) {
	a := s.agent
	ms := append(clone(s.history), Message{Role: User, Content: prompt})
	defer func() { a.emit("finish", r.Turns) }()
	for n := 1; n <= a.cfg.MaxTurns; n++ {
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if compact(ms, a.cfg.ContextBytes) {
			a.emit("compact", n)
		}
		a.emit("start", n)
		resp, e := a.cfg.Provider.Complete(ctx, CompletionRequest{clone(ms), a.cfg.Registry.definitions()})
		r.Stats.add(resp.Usage, a.cfg.Pricing)
		s.stats.add(resp.Usage, a.cfg.Pricing)
		a.emit("end", n)
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if e != nil {
			return r, errors.New("provider failed")
		}
		msg := resp.Message
		if msg.Role != Assistant {
			return r, errors.New("invalid assistant response")
		}
		ms = append(ms, msg)
		if len(msg.Calls) == 0 {
			s.history = clone(ms)
			r.Reply = msg.Content
			return r, nil
		}
		if n == a.cfg.MaxTurns {
			break
		}
		for _, call := range msg.Calls {
			if ctx.Err() != nil {
				return r, ctx.Err()
			}
			out, e := a.execute(ctx, call, n)
			if e != nil {
				return r, e
			}
			if ctx.Err() != nil {
				return r, ctx.Err()
			}
			ms = append(ms, Message{Role: ToolResult, CallID: call.ID, Content: out})
		}
	}
	return r, ErrMaxTurns
}
