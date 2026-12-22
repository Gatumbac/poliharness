package chatcompletions

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/agent"
)

var errProtocol = errors.New("invalid chat completion")

type object map[string]any

func encode(model string, in agent.CompletionRequest) ([]byte, error) {
	return encodeStream(model, in, false)
}

func encodeStream(model string, in agent.CompletionRequest, stream bool) ([]byte, error) {
	messages := make([]object, 0, len(in.Messages))
	for _, m := range in.Messages {
		msg := object{"role": m.Role, "content": m.Content}
		switch m.Role {
		case agent.User, agent.System:
		case agent.ToolResult:
			if m.CallID == "" {
				return nil, errProtocol
			}
			msg["tool_call_id"] = m.CallID
		case agent.Assistant:
			for k, v := range m.Metadata {
				switch k {
				case "role", "content", "tool_calls", "tool_call_id":
					continue
				}
				msg[k] = v
			}
			if len(m.Calls) > 0 {
				if m.Content == "" {
					msg["content"] = nil
				}
				calls := make([]any, 0, len(m.Calls))
				for _, call := range m.Calls {
					// Replay the original object, including signatures on individual calls.
					if len(call.Raw) > 0 {
						calls = append(calls, call.Raw)
						continue
					}
					calls = append(calls, object{"id": call.ID, "type": "function", "function": object{"name": call.Name, "arguments": string(call.Arguments)}})
				}
				msg["tool_calls"] = calls
			}
		default:
			return nil, errProtocol
		}
		messages = append(messages, msg)
	}
	body := object{"model": model, "messages": messages, "stream": stream}
	if len(in.Tools) > 0 {
		tools := make([]object, 0, len(in.Tools))
		for _, d := range in.Tools {
			tools = append(tools, object{"type": "function", "function": object{"name": d.Name, "description": d.Description, "parameters": d.Schema}})
		}
		body["tools"] = tools
	}
	return json.Marshal(body)
}

type completion struct {
	Choices []struct {
		Message map[string]json.RawMessage `json:"message"`
		Finish  string                     `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		Input  *int64 `json:"prompt_tokens"`
		Output *int64 `json:"completion_tokens"`
	} `json:"usage"`
}

func decode(data []byte) (agent.CompletionResponse, error) {
	var wire completion
	var zero agent.CompletionResponse
	if !utf8.Valid(data) || json.Unmarshal(data, &wire) != nil || len(wire.Choices) != 1 {
		return zero, errProtocol
	}
	choice := wire.Choices[0]
	fields := choice.Message
	var m agent.Message
	if json.Unmarshal(fields["role"], &m.Role) != nil || m.Role != agent.Assistant {
		return zero, errProtocol
	}
	if v, ok := fields["content"]; ok && json.Unmarshal(v, &m.Content) != nil {
		return zero, errProtocol
	}
	var calls []json.RawMessage
	if v, ok := fields["tool_calls"]; ok && json.Unmarshal(v, &calls) != nil {
		return zero, errProtocol
	}
	switch choice.Finish {
	case "stop":
		if strings.TrimSpace(m.Content) == "" || len(calls) != 0 {
			return zero, errProtocol
		}
	case "tool_calls":
		if len(calls) == 0 {
			return zero, errProtocol
		}
	default:
		return zero, errProtocol
	}
	ids := map[string]bool{}
	for _, raw := range calls {
		var c struct {
			ID, Type string
			Function struct{ Name, Arguments string }
		}
		if json.Unmarshal(raw, &c) != nil || c.Type != "function" || strings.TrimSpace(c.ID) == "" || ids[c.ID] || strings.TrimSpace(c.Function.Name) == "" || !json.Valid([]byte(c.Function.Arguments)) {
			return zero, errProtocol
		}
		ids[c.ID] = true
		m.Calls = append(m.Calls, agent.ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: json.RawMessage(c.Function.Arguments), Raw: raw})
	}
	delete(fields, "role")
	delete(fields, "content")
	delete(fields, "tool_calls")
	m.Metadata = fields
	result := agent.CompletionResponse{Message: m}
	if u := wire.Usage; u != nil && u.Input != nil && u.Output != nil {
		if *u.Input < 0 || *u.Output < 0 {
			return zero, errProtocol
		}
		result.Usage = &agent.Usage{Input: *u.Input, Output: *u.Output}
	}
	return result, nil
}
