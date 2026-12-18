package demo

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/agent"
	"sync"
)

const (
	Notice   = "Usamos datos simulados y no nos conectamos a una IA externa."
	Course   = "Metodología de la Investigación"
	Task     = "Propuesta de investigación"
	Review   = "¿Qué me falta para completar esta actividad?"
	FollowUp = "¿Por dónde empiezo?"
)

type Factory func() (*agent.Agent, error)
type Session struct {
	mu      sync.Mutex
	session *agent.Session
	next    string
}

func Open(newAgent Factory) (*Session, error) {
	a, err := newAgent()
	if err != nil {
		return nil, err
	}
	return &Session{session: a.NewSession(), next: Review}, nil
}

var errSequence = errors.New("invalid demo turn")

func (s *Session) Ask(ctx context.Context, q string) (string, error) {
	if !s.mu.TryLock() {
		return "", errSequence
	}
	defer s.mu.Unlock()
	if q == "" || s.next != q {
		return "", errSequence
	}
	s.next = ""
	if err := ctx.Err(); err != nil {
		return "", err
	}
	r, err := s.session.Send(ctx, q)
	if err != nil {
		return "", err
	}
	if q == Review {
		s.next = FollowUp
	}
	return r.Reply, nil
}
