package chatcompletions

import (
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func local(t *testing.T, h http.HandlerFunc) *Client {
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, e := New(Config{BaseURL: srv.URL + "/v1/", APIKey: "synthetic-key", Model: "test"})
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestAgentHTTP(t *testing.T) {
	var calls atomic.Int32
	c := local(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer synthetic-key" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("wrong request")
		}
		data, _ := io.ReadAll(r.Body)
		body := string(data)
		if !json.Valid(data) || !strings.Contains(body, `"model":"test"`) || !strings.Contains(body, "get_assignment") {
			t.Error("bad payload")
		}
		if calls.Add(1) == 1 {
			io.WriteString(w, invocation)
			return
		}
		for _, want := range []string{"thought_signature", "inventory-01", `"tool_call_id":"a"`, "rubric_status"} {
			if !strings.Contains(body, want) {
				t.Error(want)
			}
		}
		io.WriteString(w, answer)
	})
	now := time.Unix(0, 0)
	s, e := tools.NewSession(agent.Config{Provider: c}, academic.New(demo.NewCoursework(now), now), workspace.Key{Course: "programming", Assignment: "inventory-01"}, nil)
	if e != nil {
		t.Fatal(e)
	}
	result, e := s.Send(t.Context(), "review")
	if e != nil || result.Reply != "ok" || calls.Load() != 2 {
		t.Fatal(e)
	}
}
func TestTransport(t *testing.T) {
	for _, url := range []string{"http://example.org", "https://user@example.org", "https://example.org?key=x", "broken"} {
		if _, e := New(Config{BaseURL: url, Model: "model", APIKey: "fake"}); e == nil {
			t.Fatal("invalid endpoint")
		}
	}
	for _, status := range []int{200, 302, 400, 401, 403, 404, 500} {
		var calls atomic.Int32
		c := local(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Location", "/other")
			w.WriteHeader(status)
			if status == 200 {
				io.WriteString(w, answer+strings.Repeat(" ", maxResponse))
			} else {
				io.WriteString(w, "private-marker")
			}
		})
		_, e := c.Complete(t.Context(), agent.CompletionRequest{})
		if calls.Load() != 1 || e == nil || strings.Contains(e.Error(), "private-marker") || strings.Contains(e.Error(), "synthetic-key") {
			t.Fatal(status)
		}
	}
	c := local(t, func(w http.ResponseWriter, r *http.Request) { time.Sleep(50 * time.Millisecond) })
	c.http.Timeout = time.Millisecond
	if _, e := c.Complete(t.Context(), agent.CompletionRequest{}); e == nil {
		t.Fatal("timeout")
	}
}
