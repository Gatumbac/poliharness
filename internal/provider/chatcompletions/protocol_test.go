package chatcompletions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func protocolJSON(t *testing.T, raw []byte) any {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if !json.Valid(raw) || d.Decode(&v) != nil {
		t.Fatal("invalid contract JSON")
	}
	return v
}

// Tag each real academic read so swapped results cannot pass by coincidence.
type numberedReads struct {
	*academic.Service
	count int
}

func (r *numberedReads) Task(ctx context.Context, course, id string) (academic.Detail, error) {
	d, e := r.Service.Task(ctx, course, id)
	r.count++
	d.Title = fmt.Sprintf("Read %d", r.count)
	return d, e
}

func protocolSession(t *testing.T, c *Client, r *numberedReads) *tools.Session {
	now := time.Unix(0, 0)
	r.Service = academic.New(demo.NewCoursework(now), now)
	key := workspace.Key{Source: "demo", Account: "demo", Course: "programming", Assignment: "inventory-01"}
	s, e := tools.NewExternalSession(t.Context(), agent.Config{Provider: c}, r, key, nil, func(consent.Scope) bool { return true })
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(s.Close)
	return s
}

func TestProtocolFollowUp(t *testing.T) {
	for _, name := range []string{"gemini", "deepseek", "openrouter", "generic", "multiple"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile("testdata/protocol/" + name + ".json")
			if e != nil {
				t.Fatal(e)
			}
			var fixture completion
			if json.Unmarshal(raw, &fixture) != nil {
				t.Fatal("bad fixture")
			}
			message, _ := json.Marshal(fixture.Choices[0].Message)
			var calls []json.RawMessage
			if json.Unmarshal(fixture.Choices[0].Message["tool_calls"], &calls) != nil {
				t.Fatal("missing calls")
			}
			decoded, e := decode(raw)
			if e != nil || len(decoded.Message.Calls) != len(calls) {
				t.Fatal("decode")
			}
			for i, call := range calls {
				if !bytes.Equal(decoded.Message.Calls[i].Raw, call) {
					t.Fatal("raw call changed")
				}
			}
			const stop = `{"role":"assistant","content":"ok","reasoning_content":"synthetic final trace"}`
			final := `{"choices":[{"finish_reason":"stop","message":` + stop + `}]}`
			responses := []string{string(raw), final, answer, answer}
			var n atomic.Int32
			requests := make(chan []byte, len(responses))
			c := local(t, func(w http.ResponseWriter, r *http.Request) {
				i := int(n.Add(1)) - 1
				if i >= len(responses) {
					t.Error("unexpected request")
					return
				}
				body, _ := io.ReadAll(r.Body)
				requests <- body
				io.WriteString(w, responses[i])
			})
			reads := new(numberedReads)
			s := protocolSession(t, c, reads)
			send := func(s *tools.Session, prompt string) {
				result, e := s.Send(t.Context(), prompt)
				if e != nil || result.Reply != "ok" {
					t.Fatal("unexpected visible reply")
				}
			}
			send(s, "review")
			send(s, "follow up")
			s.Close()
			if _, e := s.Send(t.Context(), "revoked"); e == nil || n.Load() != 3 {
				t.Fatal("revoked transfer")
			}
			send(protocolSession(t, c, new(numberedReads)), "fresh")
			if n.Load() != 4 || reads.count != len(calls) {
				t.Fatal("operation count")
			}
			for i := range responses {
				var req struct {
					Model    string
					Tools    []struct{ Function struct{ Name string } }
					Messages []json.RawMessage
				}
				if json.Unmarshal(<-requests, &req) != nil || req.Model != "test" || len(req.Tools) != 1 || req.Tools[0].Function.Name != "get_assignment" {
					t.Fatal("request scope")
				}
				ms := req.Messages
				want := []int{1, 2 + len(calls), 4 + len(calls), 1}[i]
				if len(ms) != want {
					t.Fatalf("request %d history length", i)
				}
				check := func(index int, expected []byte) {
					if !reflect.DeepEqual(protocolJSON(t, ms[index]), protocolJSON(t, expected)) {
						t.Fatalf("request %d message %d changed", i, index)
					}
				}
				if i == 3 {
					check(0, []byte(`{"role":"user","content":"fresh"}`))
					continue
				}
				check(0, []byte(`{"role":"user","content":"review"}`))
				if i == 0 {
					continue
				}
				check(1, message)
				for j, call := range calls {
					var original struct{ ID string }
					var result struct {
						Role, Content string
						ID            string `json:"tool_call_id"`
					}
					var detail academic.Detail
					if json.Unmarshal(call, &original) != nil || json.Unmarshal(ms[2+j], &result) != nil || result.Role != "tool" || result.ID != original.ID || json.Unmarshal([]byte(result.Content), &detail) != nil || detail.ID != "inventory-01" || detail.Title != fmt.Sprintf("Read %d", j+1) {
						t.Fatal("tool result correlation")
					}
				}
				if i == 2 {
					check(len(ms)-2, []byte(stop))
					check(len(ms)-1, []byte(`{"role":"user","content":"follow up"}`))
				}
			}
		})
	}
}

func TestProtocolInvalidBatch(t *testing.T) {
	bad := strings.Replace(invocation, `"tool_calls":[`, `"tool_calls":[{"id":"a","type":"function","function":{"name":"get_assignment","arguments":"{}"},"note":"private-marker"},`, 1)
	var n atomic.Int32
	c := local(t, func(w http.ResponseWriter, r *http.Request) { n.Add(1); io.WriteString(w, bad) })
	reads := new(numberedReads)
	_, e := protocolSession(t, c, reads).Send(t.Context(), "review")
	if e == nil || n.Load() != 1 || reads.count != 0 || strings.Contains(e.Error(), "private-marker") || strings.Contains(e.Error(), "synthetic-key") {
		t.Fatal("unsafe protocol failure")
	}
}

func TestProtocolMalformed(t *testing.T) {
	for name, body := range map[string]string{
		"truncated":       answer[:len(answer)-1],
		"utf8":            strings.Replace(answer, "ok", string([]byte{255}), 1),
		"choices":         strings.Replace(answer, `"choices":[`, `"choices":[{},`, 1),
		"empty":           strings.Replace(answer, "ok", "  ", 1),
		"stop_with_calls": strings.Replace(invocation, "tool_calls", "stop", 1),
		"missing_calls":   strings.Replace(answer, "stop", "tool_calls", 1),
		"empty_name":      strings.Replace(invocation, "get_assignment", " ", 1),
		"wrong_type":      strings.Replace(invocation, `"type":"function"`, `"type":"other"`, 1),
		"negative_input":  strings.Replace(answer, "12", "-1", 1),
		"negative_output": strings.Replace(answer, ":3", ":-3", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, e := decode([]byte(body)); e != errProtocol {
				t.Fatal("expected protocol rejection")
			}
		})
	}
}

func TestProtocolReservedFields(t *testing.T) {
	m := agent.Message{Role: agent.Assistant, Content: "ok", Metadata: map[string]json.RawMessage{}}
	for _, k := range []string{"content", "role", "tool_call_id", "tool_calls"} {
		m.Metadata[k] = json.RawMessage(`"override"`)
	}
	body, e := encode("test", agent.CompletionRequest{Messages: []agent.Message{m}})
	if e != nil || strings.Contains(string(body), "override") {
		t.Fatal("reserved field override")
	}
}

func TestProtocolToolErrors(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{"{}", "[]", "invalid arguments"}, {"get_assignment", "missing_tool", "unknown tool"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			var n atomic.Int32
			c := local(t, func(w http.ResponseWriter, r *http.Request) {
				if n.Add(1) == 1 {
					io.WriteString(w, strings.Replace(invocation, tc.from, tc.to, 1))
					return
				}
				var req struct {
					Messages []struct {
						Role, Content string
						ID            string `json:"tool_call_id"`
					}
				}
				if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 3 {
					t.Error("invalid tool history")
					return
				}
				m := req.Messages[2]
				if m.Role != "tool" || m.ID != "a" || m.Content != tc.want {
					t.Error("unexpected tool failure")
				}
				io.WriteString(w, answer)
			})
			reads := new(numberedReads)
			result, e := protocolSession(t, c, reads).Send(t.Context(), "review")
			if e != nil || result.Reply != "ok" || n.Load() != 2 || reads.count != 0 {
				t.Fatal("invalid tool execution")
			}
		})
	}
}
