package tui

import (
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func columns(left, right string, width int) string {
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 2 {
		return left + "\n" + right
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m model) academicStatus(t a.Assignment) string {
	color := m.theme.colors.secondary
	now := m.snap.Now
	switch {
	case a.Overdue.Matches(t, now):
		color = m.theme.colors.failure
	case t.Submission.Unconfirmed() || a.Today.Matches(t, now) && a.Pending.Matches(t, now):
		color = m.theme.colors.warning
	case a.Submitted.Matches(t, now):
		color = m.theme.colors.success
	}
	return m.theme.tint(color, m.status(t))
}

func (m model) taskLabel(t a.Assignment) string {
	width := max(1, fit(m.width, m.height).width-4)
	title := ansi.Truncate(safeLabel(t.Title), width, "…")
	due := date(t.Due, m.snap.Now)
	if m.width < 60 {
		width = 0
	}
	meta := m.academicStatus(t)
	if m.screen != courseView && m.width >= 40 {
		meta = m.theme.tint(m.theme.colors.secondary, m.courseName(t.CourseID)+" · ") + meta
	}
	return columns(title, due, width) + "\n" + meta
}

// Headings occupy display rows only. Selection indices still address assignments.
func (m model) groupHeading(i int) string {
	if m.screen == filtersView {
		if i == 0 {
			return m.theme.emphasis("Materia")
		}
		if i == len(m.snap.Courses)+1 {
			return m.theme.emphasis("Estado")
		}
	}
	if m.screen == weekView {
		w := m.snap.Week
		for _, g := range []struct {
			name  string
			count int
		}{{"Vencidas", len(w.Overdue)}, {"Esta semana", len(w.ThisWeek)}, {"Sin fecha", len(w.Undated)}} {
			if i == 0 && g.count > 0 {
				return m.theme.emphasis(fmt.Sprintf("%s (%d)", g.name, g.count))
			}
			i -= g.count
		}
	}
	return ""
}
