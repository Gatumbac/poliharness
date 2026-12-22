package interaction

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"strings"
)

// A bare request for another pass has the same scope as /review.
// Keep any specific question intact so it cannot trigger a full estimate.
func reviewRequest(line string) (string, bool) {
	if line == "/review" || strings.HasPrefix(line, "/review ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "/review")), true
	}
	if strings.HasPrefix(line, "/") {
		return line, false
	}
	normalized := strings.Trim(strings.ToLower(line), " ¿?¡!.,")
	normalized = strings.TrimPrefix(normalized, "ya terminé, ")
	normalized = strings.TrimPrefix(normalized, "por favor, ")
	normalized = strings.TrimSuffix(normalized, ", por favor")
	for _, phrase := range []string{"revísalo otra vez", "revisalo otra vez", "revisa los cambios", "vuelve a evaluar", "revísalo nuevamente"} {
		if normalized == phrase {
			return "", true
		}
		if strings.Contains(normalized, phrase) {
			return line, true
		}
	}
	return line, false
}

type TurnKind int

const (
	FollowUp TurnKind = iota
	Assessment
)

type Turn struct {
	Kind     TurnKind
	Question string
}
type Result struct {
	Report *review.Report
	Reply  string
}

var ErrBusy = errors.New("review already running")
var ErrFilesRequired = errors.New("workspace files required for assessment")

func ParseTurn(line string) Turn {
	q, repeat := reviewRequest(line)
	if repeat {
		return Turn{Assessment, q}
	}
	return Turn{FollowUp, q}
}
func (s *Session) Initial() (Turn, bool) {
	if s.info.Mode == review.General || (s.info.Mode == review.Academic && !s.info.Files) {
		return Turn{FollowUp, s.question}, s.question != ""
	}
	return Turn{Assessment, s.question}, true
}

// Run serializes access to the reader and conversation. Hooks may cancel
// the session but must leave Close to the owner after Run returns.
func (s *Session) Run(ctx context.Context, t Turn) (out Result, err error) {
	if !s.mu.TryLock() {
		// Background cleanup may hold the lock after cancellation.
		if s.ctx.Err() != nil {
			return out, review.ErrClosed
		}
		return out, ErrBusy
	}
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		return out, review.ErrClosed
	}
	if t.Kind != FollowUp && (t.Kind != Assessment || s.info.Mode == review.General) {
		return out, review.ErrSelection
	}
	if t.Kind == Assessment && s.info.Mode == review.Academic && !s.info.Files {
		return out, ErrFilesRequired
	}
	stage := "follow_up"
	if t.Kind == Assessment {
		stage = "assessment"
	}
	defer func() {
		if err == nil {
			err = s.inner.Validate(ctx)
			if err != nil {
				out = Result{}
			}
		}
		if ctx.Err() != nil || s.ctx.Err() != nil {
			if ctx.Err() != nil {
				err = ctx.Err()
			} else {
				err = s.ctx.Err()
			}
			out = Result{}
			s.cancel()
			s.inner.Close()
		}
		if errors.Is(err, academic.ErrExpired) || errors.Is(err, academic.ErrForbidden) || errors.Is(err, academic.ErrAccessInvalid) || errors.Is(err, academic.ErrNotFound) || errors.Is(err, workspace.ErrConflict) {
			s.cancel()
			s.inner.Close()
		}
		if err != nil && s.h.Failure != nil {
			s.h.Failure(stage, reviewFailureCode(err))
		}
	}()
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if e := s.inner.Validate(ctx); e != nil {
		s.cancel()
		return out, e
	}
	if s.h.Progress != nil {
		s.h.Progress(stage)
	}
	if t.Kind == Assessment {
		r, e := s.inner.Evaluate(ctx, review.EvaluationRequest{Question: t.Question})
		if e != nil {
			return out, e
		}
		if s.h.Progress != nil {
			s.h.Progress("report")
		}
		if s.h.Failure != nil {
			for _, code := range r.Rejections {
				s.h.Failure("finding", code)
			}
		}
		return Result{Report: &r}, nil
	}
	sendCtx := ctx
	d := display{emit: s.h.OnText}
	if s.h.OnText != nil {
		sendCtx = agent.WithStream(ctx, d.write)
	}
	r, e := s.inner.Send(sendCtx, t.Question)
	if e != nil {
		return out, e
	}
	if !d.truncated {
		if d.pending.Len() == 0 && d.shown.Len() == 0 {
			d.emit = nil // Complete replies are rendered once by the caller.
			d.write(r.Reply)
		}
		if !d.truncated {
			d.flush("")
		}
	}
	return Result{Reply: d.shown.String()}, nil
}
