package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"image/color"
	"strings"
)

const headline = "Tus materias, tus archivos y tu IA en una sola terminal."
const mark = `██████╗  ██████╗ ██╗     ██╗
██╔══██╗██╔═══██╗██║     ██║
██████╔╝██║   ██║██║     ██║
██╔═══╝ ██║   ██║██║     ██║
██║     ╚██████╔╝███████╗██║
╚═╝      ╚═════╝ ╚══════╝╚═╝`

func (t theme) wordmark() string {
	if !t.colored() {
		return mark
	}
	width := lipgloss.Width(mark)
	a, b := lipgloss.Color(t.colors.blue), lipgloss.Color(t.colors.cyan)
	r, g, bl, _ := a.RGBA()
	R, G, B, _ := b.RGBA()
	shadow := lipgloss.Color(t.colors.shadow)
	columns := make([]string, width)
	for x := range columns {
		blend := func(first, last uint32) uint8 {
			return uint8(((int(first)*(width-1-x) + int(last)*x) / (width - 1)) >> 8)
		}
		var c color.Color = color.RGBA{blend(r, R), blend(g, G), blend(bl, B), 255}
		if t.profile == colorprofile.ANSI {
			c = lipgloss.ANSIColor(4)
			if x >= width/2 {
				c = lipgloss.ANSIColor(6)
			}
		}
		columns[x] = t.paint(c, "█")
	}
	var s strings.Builder
	x := 0
	for _, ch := range mark {
		switch ch {
		case '\n':
			s.WriteByte('\n')
			x = 0
			continue
		case ' ':
			s.WriteByte(' ')
		case '█':
			s.WriteString(columns[x])
		default:
			s.WriteString(t.paint(shadow, string(ch)))
		}
		x += lipgloss.Width(string(ch))
	}
	return s.String()
}

func (m model) title(width int) string {
	const name = "PoliHarness"
	gap := width - lipgloss.Width(name) - lipgloss.Width(m.version)
	if gap < 2 || m.version == "" {
		return name
	}
	v := m.version
	if m.theme.colored() && m.theme.profile >= colorprofile.ANSI256 {
		v = m.theme.paint(lipgloss.Color(m.theme.colors.secondary), v)
	}
	return name + strings.Repeat(" ", gap) + v
}
