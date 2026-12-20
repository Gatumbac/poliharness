package canvas

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

func TestSubmissionWeek(t *testing.T) {
	data, e := os.ReadFile("testdata/submissions/week.json")
	if e != nil {
		t.Fatal(e)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == route {
			fmt.Fprint(w, `[{"id":1,"name":"Historia"}]`)
			return
		}
		if r.URL.Path != assignments("1") || r.URL.Query().Get("include[]") != "submission" {
			t.Error("unexpected read")
		}
		w.Write(data)
	}))
	defer server.Close()
	for _, account := range []string{"7", "8"} {
		c, e := NewStudentClient(t.Context(), "synthetic", a.Identity{Source: a.ESPOL, Account: account})
		if e != nil {
			t.Fatal(e)
		}
		c.origin = server.URL
		c.http.Transport = server.Client().Transport
		o, e := a.New(c, time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)).Overview(t.Context())
		c.Close()
		if account == "8" {
			if e != a.ErrUnavailable || len(o.Tasks) != 0 {
				t.Fatal("account isolation")
			}
			continue
		}
		if e != nil || len(o.Tasks) != 5 || o.Pending != 2 || o.Today != 1 || o.Next == nil || o.Next.ID != "3" || !o.Next.Submission.Missing || len(o.Week.Overdue) != 1 || o.Week.Overdue[0].ID != "2" || len(o.Week.Undated) != 2 {
			t.Fatal("week")
		}
		if s := o.Tasks[0].Submission; s.Attempt != 2 || !s.Late || s.Status != "submitted" {
			t.Fatal("late submission")
		}
	}
}
