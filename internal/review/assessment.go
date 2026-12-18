package review

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"strings"
)

type Status string

const (
	Satisfied  Status = "satisfied"
	Partial    Status = "partial"
	Missing    Status = "missing"
	Unverified Status = "unverified"
	Unknown    Status = "unknown"
)

type Citation struct {
	Path  string `json:"path"`
	Start int    `json:"start_line"`
	End   int    `json:"end_line"`
	Quote string `json:"quote,omitempty"`
}
type EvaluationRequest struct {
	Question   string   `json:"question,omitempty"`
	Criterion  string   `json:"criterion,omitempty"`
	References []string `json:"references,omitempty"`
}
type Finding struct {
	Description string     `json:"description,omitempty"`
	Criterion   string     `json:"criterion"`
	Source      string     `json:"source"`
	Passage     string     `json:"passage,omitempty"`
	Reference   *Citation  `json:"reference,omitempty"`
	Status      Status     `json:"status"`
	Explanation string     `json:"explanation"`
	Evidence    []Citation `json:"evidence"`
	Next        string     `json:"next_step"`
	Rating      string     `json:"rating_id,omitempty"`
}
type proposal struct {
	Findings []Finding `json:"findings"`
}
type Estimate struct {
	Points  float64 `json:"points"`
	Maximum float64 `json:"maximum"`
}
type Report struct {
	Rejections   []string       `json:"-"` // Diagnostic codes only, excluded from follow-up context.
	Mode         Mode           `json:"mode"`
	Course       string         `json:"course,omitempty"`
	Assignment   string         `json:"assignment,omitempty"`
	Targeted     bool           `json:"targeted"`
	RubricStatus string         `json:"rubric_status"`
	Findings     []Finding      `json:"findings"`
	Advice       []Finding      `json:"advice,omitempty"`
	Counts       map[Status]int `json:"counts"`
	Limitations  []string       `json:"limitations,omitempty"`
	Estimate     *Estimate      `json:"estimate,omitempty"`
}
type requirements struct {
	task    academic.Detail
	manual  string
	request EvaluationRequest
}

func (r requirements) criterion(id string) (academic.Criterion, bool) {
	if r.task.Rubric != nil {
		for _, c := range r.task.Rubric.Criteria {
			if c.ID == id && id != "" {
				return c, true
			}
		}
	}
	return academic.Criterion{}, false
}
func (r requirements) recognizes(f Finding) bool {
	if strings.TrimSpace(f.Criterion) == "" {
		return false
	}
	if f.Source == "rubric" {
		_, ok := r.criterion(f.Criterion)
		return ok && f.Passage == "" && f.Reference == nil
	}
	if _, ok := r.criterion(f.Criterion); ok || f.Rating != "" {
		return false
	}
	if f.Source != "reference" && f.Reference != nil {
		return false
	}
	if f.Source == "general" {
		return f.Passage == ""
	}
	if strings.TrimSpace(f.Passage) == "" {
		return false
	}
	switch f.Source {
	case "user":
		return strings.Contains(r.manual, f.Passage)
	case "assignment":
		return r.task.Instructions != nil && strings.Contains(*r.task.Instructions, f.Passage)
	case "reference":
		if f.Reference == nil || f.Reference.Quote != f.Passage {
			return false
		}
		for _, p := range r.request.References {
			if p == f.Reference.Path {
				return true
			}
		}
	}
	return false
}
