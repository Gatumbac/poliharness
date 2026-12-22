package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/text/unicode/norm"
)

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
	if c.intent == "" {
		rows = append(rows, pickerRow{index: 1, label: "Consulta general", current: q.Mode == review.General})
	}
	rows = append(rows, pickerRow{index: len(rows), label: "Carpeta actual", current: q.Mode == review.Local})
	if !m.canReviewTasks() {
		return rows
	}
	base := len(rows)
	query := foldSearch(c.ask.query)
	groups := map[string][]pickerRow{}
	var order []string
	for i, t := range m.snap.Tasks {
		name := m.courseName(t.CourseID)
		title := safeLabel(t.Title)
		if !strings.Contains(foldSearch(title+" "+name), query) {
			continue
		}
		if groups[t.CourseID] == nil {
			order = append(order, t.CourseID)
		}
		groups[t.CourseID] = append(groups[t.CourseID], pickerRow{i + base, name, title, q.Mode == review.Academic && q.Course == t.CourseID && q.Assignment == t.ID})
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
	page := max(1, (m.height-6)/2)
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
	lines := []string{title, "❯ " + query}
	if m.height >= 10 {
		lines = append(lines, "Cambiar cerrará la sesión actual.")
	}
	if m.snap.Coverage.Partial() && m.height >= 12 {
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
	room := max(1, m.height-len(lines)-2)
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
