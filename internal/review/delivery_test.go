package review

import (
	"testing"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/tools"
)

func TestPartialAssignmentDelivery(t *testing.T) {
	text := "📝 unseen"
	d := academic.Detail{Assignment: academic.Assignment{Instructions: &text}, Rubric: &academic.Rubric{Criteria: []academic.Criterion{{ID: "a"}, {ID: "b"}}}}
	p := proposal{Findings: []Finding{{Source: "assignment", Criterion: "x", Passage: "unseen"}, {Source: "rubric", Criterion: "a"}, {Source: "rubric", Criterion: "b"}}}
	c := tools.AssignmentCoverage{Summary: true, Instructions: 2, Criteria: map[string]bool{"a": true}}
	if !restrictProposal(d, &p, c) || len(p.Findings) != 1 || p.Findings[0].Criterion != "a" {
		t.Fatal("unseen source accepted")
	}
	c.Instructions = len([]rune(text))
	c.Criteria["b"] = true
	if restrictProposal(d, &p, c) {
		t.Fatal("complete sections marked partial")
	}
}
