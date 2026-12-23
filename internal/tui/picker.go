package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/text/unicode/norm"
)

type reviewTarget struct {
	course, id, title string
	linked            bool
}

func (m model) currentLink() *a.Assignment {
	if m.snap.LinkError || m.linked == nil || !m.canReviewTasks() {
		return nil
	}
	for _, t := range m.snap.Links {
		if t != nil && t.ID == m.linked.ID && t.CourseID == m.linked.CourseID {
			return t
		}
	}
	return nil
}

func (m *model) contextMenu() {
	c := &m.chat
	p := &decision{picker: true, text: "Contexto de la conversación", options: []string{"Cancelar"}}
	evaluating := c.intent != ""
	if evaluating {
		p.text = "¿Qué quieres evaluar?"
	}
	if m.canReviewTasks() {
		seen := map[[2]string]bool{}
		add := func(t a.Assignment, linked bool) {
			key := [2]string{t.CourseID, t.ID}
			if !seen[key] {
				p.targets = append(p.targets, reviewTarget{t.CourseID, t.ID, safeLabel(t.Title), linked})
				seen[key] = true
			}
		}
		if !m.snap.LinkError {
			for _, t := range m.snap.Links {
				if t != nil {
					add(*t, true)
				}
			}
		}
		p.linkedOnly = evaluating && len(p.targets) > 0
		if !p.linkedOnly {
			for _, t := range m.snap.Tasks {
				add(t, false)
			}
		}
	}
	if m.snap.LinkError || len(m.snap.Links) > 0 && (len(p.targets) == 0 || !p.targets[0].linked) {
		p.warning = "Vínculo no disponible. Elige otra opción o usa /refresh."
	}
	if !evaluating {
		p.options = append(p.options, "Consulta general")
	}
	if !p.linkedOnly {
		p.options = append(p.options, "Solo carpeta, sin actividad")
	}
	for _, target := range p.targets {
		label := target.title + "    " + m.courseName(target.course)
		if target.linked {
			label = "Vinculada: " + label
		}
		p.options = append(p.options, label)
	}
	p.text += "\nCambiar de contexto cerrará la sesión actual."
	if p.warning != "" {
		p.text += "\n" + p.warning
	}
	if m.snap.Coverage.Partial() {
		p.text += "\n" + m.coverageMessage()
	}
	c.reading = false
	c.ask = p
	c.index, c.scroll = 0, 0
}

// A refresh may change list order while a picker is open.
func (m model) resolveTarget(r reviewTarget) *a.Assignment {
	if !m.canReviewTasks() {
		return nil
	}
	if r.linked {
		if m.snap.LinkError {
			return nil
		}
		for _, t := range m.snap.Links {
			if t != nil && t.ID == r.id && t.CourseID == r.course {
				return t
			}
		}
	} else {
		for i := range m.snap.Tasks {
			t := &m.snap.Tasks[i]
			if t.ID == r.id && t.CourseID == r.course {
				return t
			}
		}
	}
	return nil
}

type pickerRow struct {
	index        int
	group, label string
	current      bool
}

func foldSearch(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s))
}

func (m model) pickerRows() []pickerRow {
	c := m.chat
	q := c.request().Review
	rows := []pickerRow{{label: "Cancelar"}}
	if c.ask.links == nil && c.intent == "" {
		rows = append(rows, pickerRow{index: 1, label: "Consulta general", current: q.Mode == review.General})
	}
	if c.ask.links == nil && !c.ask.linkedOnly {
		rows = append(rows, pickerRow{index: len(rows), label: "Solo carpeta, sin actividad", current: q.Mode == review.Local})
	}
	if !m.canReviewTasks() && c.ask.links == nil {
		return rows
	}
	base := len(rows)
	query := foldSearch(c.ask.query)
	groups := map[string][]pickerRow{}
	var order []string
	for i, r := range c.ask.targets {
		name := m.courseName(r.course)
		title := r.title
		if !strings.Contains(foldSearch(title+" "+name), query) {
			continue
		}
		if r.linked && c.ask.links == nil {
			rows = append(rows, pickerRow{i + base, "Vinculada: " + name, title, q.Mode == review.Academic && q.Course == r.course && q.Assignment == r.id})
			continue
		}
		if groups[r.course] == nil {
			order = append(order, r.course)
		}
		groups[r.course] = append(groups[r.course], pickerRow{i + base, name, title, q.Mode == review.Academic && q.Course == r.course && q.Assignment == r.id})
	}
	for _, id := range order {
		rows = append(rows, groups[id]...)
	}
	return rows
}

func (m *model) pickerKey(key, text string) tea.Cmd {
	c := &m.chat
	p := c.ask
	rows := m.pickerRows()
	page := max(1, (m.contentHeight()-6)/2)
	switch key {
	case "enter":
		if c.index < len(rows) {
			return m.decide(rows[c.index].index)
		}
	case "home":
		c.index = 0
	case "end":
		c.index = len(rows) - 1
	case "up", "shift+tab":
		c.index--
	case "down", "tab":
		c.index++
	case "pgup":
		c.index -= page
	case "pgdown":
		c.index += page
	case "wheelup":
		c.index -= 3
	case "wheeldown":
		c.index += 3
	default:
		if key == "backspace" {
			_, n := utf8.DecodeLastRuneInString(p.query)
			p.query = p.query[:len(p.query)-n]
		} else if text != "" && len(text)+len(p.query) <= 256 && safeLabel("x"+text+"x") == "x"+text+"x" {
			p.query += text
		} else {
			return nil
		}
		c.index = 0
		if p.query != "" {
			for i, r := range m.pickerRows() {
				if r.group != "" {
					c.index = i
					break
				}
			}
		}
		return nil
	}
	c.index = max(0, min(len(rows)-1, c.index))
	return nil
}

func (m model) pickerView() tea.View {
	l := fit(m.width, m.height)
	w := l.width
	c := m.chat
	rows := m.pickerRows()
	idx := min(c.index, len(rows)-1)
	query := "Buscar actividad o materia"
	if c.ask.query != "" {
		query = ansi.TruncateLeft(c.ask.query, max(0, ansi.StringWidth(c.ask.query)-w+4), "") + "▏"
	}
	title := "Contexto de la conversación"
	if c.intent != "" {
		title = "¿Qué quieres evaluar?"
	}
	if c.ask.links != nil {
		title = c.ask.text
	}
	lines := []string{title, "❯ " + query}
	if c.ask.links != nil {
		lines = append(lines, c.ask.links.label())
	} else if m.contentHeight() >= 10 {
		lines = append(lines, "Cambiar cierra el chat.")
	}
	if c.ask.warning != "" {
		lines = append(lines, c.ask.warning)
	}
	if m.snap.Coverage.Partial() && m.contentHeight() >= 12 {
		lines = append(lines, m.coverageMessage())
	}
	if c.ask.query != "" && rows[len(rows)-1].group == "" {
		lines = append(lines, "Sin resultados. Borra texto.")
	}
	var body []string
	selected := 0
	last := ""
	for i, r := range rows {
		if r.group != last {
			body = append(body, m.theme.emphasis(r.group))
			last = r.group
		}
		label := r.label
		if r.current {
			label = ansi.Truncate(label, max(1, w-12), "…") + "  ✓ Actual"
		}
		if i == idx {
			selected = len(body)
		}
		body = append(body, m.theme.option(label, i == idx))
	}
	room := max(1, m.contentHeight()-len(lines)-2)
	start := min(max(0, len(body)-room), max(0, selected-room/2))
	lines = append(lines, body[start:min(len(body), start+room)]...)
	count := fmt.Sprintf("%d/%d  ", idx+1, len(rows))
	lines = append(lines, count+m.theme.hints(w-len(count), shortcut{"↑ ↓", "navegar"}, shortcut{"Enter", "elegir"}, shortcut{"Esc", "cancelar"}))
	for i, line := range lines {
		lines[i] = strings.Repeat(" ", l.margin) + ansi.Truncate(line, w, "…")
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	if len(body) > room {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}
