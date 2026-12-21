package canvas

import (
	"context"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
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

func TestConcurrentOperations(t *testing.T) {
	var inFlight, peak atomic.Int32
	allReady := make(chan struct{})
	var readyCount atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		cur := inFlight.Add(1)
		for {
			prev := peak.Load()
			if cur <= prev || peak.CompareAndSwap(prev, cur) {
				break
			}
		}
		if readyCount.Add(1) == 4 {
			close(allReady)
		}
		select {
		case <-allReady:
		case <-time.After(2 * time.Second):
		}
		inFlight.Add(-1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "[]")
	})
	if c.Concurrency() != 4 {
		t.Fatalf("Concurrency() = %d, want 4", c.Concurrency())
	}
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = c.get(t.Context(), route, nil)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("call %d failed: %v", i, err)
		}
	}
	if p := peak.Load(); p < 2 || p > 4 {
		t.Fatalf("peak concurrency = %d, want in [2,4]", p)
	}

	// Verify 401 on one concurrent request expires the client and cancels siblings.
	started := make(chan struct{})
	c2 := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("role") == "slow" {
			close(started)
			<-r.Context().Done()
			return
		}
		<-started
		w.WriteHeader(http.StatusUnauthorized)
	})
	var wg2 sync.WaitGroup
	var slowErr, expiredErr error
	wg2.Add(2)
	go func() {
		defer wg2.Done()
		_, slowErr = c2.get(t.Context(), route, url.Values{"role": {"slow"}})
	}()
	go func() {
		defer wg2.Done()
		_, expiredErr = c2.get(t.Context(), route, url.Values{"role": {"expire"}})
	}()
	wg2.Wait()
	if expiredErr != a.ErrExpired || slowErr != a.ErrExpired {
		t.Fatalf("want ErrExpired for both, got expired=%v slow=%v", expiredErr, slowErr)
	}
}
