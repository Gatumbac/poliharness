package review

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/demo"
	cc "github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type script func(agent.CompletionRequest)

func (f script) Complete(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	f(r)
	return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: "ok"}}, nil
}
func TestModes(t *testing.T) {
	root := t.TempDir()
	w, _ := workspace.New(links{}, root, "demo", "demo")
	now := time.Unix(0, 0)
	for _, tc := range []struct {
		mode  Mode
		files bool
		count int
	}{{General, false, 0}, {Local, true, 3}, {Academic, false, 1}, {Academic, true, 4}} {
		q := Request{Mode: tc.mode, Instructions: "student-marker"}
		s := New(w, nil)
		if tc.mode == Academic {
			s = New(w, academic.New(demo.NewCoursework(now), now))
			q.Course = "research"
			q.Assignment = "proposal-01"
		}
		calls := 0
		p := script(func(r agent.CompletionRequest) {
			calls++
			if len(r.Tools) != tc.count || len(r.Messages) != calls*2 || r.Messages[0].Role != agent.System || strings.Contains(r.Messages[0].Content, "student-marker") || !strings.Contains(r.Messages[1].Content, `"source":"user"`) {
				t.Fatal("unexpected context")
			}
			for _, tool := range r.Tools {
				if tool.Name == "get_assignment" && tc.mode != Academic {
					t.Fatal("unexpected assignment")
				}
			}
		})
		o := Options{Offline: true, Agent: agent.Config{Provider: p}, Files: tc.files, Confirm: func(string, []string) bool { return true }}
		session, e := s.Open(t.Context(), q, o)
		if e != nil {
			t.Fatal(e)
		}
		for range 2 {
			if _, e = session.Send(t.Context(), "help"); e != nil {
				t.Fatal(e)
			}
		}
		if e = session.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e = session.Send(t.Context(), "again"); e != ErrClosed {
			t.Fatal(e)
		}
	}
}
func TestExternalGeneral(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), "You are Poli") || strings.Contains(string(b), `"tools":`) {
			t.Error("unexpected payload")
		}
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}]}`)
	}))
	defer srv.Close()
	client, e := cc.New(cc.Config{BaseURL: srv.URL, Model: "test", APIKey: "synthetic-key"})
	if e != nil {
		t.Fatal(e)
	}
	s := New(nil, nil)
	q := Request{Mode: General}
	o := Options{Agent: agent.Config{Provider: client}}
	if _, e = s.Open(t.Context(), q, o); e != consent.ErrRequired {
		t.Fatal(e)
	}
	o.Approve = func(p consent.Scope) bool { return p.Mode == consent.General }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	session, e := s.Open(ctx, q, o)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = session.Send(t.Context(), "help"); e != nil {
		t.Fatal(e)
	}
	cancel()
	if _, e = session.Send(t.Context(), "again"); e != context.Canceled || count.Load() != 1 {
		t.Fatal("cancellation")
	}
}
