package tools

import (
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"sort"
	"strings"
)

const assignmentSchema = `{"type":"object","properties":{"section":{"type":"string","enum":["instructions","rubric"]},"offset":{"type":"integer","minimum":0},"fragment":{"type":"integer","minimum":0}},"additionalProperties":false}`

type pageMap = map[string]any

func encodePage(v any) string { b, _ := json.Marshal(v); return string(b) }

func assignmentPage(fields pageMap, d academic.Detail, args map[string]json.RawMessage, limit int) string {
	full := encodePage(fields)
	if workspace.Sensitive(full) || d.Instructions != nil && workspace.Sensitive(*d.Instructions) {
		return `{"error":"restricted"}`
	}
	if len(args) == 0 {
		if len(full) <= limit {
			return full
		}
		delete(fields, "instructions")
		delete(fields, "rubric")
		sections := []string{}
		if d.Instructions != nil && *d.Instructions != "" {
			sections = append(sections, "instructions")
		}
		if d.Rubric != nil {
			sections = append(sections, "rubric")
			r := *d.Rubric
			r.Criteria = nil
			fields["rubric"] = r
		}
		fields["sections"] = sections
		fields["partial"] = true
		if out := encodePage(fields); len(out) <= limit {
			return out
		}
		return tooLarge
	}
	var offset, fragment int
	if raw, ok := args["offset"]; ok {
		if json.Unmarshal(raw, &offset) != nil || offset < 0 {
			return invalid
		}
	}
	section := value(args["section"])
	p := pageMap{"section": section, "offset": offset}
	if section == "instructions" {
		if _, hasFragment := args["fragment"]; hasFragment || d.Instructions == nil {
			return invalid
		}
		return textPage(p, *d.Instructions, offset, limit, false, false)
	}
	if section != "rubric" {
		return invalid
	}
	if raw, ok := args["fragment"]; ok && (json.Unmarshal(raw, &fragment) != nil || fragment < 0) {
		return invalid
	}
	if d.Rubric == nil {
		if offset != 0 || fragment != 0 {
			return invalid
		}
		switch d.RubricStatus {
		case "absent", "unsupported", "forbidden", "unavailable":
			p["rubric_status"] = d.RubricStatus
			p["criteria"] = []academic.Criterion{}
			out := encodePage(p)
			if len(out) > limit {
				return tooLarge
			}
			return out
		default:
			return invalid
		}
	}
	criteria := d.Rubric.Criteria
	if offset >= len(criteria) {
		return invalid
	}
	if fragment == 0 {
		var best string
		for i := offset + 1; i <= len(criteria); i++ {
			p["criteria"] = criteria[offset:i]
			p["partial"] = i < len(criteria)
			if i < len(criteria) {
				p["next_offset"] = i
			} else {
				delete(p, "next_offset")
			}
			out := encodePage(p)
			if len(out) > limit {
				break
			}
			best = out
		}
		if best != "" {
			return best
		}
		delete(p, "criteria")
		delete(p, "next_offset")
	}
	return textPage(p, encodePage(criteria[offset]), fragment, limit, true, offset+1 < len(criteria))
}

// Offsets count Unicode code points, including in serialized criterion fragments.
func textPage(p pageMap, text string, start, limit int, criterion, more bool) string {
	r := []rune(text)
	if start >= len(r) {
		return invalid
	}
	r = r[start:]
	render := func(n int) string {
		delete(p, "next_offset")
		delete(p, "next_fragment")
		p["partial"] = n < len(r) || more
		if criterion {
			p["fragment"] = start
			p["criterion_json"] = string(r[:n])
			if n < len(r) {
				p["next_fragment"] = start + n
			} else if more {
				p["next_offset"] = p["offset"].(int) + 1
			}
		} else {
			p["instructions"] = string(r[:n])
			if n < len(r) {
				p["next_offset"] = start + n
			}
		}
		return encodePage(p)
	}
	if len(r) <= limit {
		if out := render(len(r)); len(out) <= limit {
			return out
		}
	}
	n := sort.Search(min(limit, len(r)-1), func(i int) bool { return len(render(i+1)) > limit })
	if n == 0 {
		return tooLarge
	}
	if !criterion {
		if i := strings.LastIndexAny(string(r[n/2:n]), " \n\t"); i >= 0 {
			tail := string(r[n/2 : n])
			n = n/2 + len([]rune(tail[:i])) + 1
		}
	}
	return render(n)
}

// AssignmentCoverage counts only pages delivered to the provider in an assessment.
type AssignmentCoverage struct {
	Full, Summary bool
	Instructions  int
	Criteria      map[string]bool
	fragments     map[int]int
}

func (s *Session) AssignmentCoverage() AssignmentCoverage { return s.coverage }
func (c *AssignmentCoverage) record(raw string, d *academic.Detail) {
	var p struct {
		Error, Section, Instructions, CriterionJSON string
		Offset, Fragment                            int
		Next                                        int `json:"next_fragment"`
		Partial                                     bool
		Criteria                                    []academic.Criterion
	}
	if d == nil || json.Unmarshal([]byte(raw), &p) != nil || p.Error != "" {
		return
	}
	switch p.Section {
	case "":
		c.Summary = true
		c.Full = !p.Partial
	case "instructions":
		if p.Offset <= c.Instructions {
			if end := p.Offset + len([]rune(p.Instructions)); end > c.Instructions {
				c.Instructions = end
			}
		}
	case "rubric":
		// A status-only page delivers no criterion or fragment.
		if d.Rubric == nil || p.Offset < 0 || p.Offset >= len(d.Rubric.Criteria) {
			return
		}
		if c.Criteria == nil {
			c.Criteria = map[string]bool{}
			c.fragments = map[int]int{}
		}
		for _, v := range p.Criteria {
			c.Criteria[v.ID] = true
		}
		if len(p.Criteria) == 0 && p.Fragment <= c.fragments[p.Offset] {
			if p.Next > 0 {
				if p.Next > c.fragments[p.Offset] {
					c.fragments[p.Offset] = p.Next
				}
			} else {
				c.Criteria[d.Rubric.Criteria[p.Offset].ID] = true
			}
		}
	}
}
