// Package tools binds read-only agent capabilities to one selected context.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/consent"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

const (
	outputLimit   = 16 << 10
	evidenceLimit = 2 << 20
	emptySchema   = `{"type":"object","properties":{},"additionalProperties":false}`
	readSchema    = `{"type":"object","properties":{"path":{"type":"string","minLength":1},"start_line":{"type":"integer","minimum":1},"end_line":{"type":"integer","minimum":1}},"required":["path"],"dependentRequired":{"start_line":["end_line"],"end_line":["start_line"]},"additionalProperties":false}`
	searchSchema  = `{"type":"object","properties":{"query":{"type":"string","minLength":1}},"required":["query"],"additionalProperties":false}`
)

type TaskReader interface {
	Task(context.Context, string, string) (academic.Detail, error)
}
type Session struct {
	pages      map[string]bool
	coverage   AssignmentCoverage
	snapshot   *academic.Detail
	Activity   func(Activity)
	supplement string
	engine     *agent.Agent
	grant      *consent.Grant
	scope      consent.Scope
	session    *agent.Session
	pending    map[string][]workspace.Evidence
	record     []workspace.Evidence
	seen       map[workspace.Evidence]bool
	used       int
}

func (s *Session) Evidence() []workspace.Evidence { return slices.Clone(s.record) }
func (s *Session) Send(ctx context.Context, prompt string) (agent.Result, error) {
	defer clear(s.pending)
	defer func() {
		if ctx.Err() != nil {
			s.Close()
		}
	}()
	return s.runTurn(ctx, prompt, s.session.Send)
}

type tool struct {
	name, description, schema string
	run                       func(context.Context, map[string]json.RawMessage) (string, error)
}

func (t tool) Name() string                 { return t.name }
func (t tool) Description() string          { return t.description }
func (t tool) Permission() agent.Permission { return agent.Read }
func (t tool) Schema() json.RawMessage      { return json.RawMessage(t.schema) }

const invalid = `{"error":"invalid_arguments"}`
const tooLarge = `{"partial":true,"error":"result_too_large"}`

func (t tool) Run(ctx context.Context, raw json.RawMessage) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var args map[string]json.RawMessage
	if !utf8.Valid(raw) || json.Unmarshal(raw, &args) != nil || args == nil {
		return invalid, nil
	}
	var spec struct{ Properties map[string]json.RawMessage }
	if json.Unmarshal(t.Schema(), &spec) != nil {
		return invalid, nil
	}
	for k, v := range args {
		if spec.Properties[k] == nil || string(v) == "null" {
			return invalid, nil
		}
	}
	out, e := t.run(ctx, args)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if e != nil {
		return `{"error":"unavailable"}`, nil
	}
	return out, nil
}
func value(raw json.RawMessage) string {
	var v string
	if json.Unmarshal(raw, &v) != nil || strings.TrimSpace(v) == "" {
		return ""
	}
	return v
}

// NewExternalSession fixes the task, reader and destination before prompting.
func NewExternalSession(ctx context.Context, cfg agent.Config, tasks TaskReader, key workspace.Key, r *workspace.Reader, approve consent.Approve, checks ...consent.Check) (*Session, error) {
	p, ok := cfg.Provider.(interface{ Target() consent.Target })
	if !ok {
		return nil, consent.ErrDenied
	}
	s, e := NewSession(cfg, tasks, key, r)
	if e != nil {
		return nil, e
	}
	s.scope = consent.Scope{Mode: consent.Academic, Task: key, Target: p.Target()}
	if tasks == nil {
		s.scope.Mode = consent.General
		if r != nil {
			s.scope.Mode = consent.Local
		}
	}
	if r != nil {
		s.scope.Paths = r.Scopes()
	}
	s.grant, e = consent.Authorize(ctx, s.scope, approve, checks...)
	if e != nil {
		return nil, e
	}
	return s, nil
}

// Close revokes external access. The caller still owns the local reader.
func (s *Session) Close() {
	if s.grant != nil {
		s.grant.Revoke()
	}
}

// NewSession owns a fresh registry and record. The caller owns the reader lifetime.
// Use NewExternalSession for network providers.
func NewSession(cfg agent.Config, tasks TaskReader, key workspace.Key, r *workspace.Reader) (*Session, error) {
	if tasks == nil {
		if key != (workspace.Key{Workspace: key.Workspace}) || (r == nil) != (key.Workspace == "") {
			return nil, errors.New("invalid standalone context")
		}
	} else if key.Course == "" || key.Assignment == "" {
		return nil, errors.New("invalid assignment")
	}
	if cfg.Provider == nil || r != nil && r.Key() != key {
		return nil, errors.New("invalid review context")
	}
	s := &Session{pending: make(map[string][]workspace.Evidence), seen: make(map[workspace.Evidence]bool)}
	limit := cfg.OutputBytes
	if limit <= 0 || limit > outputLimit {
		limit = outputLimit
	}
	if limit < 128 {
		return nil, errors.New("tool budget too small")
	}
	cfg.OutputBytes = limit
	b := binding{s, r, limit}
	assignment := tool{"get_assignment", "Start with {} for the selected task. Reuse complete results. Only request listed sections of a partial summary, starting at offset 0. Skip rubric unless rubric_status is available. Do not retry missing or inaccessible rubrics. Follow next_offset or next_fragment and join criterion_json pieces in order.", assignmentSchema, func(ctx context.Context, args map[string]json.RawMessage) (string, error) {
		var d academic.Detail
		var e error
		if s.snapshot != nil {
			d = *s.snapshot
		} else {
			d, e = tasks.Task(ctx, key.Course, key.Assignment)
		}
		if errors.Is(e, academic.ErrExpired) || errors.Is(e, academic.ErrForbidden) || errors.Is(e, academic.ErrAccessInvalid) || errors.Is(e, academic.ErrNotFound) {
			if stop, ok := ctx.Value(stopTurn{}).(context.CancelCauseFunc); ok {
				stop(e)
			}
		}
		if e != nil {
			return "", e
		}
		if d.ID != key.Assignment || d.CourseID != key.Course {
			return "", errors.New("unexpected assignment")
		}
		s.snapshot = &d
		fields := map[string]any{"title": d.Title, "instructions": d.Instructions, "due_at": d.Due, "unlock_at": d.Unlock, "lock_at": d.Lock, "rubric": d.Rubric, "rubric_status": d.RubricStatus}
		if named, ok := tasks.(interface{ CourseName() string }); ok {
			fields["course_name"] = named.CourseName()
		}
		out := assignmentPage(fields, d, args, limit)
		if s.pages != nil {
			s.pages[out] = true
		}
		return out, nil
	}}
	var ts []agent.Tool
	if tasks != nil {
		ts = append(ts, assignment)
	}
	if r != nil {
		ts = append(ts,
			tool{"list_files", "List authorized relative paths.", emptySchema, b.list},
			tool{"read_file", "For the first read supply only path. This returns up to 100 lines prefixed with their line number and |, plus total_lines. For subsequent pages use both inclusive endpoints within total_lines. Never guess the end line.", readSchema, b.read},
			tool{"search_files", "Search authorized text for a literal substring.", searchSchema, b.search})
	}
	for i, t := range ts {
		ts[i] = observed{t, s}
	}
	registry, e := agent.NewRegistry(ts...)
	if e != nil {
		return nil, e
	}
	cfg.Registry = registry
	cfg.Provider = recorder{s, cfg.Provider}
	a, e := agent.New(cfg)
	if e != nil {
		return nil, e
	}
	s.engine = a
	s.session = a.NewSession()
	return s, nil
}

// Assess uses fresh history and evidence under the existing sequential grant.
// Do not commit unvalidated model output to the conversation.
func (s *Session) Assess(ctx context.Context, prompt string) (agent.Result, error) {
	s.session = s.engine.NewSession()
	s.pages = make(map[string]bool)
	s.coverage = AssignmentCoverage{}
	defer func() { s.pages = nil }()
	clear(s.pending)
	clear(s.seen)
	s.record = nil
	s.used = 0
	defer clear(s.pending)
	return s.runTurn(ctx, prompt, s.engine.Run)
}

// FollowUp attaches a replaceable report without putting it into persistent turn history.
func (s *Session) FollowUp(ctx context.Context, prompt, report string) (agent.Result, error) {
	s.supplement = report
	defer func() { s.supplement = "" }()
	return s.Send(ctx, prompt)
}

// The engine normally reports tool failures to the model. Loss of access
// must stop the turn before another provider request can be made.
type stopTurn struct{}

func (s *Session) runTurn(ctx context.Context, prompt string, run func(context.Context, string) (agent.Result, error)) (agent.Result, error) {
	defer func() { s.snapshot = nil }()
	child, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	r, err := run(context.WithValue(child, stopTurn{}, cancel), prompt)
	if cause := context.Cause(child); errors.Is(cause, academic.ErrExpired) || errors.Is(cause, academic.ErrForbidden) || errors.Is(cause, academic.ErrAccessInvalid) || errors.Is(cause, academic.ErrNotFound) {
		s.Close()
		return agent.Result{}, cause
	}
	return r, err
}
