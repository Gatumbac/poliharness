package review

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

var ErrModel = errors.New("model required")
var ErrClosed = errors.New("review session closed")

type Options struct {
	Prepare   func(Context) (*workspace.Link, error)
	Validate  consent.Check
	Activity  func(tools.Activity)
	Agent     agent.Config
	Offline   bool // Explicit opt-in for trusted scripted providers only.
	Files     bool
	LocalLink *workspace.Key
	Confirm   workspace.Confirm
	Approve   consent.Approve
}

// assessmentTask keeps tool reads consistent with the evaluator for one turn.
type assessmentTask struct{}
type taskReader struct {
	tools.TaskReader
	name string
}

func (r taskReader) CourseName() string { return r.name }

func (r taskReader) Task(ctx context.Context, course, id string) (academic.Detail, error) {
	if d, ok := ctx.Value(assessmentTask{}).(academic.Detail); ok && d.CourseID == course && d.ID == id {
		return d, nil
	}
	return r.TaskReader.Task(ctx, course, id)
}

// Session owns its reader and one sequential conversation.
type Session struct {
	check        consent.Check
	mode         Mode
	manual       string
	tasks        tools.TaskReader
	key          workspace.Key
	last         []byte
	conversation *tools.Session
	reader       *workspace.Reader
	instructions string
	lifetime     context.Context
}

// Open resolves the current metadata again instead of trusting mutable UI state.
func (s *Service) Open(ctx context.Context, q Request, o Options) (*Session, error) {
	if o.Agent.Provider == nil {
		return nil, ErrModel
	}
	c, e := s.Resolve(ctx, q)
	if e != nil {
		return nil, e
	}
	if c.Mode == "" || c.Mode == General && o.Files || c.Mode != Local && o.LocalLink != nil {
		return nil, ErrSelection
	}
	var preview *workspace.Link
	if o.Prepare != nil {
		preview, e = o.Prepare(c)
		if e != nil {
			return nil, e
		}
		o.Files = preview != nil
	}
	var tasks tools.TaskReader
	var reader *workspace.Reader
	key := c.key
	switch c.Mode {
	case Academic:
		tasks = taskReader{s.source, c.Course.Name}
		if o.Files {
			if c.Link != nil {
				reader, e = s.workspace.Open(ctx, key, o.Confirm)
			} else {
				reader, e = s.workspace.OpenForTask(ctx, key, o.Confirm)
				if e == nil {
					key = reader.Key()
				}
			}
		} else {
			key.Workspace = ""
		}
	case Local:
		reader, e = s.workspace.OpenTemporary(ctx, o.LocalLink, o.Confirm)
		if e == nil {
			key = reader.Key()
		}
	}
	if e != nil {
		return nil, e
	}
	if preview != nil && !reader.Matches(*preview) {
		if reader != nil {
			reader.Close()
		}
		return nil, workspace.ErrConflict
	}
	if reader != nil && c.Mode == Academic && c.Link != nil && !c.Inherited && len(c.Link.Scopes) > 0 {
		if o.Confirm == nil || !o.Confirm(key.Workspace, reader.Scopes()) {
			reader.Close()
			return nil, workspace.ErrDenied
		}
	}
	check := func(ctx context.Context) error {
		if o.Validate != nil {
			if err := o.Validate(ctx); err != nil {
				return err
			}
		}
		return reader.Validate(ctx)
	}
	session := &Session{check: check, mode: c.Mode, manual: c.Instructions, tasks: tasks, key: key, reader: reader, instructions: c.Instructions, lifetime: ctx}
	o.Agent.SystemPrompt = identity + "\nCurrent assistance mode: " + string(c.Mode)
	if !o.Offline {
		session.conversation, e = tools.NewExternalSession(ctx, o.Agent, tasks, key, reader, o.Approve, check)
	} else {
		session.conversation, e = tools.NewSession(o.Agent, tasks, key, reader)
	}
	if e != nil {
		session.Close()
		return nil, e
	}
	session.conversation.Activity = o.Activity
	return session, nil
}
func (s *Session) Validate(ctx context.Context) error {
	if s.check == nil {
		return ctx.Err()
	}
	return s.check(ctx)
}
func (s *Session) Send(ctx context.Context, prompt string) (agent.Result, error) {
	if s.conversation == nil {
		return agent.Result{}, ErrClosed
	}
	if e := s.lifetime.Err(); e != nil {
		s.Close()
		return agent.Result{}, e
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(s.lifetime, cancel)
	defer stop()
	if s.instructions != "" {
		b, _ := json.Marshal(map[string]string{"source": "user", "instructions": s.instructions, "request": prompt})
		prompt = string(b)
	}
	r, e := s.conversation.FollowUp(child, prompt, string(s.last))
	if e == nil {
		s.instructions = ""
	}
	if child.Err() != nil || s.lifetime.Err() != nil {
		s.Close()
	}
	return r, e
}
func (s *Session) Evidence() []workspace.Evidence {
	if s.conversation == nil {
		return nil
	}
	return s.conversation.Evidence()
}
func (s *Session) Close() error {
	s.last = nil
	s.manual = ""
	if s.conversation != nil {
		s.conversation.Close()
		s.conversation = nil
	}
	s.instructions = ""
	if s.reader != nil {
		r := s.reader
		s.reader = nil
		return r.Close()
	}
	return nil
}
