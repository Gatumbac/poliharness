package tui

import (
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/charmbracelet/x/ansi"
	"regexp"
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
	case a.Submitted.Matches(t, now) && t.Submission.Late:
		color = m.theme.colors.warning
	case a.Submitted.Matches(t, now):
		color = m.theme.colors.success
	}
	return m.theme.tint(color, m.status(t))
}

func (m model) taskLabel(t a.Assignment) string {
	width := max(1, fit(m.width, m.height).width-4)
	titleWidth := width
	due := date(t.Due, m.snap.Now)
	if m.width < 60 {
		width = 0
	} else {
		titleWidth = max(1, width-ansi.StringWidth(due)-2)
	}
	title := ansi.Truncate(safeLabel(t.Title), titleWidth, "…")
	meta := m.academicStatus(t)
	if (m.screen != tasksView || m.course == "") && m.screen != courseView && m.width >= 40 {
		meta = m.theme.tint(m.theme.colors.secondary, m.courseName(t.CourseID)+"    ") + meta
	}
	return columns(title, due, width) + "\n" + meta
}

var numberedCriterion = regexp.MustCompile("^[0-9]+[.)][[:space:]]+")

func criterionTitle(i int, text string) string {
	text = safeLabel(text)
	if numberedCriterion.MatchString(strings.TrimSpace(text)) {
		return text
	}
	return fmt.Sprintf("%d. %s", i+1, text)
}

type weekGroup struct {
	title string
	tasks []a.Assignment
}

// Keep the domain snapshot intact. Both selection and display use this order.
func (m model) weekGroups() []weekGroup {
	w := m.snap.Week
	groups := []weekGroup{{title: "Hoy"}, {title: "Próximas entregas"}, {title: "Esta semana"}, {title: "Vencidas recientemente"}, {title: "Sin fecha", tasks: w.Undated}, {title: "Vencidas anteriores"}}
	now := m.snap.Now
	for _, t := range w.ThisWeek {
		i := 2
		if a.Today.Matches(t, now) {
			i = 0
		} else if t.Due != nil && t.Due.After(now) && a.Pending.Matches(t, now) {
			i = 1
		}
		groups[i].tasks = append(groups[i].tasks, t)
	}
	cutoff := w.Start.AddDate(0, 0, -7)
	for _, t := range w.Overdue {
		i := 3
		if t.Due != nil && t.Due.Before(cutoff) {
			i = 5
		}
		groups[i].tasks = append(groups[i].tasks, t)
	}
	return groups
}

func (m model) courseFilters() bool {
	return m.screen == filtersView && len(m.history) > 0 && m.history[len(m.history)-1].screen == courseView
}

func (m model) groupHeadings() map[int]string {
	if m.courseFilters() {
		return map[int]string{0: "Estado"}
	}
	if m.screen == filtersView {
		return map[int]string{0: "Materia", len(m.snap.Courses) + 1: "Estado"}
	}
	if m.screen != weekView {
		return nil
	}
	headings := map[int]string{}
	i := 0
	for _, g := range m.weekGroups() {
		if n := len(g.tasks); n > 0 {
			headings[i] = fmt.Sprintf("%s (%d)", g.title, n)
			i += n
		}
	}
	return headings
}

// Keep the numbered interface intact while offering direct keys in inline mode.
func (m model) readOnlyPage(p page) bool {
	return m.screen == rubricView || (m.screen == tasksView || m.screen == courseView) && len(p.choices) == 2 && p.choices[0].target == filtersView
}

func visibleOptions(rows []string, starts, headings []int, groups map[int]string, focus, off, end, limit int) []string {
	// Never start on the metadata line of a previous activity.
	first := 0
	for first < len(starts)-1 && starts[first] < off {
		first++
	}
	off = starts[first]
	header := -1
	for _, h := range headings {
		if h >= off {
			break
		}
		header = h
	}
	if header >= 0 && end-off < limit {
		off--
		rows[off] = rows[header]
	}
	last := min(len(rows), off+limit)
	for k := focus + 1; k < len(starts); k++ {
		next := len(rows)
		if k+1 < len(starts) {
			next = starts[k+1]
		}
		if next > last {
			last = starts[k]
			if _, ok := groups[k]; ok {
				last--
			}
			break
		}
	}
	return rows[off:last]
}

func (m model) rubricWidth() int { return min(94, max(1, fit(m.width, m.height).width)) }

// Keep continuation lines aligned and limit descriptions to 90 text cells.
func indentRubric(text string, width, n int) string {
	n = min(n, width-1)
	pad := strings.Repeat(" ", n)
	lines := ansi.Hardwrap(ansi.Wordwrap(text, width-n, ""), width-n, false)
	return pad + strings.ReplaceAll(lines, "\n", "\n"+pad)
}
func (m model) ratingBlock(r a.Rating) string {
	width := m.rubricWidth()
	name := safeLabel(r.Description)
	if !m.theme.colored() {
		name = "Nivel: " + name
	}
	label := indentRubric(name, width, 2)
	label = m.theme.tint(m.theme.colors.cyan, m.theme.emphasis(label))
	if r.Points != nil {
		points := fmt.Sprintf("%g puntos", *r.Points)
		if *r.Points == 1 {
			points = "1 punto"
		}
		if strings.Contains(label, "\n") || ansi.StringWidth(label)+2+len(points) > width {
			label += "\n" + m.theme.tint(m.theme.colors.secondary, indentRubric(points, width, 2))
		} else {
			label = columns(label, m.theme.tint(m.theme.colors.secondary, points), width)
		}
	}
	if r.LongDescription != "" {
		label += "\n" + indentRubric(safeLabel(r.LongDescription), width, 4)
	}
	return label
}

func (m model) canResetFilters() bool {
	if m.screen != filtersView || len(m.history) == 0 {
		return false
	}
	prior := m.history[len(m.history)-1]
	return prior.category != 0 || prior.screen == tasksView && prior.course != ""
}
