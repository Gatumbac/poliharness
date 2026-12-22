package tui

import (
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

type messageKind uint8

const (
	messageUser messageKind = iota
	messageAssistant
	messageActivity
	messageNotice
	messageError
	messageReviewStep
)

type message struct {
	kind    messageKind
	content string
}

func (t theme) userBlock(text string, w int) string {
	inner := max(1, w-2)
	rows := strings.Split(ansi.Hardwrap(ansi.Wordwrap(text, inner, ""), inner, false), "\n")
	rows = append([]string{"Tú"}, rows...)
	shade := t.colored() && t.profile >= colorprofile.ANSI256
	style := lipgloss.NewStyle()
	if shade {
		style = style.Background(t.profile.Convert(lipgloss.Color(t.colors.userBG))).Foreground(t.profile.Convert(lipgloss.Color(t.colors.userFG)))
	}
	for i, row := range rows {
		if shade {
			rows[i] = style.Bold(i == 0).Render(" " + row + strings.Repeat(" ", max(1, w-1-ansi.StringWidth(row))))
		} else {
			if i == 0 {
				row = t.emphasis(row)
			}
			rows[i] = " " + row
		}
	}
	return strings.Join(rows, "\n")
}

// Zero width selects the linear transcript, independent of terminal capabilities.
func (t theme) transcript(history []message, w int) string {
	var b strings.Builder
	for i := 0; i < len(history); i++ {
		msg := history[i]
		if i > 0 {
			b.WriteByte('\n')
			if w == 0 || (msg.kind != messageActivity && msg.kind != messageReviewStep) || history[i-1].kind != msg.kind {
				b.WriteByte('\n')
			}
		}
		text := msg.content
		if w == 0 {
			switch msg.kind {
			case messageUser:
				b.WriteString("Tú\n")
			case messageAssistant:
				b.WriteString("Poli\n")
			}
		} else {
			switch msg.kind {
			case messageUser:
				text = t.userBlock(text, w)
			case messageAssistant:
				text = t.paint(lipgloss.Color(t.colors.cyan), t.emphasis("Poli")) + "\n" + text
			case messageReviewStep:
				if i == 0 || history[i-1].kind != messageReviewStep {
					b.WriteString(t.emphasis("Actividad de la revisión") + "\n")
				}
				count := 1
				for i+1 < len(history) && history[i+1] == msg {
					count++
					i++
				}
				if count > 1 {
					text += fmt.Sprintf(" (×%d)", count)
				}
				marker := t.tint(t.colors.success, "✓")
				if strings.HasSuffix(msg.content, "(resultado parcial)") {
					marker = t.tint(t.colors.warning, "◐")
				}
				text = marker + " " + text
			case messageActivity, messageNotice:
				text = t.paint(lipgloss.Color(t.colors.secondary), text)
			case messageError:
				text = t.paint(lipgloss.Color(t.colors.failure), text)
			}
		}
		b.WriteString(text)
	}
	return b.String()
}
