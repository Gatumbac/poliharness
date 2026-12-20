package canvas

import (
	"fmt"
	"net/http"
	"os"
	"testing"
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
