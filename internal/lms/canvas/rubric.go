package canvas

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type rubricItem struct {
	ID          json.RawMessage
	Description string
	Long        string `json:"long_description"`
	Points      *float64
	Range       bool `json:"criterion_use_range"`
	Ratings     []rubricItem
}

func (v rubricItem) texts(seen map[string]bool) (string, string, string, bool) {
	var id string
	if json.Unmarshal(v.ID, &id) != nil {
		var n identifier
		if json.Unmarshal(v.ID, &n) != nil {
			return "", "", "", false
		}
		id = string(n)
	}
	if id == "" || seen[id] || strings.IndexFunc(id, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return "", "", "", false
	}
	seen[id] = true
	short, e := description(v.Description)
	long, f := description(v.Long)
	return id, short, long, e == nil && f == nil && (short != "" || long != "")
}
func embedded(raw json.RawMessage) (*a.Rubric, string) {
	var v struct {
		Graded   *bool `json:"use_rubric_for_grading"`
		Settings *struct {
			Hidden bool `json:"hide_points"`
			Free   bool `json:"free_form_criterion_comments"`
		} `json:"rubric_settings"`
		Rubric []rubricItem
	}
	if json.Unmarshal(raw, &v) != nil {
		return nil, "unavailable"
	}
	if len(v.Rubric) == 0 {
		if v.Settings != nil || v.Graded != nil && *v.Graded {
			return nil, "unavailable"
		}
		return nil, "absent"
	}
	r := &a.Rubric{GradingUnknown: v.Graded == nil, Graded: v.Graded != nil && *v.Graded}
	if v.Settings != nil {
		r.PointsHidden = v.Settings.Hidden
		r.FreeForm = v.Settings.Free
	}
	criteria := map[string]bool{}
	for _, item := range v.Rubric {
		id, short, long, ok := item.texts(criteria)
		if !ok {
			return nil, "unavailable"
		}
		c := a.Criterion{ID: id, Description: short, LongDescription: long, UseRange: item.Range, Ratings: []a.Rating{}}
		if !r.PointsHidden {
			c.Points = item.Points
		}
		levels := map[string]bool{}
		for _, level := range item.Ratings {
			key, name, text, ok := level.texts(levels)
			if !ok {
				return nil, "unavailable"
			}
			rating := a.Rating{ID: key, Description: name, LongDescription: text}
			if !r.PointsHidden {
				rating.Points = level.Points
			}
			c.Ratings = append(c.Ratings, rating)
		}
		r.Criteria = append(r.Criteria, c)
	}
	return r, "available"
}

func (c *Client) GetDetail(ctx context.Context, course, id string) (a.Detail, error) {
	if !validID(course) || !validID(id) {
		return a.Detail{}, a.ErrNotFound
	}
	var raw json.RawMessage
	rows, e := c.resolve(ctx, course, id, &raw)
	if e != nil {
		return a.Detail{}, e
	}
	r, status := embedded(raw)
	if ctx.Err() != nil {
		return a.Detail{}, ctx.Err()
	}
	if c.parent.Err() != nil {
		return a.Detail{}, c.parent.Err()
	}
	return a.Detail{Assignment: rows[0], Rubric: r, RubricStatus: status}, nil
}

func (c *Client) GetRubric(ctx context.Context, course, id string) (a.Rubric, error) {
	d, e := c.GetDetail(ctx, course, id)
	if e != nil {
		return a.Rubric{}, e
	}
	switch d.RubricStatus {
	case "available":
		return *d.Rubric, nil
	case "absent":
		return a.Rubric{}, a.ErrNotFound
	default:
		return a.Rubric{}, a.ErrUnavailable
	}
}

var _ a.DetailReader = (*Client)(nil)
var _ a.RubricReader = (*Client)(nil)
