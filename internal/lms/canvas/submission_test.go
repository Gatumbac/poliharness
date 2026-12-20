package canvas

import (
	"encoding/json"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"testing"
)

func TestSubmission(t *testing.T) {
	for raw, want := range map[string]string{
		"null": "unknown", `{"workflow_state":"unsubmitted","missing":true}`: "pending",
		`{"workflow_state":"pending_review"}`:                                    "submitted",
		`{"workflow_state":"graded"}`:                                            "unknown",
		`{"workflow_state":"graded","submitted_at":"2026-12-21T05:00:00Z"}`:      "submitted",
		`{"workflow_state":"unsubmitted","submitted_at":"2026-12-21T05:00:00Z"}`: "unknown",
		`{"workflow_state":"submitted","submitted_at":"bad"}`:                    "unknown",
		`{"workflow_state":"submitted","redo_request":true}`:                     "resubmit",
		`{"excused":true,"redo_request":true}`:                                   "excused",
		`{"workflow_state":"future"}`:                                            "unknown",
	} {
		var s *submission
		if json.Unmarshal([]byte(raw), &s) != nil {
			t.Fatal(raw)
		}
		v, e := s.normalize("1", "2")
		if e != nil || v.Status != want {
			t.Fatal(raw)
		}
	}
	for _, s := range []submission{{User: "3"}, {Assignment: "3"}} {
		if _, e := s.normalize("1", "2"); e != a.ErrUnavailable {
			t.Fatal("foreign submission")
		}
	}
}
