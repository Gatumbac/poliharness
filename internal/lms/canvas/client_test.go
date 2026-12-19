package canvas

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

const route = "/api/v1/courses"

func fixture(t *testing.T, h http.HandlerFunc) *Client {
	s := httptest.NewTLSServer(h)
	t.Cleanup(s.Close)
	c, e := NewClient(t.Context(), "synthetic")
	if e != nil {
		t.Fatal(e)
	}
	c.origin = s.URL
	c.http.Transport = s.Client().Transport
	return c
}
func TestBoundary(t *testing.T) {
	var calls atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer synthetic" || r.Header.Get("Accept") != "application/json" {
			t.Error("invalid headers")
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Has("redirect") {
			http.Redirect(w, r, route, 302)
			return
		}
		fmt.Fprint(w, "9007199254740993")
	})
	for _, p := range []string{"https://example.invalid", "/api/v1/../x", "/api/v1/%2f", "/other", route + "#x"} {
		if _, e := c.get(t.Context(), p, nil); e == nil {
			t.Fatal(p)
		}
	}
	for _, q := range []url.Values{{"access_token": {"secret"}}, {"redirect": {"yes"}}} {
		if _, e := c.get(t.Context(), route, q); e == nil {
			t.Fatal("unsafe request")
		}
	}
	b, e := c.get(t.Context(), route, nil)
	if e != nil || string(b) != "9007199254740993" || calls.Load() != 2 {
		t.Fatal("unexpected transfer")
	}
}
