//go:build acceptance

package canvas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

func TestPersonalJourney(t *testing.T) {
	for _, tc := range []struct {
		name, answers string
		code, hits    int
	}{
		{"refuse", "n", 130, 0},
		{"status", "s 2 3", 0, 1},
		{"denyCourses", "s 1 n 3", 0, 1},
		{"denyTasks", "s 1 s 1 n 3", 0, 2},
		{"denyDetail", "s 1 s 1 s 5 1 n 3", 0, 3},
		{"otherCourse", "s 1 s 1 s 1 s 2 3", 0, 4},
		{"complete", "s 1 s 1 s 5 1 s 3", 0, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home)
			var hits atomic.Int32
			c := personalFixture(t, func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer synthetic" {
					t.Error("wrong request")
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v1/users/self":
					fmt.Fprint(w, `{"id":"42"}`)
				case route:
					fmt.Fprint(w, `[{"id":1,"name":"Course"},{"id":3,"name":"Other"}]`)
				case assignments("1"):
					fmt.Fprint(w, `[{"id":2,"course_id":1,"name":"Essay","due_at":null}]`)
				case assignments("1") + "/2":
					data, e := os.ReadFile("testdata/rubrics/detail.json")
					if e != nil {
						t.Error(e)
					}
					w.Write(data)
				default:
					t.Error("outside approved scope")
					w.WriteHeader(403)
				}
			})
			answers := append([]string{"synthetic"}, strings.Fields(tc.answers)...)
			var out strings.Builder
			code := cli.CampusCheck(t.Context(), &out, func(hidden bool) (string, error) {
				if len(answers) == 0 || hidden != (answers[0] == "synthetic") {
					t.Fatal("unexpected prompt")
				}
				v := answers[0]
				answers = answers[1:]
				return v, nil
			}, func(ctx context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
				if token != "synthetic" {
					t.Fatal("token")
				}
				return c.authenticate(ctx)
			})
			if code != tc.code || len(answers) != 0 || int(hits.Load()) != tc.hits || strings.Contains(out.String(), "synthetic") {
				t.Fatal("unexpected result", code, hits.Load())
			}
			if tc.name == "complete" && (!strings.Contains(out.String(), "Fuentes") || !strings.Contains(out.String(), "Sesión local cerrada")) {
				t.Fatal("missing detail or logout")
			}
			if tc.hits > 0 && c.parent.Err() == nil {
				t.Fatal("client still active")
			}
			if files, err := os.ReadDir(home); err != nil || len(files) != 0 {
				t.Fatal("unexpected storage")
			}
		})
	}
}

func TestPersonalNoRetry(t *testing.T) {
	for _, status := range []int{401, 403, 429, 503} {
		var hits atomic.Int32
		c := personalFixture(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1); w.WriteHeader(status) })
		if _, _, err := c.authenticate(t.Context()); err == nil || hits.Load() != 1 {
			t.Fatal(status)
		}
	}
}

func TestPersonalNoGlobalDates(t *testing.T) {
	c := personalFixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/users/self":
			fmt.Fprint(w, `{"id":42}`)
		case assignments("1") + "/2":
			fmt.Fprint(w, `{"id":2,"course_id":1,"name":"Essay"}`)
		default:
			t.Error("global request")
			w.WriteHeader(403)
		}
	})
	if _, _, err := c.authenticate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetDetail(t.Context(), "1", "2"); err == nil {
		t.Fatal("unresolved deadline")
	}
}

func personalFixture(t *testing.T, h http.HandlerFunc) *Client {
	server := httptest.NewTLSServer(h)
	t.Cleanup(server.Close)
	c, err := newClient(t.Context(), "synthetic", true)
	if err != nil {
		t.Fatal(err)
	}
	c.origin = server.URL
	transport := c.http.Transport.(*http.Transport)
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	if !transport.DisableKeepAlives || c.retryBudget != 0 {
		t.Fatal("unsafe retry settings")
	}
	return c
}

func TestPersonalCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var hits atomic.Int32
	c := personalFixture(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		cancel()
		<-r.Context().Done()
	})
	defer c.Close()
	if _, _, err := c.authenticate(ctx); err == nil || hits.Load() != 1 {
		t.Fatal("cancellation failed")
	}
}
