package agent

import (
	"context"
	"encoding/json"
	"errors"
)

type Config struct {
	SystemPrompt                        string
	Provider                            Provider
	Registry                            *Registry
	Approver                            Approver
	Trace                               func(Event)
	Pricing                             *Pricing
	MaxTurns, OutputBytes, ContextBytes int
	HistoryBytes                        int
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
		if compact(ms, a.cfg.ContextBytes-len(a.cfg.SystemPrompt)) {
			a.emit("compact", n)
		}
		if !a.fitsHistory(ms) {
			s.Reset()
			return r, ErrHistoryLimit
		}
		a.emit("start", n)
		messages := clone(ms)
		if a.cfg.SystemPrompt != "" {
			messages = append([]Message{{Role: System, Content: a.cfg.SystemPrompt}}, messages...)
		}
		req := CompletionRequest{messages, a.cfg.Registry.definitions()}
		var resp CompletionResponse
		var e error
		if onText, ok := ctx.Value(streamKey{}).(func(string)); ok && onText != nil {
			if sp, ok := a.cfg.Provider.(StreamingProvider); ok {
				// Tool turns can contain provisional text before a call.
				if len(req.Tools) > 0 {
					onText = func(string) {}
				}
				resp, e = sp.CompleteStream(ctx, req, onText)
			} else {
				resp, e = a.cfg.Provider.Complete(ctx, req)
			}
		} else {
			resp, e = a.cfg.Provider.Complete(ctx, req)
		}
		r.Stats.add(resp.Usage, a.cfg.Pricing)
		s.stats.add(resp.Usage, a.cfg.Pricing)
		a.emit("end", n)
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if e != nil {
			if classified, ok := e.(interface{ Failure() Failure }); ok {
				return r, classified.Failure()
			}
			if errors.Is(e, context.DeadlineExceeded) {
				return r, TimedOut
			}
			return r, errors.New("provider failed")
		}
		msg := resp.Message
		if msg.Role != Assistant {
			return r, errors.New("invalid assistant response")
		}
		ms = append(ms, msg)
		if len(msg.Calls) == 0 {
			if a.cfg.HistoryBytes > 0 {
				compact(ms, a.cfg.ContextBytes-len(a.cfg.SystemPrompt))
				if !a.fitsHistory(ms) {
					s.Reset()
					return r, ErrHistoryLimit
				}
			}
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

var ErrHistoryLimit = errors.New("conversation history limit reached")

// Count complete messages, including opaque provider fields, without slicing tool exchanges.
func (a *Agent) fitsHistory(ms []Message) bool {
	if a.cfg.HistoryBytes <= 0 {
		return true
	}
	data, err := json.Marshal(ms)
	return err == nil && len(data) <= a.cfg.HistoryBytes
}
