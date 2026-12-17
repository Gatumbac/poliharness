package tools

import (
	"context"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/agent"
)

// Activity contains only metadata from completed tool operations.
type Activity struct {
	Operation, Path string
	Failed, Partial bool
}
type observed struct {
	agent.Tool
	session *Session
}

func (t observed) Run(ctx context.Context, args json.RawMessage) (string, error) {
	out, e := t.Tool.Run(ctx, args)
	if notify := t.session.Activity; notify != nil && ctx.Err() == nil {
		var meta struct {
			Path, Error string
			Partial     bool
		}
		event := Activity{Operation: t.Name()}
		event.Failed = e != nil || json.Unmarshal([]byte(out), &meta) != nil || meta.Error != ""
		event.Partial = meta.Partial
		if !event.Failed && event.Operation == "read_file" {
			event.Path = meta.Path
		}
		notify(event)
	}
	return out, e
}
