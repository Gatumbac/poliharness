package credentials

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/private"
)

const academicFilename = "academic-credentials.json"

var ErrConflict = errors.New("academic credential changed")

// AcademicCredential is for authentication only. Revision is empty for creation
// and must match the last Load or Save for replacement.
type AcademicCredential struct {
	Source    string `json:"source"`
	AccountID string `json:"accountId"`
	Token     string `json:"-"`
	Revision  string `json:"revision"`
}

func (AcademicCredential) String() string     { return "[academic credential]" }
func (c AcademicCredential) GoString() string { return c.String() }

func (c AcademicCredential) valid() bool {
	return c.Source == academic.ESPOL && c.AccountID != "" && len(c.AccountID) <= 4096 && c.AccountID[0] != '0' &&
		strings.Trim(c.AccountID, "0123456789") == "" && c.Token != "" && len(c.Token) <= 4096 &&
		strings.IndexFunc(c.Token, func(r rune) bool { return r < 33 || r > 126 }) < 0
}

// next runs under the store lock. A nil candidate means local deletion.
func next(current AcademicCredential, revision string, candidate *AcademicCredential) (AcademicCredential, error) {
	if candidate == nil && current.Revision == "" {
		return AcademicCredential{}, nil
	}
	if current.Revision != revision {
		return AcademicCredential{}, ErrConflict
	}
	if candidate == nil {
		return AcademicCredential{}, nil
	}
	if !candidate.valid() {
		return AcademicCredential{}, private.ErrUnsafe
	}
	if current.Revision != "" && current.AccountID != candidate.AccountID {
		return AcademicCredential{}, ErrConflict
	}
	updated := *candidate
	updated.Revision = rand.Text()
	return updated, nil
}

type AcademicMemoryStore struct {
	mu     sync.Mutex
	stored AcademicCredential
}

func (s *AcademicMemoryStore) Load(ctx context.Context) (AcademicCredential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return AcademicCredential{}, err
	}
	if s.stored.Revision == "" {
		return AcademicCredential{}, os.ErrNotExist
	}
	return s.stored, nil
}
func (s *AcademicMemoryStore) Save(ctx context.Context, c AcademicCredential) (AcademicCredential, error) {
	return s.update(ctx, c.Revision, &c)
}
func (s *AcademicMemoryStore) Delete(ctx context.Context, revision string) error {
	_, err := s.update(ctx, revision, nil)
	return err
}
func (s *AcademicMemoryStore) update(ctx context.Context, revision string, c *AcademicCredential) (AcademicCredential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return AcademicCredential{}, err
	}
	updated, err := next(s.stored, revision, c)
	if err == nil {
		s.stored = updated
	}
	return updated, err
}

// AcademicFileStore writes plaintext. Callers must obtain consent before Save.
type AcademicFileStore struct{ Dir private.Dir }

type academicDocument struct {
	Version int `json:"version"`
	AcademicCredential
	Secret string `json:"token"`
}

func readAcademic(root *os.Root) (AcademicCredential, error) {
	var d academicDocument
	if err := private.Read(root, academicFilename, &d); err != nil {
		return AcademicCredential{}, err
	}
	d.Token = d.Secret
	if d.Version != 1 || !d.valid() || len(d.Revision) < 26 || len(d.Revision) > 128 || strings.Trim(d.Revision, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
		return AcademicCredential{}, private.ErrUnsafe
	}
	return d.AcademicCredential, nil
}

func (s AcademicFileStore) Load(ctx context.Context) (c AcademicCredential, err error) {
	err = s.Dir.With(ctx, false, func(root *os.Root) error {
		var e error
		c, e = readAcademic(root)
		return e
	})
	return
}
func (s AcademicFileStore) Save(ctx context.Context, c AcademicCredential) (AcademicCredential, error) {
	return s.update(ctx, c.Revision, &c)
}
func (s AcademicFileStore) Delete(ctx context.Context, revision string) error {
	_, err := s.update(ctx, revision, nil)
	return err
}
func (s AcademicFileStore) update(ctx context.Context, revision string, c *AcademicCredential) (AcademicCredential, error) {
	var saved AcademicCredential
	err := s.Dir.With(ctx, true, func(root *os.Root) error {
		current, err := readAcademic(root)
		if err != nil && err != os.ErrNotExist {
			return err
		}
		updated, err := next(current, revision, c)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if c == nil {
			if current.Revision == "" {
				return nil
			}
			return root.Remove(academicFilename)
		}
		if err := private.Write(ctx, root, academicFilename, academicDocument{1, updated, updated.Token}); err != nil {
			return err
		}
		saved = updated
		return nil
	})
	return saved, err
}
