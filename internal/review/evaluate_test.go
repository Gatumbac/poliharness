package review

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"strings"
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
	if len(out.Rejections) != 1 || out.Rejections[0] != "incomplete_document" || len(out.Findings) != 1 || out.Counts[Partial] != 1 || len(out.Limitations) != 1 || out.Estimate != nil {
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

func TestAssessmentDiagnostics(t *testing.T) {
	for _, tc := range []struct{ raw, code string }{
		{"```json\n{}\n```", "empty_findings"},
		{"{", "incomplete_json"},
		{"not JSON", "invalid_json"},
		{"{} {}", "trailing_data"},
		{"{}", "empty_findings"},
		{`{"findings":true}`, "envelope_type"},
		{`{"private-marker":true}`, "envelope_unknown_field"},
		{`{"findings":[{"private-marker":true}]}`, "finding_unknown_field"},
		{`{"findings":[{"criterion":42}]}`, "finding_type"},
		{`{"findings":[{}]}`, "missing_criterion"},
		{`{"findings":[{"criterion":"R1","description":"private-marker"}]}`, "reserved_description"},
		{strings.Repeat("x", 128<<10+1), "size_limit"},
		{string([]byte{255}), "invalid_utf8"},
		{`{"findings":[` + strings.Repeat("{},", 128) + "{}]}", "finding_limit"},
	} {
		_, err := decodeProposal(tc.raw)
		if !errors.Is(err, ErrAssessment) || err.Error() != ErrAssessment.Error() || AssessmentCode(err) != tc.code {
			t.Errorf("incorrect sanitized diagnostic for %s", tc.code)
		}
	}
	if AssessmentCode(errors.New("private-marker")) != "" {
		t.Fatal("unexpected external diagnostic")
	}
}

func TestProposalFence(t *testing.T) {
	const body = "{\"findings\":[{\"criterion\":\"R1\",\"explanation\":\"Keep the ``` marker.\"}]}"
	const fenced = "```json\n" + body + "\n```"
	for _, raw := range []string{body, fenced, "```\n" + body + "\n```", " \r\n```JSON \r\n" + body + "\r\n  ```\r\n"} {
		p, err := decodeProposal(raw)
		if err != nil || len(p.Findings) != 1 || p.Findings[0].Explanation != "Keep the ``` marker." {
			t.Error("valid proposal changed or rejected")
		}
	}
	for _, raw := range []string{
		"intro\n" + fenced, fenced + "\nafter", fenced + "\n" + fenced,
		"```json\n" + body, "```json\n" + body + "```", "```js\n" + body + "\n```",
		"```json\n" + body + " {}\n```", "```json\n{\n```",
		"```json\n" + `{"findings":[{"criterion":"R1","points":10}]}` + "\n```",
	} {
		if _, err := decodeProposal(raw); !errors.Is(err, ErrAssessment) {
			t.Error("invalid proposal accepted")
		}
	}
}

func TestReassessmentUnknownProvenance(t *testing.T) {
	var r requirements
	r.task.Rubric = &academic.Rubric{Criteria: []academic.Criterion{{ID: "A", Description: "Describe the goal"}}}
	f := Finding{Criterion: "A", Source: "rubric", Status: Satisfied, Explanation: "The goal is stated.", Next: "Confirm the scope.", Evidence: []Citation{{Path: "draft.md", Start: 1, End: 1}}}
	check := func(c coverage, want Status, citations int, rejection string) {
		t.Helper()
		out := consolidate(r, proposal{Findings: []Finding{f}}, c)
		if len(out.Findings) != 1 || out.Findings[0].Status != want || len(out.Findings[0].Evidence) != citations || strings.Join(out.Rejections, ",") != rejection {
			t.Fatalf("unexpected consolidation: %+v", out)
		}
	}
	check(coverage{"draft.md": {total: 1, lines: map[int]string{1: "Goal"}}}, Satisfied, 1, "")
	expanded := coverage{"draft.md": {total: 2, lines: map[int]string{1: "Goal", 2: "Additional context"}}}
	check(expanded, Satisfied, 1, "")
	f.Status = Unknown
	f.Explanation = "The scope is ambiguous."
	f.Evidence = append(f.Evidence, Citation{Path: "draft.md", Start: 2, End: 2})
	check(expanded, Unknown, 2, "")
	f.Evidence[1].End = 3
	check(expanded, Unknown, 0, "invalid_range")
}
