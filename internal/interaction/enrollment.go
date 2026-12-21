package interaction

import (
	"context"

	"github.com/Gatumbac/poliharness/internal/academic"
)

type AcademicState uint8

const (
	Disconnected AcademicState = iota
	Connecting
	Connected
	Expired
)

// AcademicConnection belongs to the academic session. Workers receive only the
// generation's context, never the mutable controller.
type AcademicConnection struct {
	pending    context.Context
	abort      context.CancelFunc
	attempt    uint64
	state      AcademicState
	generation uint64
	lifetime   context.Context
	cancel     context.CancelFunc
	identity   academic.Identity
}

func (c *AcademicConnection) State() AcademicState {
	if c.pending != nil && c.state != Connected {
		return Connecting
	}
	return c.state
}

// Begin keeps a verified lifetime alive until a replacement is committed.
func (c *AcademicConnection) Begin(parent context.Context) (context.Context, uint64) {
	c.CancelAttempt(c.attempt)
	c.attempt++
	c.pending, c.abort = context.WithCancel(parent)
	return c.pending, c.attempt
}

func (c *AcademicConnection) CancelAttempt(g uint64) {
	if c.abort != nil && g == c.attempt {
		c.abort()
		c.pending, c.abort = nil, nil
	}
}

func (c *AcademicConnection) Connect(g uint64, id academic.Identity, origin string) bool {
	if g != c.attempt || c.pending == nil {
		return false
	}
	if c.pending.Err() != nil || !id.Valid(origin) || id.Source != academic.ESPOL || (c.state == Connected && id != c.identity) {
		c.CancelAttempt(g)
		return false
	}
	if c.cancel != nil {
		c.cancel()
	}
	c.lifetime, c.cancel = c.pending, c.abort
	c.pending, c.abort = nil, nil
	c.state, c.identity, c.generation = Connected, id, g
	return true
}

func (c *AcademicConnection) Disconnect() {
	c.CancelAttempt(c.attempt)
	if c.cancel != nil {
		c.cancel()
	}
	*c = AcademicConnection{attempt: c.attempt}
}
func (c *AcademicConnection) Expire(g uint64) bool {
	if c.state != Connected || c.generation != g {
		return false
	}
	c.Disconnect()
	c.state = Expired
	return true
}
