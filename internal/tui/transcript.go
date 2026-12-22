package tui

import (
	"charm.land/lipgloss/v2"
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
	for i, msg := range history {
		if i > 0 {
			b.WriteByte('\n')
			if w == 0 || msg.kind != messageActivity || history[i-1].kind != messageActivity {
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
