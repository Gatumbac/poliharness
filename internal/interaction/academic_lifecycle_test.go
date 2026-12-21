package interaction

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
)

func TestLifecycleTime(t *testing.T) {
	for _, tc := range []struct {
		name          string
		minutes, skew int
		expired       bool
	}{
		{"unknown issuance", 5, 0, false},
		{"historical threshold", 45, 0, false},
		{"past advertised expiry", 61, 0, false},
		{"clock ahead", 10, 180, false},
		{"early rejection", 10, 0, true},
		{"clock behind", 120, -115, true},
		{"suspended", 360, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			f := newLifecycle(t)
			grant := f.grants["original"]
			if tc.name == "unknown issuance" {
				grant.issued = time.Time{}
			}
			if tc.name == "early rejection" {
				grant.effective = f.server.Add(9 * time.Minute)
			}
			s := f.session(t)
			loginFixture(t, s, "original", true)
			s.Close()
			f.advance(time.Duration(tc.minutes)*time.Minute, time.Duration(tc.skew)*time.Minute)
			if tc.name == "clock ahead" && f.local.Before(grant.declared) || tc.name == "clock behind" && f.local.After(grant.declared) {
				t.Fatal("invalid skew fixture")
			}
			restored := f.session(t)
			status, err := restored.Status(ctx)
			if err != nil || !status.Stored || f.checks != 1 {
				t.Fatal("status contacted authority")
			}
			err = restored.Restore(ctx)
			if f.checks != 2 || f.mutations != 0 {
				t.Fatal("unexpected authority calls")
			}
			status, statusErr := restored.Status(ctx)
			if statusErr != nil {
				t.Fatal(statusErr)
			}
			if tc.expired {
				if !errors.Is(err, a.ErrExpired) || status.State != Expired || status.Stored {
					t.Fatal("expired session", err)
				}
			} else if err != nil || status.State != Connected || !status.Stored {
				t.Fatal("valid session", err)
			}
		})
	}
}

func TestLifecycleInterruptedReplacement(t *testing.T) {
	for _, stage := range []string{"wrong account", "cancel", "close before commit", "write failure", "committed"} {
		t.Run(stage, func(t *testing.T) {
			ctx := t.Context()
			f := newLifecycle(t)
			s := f.session(t)
			old := loginFixture(t, s, "original", true)
			before, err := f.store.Load(ctx)
			if err != nil {
				t.Fatal(err)
			}
			candidate := "replacement"
			if stage == "wrong account" {
				candidate = "other"
			}
			token := []byte(candidate)
			g, err := s.BeginLogin(ctx, token)
			if strings.Trim(string(token), "\x00") != "" {
				t.Fatal("input retained")
			}
			if stage == "wrong account" {
				if err == nil {
					t.Fatal("foreign account accepted")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			switch stage {
			case "cancel":
				s.CancelLogin(g)
				if s.CommitLogin(ctx, g, true) != context.Canceled {
					t.Fatal("cancelled attempt committed")
				}
			case "close before commit":
				s.Close()
			case "write failure":
				// Occupy the exclusive temporary path to fail before atomic rename.
				path := string(f.store.Dir) + "/.academic-credentials.json.tmp"
				if err := os.WriteFile(path, nil, 0600); err != nil {
					t.Fatal(err)
				}
				if err := s.CommitLogin(ctx, g, true); err == nil || strings.Contains(err.Error(), candidate) {
					t.Fatal("unsafe write failure")
				}
			case "committed":
				if err := s.CommitLogin(ctx, g, true); err != nil {
					t.Fatal(err)
				}
			}
			if (old.Lifetime.Err() != nil) != (stage == "committed" || stage == "close before commit") {
				t.Fatal("incorrect lifetime")
			}
			s.Close()
			restarted := f.session(t)
			if err := restarted.Restore(ctx); err != nil {
				t.Fatal(err)
			}
			after, err := f.store.Load(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if stage == "committed" {
				if after.Token != candidate || after.Revision == before.Revision {
					t.Fatal("lost commit")
				}
			} else if after != before {
				t.Fatal("lost previous credential")
			}
		})
	}
}

func TestLifecycleConcurrentCommit(t *testing.T) {
	ctx := t.Context()
	f := newLifecycle(t)
	left, right := f.session(t), f.session(t)
	loginFixture(t, left, "original", true)
	if err := right.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, s := range []*AcademicSession{left, right} {
		g, err := s.BeginLogin(ctx, []byte("replacement"))
		if err != nil {
			t.Fatal(err)
		}
		go func() { <-start; results <- s.CommitLogin(ctx, g, true) }()
	}
	close(start)
	x, y := <-results, <-results
	if !(x == nil && y == credentials.ErrConflict || y == nil && x == credentials.ErrConflict) {
		t.Fatal("commit race", x, y)
	}
	active := 0
	for _, s := range []*AcademicSession{left, right} {
		status, err := s.Status(ctx)
		if err != nil || !status.Stored {
			t.Fatal("lost file")
		}
		if status.State == Connected {
			active++
		}
	}
	if active != 1 {
		t.Fatal("stale session survived")
	}
}

func TestLifecycleLateRead(t *testing.T) {
	for _, logout := range []bool{false, true} {
		t.Run(fmt.Sprint("logout=", logout), func(t *testing.T) {
			ctx := t.Context()
			f := newLifecycle(t)
			s, other := f.session(t), f.session(t)
			access := loginFixture(t, s, "original", true)
			started, resume := make(chan struct{}), make(chan struct{})
			s.client.(*syntheticClient).read = func() error {
				close(started)
				<-resume
				if logout {
					return nil
				}
				return a.ErrExpired
			}
			done := make(chan error, 1)
			go func() { _, err := access.Source.ListCourses(ctx); done <- err }()
			<-started
			if logout {
				if err := other.Logout(ctx); err != nil {
					close(resume)
					t.Fatal(err)
				}
			} else {
				loginFixture(t, other, "replacement", true)
			}
			close(resume)
			if !errors.Is(<-done, credentials.ErrConflict) || access.Lifetime.Err() == nil {
				t.Fatal("stale read")
			}
			c, err := f.store.Load(ctx)
			if logout && err != os.ErrNotExist || !logout && (err != nil || c.Token != "replacement") {
				t.Fatal("unexpected file state")
			}
		})
	}
}

func TestLifecycleRevocation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reply   error
		applied bool
		want    string
	}{
		{"acknowledged", nil, true, "confirmed"},
		{"restricted", a.ErrForbidden, false, "denied"},
		{"missing", a.ErrNotFound, false, "unknown"},
		{"timeout before", context.DeadlineExceeded, false, "unknown"},
		{"timeout after", context.DeadlineExceeded, true, "unknown"},
		{"unavailable", a.ErrUnavailable, false, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			f := newLifecycle(t)
			s := f.session(t)
			loginFixture(t, s, "original", true)
			current := loginFixture(t, s, "replacement", true)
			if got := f.revoke("original", tc.reply, tc.applied); got != tc.want {
				t.Fatal(got)
			}
			if f.revoke("missing", nil, true) != "unknown" || f.mutations != 1 {
				t.Fatal("unknown target")
			}
			if _, err := current.Source.ListCourses(ctx); err != nil {
				t.Fatal(err)
			}
			previous := f.session(t)
			_, err := previous.BeginLogin(ctx, []byte("original"))
			if tc.applied && !errors.Is(err, a.ErrExpired) || !tc.applied && err != nil {
				t.Fatal("unexpected authority state")
			}
			if err := s.Logout(ctx); err != nil || f.mutations != 1 || f.grants["replacement"].revoked {
				t.Fatal("logout changed authority")
			}
		})
	}
}

func TestLifecycleTemporaryExpiry(t *testing.T) {
	f := newLifecycle(t)
	s := f.session(t)
	ctx := t.Context()
	loginFixture(t, s, "original", true)
	saved, err := f.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	access := loginFixture(t, s, "replacement", false)
	f.grants["replacement"].effective = f.server.Add(time.Minute)
	f.advance(time.Minute, 0)
	if _, err := access.Source.ListCourses(ctx); !errors.Is(err, a.ErrExpired) {
		t.Fatal("temporary credential not expired")
	}
	if got, err := f.store.Load(ctx); err != nil || got != saved {
		t.Fatal("temporary credential changed file")
	}
	if err := s.Restore(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestLifecycleInterruptedAuthentication(t *testing.T) {
	ctx := t.Context()
	f := newLifecycle(t)
	started := make(chan struct{})
	s := NewAcademicSession(f.store, func(life context.Context, key string) (AcademicClient, a.Identity, error) {
		if key == "replacement" {
			close(started)
			<-life.Done()
			return nil, a.Identity{}, life.Err()
		}
		return f.authenticate(life, key)
	})
	defer s.Close()
	old := loginFixture(t, s, "original", true)
	attempt, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := s.BeginLogin(attempt, []byte("replacement")); done <- err }()
	<-started
	cancel()
	if err := <-done; err != context.Canceled {
		t.Fatal("unexpected authentication result")
	}
	if _, err := old.Source.ListCourses(ctx); err != nil {
		t.Fatal("lost active credential", err)
	}
	if c, err := f.store.Load(ctx); err != nil || c.Token != "original" {
		t.Fatal("overwritten credential")
	}
}
