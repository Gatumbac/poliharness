package canvas

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

func sameTime(x, y *time.Time) bool { return x == y || x != nil && y != nil && x.Equal(*y) }

func (c *Client) resolve(parent context.Context, course, id string, detail *json.RawMessage) ([]a.Assignment, error) {
	ctx, cancel := context.WithTimeout(parent, time.Minute)
	defer cancel()
	rows, e := c.inventory(ctx, course, id, detail)
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if c.parent.Err() != nil {
		return nil, context.Cause(c.parent)
	}
	if ctx.Err() != nil {
		return nil, a.ErrUnavailable
	}
	return rows, e
}

func (c *Client) inventory(ctx context.Context, course, id string, detail *json.RawMessage) ([]a.Assignment, error) {
	out := []a.Assignment{}
	pending := map[string]bool{}
	seen := map[string]int{}
	if id != "" {
		out = append(out, a.Assignment{ID: id})
		pending[id] = true
	} else {
		rows, e := c.list(ctx, assignments(course), dates())
		if e != nil {
			return nil, e
		}
		for _, raw := range rows {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			row, known, e := c.decode(raw, course, "")
			if e != nil {
				return nil, e
			}
			pending[row.ID] = pending[row.ID] || !known
			if i, ok := seen[row.ID]; ok {
				prev := out[i]
				if !sameTime(prev.Due, row.Due) {
					pending[row.ID] = true
				}
				prev.Due = row.Due
				if !reflect.DeepEqual(prev, row) {
					return nil, a.ErrUnavailable
				}
				continue
			}
			seen[row.ID] = len(out)
			out = append(out, row)
		}
	}
	// Bound detail reads before making any supplemental requests.
	count := 0
	for _, need := range pending {
		if need {
			count++
		}
	}
	if count > 10 {
		return nil, a.ErrUnavailable
	}
	missing := map[string]int{}
	for i, v := range out {
		if !pending[v.ID] {
			continue
		}
		raw, e := c.get(ctx, assignments(course)+"/"+v.ID, dates())
		if e != nil {
			return nil, e
		}
		if detail != nil {
			*detail = raw
		}
		row, known, e := c.decode(raw, course, v.ID)
		if e != nil {
			return nil, e
		}
		out[i] = row
		if !known {
			missing[v.ID] = i
		}
	}
	if len(missing) > 0 {
		// Personal acceptance must never expand a course read to the global TODO list.
		if c.personal {
			return nil, a.ErrUnavailable
		}
		if e := c.todoDates(ctx, course, missing, out); e != nil {
			return nil, e
		}
	}
	return out, nil
}

// TODO only supplements a known assignment when detail omitted due_at.
func (c *Client) todoDates(ctx context.Context, course string, missing map[string]int, out []a.Assignment) error {
	rows, e := c.list(ctx, "/api/v1/users/self/todo", nil)
	if e != nil {
		return e
	}
	for _, raw := range rows {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var item struct {
			Assignment *struct {
				ID     identifier
				Course identifier      `json:"course_id"`
				Due    json.RawMessage `json:"due_at"`
			}
		}
		if json.Unmarshal(raw, &item) != nil {
			return a.ErrUnavailable
		}
		v := item.Assignment
		if v == nil || string(v.Course) != course {
			continue
		}
		i, ok := missing[string(v.ID)]
		if !ok {
			continue
		}
		var due *time.Time
		if json.Unmarshal(v.Due, &due) != nil || due == nil || out[i].Due != nil && !due.Equal(*out[i].Due) {
			return a.ErrUnavailable
		}
		out[i].Due = due
	}
	for _, i := range missing {
		if out[i].Due == nil {
			return a.ErrUnavailable
		}
	}
	return nil
}
