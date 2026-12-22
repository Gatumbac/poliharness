package agent

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
)

type Role string

const (
	System     Role = "system"
	User       Role = "user"
	Assistant  Role = "assistant"
	ToolResult Role = "tool"
)

type ToolCall struct {
	ID, Name       string
	Arguments, Raw json.RawMessage
}

type Message struct {
	Role            Role
	Content, CallID string
	Calls           []ToolCall
	Metadata        map[string]json.RawMessage
}

func clone(ms []Message) []Message {
	out := slices.Clone(ms)
	for i := range out {
		m := &out[i]
		m.Metadata = maps.Clone(m.Metadata)
		for k, v := range m.Metadata {
			m.Metadata[k] = slices.Clone(v)
		}
		m.Calls = slices.Clone(m.Calls)
		for j := range m.Calls {
			c := &m.Calls[j]
			c.Raw = slices.Clone(c.Raw)
			c.Arguments = slices.Clone(c.Arguments)
		}
	}
	return out
}

type Definition struct {
	Name, Description string
	Schema            json.RawMessage
}

type CompletionRequest struct {
	Messages []Message
	Tools    []Definition
}

type CompletionResponse struct {
	Message Message
	Usage   *Usage
}

type Provider interface {
	Complete(context.Context, CompletionRequest) (CompletionResponse, error)
}

// StreamingProvider is an optional Provider capability that emits text deltas as they arrive.
type StreamingProvider interface {
	CompleteStream(context.Context, CompletionRequest, func(string)) (CompletionResponse, error)
}

type streamKey struct{}

// WithStream attaches an optional text delta callback to ctx for conversational turns.
func WithStream(ctx context.Context, onText func(string)) context.Context {
	if onText == nil {
		return ctx
	}
	return context.WithValue(ctx, streamKey{}, onText)
}

type Permission string

const (
	Read  Permission = "read"
	Write Permission = "write"
	Exec  Permission = "exec"
)

type Tool interface {
	Name() string
	Description() string
	Schema() json.RawMessage
	Permission() Permission
	Run(context.Context, json.RawMessage) (string, error)
}

type ApprovalRequest struct {
	Name       string
	Permission Permission
	Arguments  json.RawMessage
}

type Approver interface {
	Approve(context.Context, ApprovalRequest) (bool, error)
}

type Event struct {
	Kind string
	Turn int
}

type Usage struct{ Input, Output int64 }
type Pricing struct{ InputPerMillion, OutputPerMillion float64 }
type Stats struct {
	Turns   int
	Usage   *Usage
	CostUSD *float64
}

func (s *Stats) add(u *Usage, p *Pricing) {
	if s.Turns == 0 {
		s.Usage = &Usage{}
	}
	s.Turns++
	if u == nil || s.Usage == nil {
		s.Usage = nil
		s.CostUSD = nil
		return
	}
	s.Usage.Input += u.Input
	s.Usage.Output += u.Output
	if p != nil {
		v := (float64(s.Usage.Input)*p.InputPerMillion + float64(s.Usage.Output)*p.OutputPerMillion) / 1e6
		s.CostUSD = &v
	}
}

var ErrMaxTurns = errors.New("turn limit reached")

// Failure is a closed set of presentation-safe provider conditions.
type Failure uint8

const (
	AccessRejected Failure = iota + 1
	RateLimited
	Unavailable
	TimedOut
	UnknownModel
)

func (Failure) Error() string { return "provider failed" }
