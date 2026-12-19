package canvas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

func TestIsolation(t *testing.T) {
	var hits atomic.Int32
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer other.Close()
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("redirect") {
			http.Redirect(w, r, other.URL+route, 307)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", "<"+other.URL+route+">;rel=next")
		fmt.Fprint(w, "[1]")
	})
	if _, e := c.list(t.Context(), route, nil); e != a.ErrUnavailable {
		t.Fatal("foreign link")
	}
	if _, e := c.get(t.Context(), route, url.Values{"redirect": {"1"}}); e != a.ErrUnavailable || hits.Load() != 0 {
		t.Fatal("foreign transfer")
	}
	for _, bad := range []string{"", "bad\nheader", "two words"} {
		if _, e := NewClient(t.Context(), bad); e == nil {
			t.Fatal("unsafe credential")
		}
	}
	for _, target := range []string{"http://example.invalid", "https://user@example.invalid", c.origin + ".invalid", c.origin + "/../api/v1"} {
		u, e := url.Parse(target + route)
		if e == nil && c.valid(u) {
			t.Fatal("unsafe destination")
		}
	}
}

func TestGenerations(t *testing.T) {
	var connection interaction.AcademicConnection
	defer connection.Disconnect()
	var calls atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer second" {
			t.Error("obsolete token")
		}
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Has("next") {
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Link", "<?next>; rel=next")
		fmt.Fprint(w, "[1]")
	}))
	defer server.Close()
	start := func(token string) *Client {
		ctx, g := connection.Begin(t.Context())
		if !connection.Connect(g, a.Identity{Source: a.ESPOL, Account: token}, a.ESPOLOrigin) {
			t.Fatal("connect")
		}
		c, e := NewClient(ctx, token)
		if e != nil {
			t.Fatal(e)
		}
		c.origin = server.URL
		c.http.Transport = server.Client().Transport
		return c
	}
	old := start("first")
	current := start("second")
	if _, e := old.get(t.Context(), route, nil); e != context.Canceled {
		t.Fatal("old generation")
	}
	if rows, e := current.list(t.Context(), route, nil); e != a.ErrExpired || rows != nil || calls.Load() != 2 {
		t.Fatal("expired collection")
	}
}

func TestResponseLimits(t *testing.T) {
	for _, body := range []string{"", "<html>private</html>", "{}{}", "[12345]"} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, body)
		})
		c.limit = 5
		if data, e := c.get(t.Context(), route, nil); data != nil || e != a.ErrUnavailable {
			t.Fatal("invalid response")
		}
	}
	for _, mode := range []string{"pages", "bytes", "items"} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			n := calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Link", fmt.Sprintf("<?page=%d>;rel=next", n))
			if mode == "items" {
				fmt.Fprint(w, "["+strings.Repeat("0,", 5000)+"1]")
				return
			}
			fmt.Fprint(w, "[0]")
		})
		if mode == "bytes" {
			c.collectionLimit = 5
		}
		if rows, e := c.list(t.Context(), route, nil); rows != nil || e != a.ErrUnavailable || calls.Load() != map[string]int32{"pages": 50, "bytes": 2, "items": 1}[mode] {
			t.Fatal(mode)
		}
	}
}

func TestStopRetries(t *testing.T) {
	for _, mode := range []string{"cancel", "long", "disabled", "exhausted"} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if mode == "long" {
				w.Header().Set("Retry-After", "11")
			}
			w.WriteHeader(503)
		})
		ctx, cancel := context.WithCancel(t.Context())
		if mode == "disabled" {
			c.retryBudget = 0
		}
		c.wait = func(ctx context.Context, d time.Duration) error {
			if mode == "cancel" {
				cancel()
				return sleep(ctx, d)
			}
			return nil
		}
		_, e := c.get(ctx, route, nil)
		cancel()
		want, count := a.ErrUnavailable, int32(1)
		if mode == "cancel" {
			want = context.Canceled
		}
		if mode == "exhausted" {
			count = 3
		}
		if e != want || calls.Load() != count {
			t.Fatal(mode)
		}
	}
}
