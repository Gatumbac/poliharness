package canvas

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
)

func reader(t *testing.T) a.Source {
	essay, e := os.ReadFile("testdata/essay.json")
	if e != nil {
		t.Fatal(e)
	}
	const lab = `{"id":"2","course_id":3,"name":"Ensayo","due_at":null,"lock_at":"2026-12-22T00:00:00Z"}`
	return fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != route && r.URL.Query().Get("override_assignment_dates") != "true" {
			t.Error("missing effective dates")
		}
		switch r.URL.Path {
		case route:
			fmt.Fprint(w, `[{"id":1,"name":"Historia"},{"id":3,"name":"Biología"},{"id":4,"name":"Ética"}]`)
		case assignments("1"):
			fmt.Fprintf(w, "[%s,%s]", essay, essay)
		case assignments("1") + "/2":
			w.Write(essay)
		case assignments("3"):
			fmt.Fprint(w, "["+lab+"]")
		case assignments("3") + "/2":
			fmt.Fprint(w, lab)
		case assignments("4"):
			fmt.Fprint(w, "[]")
		default:
			t.Error("unexpected request")
			w.WriteHeader(404)
		}
	})
}
func TestContracts(t *testing.T) {
	at.RunReaderContract(t, reader, at.Inventory{"1": {"2"}, "3": {"2"}, "4": {}})
	at.RunRubricContract(t, reader, time.Unix(0, 0), "1", "2", "unsupported")
	d, e := reader(t).GetAssignment(t.Context(), "3", "2")
	if e != nil || d.Due != nil || d.Lock == nil || d.Submission.Status != "unknown" {
		t.Fatal("unknown submission")
	}
}
func TestForeignAssignment(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"id":1,"course_id":2,"name":"X","due_at":null}]`)
	})
	if _, e := c.ListAssignments(t.Context(), "1"); e != a.ErrUnavailable {
		t.Fatal("foreign row")
	}
}
