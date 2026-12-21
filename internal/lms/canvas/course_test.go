package canvas

import (
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestCourses(t *testing.T) {
	data, e := os.ReadFile("testdata/courses.json")
	if e != nil {
		t.Fatal(e)
	}
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("enrollment_type") != "student" || q.Get("enrollment_state") != "active" {
			t.Error("filters")
		}
		w.Header().Set("Content-Type", "application/json+canvas-string-ids")
		w.Write(data)
	})
	rows, e := c.ListCourses(t.Context())
	if e != nil || len(rows) != 1 || rows[0].ID != "9007199254740993" || rows[0].Code != "H" {
		t.Fatal("course mapping")
	}
	for _, id := range []string{"-1", "null", "1.1", "1e2", `"../"`, `""`} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `[{"id":%s,"name":"X"}]`, id)
		})
		if _, e := c.ListCourses(t.Context()); e == nil {
			t.Fatal(id)
		}
	}
}

func TestEmptyAcademicHome(t *testing.T) {
	for _, count := range []int{0, 1} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == route && count == 1 {
				fmt.Fprint(w, `[{"id":1,"name":"Empty"}]`)
				return
			}
			if r.URL.Path != route && (count == 0 || r.URL.Path != assignments("1")) {
				t.Error("unexpected route")
			}
			fmt.Fprint(w, "[]")
		})
		o, err := a.New(c, time.Unix(0, 0)).Overview(t.Context())
		if err != nil || len(o.Courses) != count || o.Tasks == nil || len(o.Tasks) != 0 || o.Next != nil || o.Coverage.Partial() {
			t.Fatal("invalid empty home")
		}
	}
}
