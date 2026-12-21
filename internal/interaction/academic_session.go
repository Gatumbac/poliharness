package interaction

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
)

var ErrAcademicIdentity = errors.New("academic account mismatch")

type AcademicClient interface {
	a.Source
	a.DetailReader
	a.RubricReader
	Close()
}
type AcademicAuthenticator func(context.Context, string) (AcademicClient, a.Identity, error)
type academicStore interface {
	Load(context.Context) (credentials.AcademicCredential, error)
	Save(context.Context, credentials.AcademicCredential) (credentials.AcademicCredential, error)
	Delete(context.Context, string) error
}

type AcademicStatus struct {
	revision          string
	State             AcademicState
	Stored, Temporary bool
}

type login struct {
	client     AcademicClient
	credential credentials.AcademicCredential
	restore    bool
}

func (access AcademicAccess) AllowsReview() bool {
	r, ok := access.Source.(sessionReader)
	return ok && r.session != nil && access.Lifetime != nil && access.Lifetime.Err() == nil
}

// AcademicSession serializes local transitions. Authentication and reader calls
// run outside the lock and must still own their generation on return.
type AcademicSession struct {
	mu           sync.Mutex
	connection   AcademicConnection
	store        academicStore
	authenticate AcademicAuthenticator
	pending      *login
	client       AcademicClient
	revision     string
	temporary    bool
	closed       bool
}

func NewAcademicSession(store academicStore, authenticate AcademicAuthenticator) *AcademicSession {
	return &AcademicSession{store: store, authenticate: authenticate}
}

func (s *AcademicSession) stored(ctx context.Context) (credentials.AcademicCredential, error) {
	c, err := s.store.Load(ctx)
	if errors.Is(err, os.ErrNotExist) {
		return credentials.AcademicCredential{}, nil
	}
	return c, err
}

func (s *AcademicSession) Status(ctx context.Context) (AcademicStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.stored(ctx)
	if s.client != nil && ctx.Err() == nil && (err != nil || c.Revision != s.revision) {
		s.release()
	}
	return AcademicStatus{c.Revision, s.connection.State(), c.Revision != "", s.temporary}, err
}

func (s *AcademicSession) cancel() {
	s.connection.CancelAttempt(s.connection.attempt)
	if s.pending != nil {
		s.pending.client.Close()
		s.pending = nil
	}
}
func (s *AcademicSession) CancelLogin(g uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g == s.connection.attempt {
		s.cancel()
	}
}

func (s *AcademicSession) BeginLogin(ctx context.Context, token []byte) (uint64, error) {
	defer clear(token)
	if len(token) == 0 || len(token) > 4096 {
		return 0, a.ErrUnavailable
	}
	return s.begin(ctx, string(token), false)
}

func (s *AcademicSession) Restore(ctx context.Context) error {
	g, err := s.begin(ctx, "", true)
	if err != nil {
		return err
	}
	return s.CommitLogin(ctx, g, true)
}

func (s *AcademicSession) begin(ctx context.Context, token string, restore bool) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, context.Canceled
	}
	c, err := s.stored(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.release()
		}
		return 0, err
	}
	if s.client != nil && s.revision != c.Revision {
		s.release()
		return 0, credentials.ErrConflict
	}
	if restore && c.Revision == "" {
		return 0, os.ErrNotExist
	}

	if !restore {
		c.Token = token
	}
	s.cancel()
	// The operation deadline must not become the lifetime of a committed client.
	life, g := s.connection.Begin(context.Background())
	abort := s.connection.abort
	stop := context.AfterFunc(ctx, abort)
	s.mu.Unlock()
	client, id, err := s.authenticate(life, c.Token)
	stop()
	s.mu.Lock()
	if g != s.connection.attempt || life.Err() != nil || ctx.Err() != nil {
		if client != nil {
			client.Close()
		}
		s.connection.CancelAttempt(g)
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, context.Canceled
	}
	if err != nil || client == nil || id.Source != a.ESPOL || !id.Valid(a.ESPOLOrigin) ||
		(c.AccountID != "" && id.Account != c.AccountID) || (s.client != nil && id != s.connection.identity) {
		s.connection.CancelAttempt(g)
		if client != nil {
			client.Close()
		}
		if err == nil && client != nil && id.Source == a.ESPOL && id.Valid(a.ESPOLOrigin) {
			return 0, ErrAcademicIdentity
		}
		if errors.Is(err, a.ErrExpired) && restore {
			if s.client != nil && !s.temporary {
				return 0, errors.Join(a.ErrExpired, s.expire(ctx, s.connection.generation))
			}
			if s.client == nil {
				s.connection.state = Expired
			}
			return 0, errors.Join(a.ErrExpired, s.store.Delete(ctx, c.Revision))
		}
		for _, known := range []error{a.ErrExpired, a.ErrForbidden, a.ErrNotFound, context.Canceled, context.DeadlineExceeded} {
			if errors.Is(err, known) {
				return 0, known
			}
		}
		return 0, a.ErrUnavailable
	}
	c.AccountID, c.Source = id.Account, id.Source
	s.pending = &login{client, c, restore}
	return g, nil
}

// CommitLogin requires explicit consent to persist a new token. Restoration
// only compares the observed revision and never rewrites an existing record.
func (s *AcademicSession) CommitLogin(ctx context.Context, g uint64, persist bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending
	if p == nil || g != s.connection.attempt {
		return context.Canceled
	}
	c := p.credential
	var err error
	if persist && !p.restore {
		c, err = s.store.Save(ctx, c)
	} else {
		var current credentials.AcademicCredential
		current, err = s.stored(ctx)
		if err == nil && current.Revision != c.Revision {
			err = credentials.ErrConflict
		}
	}
	if err != nil {
		s.cancel()
		if errors.Is(err, credentials.ErrConflict) || (!persist && ctx.Err() == nil) {
			s.release()
		}
		return err
	}
	if !s.connection.Connect(g, a.Identity{Source: c.Source, Account: c.AccountID}, a.ESPOLOrigin) {
		s.cancel()
		return context.Canceled
	}
	if s.client != nil {
		s.client.Close()
	}
	s.client, s.revision, s.temporary = p.client, c.Revision, !persist
	s.pending = nil
	return nil
}

func (s *AcademicSession) release() {
	s.cancel()
	s.connection.Disconnect()
	if s.client != nil {
		s.client.Close()
	}
	s.client, s.revision, s.temporary = nil, "", false
}

func (s *AcademicSession) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.release()
}

func (s *AcademicSession) Logout(ctx context.Context) error { return s.logout(ctx, nil) }

// LogoutObserved binds confirmation to the revision seen before prompting.
func (s *AcademicSession) LogoutObserved(ctx context.Context, status AcademicStatus) error {
	return s.logout(ctx, &status)
}
func (s *AcademicSession) logout(ctx context.Context, observed *AcademicStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return context.Canceled
	}
	revision := s.revision
	if s.client == nil {
		c, err := s.stored(ctx)
		if err != nil {
			s.release()
			return err
		}
		revision = c.Revision
	}
	if observed != nil && revision != observed.revision {
		return credentials.ErrConflict
	}
	s.release()
	if revision == "" {
		return nil
	}
	return s.store.Delete(ctx, revision)
}

func (s *AcademicSession) expire(ctx context.Context, g uint64) error {
	if !s.connection.Expire(g) {
		return context.Canceled
	}
	revision, temporary := s.revision, s.temporary
	s.release()
	s.connection.state = Expired
	if temporary {
		return nil
	}
	return s.store.Delete(ctx, revision)
}

// AcademicAccess binds reads and dependent grants to one verified lifetime.
type AcademicAccess struct {
	Identity a.Identity
	Lifetime context.Context
	Source   a.Source
}

// Validate verifies the captured generation before reusing academic data.
func (access AcademicAccess) Validate(ctx context.Context) error {
	r, ok := access.Source.(sessionReader)
	if !ok {
		return a.ErrUnavailable
	}
	r.session.mu.Lock()
	defer r.session.mu.Unlock()
	return r.check(ctx)
}

func (s *AcademicSession) Access() (AcademicAccess, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client == nil {
		return AcademicAccess{}, a.ErrUnavailable
	}
	return AcademicAccess{s.connection.identity, s.connection.lifetime, sessionReader{s, s.connection.generation}}, nil
}

type sessionReader struct {
	session    *AcademicSession
	generation uint64
}

func (r sessionReader) check(ctx context.Context) error {
	s := r.session
	if s.client == nil || s.connection.generation != r.generation {
		return context.Canceled
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := s.stored(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.release()
			return errors.Join(a.ErrAccessInvalid, err)
		}
		return err
	}
	if c.Revision != s.revision {
		s.release()
		return errors.Join(a.ErrAccessInvalid, credentials.ErrConflict)
	}
	return nil
}

func readAcademic[T any](ctx context.Context, r sessionReader, read func(AcademicClient) (T, error)) (T, error) {
	var zero T
	s := r.session
	s.mu.Lock()
	err := r.check(ctx)
	client := s.client
	s.mu.Unlock()
	if err != nil {
		return zero, err
	}
	result, err := read(client)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connection.generation != r.generation {
		return zero, context.Canceled
	}
	if errors.Is(err, a.ErrExpired) {
		// Expiring cancels dependent reads, including their storage contexts.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		return zero, errors.Join(a.ErrExpired, s.expire(cleanup, r.generation))
	}
	if e := r.check(ctx); e != nil {
		return zero, e
	}
	return result, err
}
func (r sessionReader) ListCourses(ctx context.Context) ([]a.Course, error) {
	return readAcademic(ctx, r, func(c AcademicClient) ([]a.Course, error) { return c.ListCourses(ctx) })
}
func (r sessionReader) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	return readAcademic(ctx, r, func(c AcademicClient) ([]a.Assignment, error) { return c.ListAssignments(ctx, id) })
}
func (r sessionReader) GetAssignment(ctx context.Context, course, id string) (a.Assignment, error) {
	return readAcademic(ctx, r, func(c AcademicClient) (a.Assignment, error) { return c.GetAssignment(ctx, course, id) })
}
func (r sessionReader) GetDetail(ctx context.Context, course, id string) (a.Detail, error) {
	return readAcademic(ctx, r, func(c AcademicClient) (a.Detail, error) { return c.GetDetail(ctx, course, id) })
}
func (r sessionReader) GetRubric(ctx context.Context, course, id string) (a.Rubric, error) {
	return readAcademic(ctx, r, func(c AcademicClient) (a.Rubric, error) { return c.GetRubric(ctx, course, id) })
}
func (r sessionReader) Concurrency() int {
	s := r.session
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connection.generation != r.generation || s.client == nil {
		return 1
	}
	if cr, ok := s.client.(a.ConcurrentReader); ok && cr.Concurrency() > 1 {
		return cr.Concurrency()
	}
	return 1
}
