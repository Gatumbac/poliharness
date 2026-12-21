// Package consent binds a disclosure decision to one review session.
package consent

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"slices"
	"strings"
)

var ErrRequired = errors.New("session authorization required")
var ErrDenied = errors.New("disclosure denied")

type Target struct{ Provider, Model, Endpoint string }
type Mode string

const (
	Academic Mode = "academic"
	Local    Mode = "local"
	General  Mode = "general"
)

type Scope struct {
	Mode   Mode
	Task   workspace.Key
	Target Target
	Paths  []string
}
type Approve func(Scope) bool
type Check func(context.Context) error
type Grant struct {
	checks   []Check
	scope    Scope
	lifetime context.Context
	revoke   context.CancelFunc
}
type contextKey struct{}

func Authorize(ctx context.Context, scope Scope, approve Approve, checks ...Check) (*Grant, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	k, t := scope.Task, scope.Target
	switch scope.Mode {
	case "", Academic:
		if k.Source == "" || k.Account == "" || k.Course == "" || k.Assignment == "" {
			return nil, ErrDenied
		}
	case Local:
		if k.Workspace == "" || len(scope.Paths) == 0 || k != (workspace.Key{Workspace: k.Workspace}) {
			return nil, ErrDenied
		}
	case General:
		if k != (workspace.Key{}) || len(scope.Paths) != 0 {
			return nil, ErrDenied
		}
	default:
		return nil, ErrDenied
	}
	if t.Provider == "" || t.Model == "" || t.Endpoint == "" || len(scope.Paths) > 0 && k.Workspace == "" {
		return nil, ErrDenied
	}
	if approve == nil {
		return nil, ErrRequired
	}
	preview := scope
	preview.Paths = slices.Clone(scope.Paths)
	scope.Paths = slices.Clone(scope.Paths)
	if !approve(preview) {
		return nil, ErrDenied
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	life, cancel := context.WithCancel(ctx)
	g := &Grant{slices.Clone(checks), scope, life, cancel}
	if err := g.validate(ctx); err != nil {
		return nil, err
	}
	return g, nil
}
func (g *Grant) Revoke() { g.revoke() }

func (g *Grant) validate(ctx context.Context) error {
	for _, check := range g.checks {
		if check != nil {
			if err := check(ctx); err != nil {
				g.Revoke()
				return err
			}
		}
	}
	if g.lifetime.Err() != nil {
		return ErrRequired
	}
	return ctx.Err()
}

// Bind checks the session's fixed inputs and links revocation to in-flight HTTP.
func (g *Grant) Bind(ctx context.Context, s Scope) (context.Context, func(), error) {
	if g == nil || g.lifetime == nil || g.lifetime.Err() != nil || g.scope.Mode != s.Mode || g.scope.Task != s.Task || g.scope.Target != s.Target || !slices.Equal(g.scope.Paths, s.Paths) {
		return nil, nil, ErrRequired
	}
	if err := g.validate(ctx); err != nil {
		return nil, nil, err
	}
	child, cancel := context.WithCancel(context.WithValue(ctx, contextKey{}, g))
	stop := context.AfterFunc(g.lifetime, cancel)
	return child, func() { stop(); cancel() }, nil
}

// Transfer authorizes the final encoded snapshot again on every attempt.
func Transfer(ctx context.Context, t Target, payload, key string, send func(context.Context, workspace.Snapshot) error) error {
	g, _ := ctx.Value(contextKey{}).(*Grant)
	if g == nil || g.lifetime.Err() != nil || g.scope.Target != t {
		return ErrRequired
	}
	snapshot := workspace.Snapshot{Destination: t.Endpoint, Payload: payload}
	root := g.scope.Task.Workspace
	unsafe := func(v string) bool {
		return workspace.Sensitive(v) || key != "" && strings.Contains(v, key) || len(root) > 1 && strings.Contains(v, root)
	}
	// Inspect decoded strings as well as JSON text (tool results are nested JSON).
	var body any
	if json.Unmarshal([]byte(payload), &body) != nil || unsafe(payload) || contains(body, unsafe) {
		return ErrDenied
	}
	if err := g.validate(ctx); err != nil {
		return err
	}
	return workspace.Transfer(ctx, snapshot, func(workspace.Snapshot) bool { return g.lifetime.Err() == nil }, send)
}
func contains(value any, unsafe func(string) bool) bool {
	switch v := value.(type) {
	case string:
		return unsafe(v)
	case []any:
		for _, item := range v {
			if contains(item, unsafe) {
				return true
			}
		}
	case map[string]any:
		for name, item := range v {
			if unsafe(name) || contains(item, unsafe) {
				return true
			}
		}
	}
	return false
}
