package canvas

import (
	"bytes"
	"encoding/json"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"net/http"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestEmbedded(t *testing.T) {
	raw, e := os.ReadFile("testdata/rubrics/detail.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, hidden := range []bool{true, false} {
		data := raw
		if hidden {
			data = bytes.Replace(raw, []byte("false"), []byte("true"), 1)
		}
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.Write(data)
		})
		d, e := a.New(c, time.Unix(0, 0)).Task(t.Context(), "1", "2")
		if e != nil || calls.Load() != 1 || d.Rubric == nil || !d.Rubric.Graded || len(d.Rubric.Criteria) != 2 || !d.Rubric.Criteria[1].UseRange {
			t.Fatal("combined read")
		}
		item := d.Rubric.Criteria[0]
		if item.LongDescription != "Cita fuentes." || len(item.Ratings) != 3 {
			t.Fatal("criteria")
		}
		if hidden {
			b, _ := json.Marshal(d)
			if item.Points != nil || bytes.Contains(b, []byte("1.25")) || bytes.Contains(b, []byte("2.5")) {
				t.Fatal("leaked points")
			}
		} else if *item.Points != 2.5 || *item.Ratings[2].Points != 0 {
			t.Fatal("scale")
		}
	}
	for raw, want := range map[string]string{`{}`: "absent", `{"rubric":null}`: "absent", `{"rubric_settings":{}}`: "unavailable", `{"rubric":[{"id":"a","description":"X"},{"id":"a","description":"Y"}]}`: "unavailable"} {
		if _, s := embedded([]byte(raw)); s != want {
			t.Fatal(raw)
		}
	}
}
