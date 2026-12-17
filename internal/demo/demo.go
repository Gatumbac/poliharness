package demo

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/Gatumbac/poliharness/internal/agent"
)

type fixture struct{ name, text string }

func (f fixture) Name() string                 { return f.name }
func (f fixture) Description() string          { return "Read synthetic " + f.name }
func (f fixture) Permission() agent.Permission { return agent.Read }
func (f fixture) Schema() json.RawMessage {
	return []byte(`{"type":"object","additionalProperties":false}`)
}

func (f fixture) Run(_ context.Context, args json.RawMessage) (string, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(args, &fields) != nil || fields == nil || len(fields) > 0 {
		return "", errors.New("expected empty object")
	}
	return f.text, nil
}

func New() (*agent.Agent, error) {
	reg, e := agent.NewRegistry(fixture{"requirements", "question recruitment timeline"}, fixture{"draft", "question sample"})
	if e != nil {
		return nil, e
	}
	return agent.New(agent.Config{Provider: script{}, Registry: reg})
}

type script struct{}

func (script) Complete(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	m := agent.Message{Role: agent.Assistant}
	history := r.Messages
	switch {
	case len(history) == 1:
		for _, tool := range r.Tools {
			m.Calls = append(m.Calls, agent.ToolCall{ID: tool.Name, Name: tool.Name, Arguments: []byte("{}")})
		}
	case len(history) == 4:
		draft := strings.Fields(history[3].Content)
		for _, item := range strings.Fields(history[2].Content) {
			switch item {
			case "question":
				if slices.Contains(draft, "question") {
					m.Content += "✓ Ya definiste la pregunta de investigación.\n"
				}
			case "recruitment":
				if slices.Contains(draft, "sample") && !slices.Contains(draft, item) {
					m.Content += "◐ Describiste la muestra, pero falta explicar cómo reclutarás a los participantes.\n"
				}
			case "timeline":
				if !slices.Contains(draft, item) {
					m.Content += "✗ Falta incluir el cronograma."
				}
			}
		}
	case len(history) == 6 && slices.Contains(strings.Fields(history[2].Content), "recruitment"):
		m.Content = "Empieza por explicar cómo contactarás a los participantes. Después, añade las fechas de recolección y análisis de datos."
	default:
		return agent.CompletionResponse{}, errors.New("unexpected demo history")
	}
	return agent.CompletionResponse{Message: m}, nil
}
