package interaction

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/review"
	"slices"
	"sync"
)

type Session struct {
	inner    *review.Session
	info     SessionInfo
	ctx      context.Context
	cancel   context.CancelFunc
	h        Hooks
	question string
	mu       sync.Mutex
}

func (s *Session) Info() SessionInfo { a := s.info; a.Paths = slices.Clone(a.Paths); return a }
func (s *Session) Cancel()           { s.cancel() }
func (s *Session) Close() error {
	s.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.inner.Close()
}
