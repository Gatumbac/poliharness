//go:build personal && acceptance

package canvas

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

var liveBatch = flag.Bool("campus-batch", false, "Run one authorized personal acceptance session")

type totals map[string]int

func (m totals) count(k string, b bool) {
	if b {
		m[k]++
	}
}

type bounded struct {
	c    *Client
	base http.RoundTripper
	m    totals
}

func (b bounded) RoundTrip(r *http.Request) (*http.Response, error) {
	if b.m["gets"] >= 300 || r.Method != "GET" || !b.c.valid(r.URL) {
		b.m["blocked"]++
		return nil, a.ErrUnavailable
	}
	b.m["gets"]++
	b.m.count("pagination", r.URL.Query().Has("page"))
	res, e := b.base.RoundTrip(r)
	if e != nil {
		b.c.stop(a.ErrUnavailable)
		return nil, e
	}
	b.m[fmt.Sprintf("http_%d", res.StatusCode)]++
	if res.StatusCode == 429 || res.StatusCode >= 500 || res.Header.Get("X-Rate-Limit-Remaining") == "0" {
		b.c.stop(a.ErrUnavailable)
	}
	// Inspect only list pages. Replay the same bounded bytes to the adapter.
	if res.StatusCode == 200 && strings.HasSuffix(r.URL.Path, "/assignments") {
		data, err := io.ReadAll(io.LimitReader(res.Body, b.c.limit+1))
		res.Body.Close()
		if err != nil {
			return nil, a.ErrUnavailable
		}
		res.Body = io.NopCloser(bytes.NewReader(data))
		var rows []assignment
		if int64(len(data)) <= b.c.limit && json.Unmarshal(data, &rows) == nil {
			for _, row := range rows {
				sub, err := row.Submission.normalize(b.c.account, string(row.ID))
				if err == nil && sub.Status == "unknown" {
					b.m["wire_unknown_"+uncertainty(row.Submission)]++
				}
			}
		}
	}
	return res, nil
}
func same(x, y *time.Time) bool { return x == nil && y == nil || x != nil && y != nil && x.Equal(*y) }
func auditBatch(ctx context.Context, c *Client, now time.Time) (m totals) {
	m = totals{}
	c.http.Transport = bounded{c, c.http.Transport, m}
	defer func() {
		c.Close()
		c.mu.Lock()
		defer c.mu.Unlock()
		m.count("closed", c.token == "" && c.parent.Err() != nil)
	}()
	_, id, e := c.authenticate(ctx)
	if e != nil || id.Account == "" || id.Account != c.account {
		return
	}
	m["bound"] = 1
	courses, e := a.New(c, now).Courses(ctx)
	if e != nil {
		return
	}
	m["courses"] = len(courses)
	var tasks []a.Assignment
	for _, course := range courses {
		if c.parent.Err() != nil || m["gets"] >= 300 {
			return
		}
		rows, e := c.ListAssignments(ctx, course.ID)
		if e != nil {
			m["list_failed"]++
			continue
		}
		m["lists"]++
		seen := map[string]bool{}
		for _, x := range rows {
			if x.CourseID != course.ID || seen[x.ID] {
				m["invalid_row"]++
				continue
			}
			seen[x.ID] = true
			tasks = append(tasks, x)
			s := x.Submission
			m["tasks"]++
			m.count("effective_pending", a.Pending.Matches(x, now))
			m.count("unconfirmed", s.Unconfirmed())
			m.count("graded_label", interaction.AssignmentStatus(x, now) == "Calificada sin registro de entrega")
			switch s.Status {
			case "pending", "submitted", "excused", "resubmit":
				m[s.Status]++
			default:
				m["unknown"]++
			}
			m.count("attempted", s.Attempt > 0)
			m.count("multiple", s.Attempt > 1)
			m.count("missing", s.Missing)
			m.count("late", s.Late)
			m.count("undated", x.Due == nil)
			m.count("past", x.Due != nil && x.Due.Before(now))
			m.count("older365", x.Due != nil && x.Due.Before(now.AddDate(0, 0, -365)))
			m.count("unlock", x.Unlock != nil)
			m.count("future_unlock", x.Unlock != nil && x.Unlock.After(now))
			m.count("lock", x.Lock != nil)
			m.count("inverted_window", x.Lock != nil && x.Unlock != nil && x.Lock.Before(*x.Unlock))
			if x.Lock != nil && !x.Lock.After(now) {
				m["locked"]++
				m.count("locked_unsubmitted", s.Status == "pending" || s.Status == "resubmit")
				if a.Pending.Matches(x, now) {
					m["locked_pending"]++
					m.count("locked_pending_missing", s.Missing)
				}
			}
		}
	}
	for _, x := range tasks {
		if c.parent.Err() != nil || m["gets"] >= 300 {
			return
		}
		d, e := c.GetDetail(ctx, x.CourseID, x.ID)
		if e != nil {
			m["detail_failed"]++
			m.count("detail_forbidden", e == a.ErrForbidden)
			continue
		}
		m["details"]++
		m.count("identity_diff", x.ID != d.ID || x.CourseID != d.CourseID || x.Title != d.Title)
		m.count("submission_diff", x.Submission != d.Submission)
		m.count("due_diff", !same(x.Due, d.Due))
		m.count("availability_diff", !same(x.Lock, d.Lock) || !same(x.Unlock, d.Unlock))
		switch d.RubricStatus {
		case "available", "absent":
			m["rubric_"+d.RubricStatus]++
		default:
			m["rubric_unavailable"]++
		}
		if r := d.Rubric; r != nil {
			m.count("graded", r.Graded)
			m.count("hidden", r.PointsHidden)
			m["criteria"] += len(r.Criteria)
		}
	}
	return
}
func TestAuthorizedBatch(t *testing.T) {
	if !*liveBatch {
		t.SkipNow()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	raw, e := exec.CommandContext(ctx, "/usr/bin/zenity", "--password", "--title=PoliHarness · Token de Aula Virtual Espol").Output()
	defer clear(raw)
	if e != nil {
		t.Fatal("dialog unavailable or canceled")
	}
	c, e := newClient(ctx, string(bytes.TrimSuffix(raw, []byte("\n"))), true)
	clear(raw)
	if e != nil || c.origin != a.ESPOLOrigin {
		t.Fatal("invalid input")
	}
	fmt.Println(auditBatch(ctx, c, time.Now()))
}
func TestBatchOffline(t *testing.T) {
	c := personalFixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/users/self":
			fmt.Fprint(w, `{"id":"42"}`)
		case route:
			fmt.Fprint(w, `[{"id":1,"name":"Course"}]`)
		default:
			row := `{"id":2,"course_id":1,"name":"Essay","due_at":"2022-01-01T00:00:00Z","lock_at":"2022-02-01T00:00:00Z","submission":{"workflow_state":"unsubmitted","missing":true}}`
			if r.URL.Path == assignments("1") {
				row = "[" + row + "]"
			}
			fmt.Fprint(w, row)
		}
	})
	m := auditBatch(t.Context(), c, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if m["gets"] != 4 || m["closed"] != 1 || m["details"] != 1 || m["older365"] != 1 || m["locked"] != 1 || m["missing"] != 1 {
		t.Fatal(m)
	}
	b := bounded{c, nil, totals{"gets": 300}}
	r, _ := http.NewRequest("GET", c.origin+route, nil)
	if _, e := b.RoundTrip(r); e == nil {
		t.Fatal("budget")
	}
}

// Only fixed categories may reach the aggregate report.
func uncertainty(s *submission) string {
	if s == nil {
		return "absent"
	}
	var at *time.Time
	if s.Submitted != nil && json.Unmarshal(s.Submitted, &at) != nil {
		return "invalid_time"
	}
	switch s.State {
	case "graded":
		return "graded_without_time"
	case "unsubmitted":
		return "conflicting_time"
	case "":
		return "insufficient"
	default:
		return "other_state"
	}
}

func TestUncertainEvidence(t *testing.T) {
	for raw, want := range map[string]string{
		"null": "absent",
		`{"workflow_state":"graded","attempt":2}`:                                "graded_without_time",
		`{"workflow_state":"unsubmitted","submitted_at":"2024-01-01T05:00:00Z"}`: "conflicting_time",
		`{"workflow_state":"submitted","submitted_at":"bad"}`:                    "invalid_time",
		`{"workflow_state":"future"}`:                                            "other_state",
		`{"attempt":1}`:                                                          "insufficient",
	} {
		var s *submission
		if json.Unmarshal([]byte(raw), &s) != nil {
			t.Fatal(want)
		}
		v, e := s.normalize("1", "2")
		if e != nil || v.Status != "unknown" || uncertainty(s) != want || v.GradedWithoutSubmission != (want == "graded_without_time") {
			t.Fatal(want)
		}
	}
}

func TestGradedPresentation(t *testing.T) {
	now := time.Unix(42, 0)
	for _, raw := range []string{`{"workflow_state":"graded"}`, `{"workflow_state":"graded","submitted_at":null,"attempt":1}`} {
		var s submission
		if json.Unmarshal([]byte(raw), &s) != nil {
			t.Fatal("fixture")
		}
		v, e := s.normalize("1", "2")
		task := a.Assignment{Submission: v, Lock: &now}
		if e != nil || v.Status != "unknown" || v.Unconfirmed() || interaction.AssignmentStatus(task, now) != "Calificada sin registro de entrega" || a.Pending.Matches(task, now.Add(-time.Hour)) || a.Submitted.Matches(task, now) {
			t.Fatal("unexpected projection")
		}
	}
}
