package chatcompletions

import (
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/agent"
	"strings"
	"testing"
)

const answer = `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":12,"completion_tokens":3}}`
const invocation = `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,"extra":{"opaque":9007199254740993},"tool_calls":[{"type":"function","id":"a","function":{"name":"get_assignment","arguments":"{}"},"extra_content":{"google":{"thought_signature":"synthetic"}}}]}}]}`

func TestRoundTrip(t *testing.T) {
	data := strings.Replace(invocation, `"tool_calls":[`, `"tool_calls":[{"type":"function","id":"b","function":{"name":"list_files","arguments":"{}"}},`, 1)
	r, e := decode([]byte(data))
	if e != nil || len(r.Message.Calls) != 2 || r.Usage != nil {
		t.Fatal(e)
	}
	body, e := encode("model", agent.CompletionRequest{Messages: []agent.Message{r.Message}})
	if e != nil || !strings.Contains(string(body), "9007199254740993") {
		t.Fatal(e)
	}
	for _, call := range r.Message.Calls {
		if !strings.Contains(string(body), string(call.Raw)) {
			t.Fatal("lost opaque call")
		}
	}
	v, e := decode([]byte(answer))
	if e != nil || v.Usage == nil || v.Usage.Input != 12 || v.Usage.Output != 3 {
		t.Fatal(e)
	}
	v, e = decode([]byte(strings.Replace(answer, "prompt_tokens", "other", 1)))
	if e != nil || v.Usage != nil {
		t.Fatal("unknown usage")
	}
}
func TestMalformed(t *testing.T) {
	for _, data := range []string{"bad", "{}", `{"choices":[]}`, strings.Replace(answer, "stop", "length", 1), strings.Replace(answer, "assistant", "user", 1), strings.Replace(invocation, "{}", "bad", 1), strings.Replace(invocation, `"a"`, `""`, 1)} {
		if _, e := decode(json.RawMessage(data)); e == nil {
			t.Fatal("accepted incomplete response")
		}
	}
}

func TestSystemMessage(t *testing.T) {
	b, e := encode("test", agent.CompletionRequest{Messages: []agent.Message{{Role: agent.System, Content: "trusted"}, {Role: agent.User, Content: "question"}}})
	if e != nil || !strings.Contains(string(b), `"role":"system"`) {
		t.Fatal("missing system message")
	}
}
