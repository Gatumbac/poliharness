package canvas

import (
	"context"
	"encoding/json"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

// NewStudentClient binds a previously verified identity to one session.
func NewStudentClient(ctx context.Context, token string, id a.Identity) (*Client, error) {
	if !id.Valid(a.ESPOLOrigin) || id.Source != a.ESPOL || !validID(id.Account) {
		return nil, a.ErrUnavailable
	}
	c, e := NewClient(ctx, token)
	if e == nil {
		c.account = id.Account
	}
	return c, e
}

type submission struct {
	Assignment             identifier      `json:"assignment_id"`
	User                   identifier      `json:"user_id"`
	State                  string          `json:"workflow_state"`
	Submitted              json.RawMessage `json:"submitted_at"`
	Attempt                json.RawMessage
	Late, Missing, Excused bool
	Redo                   bool `json:"redo_request"`
}

func (s *submission) normalize(account, id string) (a.Submission, error) {
	v := a.Submission{Status: "unknown"}
	if s == nil {
		return v, nil
	}
	if s.Assignment != "" && string(s.Assignment) != id || s.User != "" && string(s.User) != account {
		return v, a.ErrUnavailable
	}
	v.Late, v.Missing = s.Late, s.Missing
	var attempt int
	if json.Unmarshal(s.Attempt, &attempt) == nil && attempt > 0 {
		v.Attempt = attempt
	}
	var at *time.Time
	switch {
	case s.Excused:
		v.Status = "excused"
	case s.Redo:
		v.Status = "resubmit"
	case s.Submitted != nil && json.Unmarshal(s.Submitted, &at) != nil:
		return v, nil
	case s.State == "submitted" || s.State == "pending_review" || s.State == "graded" && at != nil:
		v.Status = "submitted"
	case s.State == "graded":
		v.GradedWithoutSubmission = true
	case s.State == "unsubmitted" && at == nil:
		v.Status = "pending"
	}
	return v, nil
}
