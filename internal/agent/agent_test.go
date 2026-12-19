package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

type model func(CompletionRequest) Message

func (f model) Complete(_ context.Context, r CompletionRequest) (CompletionResponse, error) {
	return CompletionResponse{f(r), &Usage{1, 2}}, nil
}

type stub struct {
	perm   Permission
	calls  int
	fail   bool
	schema string
}

func (*stub) Name() string        { return "lookup" }
func (*stub) Description() string { return "lookup" }
func (s *stub) Schema() json.RawMessage {
	if s.schema != "" {
		return []byte(s.schema)
	}
	return []byte(`{"type":"object"}`)
}

func (s *stub) Permission() Permission { return s.perm }
func (s *stub) Run(context.Context, json.RawMessage) (string, error) {
	s.calls++
	if s.fail {
		return "", errors.New("SECRET")
	}
	return "éééé", nil
}

type approval bool

func (b approval) Approve(context.Context, ApprovalRequest) (bool, error) { return bool(b), nil }
func TestValidation(t *testing.T) {
	if _, e := New(Config{}); e == nil {
		t.Fatal("missing provider")
	}
	for _, tools := range [][]Tool{{nil}, {(*stub)(nil)}, {&stub{}, &stub{}}, {&stub{schema: "bad"}}} {
		if _, e := NewRegistry(tools...); e == nil {
			t.Fatal("invalid registry")
		}
	}
}

func TestPermissions(t *testing.T) {
	for _, tc := range []struct {
		p    Permission
		gate Approver
		args string
		want int
	}{
		{Write, nil, "{}", 0}, {Write, approval(false), "{}", 0}, {Exec, approval(true), "{}", 1}, {"other", approval(true), "{}", 0}, {Read, nil, "[]", 0}, {Read, nil, "{}", 1}} {
		s := &stub{perm: tc.p}
		reg, _ := NewRegistry(s)
		a := Agent{Config{Registry: reg, Approver: tc.gate}}
		a.execute(t.Context(), ToolCall{Name: "lookup", Arguments: []byte(tc.args)}, 1)
		if s.calls != tc.want {
			t.Fatal(tc)
		}
	}
}

func TestSession(t *testing.T) {
	s := &stub{perm: Read}
	reg, _ := NewRegistry(s)
	var events []Event
	m := model(func(r CompletionRequest) Message {
		if len(r.Messages) == 1 {
			return Message{Role: Assistant, Metadata: map[string]json.RawMessage{"opaque": []byte("1")}, Calls: []ToolCall{{"a", "lookup", []byte("{}"), []byte("42")}, {"b", "unknown", nil, nil}}}
		}
		if len(r.Messages) < 4 || string(r.Messages[1].Calls[0].Raw) != "42" || string(r.Messages[1].Metadata["opaque"]) != "1" || r.Messages[2].CallID != "a" || r.Messages[3].Content != "unknown tool" || !utf8.ValidString(r.Messages[2].Content) || r.Messages[2].Content != "é [truncated]" {
			t.Fatal(r)
		}
		return Message{Role: Assistant, Content: "done"}
	})
	a, _ := New(Config{Provider: m, Registry: reg, OutputBytes: 3, Pricing: &Pricing{1, 2}, Trace: func(e Event) { events = append(events, e) }})
	sess := a.NewSession()
	for range 2 {
		r, e := sess.Send(t.Context(), "SECRET")
		if e != nil || r.Reply != "done" {
			t.Fatal(e)
		}
	}
	if s.calls != 1 || sess.Stats().Turns != 3 || *sess.Stats().CostUSD != 15e-6 || len(a.NewSession().Messages()) != 0 || strings.Contains(fmt.Sprint(events), "SECRET") {
		t.Fatal("session state")
	}
	sess.Reset()
	if len(sess.Messages()) != 0 || sess.Stats().Turns != 0 {
		t.Fatal("reset")
	}
}

func TestBounds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	a, _ := New(Config{Provider: model(func(CompletionRequest) Message { return Message{Role: Assistant, Calls: []ToolCall{{Name: "missing"}}} })})
	s := a.NewSession()
	if r, e := s.Send(ctx, "x"); !errors.Is(e, ErrMaxTurns) || r.Turns != 10 || len(s.Messages()) != 0 || s.Stats().Turns != 10 {
		t.Fatal(e)
	}
	a.cfg.Provider = model(func(CompletionRequest) Message { cancel(); return Message{Role: Assistant} })
	for i := 1; i >= 0; i-- {
		if r, e := s.Send(ctx, "x"); e != context.Canceled || r.Turns != i {
			t.Fatal(e)
		}
	}
}

func TestLimitsAndErrors(t *testing.T) {
	ms := make([]Message, 5)
	for i := range ms {
		ms[i] = Message{Role: ToolResult, Content: strings.Repeat("x", 50)}
	}
	if !compact(ms, 1) || ms[0].Content != "[compacted]" || len(ms[1].Content) != 50 {
		t.Fatal("compact")
	}
	var v Stats
	v.add(&Usage{}, nil)
	if v.CostUSD != nil {
		t.Fatal("unknown price")
	}
	v.add(&Usage{}, &Pricing{})
	if *v.CostUSD != 0 {
		t.Fatal("free")
	}
	v.add(nil, &Pricing{})
	if v.Usage != nil || v.CostUSD != nil {
		t.Fatal("unknown usage")
	}
	reg, _ := NewRegistry(&stub{fail: true, perm: Read})
	a := Agent{Config{Registry: reg}}
	if out, _ := a.execute(t.Context(), ToolCall{Name: "lookup", Arguments: []byte("{}")}, 1); out != "tool failed" {
		t.Fatal(out)
	}
}

type broken struct{}

func (broken) Complete(context.Context, CompletionRequest) (CompletionResponse, error) {
	return CompletionResponse{Usage: &Usage{2, 3}}, errors.New("SECRET")
}

func TestFailedTurn(t *testing.T) {
	a, _ := New(Config{Provider: model(func(CompletionRequest) Message { return Message{Role: Assistant, Content: "ok"} })})
	s := a.NewSession()
	if _, err := s.Send(t.Context(), "first"); err != nil {
		t.Fatal(err)
	}
	a.cfg.Provider = broken{}
	r, err := s.Send(t.Context(), "second")
	if err == nil || strings.Contains(err.Error(), "SECRET") || r.Usage.Output != 3 || s.Stats().Usage.Output != 5 || len(s.Messages()) != 2 {
		t.Fatal("failure was not isolated")
	}
}

type unnamed struct{ stub }

func (unnamed) Name() string { return "" }
func TestEmptyName(t *testing.T) {
	if _, err := NewRegistry(&unnamed{}); err == nil {
		t.Fatal("empty name accepted")
	}
}

func TestSystemPrompt(t *testing.T) {
	a, e := New(Config{ContextBytes: 1, SystemPrompt: "trusted", Provider: model(func(r CompletionRequest) Message {
		if r.Messages[0].Role != System || r.Messages[0].Content != "trusted" {
			t.Fatal("missing system")
		}
		for _, m := range r.Messages[1:] {
			if m.Role == System {
				t.Fatal("duplicate system")
			}
		}
		return Message{Role: Assistant, Content: "ok"}
	})})
	if e != nil {
		t.Fatal(e)
	}
	s := a.NewSession()
	for range 4 {
		if _, e = s.Send(t.Context(), "user"); e != nil {
			t.Fatal(e)
		}
	}
	if len(s.Messages()) != 8 {
		t.Fatal("system leaked into history")
	}
}

func TestHistoryBudget(t *testing.T) {
	calls := 0
	a, _ := New(Config{HistoryBytes: 512, Provider: model(func(r CompletionRequest) Message {
		calls++
		return Message{Role: Assistant, Content: "ok", Metadata: map[string]json.RawMessage{"opaque": json.RawMessage(`"` + strings.Repeat("x", 180) + `"`)}}
	})})
	s := a.NewSession()
	for _, prompt := range []string{strings.Repeat("p", 513), "a", "b"} {
		_, err := s.Send(t.Context(), prompt)
		if prompt == "a" {
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		if !errors.Is(err, ErrHistoryLimit) || len(s.Messages()) != 0 {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestProtocolHistoryIsolation(t *testing.T) {
	s := Session{history: []Message{
		{Role: Assistant, Metadata: map[string]json.RawMessage{"opaque": []byte("123")}, Calls: []ToolCall{{ID: "a", Raw: []byte(`{"id":"a"}`), Arguments: []byte("{}")}}},
		{Role: ToolResult, CallID: "a", Content: "long synthetic result"},
		{Role: Assistant}, {Role: User}, {Role: Assistant}, {Role: User},
	}}
	copy := s.Messages()
	copy[0].Metadata["opaque"][0] = '9'
	copy[0].Calls[0].Raw[0] = 'x'
	copy[0].Calls[0].Arguments[0] = 'x'
	if !compact(s.history, 1) || s.history[1].Content != "[compacted]" {
		t.Fatal("missing compaction")
	}
	m := s.Messages()[0]
	if string(m.Metadata["opaque"]) != "123" || string(m.Calls[0].Raw) != `{"id":"a"}` || string(m.Calls[0].Arguments) != "{}" {
		t.Fatal("protocol history corrupted")
	}
	s.Reset()
	if len(s.Messages()) != 0 {
		t.Fatal("history survived reset")
	}
}
