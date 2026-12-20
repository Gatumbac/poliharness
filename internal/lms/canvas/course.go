package canvas

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"unicode"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type identifier string

func validID(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }
func (i *identifier) UnmarshalJSON(b []byte) error {
	s := string(b)
	if b[0] == '"' {
		if json.Unmarshal(b, &s) != nil {
			return a.ErrUnavailable
		}
	}
	if !validID(s) {
		return a.ErrUnavailable
	}
	*i = identifier(s)
	return nil
}
func label(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s))
}
func (c *Client) ListCourses(ctx context.Context) ([]a.Course, error) {
	rows, e := c.list(ctx, "/api/v1/courses", url.Values{"enrollment_type": {"student"}, "enrollment_state": {"active"}})
	if e != nil {
		return nil, e
	}
	out := []a.Course{}
	seen := map[string]a.Course{}
	for _, raw := range rows {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var v struct {
			ID   identifier
			Name string
			Code string `json:"course_code"`
		}
		if json.Unmarshal(raw, &v) != nil || v.ID == "" || label(v.Name) == "" {
			return nil, a.ErrUnavailable
		}
		course := a.Course{ID: string(v.ID), Name: label(v.Name), Code: label(v.Code)}
		if prev, ok := seen[course.ID]; ok {
			if prev != course {
				return nil, a.ErrUnavailable
			}
			continue
		}
		seen[course.ID] = course
		out = append(out, course)
	}
	return out, nil
}

var _ a.CourseReader = (*Client)(nil)
