package interaction

import (
	a "github.com/Gatumbac/poliharness/internal/academic"
	"testing"
	"time"
)

func TestClosedStatus(t *testing.T) {
	now := time.Unix(42, 0)
	for state, want := range map[string]string{"pending": "Cerrada sin entregar", "resubmit": "Reentrega cerrada", "unknown": "Cerrada. Estado sin confirmar", "submitted": "Entregada con retraso", "excused": "Exonerada"} {
		task := a.Assignment{Lock: &now, Submission: a.Submission{Status: state, Late: state == "submitted"}}
		if got := AssignmentStatus(task, now); got != want {
			t.Errorf("%s: %s", state, got)
		}
	}
}
