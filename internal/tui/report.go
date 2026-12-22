package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"

	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
	"strconv"
	"strings"
)

func (c conversation) renderReport(number int) string {
	var b strings.Builder
	if number > 0 {
		interaction.WriteFinding(&b, c.report.Findings[number-1], true)
	} else {
		interaction.WriteReport(&b, *c.report, c.info.Assignment, true)
	}
	return strings.TrimSpace(b.String())
}

func (m *model) openReport(line string) tea.Cmd {
	c := &m.chat
	if c.report == nil {
		c.notice = "No hay un informe vigente. Usa /review."
		return nil
	}
	n := 0
	if line != "/report" {
		v, e := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "/report")))
		if e != nil || v < 1 || v > len(c.report.Findings) {
			c.notice = "Elige un criterio disponible con /report y su número."
			return nil
		}
		n = v
	}
	c.scroll = 0
	c.browsing = true
	c.detail = n > 0
	c.criterion = max(1, n)
	return nil
}
func (c conversation) reportText() string {
	n := len(c.report.Findings)
	if n == 0 {
		return c.renderReport(0)
	}
	header := fmt.Sprintf("Criterio %d de %d\n", c.criterion, n)
	if c.detail {
		return header + c.renderReport(c.criterion)
	}
	var b strings.Builder
	b.WriteString(header)
	for i, f := range c.report.Findings {
		prefix := "  "
		if i+1 == c.criterion {
			prefix = "› "
		}
		fmt.Fprintf(&b, "%s%d. %s\n", prefix, i+1, safeLabel(f.Description+" "+f.Criterion))
	}
	return b.String() + "\n" + c.renderReport(0)
}
func (m *model) reportKey(key string) {
	c := &m.chat
	n := len(c.report.Findings)
	page := max(1, m.height-3)
	switch key {
	case "esc":
		if c.detail {
			c.detail = false
		} else {
			c.browsing = false
		}
	case "pgdown":
		c.scroll = min(m.chatLimit(), c.scroll+page)
		return
	case "pgup":
		c.scroll = max(0, c.scroll-page)
		return
	case "end":
		c.scroll = m.chatLimit()
		return
	case "home":
	case "enter":
		c.detail = n > 0
	case "up", "left":
		c.criterion = max(1, c.criterion-1)
	case "down", "right":
		c.criterion = max(1, min(n, c.criterion+1))
	default:
		return
	}
	c.scroll = 0
	if c.browsing && !c.detail && key != "home" {
		m.focusCriterion()
	}
}

// The linear report remains complete. The interactive index opens evidence on demand.
func (m model) reportIndex(w int) (string, int) {
	c := m.chat
	r := *c.report
	findings := r.Findings
	r.Findings = nil
	if r.Targeted {
		r.Estimate = nil
	}
	var b strings.Builder
	interaction.WriteReport(&b, r, c.info.Assignment, true)
	if len(findings) == 0 {
		return b.String(), 0
	}
	if !r.Targeted {
		fmt.Fprintf(&b, "\nRequisitos evaluados: %d\n", len(findings))
		for _, status := range []review.Status{review.Satisfied, review.Partial, review.Missing, review.Unverified, review.Unknown} {
			if count := r.Counts[status]; count > 0 {
				fmt.Fprintf(&b, "%s: %d\n", m.findingBadge(status), count)
			}
		}
	}
	fmt.Fprintf(&b, "\nCriterio %d de %d\n", c.criterion, len(findings))
	selected := 0
	for i, f := range findings {
		active := i+1 == c.criterion
		if active {
			selected = strings.Count(ansi.Hardwrap(ansi.Wordwrap(b.String(), w, ""), w, false), "\n")
		}
		title := fmt.Sprintf("%d. %s", i+1, interaction.FindingTitle(f))
		row := columns(title, m.findingBadge(f.Status), w-2)
		b.WriteString(m.theme.option(row, active) + "\n")
	}
	return strings.TrimSpace(b.String()), selected
}

func (m model) findingBadge(s review.Status) string {
	color := m.theme.colors.secondary
	switch s {
	case review.Satisfied:
		color = m.theme.colors.success
	case review.Partial, review.Unverified:
		color = m.theme.colors.warning
	case review.Missing:
		color = m.theme.colors.failure
	}
	text := interaction.FindingStatus(s)
	if s == review.Unverified {
		text = "? " + text
	}
	return m.theme.tint(color, text)
}

func (m *model) focusCriterion() {
	_, row := m.reportIndex(max(1, fit(m.width, m.height).width))
	m.chat.scroll = min(m.chatLimit(), max(0, row-max(1, m.height/2)))
}

func (m model) criterionDetail() string {
	c := m.chat
	f := c.report.Findings[c.criterion-1]
	var b strings.Builder
	fmt.Fprintf(&b, "Criterio %d de %d\n%s\n%s", c.criterion, len(c.report.Findings), m.theme.emphasis(interaction.FindingTitle(f)), m.findingBadge(f.Status))
	section := func(title, value string) {
		if strings.TrimSpace(value) != "" {
			fmt.Fprintf(&b, "\n\n%s\n%s", m.theme.emphasis(title), value)
		}
	}
	source := interaction.FindingSource(f, true)
	if f.Passage != "" {
		source += "\n" + interaction.ReportText(f.Passage)
	}
	section("Fuente", source)
	section("Evaluación", interaction.ReportText(f.Explanation))
	var citations []string
	add := func(v review.Citation) {
		text := fmt.Sprintf("%s, líneas %d a %d", interaction.ReportText(v.Path), v.Start, v.End)
		citations = append(citations, m.theme.tint(m.theme.colors.secondary, text))
	}
	if f.Reference != nil {
		add(*f.Reference)
	}
	for _, v := range f.Evidence {
		add(v)
	}
	section("Evidencia", strings.Join(citations, "\n"))
	section("Qué puedes mejorar", interaction.ReportText(f.Next))
	return b.String()
}

func (c conversation) reviewSummary() string {
	title := "Revisión completada"
	if c.reassessing {
		title = "Reevaluación completada"
	}
	r := c.report
	if r.Targeted {
		return title + "\nRevisión específica de tu pregunta."
	}
	if len(r.Findings) == 0 {
		return title + "\nConsulta las observaciones del informe."
	}
	var parts []string
	for _, s := range []review.Status{review.Satisfied, review.Partial, review.Missing, review.Unverified, review.Unknown} {
		if n := r.Counts[s]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s: %d", interaction.FindingStatus(s), n))
		}
	}
	return title + "\n" + strings.Join(parts, "    ")
}
