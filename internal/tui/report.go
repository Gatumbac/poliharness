package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"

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
}
