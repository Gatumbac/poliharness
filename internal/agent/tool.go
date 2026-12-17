package agent

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

type Registry struct {
	tools map[string]Tool
	defs  []Definition
}

var namePattern = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func NewRegistry(ts ...Tool) (*Registry, error) {
	r := &Registry{tools: make(map[string]Tool)}
	for _, t := range ts {
		if t == nil || reflect.ValueOf(t).Kind() == reflect.Pointer && reflect.ValueOf(t).IsNil() {
			return nil, errors.New("nil tool")
		}
		name := t.Name()
		var schema struct{ Type string }
		raw := t.Schema()
		if !namePattern.MatchString(name) || r.tools[name] != nil || json.Unmarshal(raw, &schema) != nil || schema.Type != "object" {
			return nil, errors.New("invalid or duplicate tool definition")
		}
		r.tools[name] = t
		r.defs = append(r.defs, Definition{name, t.Description(), slices.Clone(raw)})
	}
	return r, nil
}

func (r *Registry) definitions() []Definition {
	d := slices.Clone(r.defs)
	for i := range d {
		d[i].Schema = slices.Clone(d[i].Schema)
	}
	return d
}

func (a *Agent) execute(ctx context.Context, c ToolCall, turn int) (string, error) {
	deny := func() (string, error) { a.emit("denied", turn); return "permission denied", nil }
	t := a.cfg.Registry.tools[c.Name]
	if t == nil {
		return "unknown tool", nil
	}
	var args map[string]json.RawMessage
	if json.Unmarshal(c.Arguments, &args) != nil || args == nil {
		return "invalid arguments", nil
	}
	perm := t.Permission()
	switch perm {
	case Read:
	case Write, Exec:
		if a.cfg.Approver == nil {
			return deny()
		}
		ok, err := a.cfg.Approver.Approve(ctx, ApprovalRequest{c.Name, perm, slices.Clone(c.Arguments)})
		if err != nil || !ok {
			return deny()
		}
	default:
		return deny()
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	a.emit("tool", turn)
	out, err := t.Run(ctx, slices.Clone(c.Arguments))
	if err != nil {
		return "tool failed", nil
	}
	if len(out) > a.cfg.OutputBytes {
		out = strings.ToValidUTF8(out[:a.cfg.OutputBytes], "") + " [truncated]"
		a.emit("truncate", turn)
	}
	return out, nil
}
