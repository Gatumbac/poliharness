package interaction

import (
	a "github.com/Gatumbac/poliharness/internal/academic"
	"time"
)

func AssignmentStatus(t a.Assignment, now time.Time) string {
	if t.Submission.GradedWithoutSubmission {
		return "Calificada sin registro de entrega"
	}
	s := "Estado sin confirmar"
	if t.Closed(now) {
		switch t.Submission.Status {
		case "pending":
			return "Cerrada sin entregar"
		case "resubmit":
			return "Reentrega cerrada"
		case "unknown":
			return "Cerrada. Estado sin confirmar"
		}
	}
	switch t.Submission.Status {
	case "pending":
		s = "Pendiente"
	case "resubmit":
		s = "Requiere otra entrega"
	case "excused":
		s = "Exonerada"
	case "submitted":
		s = "Entregada"
		if t.Submission.Late {
			s += " con retraso"
		}
	}
	if t.Upcoming(now) && a.Pending.Matches(t, now) {
		return "Abre próximamente. " + s
	}
	if a.Overdue.Matches(t, now) {
		s = "Vencida. " + s
	}
	return s
}
