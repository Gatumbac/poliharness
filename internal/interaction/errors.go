package interaction

import (
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func reviewFailureCode(err error) string {
	if code := review.AssessmentCode(err); code != "" {
		return code
	}
	switch {
	case errors.Is(err, agent.ErrHistoryLimit):
		return "history_limit"
	case errors.Is(err, agent.ErrMaxTurns):
		return "turn_limit"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, agent.TimedOut):
		return "timeout"
	case errors.Is(err, review.ErrSelection):
		return "selection"
	case errors.Is(err, consent.ErrDenied), errors.Is(err, workspace.ErrDenied):
		return "denied"
	case errors.Is(err, agent.RateLimited):
		return "rate_limit"
	case errors.Is(err, agent.Unavailable):
		return "unavailable"
	}
	return "other"
}

var ErrChoice = errors.New("invalid choice")
