package review

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/agent"
	"testing"
)

type fakeAssessment string

func (p fakeAssessment) Complete(context.Context, agent.CompletionRequest) (agent.CompletionResponse, error) {
	return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: string(p)}}, nil
}
func TestEvaluateGeneral(t *testing.T) {
	for _, raw := range []string{`{}`, `{"findings":[{"points":7}]}`, `{"findings":[]} {}`, "bad"} {
		if _, e := decodeProposal(raw); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	p := fakeAssessment(`{"findings":[{"source":"general","criterion":"clarity","status":"unknown","explanation":"Falta contexto.","next_step":"Comparte el texto.","evidence":[]}]}`)
	s, e := New(nil, nil).Open(t.Context(), Request{Mode: General}, Options{Offline: true, Agent: agent.Config{Provider: p}})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.Evaluate(t.Context(), EvaluationRequest{})
	if e != nil || len(r.Advice) != 1 {
		t.Fatal(e)
	}
	r.Advice[0].Next = "changed"
	if last, ok := s.LastReport(); !ok || last.Advice[0].Next == "changed" {
		t.Fatal("shared report")
	}
}
