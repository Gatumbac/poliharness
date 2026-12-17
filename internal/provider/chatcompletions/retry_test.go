package chatcompletions

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetry(t *testing.T) {
	for _, status := range []int{429, 503} {
		var calls atomic.Int32
		c := local(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 5 && status == 503 {
				io.WriteString(w, answer)
				return
			}
			w.WriteHeader(status)
		})
		var got []time.Duration
		c.wait = func(ctx context.Context, d time.Duration) error { got = append(got, d/time.Second); return nil }
		_, e := c.Complete(approved(t, c), agent.CompletionRequest{})
		if (e == nil) != (status == 503) || calls.Load() != 5 || !slices.Equal(got, []time.Duration{2, 4, 8, 16}) {
			t.Fatal(e, got)
		}
		ctx, cancel := context.WithCancel(approved(t, c))
		c.wait = func(ctx context.Context, d time.Duration) error { cancel(); return wait(ctx, d) }
		_, e = c.Complete(ctx, agent.CompletionRequest{})
		cancel()
		if e != context.Canceled || calls.Load() != 6 {
			t.Fatal(e)
		}
	}
}

func TestDisabledRetries(t *testing.T) {
	for _, status := range []int{429, 503} {
		var calls atomic.Int32
		c := local(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(status) })
		c.disableRetries = true
		c.wait = func(context.Context, time.Duration) error { t.Fatal("unexpected retry"); return nil }
		_, err := c.Complete(approved(t, c), agent.CompletionRequest{})
		if err != (StatusError{Code: status}) || calls.Load() != 1 {
			t.Fatalf("unexpected result: %v", err)
		}
	}
}

func TestRevokeBeforeRetry(t *testing.T) {
	var calls atomic.Int32
	c := local(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(503) })
	scope := consent.Scope{Task: workspace.Key{Source: "demo", Account: "demo", Course: "c", Assignment: "a"}, Target: c.Target()}
	g, e := consent.Authorize(t.Context(), scope, func(consent.Scope) bool { return true })
	if e != nil {
		t.Fatal(e)
	}
	ctx, done, e := g.Bind(t.Context(), scope)
	if e != nil {
		t.Fatal(e)
	}
	defer done()
	c.wait = func(context.Context, time.Duration) error { g.Revoke(); return nil }
	if _, e = c.Complete(ctx, agent.CompletionRequest{}); e == nil || calls.Load() != 1 {
		t.Fatal("retry after revocation")
	}
}
