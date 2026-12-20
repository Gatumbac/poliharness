package canvas

import (
	"context"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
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
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer synthetic" || r.Header.Get("Accept") != "application/json+canvas-string-ids" {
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

func TestLifetime(t *testing.T) {
	for code, want := range map[int]error{401: a.ErrExpired, 403: a.ErrForbidden, 404: a.ErrNotFound, 500: a.ErrUnavailable} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1); http.Error(w, "private", code) })
		for range 2 {
			if _, e := c.get(t.Context(), route, nil); e != want {
				t.Fatal(code)
			}
		}
		if (calls.Load() == 1) != (code == 401) {
			t.Fatal("invalid session state")
		}
	}
	started := make(chan struct{})
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() })
	done := make(chan error, 1)
	go func() { _, e := c.get(t.Context(), route, nil); done <- e }()
	<-started
	c.Close()
	c.Close()
	if <-done != context.Canceled {
		t.Fatal("close")
	}
	if _, e := c.get(t.Context(), route, nil); e != context.Canceled {
		t.Fatal("reuse")
	}
}
