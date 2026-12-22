package canvas

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetry(t *testing.T) {
	for _, code := range []int{403, 429, 503} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if calls.Add(1) < 3 {
				w.Header().Set("X-Rate-Limit-Remaining", "0")
				w.WriteHeader(code)
				return
			}
			fmt.Fprint(w, "[]")
		})
		waits := 0
		c.wait = func(_ context.Context, d time.Duration) error {
			waits++
			if d != time.Duration(waits)*time.Second {
				t.Fatal(d)
			}
			return nil
		}
		if _, e := c.get(t.Context(), route, nil); e != nil || waits != 2 {
			t.Fatal(code)
		}
	}
}
func TestDelay(t *testing.T) {
	now := time.Unix(0, 0).UTC()
	for raw, want := range map[string]int{"3": 3, "999999999999999999999": 11, "bad": 1, now.Add(5 * time.Second).Format(http.TimeFormat): 5} {
		if delay(raw, now, time.Second) != time.Duration(want)*time.Second {
			t.Fatal(raw)
		}
	}
}
func TestPageBudget(t *testing.T) {
	var calls atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n%3 != 0 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Link", fmt.Sprintf("<?page=%d>;rel=next", n))
		fmt.Fprint(w, "[1]")
	})
	c.wait = func(context.Context, time.Duration) error { return nil }
	if rows, e := c.list(t.Context(), route, nil); e == nil || rows != nil || calls.Load() != 7 {
		t.Fatal("retry budget")
	}
}

func TestCancelRetryWait(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var hits atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) { hits.Add(1); w.WriteHeader(503) })
	c.wait = func(ctx context.Context, d time.Duration) error { cancel(); return sleep(ctx, time.Hour) }
	if _, err := c.get(ctx, route, nil); err != context.Canceled || hits.Load() != 1 {
		t.Fatal(err, hits.Load())
	}
}
