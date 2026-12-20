package canvas

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
)

func TestCourseworkConsumers(t *testing.T) {
	for _, code := range []int{200, 403, 401} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case route:
					fmt.Fprint(w, `[{"id":1,"name":"Historia"},{"id":3,"name":"Biología"}]`)
				case assignments("1"):
					fmt.Fprint(w, `[{"course_id":1,"id":2,"name":"Ensayo","due_at":null,"description":"<p>Analiza &amp; compara</p>"}]`)
				case assignments("3"):
					if code == 200 {
						fmt.Fprint(w, "[]")
					} else {
						http.Error(w, "private", code)
					}
				default:
					t.Error("unexpected auxiliary read")
					w.WriteHeader(404)
				}
			})
			d := cli.Dependencies{Identity: a.Identity{Source: a.ESPOL, Account: "private"}, Origin: a.ESPOLOrigin,
				Now: func() time.Time { return time.Unix(0, 0) }, Source: func(time.Time) a.Source { return c },
				Provider: func() (*provider.Service, error) { panic("unexpected provider") }}
			for _, cmd := range []string{"tasks", "week"} {
				var out, diag bytes.Buffer
				status := cli.Run(t.Context(), []string{cmd, "--json"}, &out, &diag, d)
				if strings.Contains(out.String()+diag.String(), "private") {
					t.Fatal("private data in output")
				}
				if code == 401 {
					if status != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "expiró") {
						t.Fatal("expired session")
					}
					continue
				}
				var result struct {
					Source, Status string
					Coverage       a.Coverage
				}
				if json.Unmarshal(out.Bytes(), &result) != nil || result.Source != a.ESPOL || !strings.Contains(out.String(), "Ensayo") {
					t.Fatal("missing coursework")
				}
				if code == 403 {
					if status != 3 || result.Status != "partial" || result.Coverage.Reason("3") != "forbidden" || !strings.Contains(diag.String(), "Biología") {
						t.Fatal("partial coverage")
					}
				} else if status != 0 || bytes.Contains(out.Bytes(), []byte(`"coverage"`)) || diag.Len() != 0 {
					t.Fatal("complete coverage")
				}
			}
			panel := interaction.Coursework{Identity: d.Identity, Origin: d.Origin, Now: d.Now, Source: d.Source}
			snap := panel.Load(t.Context(), false)
			if code == 401 {
				if snap.Error != a.ErrExpired || snap.Tasks != nil {
					t.Fatal("expired snapshot")
				}
				return
			}
			if snap.Error != nil || len(snap.Tasks) != 1 || snap.Pending != 0 || snap.Next != nil || snap.Coverage.Partial() != (code == 403) || snap.Tasks[0].Instructions == nil || *snap.Tasks[0].Instructions != "Analiza & compara" {
				t.Fatal("snapshot mismatch")
			}
		})
	}
}

func TestBoundedSupplementalReads(t *testing.T) {
	for _, count := range []int{2, 11} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			var rows []string
			for i := 1; i <= count; i++ {
				row := fmt.Sprintf(`{"id":%d,"course_id":1,"name":"Informe"}`, i)
				if r.URL.Path == assignments("1")+fmt.Sprintf("/%d", i) {
					fmt.Fprint(w, row)
					return
				}
				if r.URL.Path == "/api/v1/users/self/todo" {
					row = fmt.Sprintf(`{"assignment":{"id":%d,"course_id":1,"due_at":"2026-12-14T05:00:00Z"}}`, i)
				}
				rows = append(rows, row)
			}
			fmt.Fprint(w, "["+strings.Join(rows, ",")+"]")
		})
		rows, e := c.ListAssignments(t.Context(), "1")
		if count == 11 {
			if e != a.ErrUnavailable || rows != nil || calls.Load() != 1 {
				t.Fatal("detail budget")
			}
		} else if e != nil || len(rows) != 2 || calls.Load() != 4 || rows[1].Due == nil {
			t.Fatal("shared TODO lookup")
		}
	}
}

func TestCancelSupplementalRead(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			fmt.Fprint(w, `[{"id":2,"course_id":1,"name":"Informe"}]`)
			return
		}
		cancel()
	})
	if rows, e := c.ListAssignments(ctx, "1"); e != context.Canceled || rows != nil || calls.Load() != 2 {
		t.Fatal("late fallback")
	}
}
