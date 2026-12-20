package canvas

import (
	"context"
	"encoding/json"
	"net/url"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type assignment struct {
	ID          identifier
	Course      identifier `json:"course_id"`
	Name        string
	Description *string
	Due         json.RawMessage `json:"due_at"`
	Unlock      *time.Time      `json:"unlock_at"`
	Lock        *time.Time      `json:"lock_at"`
}

func decode(raw json.RawMessage, course, id string) (a.Assignment, bool, error) {
	var v assignment
	if json.Unmarshal(raw, &v) != nil || v.ID == "" || string(v.Course) != course || id != "" && string(v.ID) != id || label(v.Name) == "" {
		return a.Assignment{}, false, a.ErrUnavailable
	}
	row := a.Assignment{ID: string(v.ID), CourseID: course, Title: label(v.Name), Unlock: v.Unlock, Lock: v.Lock, Submission: a.Submission{Status: "unknown"}}
	if v.Description != nil {
		text, e := description(*v.Description)
		if e != nil {
			return a.Assignment{}, false, e
		}
		row.Instructions = &text
	}
	if v.Due != nil && json.Unmarshal(v.Due, &row.Due) != nil {
		return a.Assignment{}, false, a.ErrUnavailable
	}
	return row, v.Due != nil, nil
}
func assignments(course string) string { return "/api/v1/courses/" + course + "/assignments" }
func dates() url.Values                { return url.Values{"override_assignment_dates": {"true"}} }

var _ a.Source = (*Client)(nil)

func (c *Client) GetAssignment(ctx context.Context, course, id string) (a.Assignment, error) {
	if !validID(course) || !validID(id) {
		return a.Assignment{}, a.ErrNotFound
	}
	rows, e := c.resolve(ctx, course, id)
	if e != nil {
		return a.Assignment{}, e
	}
	return rows[0], nil
}
func (c *Client) ListAssignments(ctx context.Context, course string) ([]a.Assignment, error) {
	if !validID(course) {
		return nil, a.ErrNotFound
	}
	return c.resolve(ctx, course, "")
}
