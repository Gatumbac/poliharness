package review

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"math"
)

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Only published levels are selectable. A partial finding cannot borrow
// either endpoint from a binary scale.
func points(c academic.Criterion, f Finding) (float64, bool) {
	if c.Points == nil || !finite(*c.Points) || *c.Points <= 0 || f.Rating == "" {
		return 0, false
	}
	seen := map[string]bool{}
	var result float64
	for _, level := range c.Ratings {
		if level.Points == nil || level.ID == "" || seen[level.ID] || !finite(*level.Points) || *level.Points < 0 || *level.Points > *c.Points {
			return 0, false
		}
		seen[level.ID] = true
		if level.ID == f.Rating {
			result = *level.Points
		}
	}
	return result, seen[f.Rating] && (f.Status == Satisfied && result == *c.Points || f.Status == Partial && result > 0 && result < *c.Points || f.Status == Missing && result == 0)
}
func estimate(task academic.Detail, out Report) *Estimate {
	r := task.Rubric
	if out.Targeted || task.RubricStatus != "available" || !r.CanEstimate() || len(out.Findings) < len(r.Criteria) {
		return nil
	}
	for _, f := range out.Findings {
		if f.Status == Unknown || f.Status == Unverified {
			return nil
		}
	}
	var sum Estimate
	seen := map[string]bool{}
	for i, c := range r.Criteria {
		f := out.Findings[i]
		v, ok := points(c, f)
		if !ok || f.Source != "rubric" || f.Criterion != c.ID || seen[c.ID] || c.ID == "" {
			return nil
		}
		seen[c.ID] = true
		sum.Maximum += *c.Points
		sum.Points += v
	}
	if !finite(sum.Maximum) || !finite(sum.Points) {
		return nil
	}
	return &sum
}
