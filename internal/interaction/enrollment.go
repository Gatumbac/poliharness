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

// AcademicConnection belongs to the event loop. Workers receive only the
// generation's context, never the mutable controller.
type AcademicConnection struct {
	state      AcademicState
	generation uint64
	lifetime   context.Context
	cancel     context.CancelFunc
	identity   academic.Identity
}

func (c *AcademicConnection) State() AcademicState { return c.state }
func (c *AcademicConnection) Begin(parent context.Context) (context.Context, uint64) {
	c.Disconnect()
	c.generation++
	c.lifetime, c.cancel = context.WithCancel(parent)
	c.state = Connecting
	return c.lifetime, c.generation
}
func (c *AcademicConnection) Connect(g uint64, id academic.Identity, origin string) bool {
	if g != c.generation || c.state != Connecting {
		return false
	}
	if !id.Valid(origin) || id.Source != academic.ESPOL || c.lifetime.Err() != nil {
		c.Disconnect()
		return false
	}
	c.identity = id
	c.state = Connected
	return true
}
func (c *AcademicConnection) Disconnect() {
	if c.cancel != nil {
		c.cancel()
	}
	*c = AcademicConnection{generation: c.generation}
}
func (c *AcademicConnection) Expire(g uint64) bool {
	if c.state != Connected || c.generation != g {
		return false
	}
	c.Disconnect()
	c.state = Expired
	return true
}
