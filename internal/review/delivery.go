package review

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/tools"
	"strings"
)

func restrictProposal(d academic.Detail, p *proposal, c tools.AssignmentCoverage) bool {
	if c.Full {
		return false
	}
	incomplete := !c.Summary
	var visible string
	if d.Instructions != nil {
		r := []rune(*d.Instructions)
		visible = string(r[:min(len(r), c.Instructions)])
		incomplete = incomplete || c.Instructions < len(r)
	}
	if d.Rubric != nil {
		for _, item := range d.Rubric.Criteria {
			if !c.Criteria[item.ID] {
				incomplete = true
			}
		}
	}
	kept := p.Findings[:0]
	for _, f := range p.Findings {
		if f.Source == "rubric" && !c.Criteria[f.Criterion] || f.Source == "assignment" && !strings.Contains(visible, f.Passage) {
			continue
		}
		kept = append(kept, f)
	}
	p.Findings = kept
	return incomplete
}
