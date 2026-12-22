package chatcompletions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func (c *Client) CompleteStream(ctx context.Context, in agent.CompletionRequest, onText func(string)) (agent.CompletionResponse, error) {
	var zero agent.CompletionResponse
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	payload, e := encodeStream(c.model, in, true)
	if e != nil {
		return zero, errProtocol
	}
	snapshot := string(payload)
	for attempt := 0; ; attempt++ {
		var result agent.CompletionResponse
		e := consent.Transfer(ctx, c.Target(), snapshot, c.key, func(ctx context.Context, s workspace.Snapshot) error {
			var err error
			result, err = c.postStream(ctx, s, onText)
			return err
		})
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if e == nil {
			return result, nil
		}
		status, ok := e.(StatusError)
		if c.disableRetries || !ok || attempt >= len(delays) || (status.Code != 429 && status.Code != 503) {
			return zero, e
		}
		if c.retry != nil {
			c.retry()
		}
		if e = c.wait(ctx, delays[attempt]); e != nil {
			return zero, e
		}
	}
}

func (c *Client) postStream(ctx context.Context, s workspace.Snapshot, onText func(string)) (agent.CompletionResponse, error) {
	var zero agent.CompletionResponse
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, s.Destination, strings.NewReader(s.Payload))
	if e != nil {
		return zero, errTransport
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	resp, e := c.http.Do(req)
	if errors.Is(e, context.DeadlineExceeded) {
		return zero, context.DeadlineExceeded
	}
	if e != nil {
		return zero, errTransport
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return zero, StatusError{resp.StatusCode}
	}
	typ, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if typ == "text/event-stream" {
		return decodeStream(ctx, resp.Body, onText)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil || len(data) > maxResponse {
		return zero, errTransport
	}
	res, err := decode(data)
	if err != nil {
		return zero, err
	}
	if onText != nil && len(res.Message.Calls) == 0 && res.Message.Content != "" {
		onText(res.Message.Content)
	}
	return res, nil
}

type streamChunk struct {
	Choices []struct {
		Delta  map[string]json.RawMessage `json:"delta"`
		Finish *string                    `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		Input  *int64 `json:"prompt_tokens"`
		Output *int64 `json:"completion_tokens"`
	} `json:"usage"`
}

type toolAccum struct {
	id, typ, name string
	args          strings.Builder
	nested        object
	extra         map[string]json.RawMessage
}

func decodeStream(ctx context.Context, body io.Reader, onText func(string)) (agent.CompletionResponse, error) {
	var zero agent.CompletionResponse
	reader := bufio.NewReader(io.LimitReader(body, maxResponse+1))
	var (
		total        int
		role         agent.Role
		content      strings.Builder
		finish       string
		sawToolCalls bool
		usage        *agent.Usage
		tools        = map[int]*toolAccum{}
		metaStrings  = map[string]*strings.Builder{}
		metaRaw      = map[string]json.RawMessage{}
	)
	for {
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		line, err := reader.ReadBytes('\n')
		total += len(line)
		if total > maxResponse {
			return zero, errTransport
		}
		if len(line) > 0 {
			if !utf8.Valid(line) {
				return zero, errProtocol
			}
			s := strings.TrimRight(string(line), "\r\n")
			if strings.HasPrefix(s, "data:") {
				payload := strings.TrimSpace(strings.TrimPrefix(s, "data:"))
				if payload == "[DONE]" {
					break
				}
				if payload != "" {
					var chunk streamChunk
					if json.Unmarshal([]byte(payload), &chunk) != nil {
						return zero, errProtocol
					}
					if u := chunk.Usage; u != nil && u.Input != nil && u.Output != nil {
						if *u.Input < 0 || *u.Output < 0 {
							return zero, errProtocol
						}
						usage = &agent.Usage{Input: *u.Input, Output: *u.Output}
					}
					if len(chunk.Choices) > 1 {
						return zero, errProtocol
					}
					if len(chunk.Choices) == 1 {
						if finish != "" {
							return zero, errProtocol
						}
						ch := chunk.Choices[0]
						if ch.Finish != nil && *ch.Finish != "" {
							finish = *ch.Finish
						}
						if err := mergeDelta(ch.Delta, &role, &content, &sawToolCalls, tools, metaStrings, metaRaw, onText); err != nil {
							return zero, err
						}
					}
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			if ctx.Err() != nil {
				return zero, ctx.Err()
			}
			return zero, errTransport
		}
	}
	if role == "" {
		role = agent.Assistant
	}
	if role != agent.Assistant {
		return zero, errProtocol
	}
	m := agent.Message{Role: role, Content: content.String()}
	if len(tools) > 0 {
		indices := make([]int, 0, len(tools))
		for idx := range tools {
			indices = append(indices, idx)
		}
		slices.Sort(indices)
		ids := map[string]bool{}
		for _, idx := range indices {
			t := tools[idx]
			if t.typ == "" {
				t.typ = "function"
			}
			args := t.args.String()
			if t.typ != "function" || strings.TrimSpace(t.id) == "" || ids[t.id] || strings.TrimSpace(t.name) == "" || !json.Valid([]byte(args)) {
				return zero, errProtocol
			}
			ids[t.id] = true
			fn := t.nested
			if fn == nil {
				fn = object{}
			}
			fn["name"] = t.name
			fn["arguments"] = args
			rawObj := object{
				"id":       t.id,
				"type":     t.typ,
				"function": fn,
			}
			for k, v := range t.extra {
				rawObj[k] = v
			}
			raw, err := json.Marshal(rawObj)
			if err != nil {
				return zero, errProtocol
			}
			m.Calls = append(m.Calls, agent.ToolCall{
				ID:        t.id,
				Name:      t.name,
				Arguments: json.RawMessage(args),
				Raw:       raw,
			})
		}
	}
	switch finish {
	case "stop":
		if strings.TrimSpace(m.Content) == "" || len(m.Calls) != 0 {
			return zero, errProtocol
		}
	case "tool_calls":
		if len(m.Calls) == 0 {
			return zero, errProtocol
		}
	default:
		return zero, errProtocol
	}
	if len(metaStrings) > 0 || len(metaRaw) > 0 {
		m.Metadata = make(map[string]json.RawMessage, len(metaStrings)+len(metaRaw))
		for k, v := range metaRaw {
			m.Metadata[k] = v
		}
		for k, b := range metaStrings {
			raw, err := json.Marshal(b.String())
			if err != nil {
				return zero, errProtocol
			}
			m.Metadata[k] = raw
		}
	}
	return agent.CompletionResponse{Message: m, Usage: usage}, nil
}

func isNullRaw(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func mergeDelta(
	delta map[string]json.RawMessage,
	role *agent.Role,
	content *strings.Builder,
	sawToolCalls *bool,
	tools map[int]*toolAccum,
	metaStrings map[string]*strings.Builder,
	metaRaw map[string]json.RawMessage,
	onText func(string),
) error {
	if !isNullRaw(delta["tool_calls"]) && len(delta["tool_calls"]) > 0 {
		onText = nil
	}
	for k, raw := range delta {
		if isNullRaw(raw) {
			continue
		}
		switch k {
		case "role":
			var r agent.Role
			if json.Unmarshal(raw, &r) != nil {
				return errProtocol
			}
			if r != "" {
				if r != agent.Assistant {
					return errProtocol
				}
				*role = r
			}
		case "content":
			var s string
			if json.Unmarshal(raw, &s) != nil {
				return errProtocol
			}
			if s != "" {
				content.WriteString(s)
				if !*sawToolCalls && onText != nil {
					onText(s)
				}
			}
		case "tool_calls":
			var items []map[string]json.RawMessage
			if json.Unmarshal(raw, &items) != nil {
				return errProtocol
			}
			for _, item := range items {
				*sawToolCalls = true
				idx := 0
				if v, ok := item["index"]; ok && !isNullRaw(v) {
					if json.Unmarshal(v, &idx) != nil || idx < 0 {
						return errProtocol
					}
				}
				acc := tools[idx]
				if acc == nil {
					acc = &toolAccum{}
					tools[idx] = acc
				}
				for fk, fv := range item {
					if isNullRaw(fv) || fk == "index" {
						continue
					}
					switch fk {
					case "id":
						var s string
						if json.Unmarshal(fv, &s) != nil {
							return errProtocol
						}
						if s != "" {
							if acc.id != "" && acc.id != s {
								return errProtocol
							}
							acc.id = s
						}
					case "type":
						var s string
						if json.Unmarshal(fv, &s) != nil {
							return errProtocol
						}
						if s != "" {
							if acc.typ != "" && acc.typ != s {
								return errProtocol
							}
							acc.typ = s
						}
					case "function":
						var fields map[string]json.RawMessage
						if json.Unmarshal(fv, &fields) != nil {
							return errProtocol
						}
						if acc.nested == nil {
							acc.nested = object{}
						}
						for key, value := range fields {
							if key != "name" && key != "arguments" {
								acc.nested[key] = value
							}
						}
						var fn struct {
							Name      *string `json:"name"`
							Arguments *string `json:"arguments"`
						}
						if json.Unmarshal(fv, &fn) != nil {
							return errProtocol
						}
						if fn.Name != nil {
							acc.name += *fn.Name
						}
						if fn.Arguments != nil {
							acc.args.WriteString(*fn.Arguments)
						}
					default:
						if acc.extra == nil {
							acc.extra = map[string]json.RawMessage{}
						}
						acc.extra[fk] = slices.Clone(fv)
					}
				}
			}
		default:
			var s string
			if json.Unmarshal(raw, &s) == nil {
				b := metaStrings[k]
				if b == nil {
					b = &strings.Builder{}
					metaStrings[k] = b
				}
				b.WriteString(s)
			} else {
				metaRaw[k] = slices.Clone(raw)
			}
		}
	}
	return nil
}
