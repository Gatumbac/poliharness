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

func TestNoRubric(t *testing.T) {
	text := "Describe la muestra y el reclutamiento. Incluye un cronograma."
	r := requirements{}
	r.task.Instructions = &text
	r.task.RubricStatus = "absent"
	p, e := decodeProposal(`{"findings":[{"criterion":"sample","source":"assignment","passage":"Describe la muestra y el reclutamiento.","status":"partial","explanation":"Falta el reclutamiento.","next_step":"Explica la selección.","evidence":[{"path":"draft.md","start_line":1,"end_line":1}]},{"criterion":"schedule","source":"assignment","passage":"Incluye un cronograma.","status":"missing","explanation":"Falta el cronograma.","next_step":"Añade fechas.","evidence":[{"path":"draft.md","start_line":1,"end_line":1}]},{"criterion":"invalid","points":10}]}`)
	if e != nil {
		t.Fatal(e)
	}
	c := coverage{"draft.md": {total: 1, lines: map[int]string{1: "30 estudiantes"}, read: map[int]bool{1: true}}}
	out := consolidate(r, p, c)
	if out.Estimate != nil || out.Counts[Partial] != 1 || out.Counts[Missing] != 1 || len(out.Limitations) != 1 {
		t.Fatal("invalid report")
	}

	// Only the sample section reached the model. It cannot establish that
	// the entire proposal lacks a timeline, even if it cites all 12 lines.
	p.Findings[0].Evidence = []Citation{{Path: "proposal.md", Start: 4, End: 8}}
	p.Findings[1].Evidence = []Citation{{Path: "proposal.md", Start: 1, End: 12}}
	section := coverage{"proposal.md": {total: 12, lines: map[int]string{4: "Sample", 5: "30 students", 6: "Travel time", 7: "Attendance", 8: "Aggregate results"}, read: map[int]bool{4: true, 5: true, 6: true, 7: true, 8: true}}}
	out = consolidate(r, proposal{Findings: p.Findings[:2]}, section)
	if len(out.Findings) != 1 || out.Counts[Partial] != 1 || len(out.Limitations) != 1 || out.Estimate != nil {
		t.Fatal("partial read established an omission")
	}
	p.Findings[1].Status = Unknown
	p.Findings[1].Evidence = []Citation{}
	p.Findings[1].Explanation = "Solo pude leer la sección de la muestra."
	p.Findings[1].Next = "Comparte el resto del borrador."
	out = consolidate(r, proposal{Findings: p.Findings[:2]}, section)
	if out.Counts[Unknown] != 1 || out.Counts[Partial] != 1 || len(out.Limitations) != 0 {
		t.Fatal("unresolved timeline not preserved")
	}
}
