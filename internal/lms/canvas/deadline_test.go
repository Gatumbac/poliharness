package canvas

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
)

func TestZones(t *testing.T) {
	loc, e := time.LoadLocation(a.DefaultZone)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, loc)
	at.RunServiceContract(t, reader, now, "1/2 3/2", "", "1/2", "3/2")
	at.RunServiceContract(t, reader, now.UTC(), "1/2 3/2", "", "", "3/2")
}
func TestFallback(t *testing.T) {
	const base = `{"id":2,"course_id":1,"name":"X"`
	const date = `,"due_at":"2026-12-21T05:00:00Z"`
	for _, tc := range []struct {
		list, detail, todo string
		calls              int32
		fail, undated      bool
	}{
		{base + date + "}", "", "", 1, false, false},
		{base + `,"due_at":null}`, "", "", 1, false, true},
		{base + "}", date, "", 2, false, false},
		{base + "}", "", `[{"assignment":` + base + date + `}}]`, 3, false, false},
		{base + "}", "", `[{"due_at":"2026-12-21T05:00:00Z"}]`, 3, true, false},
		{base + date + "}," + base + `,"due_at":null}`, `,"due_at":null`, "", 2, false, true},
		{base + `,"due_at":"bad"}`, "", "", 1, true, false},
	} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case assignments("1"):
				fmt.Fprint(w, "["+tc.list+"]")
			case assignments("1") + "/2":
				fmt.Fprint(w, base+tc.detail+"}")
			case "/api/v1/users/self/todo":
				fmt.Fprint(w, tc.todo)
			default:
				t.Error("unexpected request")
			}
		})
		rows, e := c.ListAssignments(t.Context(), "1")
		if (e != nil) != tc.fail || calls.Load() != tc.calls || !tc.fail && (len(rows) != 1 || (rows[0].Due == nil) != tc.undated) {
			t.Fatal(tc)
		}
	}
}
