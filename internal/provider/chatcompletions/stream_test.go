package chatcompletions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/agent"
)

func TestCompleteStreamTextAndMetadata(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["stream"] != true {
			t.Errorf("expected stream=true, got %v %v", body["stream"], err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunks := []string{
			": keep-alive\n\n",
			"data: {\"choices\":[{\"delta\":{\"role\":\"assistant\",\"reasoning_content\":\"paso 1 \"}}]}\n\n",
			"data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"paso 2\",\"content\":\"Hola \"}}]}\n\n",
			"data: {\"choices\":[{\"delta\":{\"content\":\"mundo\"},\"finish_reason\":\"stop\"}]}\n\n",
			"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":5}}\n\n",
			"data: [DONE]\n\n",
		}
		for _, ch := range chunks {
			fmt.Fprint(w, ch)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer srv.Close()

	c, err := New(Config{Provider: "deepseek", BaseURL: srv.URL, APIKey: "sk-test", Model: "deepseek-flash"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := approved(t, c)
	var deltas []string
	res, err := c.CompleteStream(ctx, agent.CompletionRequest{
		Messages: []agent.Message{{Role: agent.User, Content: "hola"}},
	}, func(d string) { deltas = append(deltas, d) })
	if err != nil {
		t.Fatalf("CompleteStream failed: %v", err)
	}
	if strings.Join(deltas, "") != "Hola mundo" || len(deltas) != 2 {
		t.Fatalf("unexpected deltas: %#v", deltas)
	}
	if res.Message.Content != "Hola mundo" || res.Message.Role != agent.Assistant {
		t.Fatalf("unexpected message: %+v", res.Message)
	}
	if string(res.Message.Metadata["reasoning_content"]) != `"paso 1 paso 2"` {
		t.Fatalf("unexpected reasoning_content metadata: %s", res.Message.Metadata["reasoning_content"])
	}
	if res.Usage == nil || res.Usage.Input != 12 || res.Usage.Output != 5 {
		t.Fatalf("unexpected usage: %+v", res.Usage)
	}
}

func TestCompleteStreamToolCallsAndRetry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"role\":\"assistant\",\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"type\":\"function\",\"function\":{\"name\":\"get_assignment\",\"arguments\":\"{\\\"off\"}}]}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\"set\\\":0}\"},\"extra_content\":{\"sig\":\"abc\"}}]},\"finish_reason\":\"tool_calls\"}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	c, err := New(Config{Provider: "deepseek", BaseURL: srv.URL, APIKey: "sk-test", Model: "deepseek-flash"})
	if err != nil {
		t.Fatal(err)
	}
	c.wait = func(context.Context, time.Duration) error { return nil }
	ctx := approved(t, c)
	var streamed strings.Builder
	res, err := c.CompleteStream(ctx, agent.CompletionRequest{
		Messages: []agent.Message{{Role: agent.User, Content: "revisa"}},
	}, func(d string) { streamed.WriteString(d) })
	if err != nil {
		t.Fatalf("CompleteStream tool calls failed: %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 1 retry, got %d hits", hits.Load())
	}
	if streamed.Len() != 0 {
		t.Fatalf("expected no text deltas during tool calls, got %q", streamed.String())
	}
	if len(res.Message.Calls) != 1 || res.Message.Calls[0].ID != "call_1" || res.Message.Calls[0].Name != "get_assignment" || string(res.Message.Calls[0].Arguments) != `{"offset":0}` {
		t.Fatalf("unexpected tool calls: %+v", res.Message.Calls)
	}
	if !strings.Contains(string(res.Message.Calls[0].Raw), `"extra_content"`) {
		t.Fatalf("expected opaque extra_content preserved in Raw: %s", res.Message.Calls[0].Raw)
	}
}

func TestCompleteStreamJSONFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Respuesta directa"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()

	c, err := New(Config{Provider: "deepseek", BaseURL: srv.URL, APIKey: "sk-test", Model: "deepseek-flash"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := approved(t, c)
	var got string
	res, err := c.CompleteStream(ctx, agent.CompletionRequest{
		Messages: []agent.Message{{Role: agent.User, Content: "hola"}},
	}, func(d string) { got += d })
	if err != nil || res.Message.Content != "Respuesta directa" || got != "Respuesta directa" {
		t.Fatalf("unexpected fallback result: res=%+v got=%q err=%v", res, got, err)
	}
}

func TestMixedDelta(t *testing.T) {
	const data = `data: {"choices":[{"delta":{"content":"draft","tool_calls":[{"index":1,"id":"b","function":{"name":"second","arguments":"{}","opaque":{"sig":1}}},{"index":0,"id":"a","function":{"name":"first","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}
`
	r, err := decodeStream(t.Context(), strings.NewReader(data), func(string) { t.Fatal("draft") })
	if err != nil || len(r.Message.Calls) != 2 || r.Message.Calls[0].ID != "a" || !strings.Contains(string(r.Message.Calls[1].Raw), `"opaque":{"sig":1}`) {
		t.Fatal("lost tool fields", err)
	}
	for _, bad := range []string{"data: {", data + data, strings.Replace(data, `"finish_reason":"tool_calls"`, `"finish_reason":null`, 1), strings.Repeat("x", maxResponse+1)} {
		if _, err := decodeStream(t.Context(), strings.NewReader(bad), nil); err == nil {
			t.Fatal("accepted invalid stream")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := decodeStream(ctx, strings.NewReader(data), nil); err != context.Canceled {
		t.Fatal(err)
	}
}
