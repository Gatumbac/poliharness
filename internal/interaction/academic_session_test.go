package interaction

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/academictest"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/review"
)

type syntheticClient struct {
	*academictest.Source
	read   func() error
	closed bool
}

func (c *syntheticClient) Close() { c.closed = true }
func (c *syntheticClient) ListCourses(ctx context.Context) ([]a.Course, error) {
	if c.read != nil {
		return nil, c.read()
	}
	return c.Source.ListCourses(ctx)
}
func (c *syntheticClient) GetDetail(context.Context, string, string) (a.Detail, error) {
	return a.Detail{}, a.ErrUnavailable
}
func (c *syntheticClient) GetRubric(context.Context, string, string) (a.Rubric, error) {
	return a.Rubric{}, a.ErrUnavailable
}

func simulated(_ context.Context, token string) (AcademicClient, a.Identity, error) {
	id := a.Identity{Source: a.ESPOL, Account: "42"}
	switch token {
	case "foreign":
		id.Account = "43"
	case "expired":
		return nil, a.Identity{}, a.ErrExpired
	case "offline":
		return nil, a.Identity{}, a.ErrUnavailable
	}
	return &syntheticClient{Source: academictest.New(time.Unix(0, 0))}, id, nil
}
func connectFixture(t *testing.T, s *AcademicSession, persist bool) AcademicAccess {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	token := []byte("fixture")
	g, err := s.BeginLogin(ctx, token)
	if err != nil || token[0] != 0 {
		t.Fatal("begin", err)
	}
	if err := s.CommitLogin(ctx, g, persist); err != nil {
		t.Fatal(err)
	}
	access, err := s.Access()
	if err != nil {
		t.Fatal(err)
	}
	return access
}

func TestAcademicSessionRestore(t *testing.T) {
	ctx := t.Context()
	store := credentials.AcademicFileStore{Dir: private.Dir(t.TempDir() + "/private")}
	calls := 0
	auth := func(ctx context.Context, token string) (AcademicClient, a.Identity, error) {
		calls++
		return simulated(ctx, token)
	}
	first := NewAcademicSession(store, auth)
	if first.Restore(ctx) != os.ErrNotExist || calls != 0 {
		t.Fatal("missing")
	}
	original := connectFixture(t, first, true)
	first.Close()
	if original.Lifetime.Err() == nil {
		t.Fatal("lifetime")
	}
	s := NewAcademicSession(store, auth)
	defer s.Close()
	if status, err := s.Status(ctx); err != nil || !status.Stored || calls != 1 {
		t.Fatal("local status")
	}
	if err := s.Restore(ctx); err != nil || calls != 2 {
		t.Fatal("restore", err)
	}
	access, _ := s.Access()
	if _, err := access.Source.ListCourses(ctx); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"foreign", "expired", "offline"} {
		if _, err := s.BeginLogin(ctx, []byte(token)); err == nil || access.Lifetime.Err() != nil {
			t.Fatal("replacement")
		}
	}
	old, _ := store.Load(ctx)
	tmp := connectFixture(t, s, false)
	if access.Lifetime.Err() == nil {
		t.Fatal("old grant")
	}
	if got, _ := store.Load(ctx); got != old {
		t.Fatal("file changed")
	}
	s.client.(*syntheticClient).read = func() error { return a.ErrExpired }
	if _, err := tmp.Source.ListCourses(ctx); !errors.Is(err, a.ErrExpired) {
		t.Fatal(err)
	}
	if got, _ := store.Load(ctx); got != old {
		t.Fatal("temporary expiry")
	}
	if err := s.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	active, _ := s.Access()
	other := NewAcademicSession(store, auth)
	defer other.Close()
	if err := other.Logout(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := active.Source.ListCourses(ctx); !errors.Is(err, credentials.ErrConflict) || active.Lifetime.Err() == nil {
		t.Fatal("remote logout")
	}
}

func TestAcademicSessionFailures(t *testing.T) {
	ctx := t.Context()
	for _, token := range []string{"foreign", "expired", "offline"} {
		store := &credentials.AcademicMemoryStore{}
		_, err := store.Save(ctx, credentials.AcademicCredential{Source: a.ESPOL, AccountID: "42", Token: token})
		if err != nil {
			t.Fatal(err)
		}
		s := NewAcademicSession(store, simulated)
		if s.Restore(ctx) == nil {
			t.Fatal("invalid restore")
		}
		status, err := s.Status(ctx)
		if err != nil || status.Stored == (token == "expired") || status.State == Connected {
			t.Fatal("restore state")
		}
		s.Close()
	}
}

func TestAcademicSessionExpiredRead(t *testing.T) {
	ctx := t.Context()
	store := &credentials.AcademicMemoryStore{}
	s := NewAcademicSession(store, simulated)
	defer s.Close()
	access := connectFixture(t, s, true)
	c := s.client.(*syntheticClient)
	c.read = func() error { return a.ErrForbidden }
	if _, err := access.Source.ListCourses(ctx); err != a.ErrForbidden || c.closed {
		t.Fatal("forbidden")
	}
	c.read = func() error { return a.ErrExpired }
	if _, err := access.Source.ListCourses(access.Lifetime); !errors.Is(err, a.ErrExpired) || !c.closed {
		t.Fatal("expiry")
	}
	if status, _ := s.Status(ctx); status.Stored || status.State != Expired {
		t.Fatal("expired record")
	}
}

func TestAcademicSessionLateRead(t *testing.T) {
	ctx := t.Context()
	for _, external := range []bool{true, false} {
		store := &credentials.AcademicMemoryStore{}
		s := NewAcademicSession(store, simulated)
		access := connectFixture(t, s, true)
		started, finish := make(chan struct{}), make(chan struct{})
		s.client.(*syntheticClient).read = func() error { close(started); <-finish; return a.ErrExpired }
		done := make(chan error, 1)
		go func() { _, err := access.Source.ListCourses(ctx); done <- err }()
		<-started
		if external {
			c, _ := store.Load(ctx)
			if _, err := store.Save(ctx, c); err != nil {
				t.Fatal(err)
			}
		} else {
			connectFixture(t, s, true)
		}
		close(finish)
		err := <-done
		if external && !errors.Is(err, credentials.ErrConflict) || !external && err != context.Canceled {
			t.Fatal(err)
		}
		if _, err := store.Load(ctx); err != nil {
			t.Fatal("lost revision")
		}
		s.Close()
	}
}

func TestAcademicSessionCancelledLogin(t *testing.T) {
	entered := make(chan struct{})
	s := NewAcademicSession(&credentials.AcademicMemoryStore{}, func(ctx context.Context, token string) (AcademicClient, a.Identity, error) {
		close(entered)
		<-ctx.Done()
		return simulated(ctx, token)
	})
	done := make(chan error, 1)
	go func() { _, err := s.BeginLogin(t.Context(), []byte("fixture")); done <- err }()
	<-entered
	s.Close()
	if <-done != context.Canceled {
		t.Fatal("late authentication")
	}
}

type failingAcademicStore struct {
	credentials.AcademicMemoryStore
	fail bool
}

func (f *failingAcademicStore) Save(ctx context.Context, c credentials.AcademicCredential) (credentials.AcademicCredential, error) {
	if f.fail {
		return credentials.AcademicCredential{}, private.ErrUnsafe
	}
	return f.AcademicMemoryStore.Save(ctx, c)
}
func (f *failingAcademicStore) Delete(ctx context.Context, r string) error {
	if f.fail {
		return private.ErrUnsafe
	}
	return f.AcademicMemoryStore.Delete(ctx, r)
}

func TestAcademicSessionStorageFailure(t *testing.T) {
	ctx := t.Context()
	store := &failingAcademicStore{}
	s := NewAcademicSession(store, simulated)
	defer s.Close()
	old := connectFixture(t, s, true)
	store.fail = true
	g, err := s.BeginLogin(ctx, []byte("candidate"))
	if err != nil {
		t.Fatal(err)
	}
	if s.CommitLogin(ctx, g, true) != private.ErrUnsafe || old.Lifetime.Err() != nil {
		t.Fatal("replacement")
	}
	if s.Logout(ctx) != private.ErrUnsafe || old.Lifetime.Err() == nil {
		t.Fatal("logout")
	}
	if status, _ := s.Status(ctx); !status.Stored || status.State != Disconnected {
		t.Fatal("remaining credential")
	}
}

func TestTemporaryRevisionChange(t *testing.T) {
	for _, saved := range []bool{true, false} {
		ctx := t.Context()
		store := &credentials.AcademicMemoryStore{}
		s := NewAcademicSession(store, simulated)
		defer s.Close()
		if saved {
			connectFixture(t, s, true)
		}
		access := connectFixture(t, s, false)
		other := NewAcademicSession(store, simulated)
		defer other.Close()
		connectFixture(t, other, true)
		current, _ := store.Load(ctx)
		if _, err := access.Source.ListCourses(ctx); !errors.Is(err, credentials.ErrConflict) || access.Lifetime.Err() == nil {
			t.Fatal("temporary access survived revision change")
		}
		if got, err := store.Load(ctx); err != nil || got != current {
			t.Fatal("new credential changed")
		}
	}
}

func TestUnreadableAcademicRevision(t *testing.T) {
	dir := t.TempDir() + "/private"
	store := credentials.AcademicFileStore{Dir: private.Dir(dir)}
	s := NewAcademicSession(store, simulated)
	defer s.Close()
	access := connectFixture(t, s, true)
	path := dir + "/academic-credentials.json"
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if access.Validate(t.Context()) == nil || access.Lifetime.Err() == nil {
		t.Fatal("invalid file retained access")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "invalid" {
		t.Fatal("invalid file modified")
	}
}

func TestConnectedReviewRequiresConsent(t *testing.T) {
	s := NewAcademicSession(new(credentials.AcademicMemoryStore), simulated)
	defer s.Close()
	access := connectFixture(t, s, false)
	co := New(Dependencies{Access: &access})
	for _, mode := range []string{"", "academic"} {
		var q Request
		if mode != "" {
			q.Review.Mode = review.Academic
		}
		if _, err := co.Open(t.Context(), q, nil, Hooks{}); err != consent.ErrRequired {
			t.Fatal(err)
		}
	}
	s.Close()
	if access.AllowsReview() || (AcademicAccess{}).AllowsReview() {
		t.Fatal("review available without active access")
	}
}
