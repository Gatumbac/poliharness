package review

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

var ErrModel = errors.New("model required")
var ErrClosed = errors.New("review session closed")

type Options struct {
	Activity  func(tools.Activity)
	Agent     agent.Config
	Offline   bool // Explicit opt-in for trusted scripted providers only.
	Files     bool
	LocalLink *workspace.Key
	Confirm   workspace.Confirm
	Approve   consent.Approve
}

// Session owns its reader and one sequential conversation.
type Session struct {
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
	var tasks tools.TaskReader
	var reader *workspace.Reader
	key := c.key
	switch c.Mode {
	case Academic:
		tasks = s.source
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
	session := &Session{mode: c.Mode, manual: c.Instructions, tasks: tasks, key: key, reader: reader, instructions: c.Instructions, lifetime: ctx}
	o.Agent.SystemPrompt = identity + "\nCurrent assistance mode: " + string(c.Mode)
	if !o.Offline {
		session.conversation, e = tools.NewExternalSession(ctx, o.Agent, tasks, key, reader, o.Approve)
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
