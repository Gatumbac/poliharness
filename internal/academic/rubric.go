package academic

import "math"

// CanEstimate requires a complete discrete scale. Evidence and the selected
// level for each finding are checked separately by the review service.
func (r *Rubric) CanEstimate() bool {
	if r == nil || !r.Graded || r.GradingUnknown || r.FreeForm || r.PointsHidden || len(r.Criteria) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, c := range r.Criteria {
		if c.ID == "" || seen[c.ID] || c.UseRange || c.Points == nil || !(*c.Points > 0) || math.IsInf(*c.Points, 0) {
			return false
		}
		seen[c.ID] = true
		levels := map[string]bool{}
		zero, full := false, false
		for _, l := range c.Ratings {
			if l.ID == "" || levels[l.ID] || l.Points == nil || !(*l.Points >= 0 && *l.Points <= *c.Points) {
				return false
			}
			levels[l.ID] = true
			zero = zero || *l.Points == 0
			full = full || *l.Points == *c.Points
		}
		if !zero || !full {
			return false
		}
	}
	return true
}
