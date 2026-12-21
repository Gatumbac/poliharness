package interaction

import (
	"context"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
)

// Only the synthetic authority knows effective expiry. The workstation's
// estimate and the advertised expiry can both be wrong.
type lifecycleGrant struct {
	account                     string
	issued, declared, effective time.Time
	revoked                     bool
}

type lifecycleFixture struct {
	server, local     time.Time
	grants            map[string]*lifecycleGrant
	store             credentials.AcademicFileStore
	checks, mutations int
}

func newLifecycle(t *testing.T) *lifecycleFixture {
	now := time.Unix(1700000000, 0).UTC()
	f := &lifecycleFixture{server: now, local: now, grants: make(map[string]*lifecycleGrant), store: credentials.AcademicFileStore{Dir: private.Dir(t.TempDir() + "/private")}}
	for _, key := range []string{"original", "replacement", "other"} {
		f.grants[key] = &lifecycleGrant{account: "42", issued: now, declared: now.Add(time.Hour), effective: now.Add(2 * time.Hour)}
	}
	f.grants["other"].account = "43"
	return f
}

func (f *lifecycleFixture) advance(elapsed, skew time.Duration) {
	f.server = f.server.Add(elapsed)
	f.local = f.local.Add(elapsed + skew)
}

func (f *lifecycleFixture) verify(key string) error {
	f.checks++
	grant := f.grants[key]
	if grant == nil || grant.revoked || !f.server.Before(grant.effective) {
		return a.ErrExpired
	}
	return nil
}
func (f *lifecycleFixture) authenticate(ctx context.Context, key string) (AcademicClient, a.Identity, error) {
	if err := f.verify(key); err != nil {
		return nil, a.Identity{}, err
	}
	client, id, err := simulated(ctx, key)
	id.Account = f.grants[key].account
	client.(*syntheticClient).read = func() error { return f.verify(key) }
	return client, id, err
}
func (f *lifecycleFixture) session(t *testing.T) *AcademicSession {
	s := NewAcademicSession(f.store, f.authenticate)
	t.Cleanup(s.Close)
	return s
}
func loginFixture(t *testing.T, s *AcademicSession, key string, persist bool) AcademicAccess {
	t.Helper()
	g, err := s.BeginLogin(t.Context(), []byte(key))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.CommitLogin(t.Context(), g, persist); err != nil {
		t.Fatal(err)
	}
	access, err := s.Access()
	if err != nil {
		t.Fatal(err)
	}
	return access
}

// A lost reply can hide either outcome. Only an explicit acknowledgement
// confirms revocation to the caller.
func (f *lifecycleFixture) revoke(key string, reply error, applied bool) string {
	grant := f.grants[key]
	if grant == nil {
		return "unknown"
	}
	f.mutations++
	if applied {
		grant.revoked = true
	}
	switch reply {
	case nil:
		return "confirmed"
	case a.ErrForbidden:
		return "denied"
	default:
		return "unknown"
	}
}
